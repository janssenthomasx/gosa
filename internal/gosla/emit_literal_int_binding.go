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
	c := e.literalIntBindingValue(rhs)
	if c == nil || c.Kind() != constant.Int {
		return
	}
	if v, ok := constant.Int64Val(c); !ok || v == -1<<63 {
		// A folded minimum literal has a positive token magnitude the
		// current SLA parser cannot represent before applying its minus.
		return
	}
	if e.literalIntLocals == nil {
		e.literalIntLocals = make(map[*types.Var]bool)
	}
	e.literalIntLocals[obj] = true
}

// The general identifier renderer already prints a checked integer
// constant as a decimal literal. Its direct name is therefore another
// proof of the same literal storage, not an invitation to infer other
// expressions or look at the spelling of a variable.
func (e *emitter) literalIntBindingValue(rhs ast.Expr) constant.Value {
	x := ast.Unparen(rhs)
	if id, ok := x.(*ast.Ident); ok {
		if named, ok := e.info.Uses[id].(*types.Const); ok {
			return named.Val()
		}
		return nil
	}
	if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		x = ast.Unparen(u.X)
	}
	lit, ok := x.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return nil
	}
	return e.info.Types[lit].Value
}
