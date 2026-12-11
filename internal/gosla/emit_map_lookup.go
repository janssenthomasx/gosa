package gosla

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

type mapLookupSite struct {
	receiver *ast.Ident
	key      string
}

func isStringIntMap(t types.Type) bool {
	m, ok := types.Unalias(t).(*types.Map)
	return ok && types.Unalias(m.Key()) == types.Typ[types.String] &&
		types.Unalias(m.Elem()) == types.Typ[types.Int]
}

func (e *emitter) stringIntMapLookup(st *ast.AssignStmt) *ast.IndexExpr {
	if len(st.Lhs) == 2 && len(st.Rhs) == 1 {
		if x, ok := ast.Unparen(st.Rhs[0]).(*ast.IndexExpr); ok && isStringIntMap(e.info.TypeOf(x.X)) {
			return x
		}
	}
	return nil
}

func plainMapKey(x ast.Expr) string {
	if lit, ok := ast.Unparen(x).(*ast.BasicLit); ok && lit.Kind == token.STRING {
		// Reuse the plain literal spelling already used for String map
		// indexing; this is not a new raw/escaped-string lowering.
		if s, err := strconv.Unquote(lit.Value); err == nil && lit.Value == "\""+s+"\"" {
			return lit.Value
		}
	}
	return ""
}

func (e *emitter) localStringIntMap(st ast.Stmt) (*types.Var, mapLiteralSite) {
	as, ok := st.(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil, mapLiteralSite{}
	}
	id, ok := as.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, mapLiteralSite{}
	}
	v, ok := e.info.Defs[id].(*types.Var)
	if !ok || !isStringIntMap(v.Type()) {
		return nil, mapLiteralSite{}
	}
	if literal := e.stringIntMapLiteral(as.Rhs[0]); literal != nil {
		if entries, err := e.mapLiteralEntries(literal); err == nil {
			return v, mapLiteralSite{owner: id, entries: entries}
		}
		return nil, mapLiteralSite{}
	}
	call := asCall(as.Rhs[0])
	if builtinName(call) != "make" || len(call.Args) != 1 {
		return nil, mapLiteralSite{}
	}
	if _, ok := e.info.Uses[call.Fun.(*ast.Ident)].(*types.Builtin); !ok {
		return nil, mapLiteralSite{}
	}
	if _, ok := call.Args[0].(*ast.MapType); !ok {
		return nil, mapLiteralSite{}
	}
	return v, mapLiteralSite{}
}

func (e *emitter) mapIndexVar(x ast.Expr) (*ast.Ident, *types.Var) {
	ix, ok := ast.Unparen(x).(*ast.IndexExpr)
	if !ok {
		return nil, nil
	}
	id, ok := ast.Unparen(ix.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, _ := e.info.Uses[id].(*types.Var)
	return id, v
}

func (e *emitter) plainMapInt(x ast.Expr) bool {
	x = ast.Unparen(x)
	if neg, ok := x.(*ast.UnaryExpr); ok && neg.Op == token.SUB {
		x = ast.Unparen(neg.X)
	}
	if lit, ok := x.(*ast.BasicLit); ok && lit.Kind == token.INT {
		// Only writes with the existing i64 value representation
		// establish this local map profile. Don't retype its inserts.
		v, ok := constant.Int64Val(e.info.Types[lit].Value)
		return ok && lit.Value == strconv.FormatInt(v, 10)
	}
	return false
}

func (e *emitter) prepareLocalMaps(file *ast.File) {
	e.mapCommaOKSites = make(map[*ast.AssignStmt]mapLookupSite)
	e.mapLiteralSites = make(map[*ast.AssignStmt]mapLiteralSite)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		locals := make(map[string]*types.Var)
		literals := make(map[*ast.AssignStmt]mapLiteralSite)
		for _, stmt := range fn.Body.List {
			if v, literal := e.localStringIntMap(stmt); v != nil {
				locals[v.Name()] = v
				if literal.owner != nil {
					literals[stmt.(*ast.AssignStmt)] = literal
				}
			}
		}
		if len(locals) != 0 {
			e.checkMapLocalUses(fn, locals)
			for stmt, site := range literals {
				if v := locals[site.owner.Name]; v != nil && e.info.Defs[site.owner] == v {
					e.mapLiteralSites[stmt] = site
				}
			}
			e.recordMapLookupSites(fn.Body, locals)
		}
	}
}

// Admit only resident maps whose values are copied out through indexing.
// A use of the whole map, a rebind, a capture, or another declaration
// sharing its emitted name cannot establish this proof. This does not
// change the representation, name, or emission of map owners.
func (e *emitter) checkMapLocalUses(fn *ast.FuncDecl, locals map[string]*types.Var) {
	indexed := make(map[*ast.Ident]bool)
	blockWrite := func(target ast.Expr) {
		if id, v := e.mapIndexVar(target); id != nil && v != nil && locals[id.Name] == v {
			delete(locals, id.Name)
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.FuncLit:
			return false // no captured receiver is allowed, even for an index
		case *ast.IndexExpr:
			id, v := e.mapIndexVar(st)
			if id != nil && v != nil && locals[id.Name] == v && plainMapKey(st.Index) != "" {
				indexed[id] = true
			}
		case *ast.AssignStmt:
			for _, lhs := range st.Lhs {
				_, direct := lhs.(*ast.IndexExpr)
				if !direct || st.Tok != token.ASSIGN || len(st.Lhs) != 1 ||
					len(st.Rhs) != 1 || !e.plainMapInt(st.Rhs[0]) {
					blockWrite(lhs)
				}
			}
		case *ast.IncDecStmt:
			blockWrite(st.X)
		case *ast.RangeStmt:
			blockWrite(st.Key)
			blockWrite(st.Value)
		}
		return true
	})
	ast.Inspect(fn, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v := locals[id.Name]; v != nil {
				def, use := e.info.Defs[id], e.info.Uses[id]
				if (def != nil && def != v) || (use == v && !indexed[id]) {
					delete(locals, id.Name)
				}
			}
		}
		return true
	})
}

func (e *emitter) recordMapLookupSites(stmt ast.Stmt, locals map[string]*types.Var) {
	switch st := stmt.(type) {
	case *ast.BlockStmt:
		for _, s := range st.List {
			e.recordMapLookupSites(s, locals)
		}
	case *ast.IfStmt:
		if st.Init == nil {
			e.recordMapLookupSites(st.Body, locals)
			e.recordMapLookupSites(st.Else, locals)
		}
	case *ast.AssignStmt:
		if st.Tok == token.DEFINE {
			if ix := e.stringIntMapLookup(st); ix != nil {
				id, v := e.mapIndexVar(ix)
				if key := plainMapKey(ix.Index); key != "" && id != nil && v != nil && locals[id.Name] == v {
					e.mapCommaOKSites[st] = mapLookupSite{receiver: id, key: key}
				}
			}
		}
	}
}

func (e *emitter) mapLookupSlots(st *ast.AssignStmt) ([]parallelSlot, error) {
	if _, ok := e.mapCommaOKSites[st]; !ok {
		return nil, e.refuse(st.Pos(), "multiple assignment not yet supported for this map comma-ok lookup: use plain literal keys on a non-escaping local make(map[string]int) or supported map literal, and an ordinary short declaration")
	}
	slots := make([]parallelSlot, 2)
	expected := [2]types.Type{types.Typ[types.Int], types.Typ[types.Bool]}
	for i, lhs := range st.Lhs {
		slot, err := e.scalarAssignmentSlot(lhs, st.Tok)
		if err != nil {
			return nil, err
		}
		if slot.name != "_" {
			if v, ok := slot.obj.(*types.Var); !ok || !slot.define ||
				types.Unalias(v.Type()) != expected[i] || !scalarOuterBindingsOnly(v) {
				return nil, e.refuse(lhs.Pos(), "map comma-ok lookup currently requires fresh int/bool targets or blanks without non-scalar shadowing")
			}
		}
		slots[i] = slot
	}
	return slots, nil
}

func (e *emitter) assignMapLookup(st *ast.AssignStmt) error {
	slots, err := e.mapLookupSlots(st)
	if err != nil {
		return err
	}
	site := e.mapCommaOKSites[st]
	e.useMap = true
	option := e.tmp()
	// Keep presence and value from the same read; a present zero is
	// not a miss. No mutation or Go lvalue store intervenes.
	e.line("let %s = %s.get(%s);", option, site.receiver.Name, site.key)
	if slots[1].name != "_" {
		slots[1].saved = e.tmp()
		e.line("let %s: bool = %s.is_some();", slots[1].saved, option)
	}
	if slots[0].name != "_" {
		slots[0].saved = e.tmp()
		e.line("let %s: i64 = %s.copied().unwrap_or_default();", slots[0].saved, option)
	}
	e.storeParallelSlots(slots)
	return nil
}
