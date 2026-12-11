package gosla

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// assignmentExpr permits a prelude only for a directly bound array literal.
// Emitting one from expr could move evaluation before earlier operands or
// outside a short-circuit branch.
func (e *emitter) assignmentExpr(x ast.Expr) (string, error) {
	if lit, ok := ast.Unparen(x).(*ast.CompositeLit); ok {
		if typ := e.info.TypeOf(lit); typ != nil {
			if array, ok := typ.Underlying().(*types.Array); ok {
				return e.arrayLiteral(lit, array, true)
			}
		}
	}
	return e.expr(x)
}

func (e *emitter) nonconstantArrayLen(x ast.Expr) (ast.Expr, *types.Array) {
	call := asCall(ast.Unparen(x))
	if !e.rangeBuiltin(call, "len") || len(call.Args) != 1 ||
		e.info.Types[call].Value != nil {
		return nil, nil
	}
	operand := call.Args[0]
	typ := e.info.TypeOf(operand)
	if typ == nil {
		return nil, nil
	}
	array, ok := typ.Underlying().(*types.Array)
	if !ok || !e.arrayLenRequiresOperand(operand) {
		return nil, nil
	}
	return operand, array
}

func (e *emitter) nonconstantArrayLenOperand(x ast.Expr) ast.Expr {
	operand, array := e.nonconstantArrayLen(x)
	if array == nil || rangeScalar(array.Elem()) == "" {
		return nil
	}
	return operand
}

func (e *emitter) firstNonconstantArrayLen(x ast.Expr) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(x, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && found == nil {
			if operand, _ := e.nonconstantArrayLen(call); operand != nil {
				found = call
			}
		}
		return found == nil
	})
	return found
}

// bindArrayLen is used only where the whole expression is already
// evaluated at a binding point. SLA can fold an array len without
// evaluating the operand, including when Go requires that evaluation.
func (e *emitter) bindArrayLen(name string, rhs ast.Expr, define bool) (bool, error) {
	if name == "_" {
		return false, nil
	}
	operand := e.nonconstantArrayLenOperand(rhs)
	if operand == nil {
		return false, nil
	}
	value, err := e.expr(operand)
	if err != nil {
		return true, err
	}
	saved := e.tmp()
	e.bind(saved, value, true)
	e.bind(name, "len("+saved+")", define)
	return true, nil
}

func (e *emitter) arrayLiteral(lit *ast.CompositeLit, array *types.Array, canBind bool) (string, error) {
	type element struct {
		index int64
		value ast.Expr
	}
	elements := make([]element, 0, len(lit.Elts))
	var next int64
	var reordered, nonconstant bool
	for _, expr := range lit.Elts {
		value := expr
		index := next
		if kv, ok := expr.(*ast.KeyValueExpr); ok {
			key := e.info.Types[kv.Key].Value
			if key == nil {
				return "", e.refuse(kv.Key.Pos(), "array literal key must be a constant index")
			}
			var ok bool
			index, ok = constant.Int64Val(constant.ToInt(key))
			if !ok {
				return "", e.refuse(kv.Key.Pos(), "array literal key must be a constant index")
			}
			value = kv.Value
		}
		if index < 0 || index >= array.Len() {
			return "", e.refuse(expr.Pos(), "array literal index %d is outside length %d", index, array.Len())
		}
		if len(elements) > 0 && index < next {
			reordered = true
		}
		nonconstant = nonconstant || e.info.Types[value].Value == nil
		elements = append(elements, element{index, value})
		next = index + 1 // Go's next unkeyed element follows the previous index.
	}

	bind := reordered && nonconstant
	if bind {
		if !canBind {
			return "", e.refuse(lit.Pos(), "bind a reordered array literal with nonconstant values before using it in an expression")
		}
		// Do not introduce intermediate moves of aggregate owners or
		// guess how to represent other types in synthetic bindings.
		ty, ok := array.Elem().Underlying().(*types.Basic)
		if !ok || (ty.Kind() != types.Int && ty.Kind() != types.Bool) {
			return "", e.refuse(lit.Pos(), "reordered array literals with nonconstant values currently require int or bool elements")
		}
	}

	vals := make([]string, array.Len())
	if int64(len(elements)) < array.Len() {
		zero, ok := e.zeroValue(array.Elem())
		if !ok {
			return "", e.refuse(lit.Pos(), "array literal zero value not yet supported for %s", array.Elem())
		}
		for i := range vals {
			vals[i] = zero
		}
	}
	for _, elt := range elements {
		val, err := e.expr(elt.value)
		if err != nil {
			return "", err
		}
		if val == "" {
			return "", e.refuse(elt.value.Pos(), "unsupported array element value")
		}
		if bind {
			// Evaluate elements in source order; assemble their values
			// in index order for the positional SLA literal.
			name := e.tmp()
			e.line("let %s = %s;", name, val)
			val = name
		}
		vals[elt.index] = val
	}
	return "[" + strings.Join(vals, ", ") + "]", nil
}
