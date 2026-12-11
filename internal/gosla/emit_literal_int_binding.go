package gosla

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A successfully emitted unannotated SLA integer-literal let has i64
// storage. Remember only this exact Go binding, without changing how
// it or any of its other reads and writes are lowered.
func (e *emitter) rememberLiteralIntBinding(id *ast.Ident, rhs ast.Expr) {
	obj, ok := e.info.Defs[id].(*types.Var)
	if !ok || id.Name == "_" || types.Unalias(obj.Type()) != types.Typ[types.Int] {
		return
	}
	x := ast.Unparen(rhs)
	if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		x = ast.Unparen(u.X)
	}
	lit, ok := x.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return
	}
	c := e.info.Types[lit].Value
	if c == nil {
		return
	}
	if _, ok := constant.Int64Val(c); !ok {
		return
	}
	if e.literalIntLocals == nil {
		e.literalIntLocals = make(map[*types.Var]bool)
	}
	e.literalIntLocals[obj] = true
}
