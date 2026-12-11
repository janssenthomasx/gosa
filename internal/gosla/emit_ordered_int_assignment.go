package gosla

import (
	"go/ast"
	"go/types"
)

const orderedIntAssignmentMessage = "nonconstant array len in a signed int assignment requires supported ordered int arithmetic"

// Only existing Go int slots with proven i64 storage may use this path.
// Other inferred SLA locals may actually hold usize.
func (e *emitter) assignOrderedIntLength(target *ast.Ident, rhs ast.Expr) (bool, error) {
	obj, ok := e.info.Uses[target].(*types.Var)
	if !ok || types.Unalias(obj.Type()) != types.Typ[types.Int] {
		return false, nil
	}
	pinned := e.signedLocalNames[target.Name]
	if !pinned && !e.literalIntLocals[obj] {
		return false, nil
	}
	// Preserve the earlier whole-value lowering and unrelated statements.
	if e.nonconstantArrayLenOperand(rhs) != nil {
		return false, nil
	}
	call := e.firstReachableArrayLen(rhs)
	// Extend literal-bound locals only for shapes the shared tree can
	// emit. Other expressions retain exactly their old handling.
	if call == nil || (!pinned && !e.supportsOrderedIntValue(rhs)) {
		return false, nil
	}
	value, err := e.stageOrderedIntValue(rhs, call.Pos(), orderedIntAssignmentMessage)
	if err != nil {
		return true, err
	}
	e.bind(target.Name, value, false)
	return true, nil
}
