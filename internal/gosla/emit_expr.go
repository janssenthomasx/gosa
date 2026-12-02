package gosla

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)


func (e *emitter) expr(x ast.Expr) (string, error) {
	switch ex := x.(type) {
	case *ast.BasicLit:
		switch ex.Kind {
		case token.INT, token.STRING:
			return ex.Value, nil
		case token.CHAR:
			// Rune literal: fold to its code point (Go rune literal).
			// ' ' -> 32, 'a' -> 97, '\n' -> 10.
			s, err := strconv.Unquote(ex.Value)
			if err != nil {
				return "", e.refuse(x.Pos(), "rune literal does not unquote")
			}
			r := []rune(s)
			if len(r) != 1 {
				return "", e.refuse(x.Pos(), "rune literal must hold one rune")
			}
			return fmt.Sprintf("%d", r[0]), nil
		default:
			return "", e.refuse(x.Pos(), "unsupported literal %s", ex.Kind)
		}
	case *ast.Ident:
		if obj := e.info.Uses[ex]; obj != nil {
			if _, isConst := obj.(*types.Const); isConst {
				if lit, ok := constLiteral(obj); ok {
					return lit, nil
				}
				return "", e.refuse(x.Pos(), "unsupported constant %q (only int/bool/string constants fold)", ex.Name)
			}
		}
		switch ex.Name {
		case "true", "false", "nil":
			return ex.Name, nil
		}
		return ex.Name, nil
	case *ast.ParenExpr:
		return e.expr(ex.X)
	case *ast.UnaryExpr:
		v, err := e.expr(ex.X)
		if err != nil {
			return "", err
		}
		switch ex.Op {
		case token.SUB, token.NOT:
			return fmt.Sprintf("(%s%s)", ex.Op, v), nil
		default:
			return "", e.refuse(x.Pos(), "unsupported unary operator %s", ex.Op)
		}
	case *ast.BinaryExpr:
		// string concatenation: emit a str_concat call on the Str
		// surface (str.sla, landed sa_plugin_sla 433288cc). Both
		// operands are converted at the call site; the result is Str.
		if ex.Op == token.ADD && (e.isString(e.info.TypeOf(ex.X)) || e.isString(e.info.TypeOf(ex.Y))) {
			l, err := e.strExpr(ex.X)
			if err != nil {
				return "", err
			}
			r, err := e.strExpr(ex.Y)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("str_concat(%s, %s)", l, r), nil
		}
		// string equality: str_equal on the Str surface (str.sla p6
		// additions, landed sa_plugin_sla f0cb3859). Named str_equal,
		// not str_eq, to avoid the lowering's builtin str_eq call form.
		if (ex.Op == token.EQL || ex.Op == token.NEQ) && (e.isString(e.info.TypeOf(ex.X)) || e.isString(e.info.TypeOf(ex.Y))) {
			l, err := e.strExpr(ex.X)
			if err != nil {
				return "", err
			}
			r, err := e.strExpr(ex.Y)
			if err != nil {
				return "", err
			}
			if ex.Op == token.EQL {
				return fmt.Sprintf("str_equal(%s, %s)", l, r), nil
			}
			return fmt.Sprintf("(!str_equal(%s, %s))", l, r), nil
		}
		l, err := e.expr(ex.X)
		if err != nil {
			return "", err
		}
		r, err := e.expr(ex.Y)
		if err != nil {
			return "", err
		}
		switch ex.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM,
			token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ,
			token.LAND, token.LOR:
			return fmt.Sprintf("(%s %s %s)", l, ex.Op, r), nil
		default:
			return "", e.refuse(x.Pos(), "unsupported binary operator %s", ex.Op)
		}
	case *ast.IndexExpr:
		return e.indexExpr(ex)
	case *ast.SliceExpr:
		return e.sliceExpr(ex)
	case *ast.SelectorExpr:
		xv, err := e.expr(ex.X)
		if err != nil {
			return "", err
		}
		return xv + "." + fieldName(ex.Sel.Name), nil
	case *ast.CompositeLit:
		return e.compositeLit(ex)
	case *ast.CallExpr:
		return e.call(ex)
	default:
		return "", e.refuse(x.Pos(), "unsupported expression %T", x)
	}
}

func (e *emitter) indexExpr(ex *ast.IndexExpr) (string, error) {
	xt := e.info.TypeOf(ex.X)
	if xt != nil && e.isString(xt) {
		// string indexing: str_byte_at returns the Unicode code point
		// (== the byte for ASCII). Index is i64, the surface takes u64.
		s, err := e.strExpr(ex.X)
		if err != nil {
			return "", err
		}
		iv, err := e.expr(ex.Index)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("str_byte_at(%s, %s as u64)", s, iv), nil
	}
	xv, err := e.expr(ex.X)
	if err != nil {
		return "", err
	}
	iv, err := e.expr(ex.Index)
	if err != nil {
		return "", err
	}
	if xt != nil {
		if _, isMap := xt.Underlying().(*types.Map); isMap {
			e.useMap = true
			// Go map read of a missing key yields the zero value.
			return fmt.Sprintf("%s.get(%s).copied().unwrap_or_default()", xv, iv), nil
		}
	}
	return fmt.Sprintf("%s[%s]", xv, iv), nil
}

// simpleStrBase reports whether x is a side-effect-free string base
// (identifier, literal, parenthesised, field, or index over such bases)
// whose strExpr text may be emitted twice — e.g. once as the slice
// operand and once inside str_len for an implicit high bound. Anything
// else (calls, concat, nested slices, ...) must not be evaluated twice,
// so a no-bound slice over it stays a positioned refusal.
func simpleStrBase(x ast.Expr) bool {
	switch ex := x.(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.ParenExpr:
		return simpleStrBase(ex.X)
	case *ast.SelectorExpr:
		return simpleStrBase(ex.X)
	case *ast.IndexExpr:
		return simpleStrBase(ex.X) && simpleStrBase(ex.Index)
	}
	return false
}

func (e *emitter) sliceExpr(ex *ast.SliceExpr) (string, error) {
	xt := e.info.TypeOf(ex.X)
	if xt == nil || !e.isString(xt) {
		return "", e.refuse(ex.Pos(), "slice expression on %s not yet supported (only string slicing)", xt)
	}
	if ex.Max != nil {
		return "", e.refuse(ex.Pos(), "3-index string slice not yet supported")
	}
	if ex.High == nil {
		// An implicit high bound re-emits the base inside str_len, so
		// the base text is evaluated twice: only side-effect-free
		// bases may take the implicit bound. Anything else stays a
		// positioned refusal rather than a double evaluation.
		if !simpleStrBase(ex.X) {
			return "", e.refuse(ex.Pos(), "string slice without explicit high bound on non-trivial base not yet supported")
		}
	}
	s, err := e.strExpr(ex.X)
	if err != nil {
		return "", err
	}
	lv := "0 as u64"
	if ex.Low != nil {
		l, err := e.expr(ex.Low)
		if err != nil {
			return "", err
		}
		lv = fmt.Sprintf("%s as u64", l)
	}
	// Implicit high bound is str_len of the base (str_slice takes
	// byte offsets; str_len returns u64 already, no cast needed).
	// str_len is a passthrough (s.len); the base text is emitted a
	// second time here, which simpleStrBase above guarantees is pure.
	hv := ""
	if ex.High != nil {
		h, err := e.expr(ex.High)
		if err != nil {
			return "", err
		}
		hv = fmt.Sprintf("%s as u64", h)
	} else {
		hs, err := e.strExpr(ex.X)
		if err != nil {
			return "", err
		}
		hv = fmt.Sprintf("str_len(%s)", hs)
	}
	return fmt.Sprintf("str_slice(%s, %s, %s)", s, lv, hv), nil
}

func (e *emitter) compositeLit(ex *ast.CompositeLit) (string, error) {
	t := e.info.TypeOf(ex)
	if t == nil {
		return "", e.refuse(ex.Pos(), "composite literal of unknown type")
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		named, ok := t.(*types.Named)
		if !ok {
			return "", e.refuse(ex.Pos(), "anonymous struct literals not yet supported")
		}
		fields := make([]string, u.NumFields())
		vals := make([]string, u.NumFields())
		for i := 0; i < u.NumFields(); i++ {
			fields[i] = fieldName(u.Field(i).Name())
			zv, _ := e.zeroValue(u.Field(i).Type())
			vals[i] = zv
		}
		for i, elt := range ex.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				key := kv.Key.(*ast.Ident).Name
				for j := 0; j < u.NumFields(); j++ {
					if u.Field(j).Name() == key {
						var v string
						var err error
						if e.isString(u.Field(j).Type()) {
							// String fields are declared Str.
							v, err = e.strExpr(kv.Value)
						} else {
							v, err = e.expr(kv.Value)
						}
						if err != nil {
							return "", err
						}
						vals[j] = v
					}
				}
			} else {
				var v string
				var err error
				if e.isString(u.Field(i).Type()) {
					// String fields are declared Str.
					v, err = e.strExpr(elt)
				} else {
					v, err = e.expr(elt)
				}
				if err != nil {
					return "", err
				}
				vals[i] = v
			}
		}
		var parts []string
		for i := range fields {
			parts = append(parts, fields[i]+": "+vals[i])
		}
		return fmt.Sprintf("%s { %s }", named.Obj().Name(), strings.Join(parts, ", ")), nil
	case *types.Array:
		ez, _ := e.zeroValue(u.Elem())
		vals := make([]string, u.Len())
		for i := range vals {
			vals[i] = ez
		}
		for _, elt := range ex.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				idx, err := e.expr(kv.Key)
				if err != nil {
					return "", err
				}
				var n int
				if _, err := fmt.Sscanf(idx, "%d", &n); err != nil {
					return "", e.refuse(ex.Pos(), "array literal key must be a constant index")
				}
				v, err := e.expr(kv.Value)
				if err != nil {
					return "", err
				}
				vals[n] = v
			}
		}
		pos := 0
		for _, elt := range ex.Elts {
			if _, ok := elt.(*ast.KeyValueExpr); ok {
				continue
			}
			v, err := e.expr(elt)
			if err != nil {
				return "", err
			}
			vals[pos] = v
			pos++
		}
		return "[" + strings.Join(vals, ", ") + "]", nil
	default:
		return "", e.refuse(ex.Pos(), "composite literal of %T not yet supported", t.Underlying())
	}
}

func (e *emitter) call(c *ast.CallExpr) (string, error) {
	if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "fmt" && sel.Sel.Name == "Println" {
			if len(c.Args) != 1 {
				return "", e.refuse(c.Pos(), "fmt.Println with %d args not yet supported", len(c.Args))
			}
			arg := c.Args[0]
			at := e.info.TypeOf(arg)
			if e.isString(at) && e.yieldsStr(arg) {
				// Str value: print via the Str surface (println of a
				// struct would print its fields). Goes through strExpr
				// so a Vec element is copied before the call —
				// str_println frees its by-value argument.
				v, err := e.strExpr(arg)
				if err != nil {
					return "", err
				}
				e.useStr = true
				e.line("str_println(%s);", v)
			} else {
				v, err := e.expr(arg)
				if err != nil {
					return "", err
				}
				if e.isString(at) {
					e.line("println(%s);", v)
				} else {
					e.line("println(\"{}\", %s);", v)
				}
			}
			return "", nil
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "fmt" && sel.Sel.Name == "Printf" {
			return e.fmtPrintf(c)
		}
		return "", e.refuse(c.Pos(), "unsupported selector call")
	}
	id, ok := c.Fun.(*ast.Ident)
	if !ok {
		return "", e.refuse(c.Pos(), "unsupported call target %T", c.Fun)
	}
	switch id.Name {
	case "len":
		if len(c.Args) != 1 {
			return "", e.refuse(c.Pos(), "len needs 1 arg")
		}
		return e.lenText(c.Args[0])
	case "int":
		// int(x): i64 stays as-is; other integer kinds (byte from
		// str_byte_at, int32, ...) cast `as i64`. Non-integer input
		// (float, string) is a positioned refusal.
		if len(c.Args) != 1 {
			return "", e.refuse(c.Pos(), "int needs 1 arg")
		}
		at := e.info.TypeOf(c.Args[0])
		if at == nil {
			return "", e.refuse(c.Pos(), "int conversion of unknown type")
		}
		b, ok := at.Underlying().(*types.Basic)
		if !ok || b.Info()&types.IsInteger == 0 {
			return "", e.refuse(c.Pos(), "int conversion from %s not yet supported", at)
		}
		v, err := e.expr(c.Args[0])
		if err != nil {
			return "", err
		}
		if b.Kind() == types.Int || b.Kind() == types.Int64 {
			return v, nil
		}
		return fmt.Sprintf("(%s as i64)", v), nil
	case "append", "make", "delete":
		return "", e.refuse(c.Pos(), "%s is only supported in statement position", id.Name)
	case "string":
		// I3 (Muse 28027): string(x) conversions refuse LOUDLY at emit
		// for now (they currently mis-emit as a verbatim `string(...)`
		// call that only fails at `sa check`). The conversion itself is
		// built in the SLA layer next (str_from_rune via
		// sa_string_from_code_point, string([]byte) via the new
		// sa_string_from_bytes export). Only the predeclared type
		// conversion refuses here: string(x) resolves to a
		// *types.TypeName, not a *types.Builtin (census bug note) — a
		// user-defined function named `string` falls through to the
		// generic call path below.
		if _, isConv := e.info.Uses[id].(*types.TypeName); isConv {
			return "", e.refuse(c.Pos(), "string(x) conversion not yet supported (I3: str_from_rune / str_from_bytes)")
		}
	}
	// Call arguments: when the callee is a named function whose i-th
	// parameter is string-typed (declared Str), convert the argument
	// via strExpr so the Str parameter receives a Str value (G4).
	// Builtins (len/int/string/...) resolve to *types.Builtin, not
	// *types.Func, and are left alone — string(x) is I3's target.
	// Variadic callees are not converted (no variadic Str support).
	var strParams []bool
	if fn, ok := e.info.Uses[id].(*types.Func); ok {
		if sig, ok := fn.Type().(*types.Signature); ok && !sig.Variadic() {
			for i := 0; i < sig.Params().Len(); i++ {
				strParams = append(strParams, e.isString(sig.Params().At(i).Type()))
			}
		}
	}
	var args []string
	for i, a := range c.Args {
		var v string
		var err error
		if i < len(strParams) && strParams[i] {
			v, err = e.strExpr(a)
		} else {
			v, err = e.expr(a)
		}
		if err != nil {
			return "", err
		}
		args = append(args, v)
	}
	return fmt.Sprintf("%s(%s)", id.Name, strings.Join(args, ", ")), nil
}

// fmtPrintf lowers fmt.Printf with a string-literal format to a single
// SLA println: %d/%v/%s verbs become {}, %% becomes %, and one trailing
// newline is dropped (println supplies the line terminator). Anything
// outside that subset — non-literal format, other verbs, flags/width,
// interior newlines, verb/arg count mismatch — is a positioned refusal,
// never an approximation (AGENTS.md rule 4).
func (e *emitter) fmtPrintf(c *ast.CallExpr) (string, error) {
	if len(c.Args) == 0 {
		return "", e.refuse(c.Pos(), "fmt.Printf needs at least a format argument")
	}
	lit, ok := c.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", e.refuse(c.Pos(), "fmt.Printf format must be a string literal")
	}
	format, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", e.refuse(c.Pos(), "fmt.Printf format literal does not unquote")
	}
	var text strings.Builder
	verbs := 0
	for i := 0; i < len(format); i++ {
		ch := format[i]
		if ch == '\n' {
			if i != len(format)-1 {
				return "", e.refuse(c.Pos(), "fmt.Printf format with interior newline not yet supported")
			}
			continue // trailing newline: println terminates the line
		}
		if ch != '%' {
			text.WriteByte(ch)
			continue
		}
		i++
		if i >= len(format) {
			return "", e.refuse(c.Pos(), "fmt.Printf format ends with a bare %%")
		}
		switch format[i] {
		case '%':
			text.WriteByte('%')
		case 'd', 'v', 's':
			text.WriteString("{}")
			verbs++
		default:
			return "", e.refuse(c.Pos(), "fmt.Printf verb %%%c not yet supported", format[i])
		}
	}
	if verbs != len(c.Args)-1 {
		return "", e.refuse(c.Pos(), "fmt.Printf format has %d verbs for %d args", verbs, len(c.Args)-1)
	}
	var args []string
	for _, a := range c.Args[1:] {
		v, err := e.expr(a)
		if err != nil {
			return "", err
		}
		args = append(args, v)
	}
	if len(args) == 0 {
		e.line("println(%s);", strconv.Quote(text.String()))
	} else {
		e.line("println(%s, %s);", strconv.Quote(text.String()), strings.Join(args, ", "))
	}
	return "", nil
}
