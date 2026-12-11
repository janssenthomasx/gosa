package gosla

import (
	"go/ast"
	"go/types"
)

const orderedIntAssignmentMessage = "nonconstant array len in a signed int assignment requires supported ordered int arithmetic"

// Only existing, already-pinned signed Go int slots may use this path.
// In particular, a plain inferred SLA local may actually hold usize.
func (e *emitter) assignOrderedIntLength(target *ast.Ident, rhs ast.Expr) (bool, error) {
	if !e.signedLocalNames[target.Name] {
		return false, nil
	}
	obj, ok := e.info.Uses[target].(*types.Var)
	if !ok || types.Unalias(obj.Type()) != types.Typ[types.Int] {
		return false, nil
	}
	// Preserve the earlier whole-value lowering and unrelated statements.
	if e.nonconstantArrayLenOperand(rhs) != nil {
		return false, nil
	}
	call := e.firstReachableArrayLen(rhs)
	if call == nil {
		return false, nil
	}
	value, err := e.stageOrderedIntValue(rhs, call.Pos(), orderedIntAssignmentMessage)
	if err != nil {
		return true, err
	}
	e.bind(target.Name, value, false)
	return true, nil
}
