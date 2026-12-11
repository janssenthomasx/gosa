package gosla

import (
	"go/ast"
	"go/types"
)

func (e *emitter) namedIntResult(fn *ast.FuncDecl) *ast.Ident {
	if fn.Recv != nil || fn.Body == nil || fn.Type.Results == nil || fn.Type.Results.NumFields() != 1 {
		return nil
	}
	field := fn.Type.Results.List[0]
	if len(field.Names) != 1 || types.Unalias(e.info.TypeOf(field.Type)) != types.Typ[types.Int] {
		return nil
	}
	return field.Names[0]
}

func (e *emitter) namedIntValue(x ast.Expr) (string, error) {
	return e.signedScalarValue(x, "nonconstant array len in a named int result must be the whole value and use int or bool elements")
}
