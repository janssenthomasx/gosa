package gosla

import (
	"go/ast"
	"go/types"
)

// Only ordinary int/bool assignments (including a direct scalar pair),
// plain int increments/decrements, and supported non-owning calls use
// this initializer path. Channel/receiver initialization stays separate.
func (e *emitter) selectionInitSlots(init ast.Stmt) ([]parallelSlot, bool) {
	switch st := init.(type) {
	case nil, *ast.EmptyStmt:
		return nil, true
	case *ast.AssignStmt:
		for _, rhs := range st.Rhs {
			if _, recv := recvChan(ast.Unparen(rhs)); recv {
				return nil, false
			}
		}
		if call, _, _ := e.selectionTupleCall(st); call != nil {
			slots, err := e.tupleAssignmentSlots(st)
			return slots, err == nil
		}
		slots, err := e.parallelSlots(st)
		return slots, err == nil
	case *ast.IncDecStmt:
		if id, ok := ast.Unparen(st.X).(*ast.Ident); ok {
			if obj := e.info.Uses[id]; obj != nil && parallelScalar(obj.Type()) == "i64" {
				return []parallelSlot{{obj: obj}}, true
			}
		}
	case *ast.ExprStmt:
		return nil, e.selectionInitCall(asCall(ast.Unparen(st.X)))
	}
	return nil, false
}

func (e *emitter) selectionTupleCall(st *ast.AssignStmt) (*ast.CallExpr, *ast.Ident, *types.Signature) {
	if len(st.Rhs) != 1 {
		return nil, nil, nil
	}
	return e.localScalarTupleCall(st.Rhs[0])
}

func (e *emitter) selectionInitCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		fn, ok := e.info.Uses[fun].(*types.Func)
		if !ok || e.funcDecls[fn] == nil {
			return false
		}
		sig := fn.Type().(*types.Signature)
		if sig.Variadic() || sig.Results().Len() > 1 {
			return false
		}
		for i := 0; i < sig.Params().Len(); i++ {
			if parallelScalar(sig.Params().At(i).Type()) == "" {
				return false
			}
		}
		return sig.Results().Len() == 0 || parallelScalar(sig.Results().At(0).Type()) != ""
	case *ast.SelectorExpr:
		if id, ok := fun.X.(*ast.Ident); ok && id.Name == "fmt" {
			if pkg, ok := e.info.Uses[id].(*types.PkgName); ok && pkg.Imported().Path() == "fmt" {
				return fun.Sel.Name == "Println" || fun.Sel.Name == "Printf"
			}
		}
	}
	return false
}

func (e *emitter) withSelectionInit(kind string, init ast.Stmt, emit func() error) error {
	if init == nil {
		return emit()
	}
	// A scope, not a loop: break, continue and return keep their Go
	// target. Nothing in the admitted init creates a lifetime handle.
	e.openBareBlock()
	defer e.closeBareBlock()
	if err := e.emitSelectionInit(kind, init); err != nil {
		return err
	}
	return emit()
}

func (e *emitter) emitSelectionInit(kind string, init ast.Stmt) error {
	if _, ok := e.selectionInitSlots(init); !ok {
		return e.refuse(init.Pos(), "%s with init statement not yet supported: use a plain int/bool assignment, an int increment/decrement, or a supported scalar call", kind)
	}
	switch st := init.(type) {
	case *ast.AssignStmt:
		if call, callee, sig := e.selectionTupleCall(st); call != nil {
			return e.assignScalarTuple(st, call, callee, sig)
		}
		return e.parallelAssignment(st) // also valid for a single source/destination
	case *ast.IncDecStmt:
		return e.incDec(st)
	case *ast.ExprStmt:
		value, err := e.initializedSelectionExpr(st.X, "an initializer call", e.expr)
		if err != nil {
			return err
		}
		if value != "" {
			e.line("%s;", value)
		}
	}
	return nil
}

func (e *emitter) initializedSelectionExpr(x ast.Expr, where string, render func(ast.Expr) (string, error)) (string, error) {
	if call := e.firstNonconstantArrayLen(x); call != nil {
		return "", e.refuse(call.Pos(), "nonconstant array len in %s with init not yet supported", where)
	}
	return e.renderWithSignedInt(x, render)
}
