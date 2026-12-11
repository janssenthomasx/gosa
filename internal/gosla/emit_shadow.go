package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A block that is itself a statement is emitted as a bare SLA scope.
// Keep a plain new int/bool binding distinct from a live outer scalar
// with the same spelling; no type or ownership change is needed.
func (e *emitter) prepareBareScalarShadows(file *ast.File, names map[types.Object]string) {
	ast.Inspect(file, func(node ast.Node) bool {
		var stmts []ast.Stmt
		switch n := node.(type) {
		case *ast.BlockStmt:
			stmts = n.List
		case *ast.CaseClause:
			stmts = n.Body
		case *ast.CommClause:
			stmts = n.Body
		case *ast.FuncLit:
			return false
		}
		for _, stmt := range stmts {
			block, ok := stmt.(*ast.BlockStmt)
			if !ok {
				continue
			}
			for _, sub := range block.List {
				id := bareScalarDeclIdent(sub)
				if id == nil || id.Name == "_" {
					continue
				}
				v, ok := e.info.Defs[id].(*types.Var)
				if ok && parallelScalar(v.Type()) != "" && names[v] == "" && unrenamedScalarAncestor(v, names) {
					names[v] = e.tmp()
				}
			}
		}
		return true
	})
}

// Match a single short declaration or an explicit, ungrouped typed var.
// The caller uses the checked object to restrict these to int/bool.
func bareScalarDeclIdent(stmt ast.Stmt) *ast.Ident {
	switch st := stmt.(type) {
	case *ast.AssignStmt:
		if st.Tok == token.DEFINE && len(st.Lhs) == 1 && len(st.Rhs) == 1 {
			id, _ := st.Lhs[0].(*ast.Ident)
			return id
		}
	case *ast.DeclStmt:
		decl, ok := st.Decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR || decl.Lparen.IsValid() || len(decl.Specs) != 1 {
			return nil
		}
		spec, ok := decl.Specs[0].(*ast.ValueSpec)
		if ok && spec.Type != nil && len(spec.Names) == 1 && len(spec.Values) <= 1 {
			return spec.Names[0]
		}
	}
	return nil
}

func unrenamedScalarAncestor(v *types.Var, names map[types.Object]string) bool {
	if v.Parent() == nil {
		return false
	}
	for parent := v.Parent().Parent(); parent != nil; {
		// Go's visibility position excludes declarations later in an
		// intermediate block, even if their object is already known.
		scope, obj := parent.LookupParent(v.Name(), v.Pos())
		outer, ok := obj.(*types.Var)
		if !ok || parallelScalar(outer.Type()) == "" {
			return false
		}
		if outer.Pkg() != nil && outer.Parent() == outer.Pkg().Scope() {
			return false
		}
		if names[outer] == "" {
			return true
		}
		// A nearer ancestor can already have a fresh name while an
		// older enclosing scalar still uses the source spelling.
		parent = scope.Parent()
	}
	return false
}
