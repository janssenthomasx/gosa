package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
)

const orderedNamedIntReturnMessage = "nonconstant array len in a named int result must be the whole value or in supported ordered int arithmetic"

// Only an explicit return may use the ordered tree. Keep the old binding
// path for result assignments, bool returns, constants and whole lengths.
func (e *emitter) namedReturnValue(x ast.Expr) (string, error) {
	if e.fnNamedResult.annotation == "i64" && e.info.Types[x].Value == nil && e.nonconstantArrayLenOperand(x) == nil {
		if call := e.firstNonconstantArrayLen(x); call != nil {
			return e.stageOrderedIntReturn(x, call.Pos(), orderedNamedIntReturnMessage)
		}
	}
	return e.namedResultValue(x)
}

func (e *emitter) stageOrderedIntReturn(x ast.Expr, lenPos token.Pos, message string) (string, error) {
	if parallelScalar(e.info.TypeOf(x)) != "i64" {
		return "", e.refuse(lenPos, "%s", message)
	}
	var value string
	var err error
	switch operand := e.nonconstantArrayLenOperand(x); {
	case e.info.Types[x].Value != nil:
		value, err = e.signedScalarValue(x, message)
	case operand != nil:
		if !e.orderedIntReturnStaticCall(operand) {
			return "", e.refuse(lenPos, "%s", message)
		}
		value, err = e.signedScalarValue(x, message)
	default:
		switch ex := ast.Unparen(x).(type) {
		case *ast.Ident:
			if _, ok := e.info.Uses[ex].(*types.Var); !ok {
				return "", e.refuse(lenPos, "%s", message)
			}
			value, err = e.exprWithSignedInt(x)
		case *ast.CallExpr:
			if !e.orderedIntReturnStaticCall(x) {
				return "", e.refuse(lenPos, "%s", message)
			}
			value, err = e.exprWithSignedInt(x)
		case *ast.UnaryExpr:
			if ex.Op != token.SUB {
				return "", e.refuse(lenPos, "%s", message)
			}
			operand, err := e.stageOrderedIntReturn(ex.X, lenPos, message)
			if err != nil {
				return "", err
			}
			value = "(-" + operand + ")"
		case *ast.BinaryExpr:
			if ex.Op != token.ADD && ex.Op != token.SUB && ex.Op != token.MUL {
				return "", e.refuse(lenPos, "%s", message)
			}
			left, err := e.stageOrderedIntReturn(ex.X, lenPos, message)
			if err != nil {
				return "", err
			}
			right, err := e.stageOrderedIntReturn(ex.Y, lenPos, message)
			if err != nil {
				return "", err
			}
			value = "(" + left + " " + ex.Op.String() + " " + right + ")"
		default:
			return "", e.refuse(lenPos, "%s", message)
		}
	}
	if err != nil {
		return "", err
	}
	// Evaluate each atom before the next operand. In particular, a right
	// length's prelude must not precede a left call.
	name := e.tmp()
	e.line("let %s: i64 = %s;", name, value)
	return name, nil
}

// Calls at these leaves are fixed local functions. Only plain constant
// scalar arguments are admitted so this path cannot reorder effects in an
// argument list or move an owner/borrow across staged operands.
func (e *emitter) orderedIntReturnStaticCall(x ast.Expr) bool {
	call := asCall(ast.Unparen(x))
	if call == nil {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	switch id.Name {
	case "len", "int", "append", "make", "delete":
		return false // these spellings have special cases in the general call renderer
	}
	fn, ok := e.info.Uses[id].(*types.Func)
	if !ok {
		return false
	}
	decl := e.funcDecls[fn]
	if decl == nil || decl.Recv != nil || decl.Body == nil || decl.Type.TypeParams != nil {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || len(call.Args) != sig.Params().Len() || sig.Results().Len() != 1 {
		return false
	}
	for i, arg := range call.Args {
		if parallelScalar(sig.Params().At(i).Type()) == "" || e.info.Types[arg].Value == nil {
			return false
		}
		switch ast.Unparen(arg).(type) {
		case *ast.Ident, *ast.BasicLit:
		default:
			return false
		}
	}
	return true
}
