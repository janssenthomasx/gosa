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
			return e.stageOrderedIntValue(x, call.Pos(), orderedNamedIntReturnMessage)
		}
	}
	return e.namedResultValue(x)
}

type orderedIntForm uint8

const (
	orderedIntUnsupported orderedIntForm = iota
	orderedIntFoldedOrLength
	orderedIntScalar
	orderedIntNegation
	orderedIntBinary
)

// Share the shape proof between the optional literal-bound assignment
// path and actual staging, so neither can widen the other's profile.
func (e *emitter) orderedIntValueForm(x ast.Expr) orderedIntForm {
	if parallelScalar(e.info.TypeOf(x)) != "i64" {
		return orderedIntUnsupported
	}
	if e.info.Types[x].Value != nil {
		return orderedIntFoldedOrLength
	}
	if operand := e.nonconstantArrayLenOperand(x); operand != nil {
		if e.orderedIntReturnStaticCall(operand) {
			return orderedIntFoldedOrLength
		}
		return orderedIntUnsupported
	}
	switch ex := ast.Unparen(x).(type) {
	case *ast.Ident:
		if _, ok := e.info.Uses[ex].(*types.Var); ok {
			return orderedIntScalar
		}
	case *ast.CallExpr:
		if e.orderedIntReturnStaticCall(x) {
			return orderedIntScalar
		}
	case *ast.UnaryExpr:
		if ex.Op == token.SUB {
			return orderedIntNegation
		}
	case *ast.BinaryExpr:
		if ex.Op == token.ADD || ex.Op == token.SUB || ex.Op == token.MUL {
			return orderedIntBinary
		}
	}
	return orderedIntUnsupported
}

func (e *emitter) supportsOrderedIntValue(x ast.Expr) bool {
	switch e.orderedIntValueForm(x) {
	case orderedIntFoldedOrLength, orderedIntScalar:
		return true
	case orderedIntNegation:
		return e.supportsOrderedIntValue(ast.Unparen(x).(*ast.UnaryExpr).X)
	case orderedIntBinary:
		ex := ast.Unparen(x).(*ast.BinaryExpr)
		return e.supportsOrderedIntValue(ex.X) && e.supportsOrderedIntValue(ex.Y)
	default:
		return false
	}
}

func (e *emitter) stageOrderedIntValue(x ast.Expr, lenPos token.Pos, message string) (string, error) {
	var value string
	var err error
	switch e.orderedIntValueForm(x) {
	case orderedIntFoldedOrLength:
		value, err = e.signedScalarValue(x, message)
	case orderedIntScalar:
		value, err = e.exprWithSignedInt(x)
	case orderedIntNegation:
		ex := ast.Unparen(x).(*ast.UnaryExpr)
		operand, err := e.stageOrderedIntValue(ex.X, lenPos, message)
		if err != nil {
			return "", err
		}
		value = "(-" + operand + ")"
	case orderedIntBinary:
		ex := ast.Unparen(x).(*ast.BinaryExpr)
		left, err := e.stageOrderedIntValue(ex.X, lenPos, message)
		if err != nil {
			return "", err
		}
		right, err := e.stageOrderedIntValue(ex.Y, lenPos, message)
		if err != nil {
			return "", err
		}
		value = "(" + left + " " + ex.Op.String() + " " + right + ")"
	default:
		return "", e.refuse(lenPos, "%s", message)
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
