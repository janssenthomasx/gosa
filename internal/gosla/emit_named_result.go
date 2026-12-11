package gosla

import (
	"go/ast"
	"go/types"
)

type namedScalarResult struct {
	ident            *ast.Ident
	annotation, zero string
}

func (e *emitter) namedResult(fn *ast.FuncDecl) namedScalarResult {
	if fn.Recv != nil || fn.Body == nil || fn.Type.Results == nil || fn.Type.Results.NumFields() != 1 {
		return namedScalarResult{}
	}
	field := fn.Type.Results.List[0]
	if len(field.Names) != 1 {
		return namedScalarResult{}
	}
	switch types.Unalias(e.info.TypeOf(field.Type)) {
	case types.Typ[types.Int]:
		return namedScalarResult{ident: field.Names[0], annotation: "i64", zero: "0"}
	case types.Typ[types.Bool]:
		return namedScalarResult{ident: field.Names[0], annotation: "bool", zero: "false"}
	}
	return namedScalarResult{}
}

func (result namedScalarResult) bareValue() string {
	if result.ident == nil {
		return ""
	}
	if result.ident.Name == "_" {
		return result.zero // a blank named result has no writable binding
	}
	return result.ident.Name
}

func (result namedScalarResult) binds(name string) bool {
	return result.ident != nil && name != "_" && result.ident.Name == name
}

func (e *emitter) namedResultValue(x ast.Expr) (string, error) {
	if e.fnNamedResult.annotation == "bool" {
		// Keep the Go type of any integer operands of the predicate.
		// An array len cannot be the whole boolean result.
		return e.signedScalarValue(x, "nonconstant array len inside a named bool result is not yet supported")
	}
	return e.signedScalarValue(x, "nonconstant array len in a named int result must be the whole value and use int or bool elements")
}
