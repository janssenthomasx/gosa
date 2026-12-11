package gosla

import (
	"go/ast"
	"go/constant"
	"go/token"
)

const orderedUnnamedIntReturnMessage = "nonconstant array len in an unnamed int return requires supported ordered int arithmetic or a direct local array producer"

// Keep the previous expression renderer for every unaffected return.
func (e *emitter) unnamedIntReturnValue(x ast.Expr) (string, error) {
	if call := e.firstReachableReturnArrayLen(x); call != nil {
		return e.stageOrderedIntReturn(x, call.Pos(), orderedUnnamedIntReturnMessage)
	}
	return e.expr(x)
}

func (e *emitter) firstReachableReturnArrayLen(x ast.Expr) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(x, func(n ast.Node) bool {
		if found != nil {
			return false
		}
		if ex, ok := n.(ast.Expr); ok && e.info.Types[ex].Value != nil {
			return false // Go need not evaluate a constant expression
		}
		switch ex := n.(type) {
		case *ast.FuncLit:
			return false // a literal does not evaluate its body
		case *ast.BinaryExpr:
			if left := e.info.Types[ex.X].Value; left != nil && left.Kind() == constant.Bool {
				if (ex.Op == token.LAND && !constant.BoolVal(left)) || (ex.Op == token.LOR && constant.BoolVal(left)) {
					return false
				}
			}
		case *ast.CallExpr:
			if operand, _ := e.nonconstantArrayLen(ex); operand != nil {
				found = ex
				return false
			}
		}
		return true
	})
	return found
}
