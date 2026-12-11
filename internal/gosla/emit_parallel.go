package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
)

func parallelScalar(t types.Type) string {
	switch types.Unalias(t) {
	case types.Typ[types.Int], types.Typ[types.UntypedInt]:
		return "i64"
	case types.Typ[types.Bool], types.Typ[types.UntypedBool]:
		return "bool"
	default:
		return ""
	}
}

type parallelSlot struct {
	name, annotation, saved string
	obj                     types.Object
	define                  bool
}

func (e *emitter) parallelSlots(st *ast.AssignStmt) ([]parallelSlot, error) {
	if len(st.Lhs) != len(st.Rhs) || (st.Tok != token.ASSIGN && st.Tok != token.DEFINE) {
		return nil, e.refuse(st.Pos(), "multiple assignment not yet supported")
	}
	slots := make([]parallelSlot, len(st.Lhs))
	for i, lhs := range st.Lhs {
		target, err := e.scalarAssignmentSlot(lhs, st.Tok)
		if err != nil {
			return nil, err
		}
		target.annotation = parallelScalar(e.info.TypeOf(st.Rhs[i]))
		if target.annotation == "" {
			return nil, e.refuse(st.Rhs[i].Pos(), "parallel assignment currently requires int or bool right-hand values")
		}
		slots[i] = target
	}
	return slots, nil
}

func (e *emitter) scalarAssignmentSlot(lhs ast.Expr, tok token.Token) (parallelSlot, error) {
	id, ok := ast.Unparen(lhs).(*ast.Ident)
	if !ok {
		return parallelSlot{}, e.refuse(lhs.Pos(), "parallel assignment targets must be plain int or bool names")
	}
	target := parallelSlot{name: id.Name}
	if id.Name != "_" {
		obj := e.info.Uses[id]
		if def := e.info.Defs[id]; tok == token.DEFINE && def != nil {
			obj, target.define = def, true
		}
		if obj == nil || parallelScalar(obj.Type()) == "" {
			return parallelSlot{}, e.refuse(id.Pos(), "parallel assignment currently requires int or bool targets")
		}
		target.obj = obj
	}
	return target, nil
}

// Prepared scalar locals and result slots need distinct SLA names even
// when their Go names shadow each other. Resolve by object identity, not
// spelling, and keep the checked identifier nodes and source positions.
func (e *emitter) prepareScalarLocals(file *ast.File) {
	names := make(map[types.Object]string)
	reserve := func(obj types.Object) {
		if obj == nil || names[obj] != "" {
			return
		}
		name := e.tmp()
		names[obj] = name
		if parallelScalar(obj.Type()) == "i64" {
			if e.signedLocalNames == nil {
				e.signedLocalNames = make(map[string]bool)
			}
			e.signedLocalNames[name] = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		var slots []parallelSlot
		switch st := n.(type) {
		case *ast.FuncDecl:
			if id := e.namedResult(st).ident; id != nil && id.Name != "_" {
				reserve(e.info.Defs[id])
			}
		case *ast.AssignStmt:
			if len(st.Lhs) >= 2 && len(st.Lhs) == len(st.Rhs) {
				slots, _ = e.parallelSlots(st)
			} else if len(st.Lhs) == 2 && len(st.Rhs) == 1 {
				if call, _, _ := e.localScalarTupleCall(st.Rhs[0]); call != nil {
					slots, _ = e.tupleAssignmentSlots(st)
				} else if _, ok := e.mapCommaOKSites[st]; ok {
					slots, _ = e.mapLookupSlots(st)
				}
			}
		case *ast.IfStmt:
			slots, _ = e.selectionInitSlots(st.Init)
		case *ast.SwitchStmt:
			slots, _ = e.selectionInitSlots(st.Init)
		}
		for _, slot := range slots {
			reserve(slot.obj)
		}
		return true
	})
	// Reserve lexical names after the existing explicitly signed slots.
	// Hygiene alone must not select a different scalar lowering.
	e.prepareBareScalarShadows(file, names)
	e.prepareBareLiteralStringShadows(file, names)
	if len(names) == 0 {
		return
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			obj := e.info.Defs[id]
			if obj == nil {
				obj = e.info.Uses[id]
			}
			if name := names[obj]; name != "" {
				id.Name = name
			}
		}
		return true
	})
}

func (e *emitter) parallelAssignment(st *ast.AssignStmt) error {
	slots, err := e.parallelSlots(st)
	if err != nil {
		return err
	}

	// Go evaluates the RHS expressions before assigning any left side.
	// Plain names have no address/index expression to evaluate first.
	for i, rhs := range st.Rhs {
		target := &slots[i]
		if _, isName := ast.Unparen(rhs).(*ast.Ident); target.name == "_" && isName {
			continue // a discarded bare name has no evaluation effects
		}
		value, err := e.parallelValue(rhs)
		if err != nil {
			return err
		}
		if target.name == "_" {
			e.line("let _ = %s;", value)
			continue
		}
		target.saved = e.tmp()
		e.line("let %s: %s = %s;", target.saved, target.annotation, value)
	}
	e.storeParallelSlots(slots)
	return nil
}

func (e *emitter) storeParallelSlots(slots []parallelSlot) {
	// Stores are left-to-right too (e.g. x, x = 1, 2). A := may
	// reuse some old bindings; only actual definitions get a new let.
	for _, target := range slots {
		if target.name != "_" {
			e.bind(target.name, target.saved, target.define)
		}
	}
}

func (e *emitter) parallelValue(x ast.Expr) (string, error) {
	return e.signedScalarValue(x, "nonconstant array len in a parallel assignment must be a whole right-hand expression and use int or bool elements")
}

func (e *emitter) signedScalarValue(x ast.Expr, nestedLenMessage string) (string, error) {
	if c := e.info.Types[x].Value; c != nil {
		if text := c.ExactString(); text != "-9223372036854775808" {
			return text, nil
		}
		return "(-9223372036854775807 - 1)", nil
	}
	if e.nonconstantArrayLenOperand(x) != nil {
		// The whole value is evaluated at its position, so it is safe to
		// stage the array operand here, but not from a nested len.
		name := e.tmp()
		_, err := e.bindArrayLen(name, x, true)
		return name + " as i64", err
	}
	if lenCall := e.firstNonconstantArrayLen(x); lenCall != nil {
		return "", e.refuse(lenCall.Pos(), "%s", nestedLenMessage)
	}
	return e.exprWithSignedInt(x)
}
