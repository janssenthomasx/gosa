package gosla

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// rangeInteger implements the Go 1.22 integer form for the supported
// signed int representation. Neither assigning to the Go iteration
// variable nor changing the original limit may steer the hidden counter.
func (e *emitter) rangeInteger(st *ast.RangeStmt, typ types.Type) error {
	var key *ast.Ident
	define := st.Tok == token.DEFINE
	if st.Key != nil {
		var ok bool
		key, ok = ast.Unparen(st.Key).(*ast.Ident)
		if !ok {
			return e.refuse(st.Key.Pos(), "integer range assignment target must be a plain int name")
		}
		if key.Name != "_" {
			obj := e.info.Uses[key]
			if define {
				obj = e.info.Defs[key]
			}
			if obj == nil || types.Unalias(obj.Type()) != types.Typ[types.Int] {
				return e.refuse(key.Pos(), "integer range iteration variable currently requires int")
			}
		}
	}
	if unaliased := types.Unalias(typ); unaliased != types.Typ[types.Int] && unaliased != types.Typ[types.UntypedInt] {
		return e.refuse(st.X.Pos(), "integer range bound currently requires int")
	}

	e.openBareBlock()
	defer e.closeBareBlock()
	bound, err := e.integerRangeBound(st.X)
	if err != nil {
		return err
	}
	limit, counter := e.tmp(), e.tmp()
	e.line("let %s: i64 = (%s) as i64;", limit, bound)
	e.line("let %s: i64 = 0;", counter)
	e.line("while %s < %s {", counter, limit)
	e.ind++
	if key != nil && key.Name != "_" {
		e.bind(key.Name, counter, define)
	}
	// Only the bound Go value is observable. Advance the private
	// counter before the body so continue needs no synthetic post,
	// and a bare break or continue never strands a dead increment.
	e.line("%s = %s + 1;", counter, counter)
	if err := e.loopBody(st.Body, ""); err != nil {
		return err
	}
	e.ind--
	e.line("}")
	return nil
}

func (e *emitter) integerRangeBound(x ast.Expr) (string, error) {
	if c := e.info.Types[x].Value; c != nil {
		n, ok := constant.Int64Val(c)
		if !ok {
			return "", e.refuse(x.Pos(), "integer range constant is outside the signed int range")
		}
		if n < 0 {
			// A negative constant makes zero trips with no evaluation
			// effects. In particular, MinInt needn't be parsed as a
			// unary minus over a positive literal outside signed i64.
			return "0", nil
		}
		return c.ExactString(), nil
	}
	if e.nonconstantArrayLenOperand(x) != nil {
		// This whole bound is evaluated once at loop entry. Save an
		// effectful array before taking its length, as for a switch tag.
		name := e.tmp()
		_, err := e.bindArrayLen(name, x, true)
		return name, err
	}
	if lenCall := e.firstNonconstantArrayLen(x); lenCall != nil {
		return "", e.refuse(lenCall.Pos(), "nonconstant array len in an integer range must be the entire bound and use int or bool elements")
	}
	previous := e.signedRangeBound
	e.signedRangeBound = true
	defer func() { e.signedRangeBound = previous }()
	return e.expr(x)
}
