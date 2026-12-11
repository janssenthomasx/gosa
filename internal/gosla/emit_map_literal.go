package gosla

import "go/ast"

type mapLiteralEntry struct {
	key   string
	value ast.Expr
}

type mapLiteralSite struct {
	owner   *ast.Ident
	entries []mapLiteralEntry
}

func (e *emitter) stringIntMapLiteral(x ast.Expr) *ast.CompositeLit {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || !isStringIntMap(e.info.TypeOf(lit)) {
		return nil
	}
	if _, ok := lit.Type.(*ast.MapType); !ok {
		return nil
	}
	return lit
}

func (e *emitter) mapLiteralEntries(lit *ast.CompositeLit) ([]mapLiteralEntry, error) {
	entries := make([]mapLiteralEntry, 0, len(lit.Elts))
	for _, item := range lit.Elts {
		pair, ok := item.(*ast.KeyValueExpr)
		if !ok {
			return nil, e.refuse(item.Pos(), "map literal elements require keys")
		}
		key := plainMapKey(pair.Key)
		if key == "" {
			return nil, e.refuse(pair.Key.Pos(), "local map literal keys currently require unescaped quoted string literals")
		}
		if !e.plainMapInt(pair.Value) {
			return nil, e.refuse(pair.Value.Pos(), "local map literal values currently require signed decimal integer literals")
		}
		entries = append(entries, mapLiteralEntry{key: key, value: pair.Value})
	}
	return entries, nil
}

func (e *emitter) bindNewMap(name string, define bool) {
	e.useMap = true
	e.bind(name, "HashMap::new()", define)
}

func (e *emitter) bindEmptyStringIntMap(name string) {
	// No insert may constrain the generics. Pin the existing String/i64
	// layout used for a nonempty map, without inserting a synthetic key.
	e.useMap = true
	e.line("let %s: HashMap<String, i64> = HashMap::new();", name)
}

func (e *emitter) assignMapLiteral(st *ast.AssignStmt, lit *ast.CompositeLit) error {
	site, ok := e.mapLiteralSites[st]
	if !ok {
		if _, err := e.mapLiteralEntries(lit); err != nil {
			return err
		}
		return e.refuse(st.Pos(), "map literal requires a fresh, non-escaping local declared directly in the function body with only supported index uses")
	}
	name := site.owner.Name
	if len(site.entries) == 0 {
		e.bindEmptyStringIntMap(name)
		return nil
	}
	e.bindNewMap(name, true)
	// Each entry is pure and uses the existing key/value representation.
	// Insert once, in source order, just like an explicit make and stores.
	for _, entry := range site.entries {
		value, err := e.expr(entry.value)
		if err != nil {
			return err
		}
		e.line("%s.insert(%s, %s);", name, entry.key, value)
	}
	return nil
}
