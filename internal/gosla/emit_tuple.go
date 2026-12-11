package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Use SLA's own Copy tuples for the two-result profile. Only defined,
// nongeneric local functions with fixed scalar parameters are admitted;
// there is no multi-result ABI for external or dynamic calls here.
func (e *emitter) scalarTupleResult(fn *ast.FuncDecl) (result [2]string) {
	if fn == nil || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil ||
		fn.Type.Results == nil || len(fn.Type.Results.List) != len(result) {
		return result
	}
	for _, field := range fn.Type.Params.List {
		if len(field.Names) == 0 || parallelScalar(e.info.TypeOf(field.Type)) == "" {
			return result
		}
	}
	for i, field := range fn.Type.Results.List {
		if len(field.Names) != 0 {
			return [2]string{}
		}
		result[i] = parallelScalar(e.info.TypeOf(field.Type))
		if result[i] == "" {
			return [2]string{}
		}
	}
	return result
}

func (e *emitter) multiResultCall(x ast.Expr) *ast.CallExpr {
	call := asCall(ast.Unparen(x))
	if call != nil {
		if tuple, ok := e.info.TypeOf(call).(*types.Tuple); ok && tuple.Len() > 1 {
			return call
		}
	}
	return nil
}

func (e *emitter) localScalarTupleCall(x ast.Expr) (*ast.CallExpr, *ast.Ident, *types.Signature) {
	call := e.multiResultCall(x)
	if call != nil {
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
			if fn, ok := e.info.Uses[id].(*types.Func); ok && e.scalarTupleResult(e.funcDecls[fn])[0] != "" {
				return call, id, fn.Type().(*types.Signature)
			}
		}
	}
	return nil, nil, nil
}

func (e *emitter) tupleAssignmentSlots(st *ast.AssignStmt) ([]parallelSlot, error) {
	if len(st.Lhs) != 2 || (st.Tok != token.ASSIGN && st.Tok != token.DEFINE) {
		return nil, e.refuse(st.Pos(), "tuple call results require two plain assignment targets")
	}
	slots := make([]parallelSlot, 2)
	for i, lhs := range st.Lhs {
		var err error
		slots[i], err = e.scalarAssignmentSlot(lhs, st.Tok)
		if err != nil {
			return nil, err
		}
	}
	return slots, nil
}

func (e *emitter) stageTupleScalar(x ast.Expr, annotation string) (string, error) {
	value, err := e.signedScalarValue(x, "nonconstant array len inside a tuple operand must be the whole scalar value")
	if err != nil {
		return "", err
	}
	name := e.tmp()
	e.line("let %s: %s = %s;", name, annotation, value)
	return name, nil
}

func (e *emitter) returnScalarTuple(st *ast.ReturnStmt) error {
	if len(st.Results) == 1 {
		return e.forwardScalarTuple(st.Results[0])
	}
	if len(st.Results) != 2 {
		return e.refuse(st.Pos(), "two scalar return expressions required")
	}
	var values [2]string
	for i, x := range st.Results {
		var err error
		values[i], err = e.stageTupleScalar(x, e.fnTupleResult[i])
		if err != nil {
			return err
		}
	}
	// Evaluate both Go expressions first, then build a native tuple.
	e.line("return (%s, %s);", values[0], values[1])
	return nil
}

func (e *emitter) forwardScalarTuple(x ast.Expr) error {
	call, callee, sig := e.localScalarTupleCall(x)
	if call == nil {
		return e.refuse(x.Pos(), "tuple forwarding in return is not yet supported except for a compatible direct local two-scalar call")
	}
	if sig.Results().Len() != len(e.fnTupleResult) {
		return e.refuse(x.Pos(), "tuple return forwarding requires the same ordered int/bool results")
	}
	for i, want := range e.fnTupleResult {
		if parallelScalar(sig.Results().At(i).Type()) != want {
			return e.refuse(x.Pos(), "tuple return forwarding requires the same ordered int/bool results")
		}
	}
	text, err := e.stagedScalarTupleCall(call, callee, sig)
	if err != nil {
		return err
	}
	// Both functions use the same native Copy-tuple layout. Forward
	// the one call's result without destructuring or rebuilding it.
	e.line("return %s;", text)
	return nil
}

func (e *emitter) stagedScalarTupleCall(call *ast.CallExpr, callee *ast.Ident, sig *types.Signature) (string, error) {
	params := sig.Params()
	if len(call.Args) == 1 && params.Len() == 2 && !sig.Variadic() && call.Ellipsis == token.NoPos {
		inner, innerCallee, innerSig := e.localScalarTupleCall(call.Args[0])
		if inner != nil {
			results := innerSig.Results()
			if results.Len() != params.Len() {
				return "", e.refuse(inner.Pos(), "tuple forwarding in call arguments requires the same ordered int/bool types")
			}
			for i := 0; i < params.Len(); i++ {
				got := parallelScalar(results.At(i).Type())
				if got == "" || got != parallelScalar(params.At(i).Type()) {
					return "", e.refuse(inner.Pos(), "tuple forwarding in call arguments requires the same ordered int/bool types")
				}
			}
			value, err := e.stagedExplicitScalarTupleCall(inner, innerCallee, innerSig)
			if err != nil {
				return "", err
			}
			first, second := e.tmp(), e.tmp()
			// Evaluate the inner call once, before invoking the outer callee.
			// The native Copy tuple's elements already match its Go parameters.
			e.line("let (%s, %s) = %s;", first, second, value)
			return callee.Name + "(" + first + ", " + second + ")", nil
		}
	}
	return e.stagedExplicitScalarTupleCall(call, callee, sig)
}

// Only one tuple argument group is expanded; the inner call retains the
// explicit scalar operand path, including all its evaluation checks.
func (e *emitter) stagedExplicitScalarTupleCall(call *ast.CallExpr, callee *ast.Ident, sig *types.Signature) (string, error) {
	if len(call.Args) != sig.Params().Len() {
		return "", e.refuse(call.Pos(), "tuple forwarding in call arguments not yet supported")
	}
	args := make([]string, len(call.Args))
	for i, x := range call.Args {
		var err error
		args[i], err = e.stageTupleScalar(x, parallelScalar(sig.Params().At(i).Type()))
		if err != nil {
			return "", err
		}
	}
	return callee.Name + "(" + strings.Join(args, ", ") + ")", nil
}

func (e *emitter) assignScalarTuple(st *ast.AssignStmt, call *ast.CallExpr, callee *ast.Ident, sig *types.Signature) error {
	slots, err := e.tupleAssignmentSlots(st)
	if err != nil {
		return err
	}
	text, err := e.stagedScalarTupleCall(call, callee, sig)
	if err != nil {
		return err
	}
	var pattern [2]string
	for i := range slots {
		pattern[i] = "_"
		if slots[i].name != "_" {
			slots[i].saved = e.tmp()
			pattern[i] = slots[i].saved
		}
	}
	// Destructure one call, then store (or define) the Go variables.
	e.line("let (%s, %s) = %s;", pattern[0], pattern[1], text)
	e.storeParallelSlots(slots)
	return nil
}
