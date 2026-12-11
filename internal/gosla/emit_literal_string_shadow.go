package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e *emitter) prepareBareLiteralStringShadows(file *ast.File, names map[types.Object]string) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Body != nil {
			e.prepareLiteralStringFunction(fn, names)
		}
	}
}

// Keep the representation proof separate from the scalar storage pass.
// Every local sharing this spelling must be a literal String used only
// as a direct Println read, so the existing spelling-based Str tracker
// cannot turn renaming into an ownership or representation change.
func (e *emitter) prepareLiteralStringFunction(fn *ast.FuncDecl, names map[types.Object]string) {
	locals := make(map[*types.Var]bool)
	literals := make(map[*types.Var]bool)
	otherUses := make(map[*types.Var]bool)
	printArgs := make(map[*ast.Ident]bool)
	var candidates []*types.Var
	hasClosure := false

	ast.Inspect(fn, func(n ast.Node) bool {
		var stmts []ast.Stmt
		switch x := n.(type) {
		case *ast.FuncLit:
			hasClosure = true
			return false
		case *ast.Ident:
			if v, ok := e.info.Defs[x].(*types.Var); ok {
				locals[v] = true
			}
			if v, ok := e.info.Uses[x].(*types.Var); ok && !printArgs[x] {
				otherUses[v] = true
			}
		case *ast.ExprStmt:
			if id := e.literalStringPrintArg(x); id != nil {
				printArgs[id] = true
			}
		case *ast.BlockStmt:
			stmts = x.List
		case *ast.CaseClause:
			stmts = x.Body
		case *ast.CommClause:
			stmts = x.Body
		case *ast.AssignStmt, *ast.DeclStmt:
			if v := e.literalStringBinding(n.(ast.Stmt)); v != nil {
				literals[v] = true
			}
		}
		for _, stmt := range stmts {
			block, ok := stmt.(*ast.BlockStmt)
			if !ok {
				continue
			}
			for _, inner := range block.List {
				if v := e.literalStringBinding(inner); v != nil {
					candidates = append(candidates, v)
				}
			}
		}
		return true
	})
	if hasClosure || len(candidates) == 0 {
		return
	}

	blocked := e.scanStrTargets(fn.Body)
	for v := range locals {
		if !literals[v] || otherUses[v] {
			blocked[v.Name()] = true
		}
	}
	for _, v := range candidates {
		if blocked[v.Name()] || names[v] != "" || v.Parent() == nil {
			continue
		}
		_, obj := v.Parent().Parent().LookupParent(v.Name(), v.Pos())
		if outer, ok := obj.(*types.Var); ok && literals[outer] && !otherUses[outer] {
			names[v] = e.tmp()
		}
	}
}

func (e *emitter) literalStringBinding(stmt ast.Stmt) *types.Var {
	id := bareScalarDeclIdent(stmt)
	if id == nil || id.Name == "_" {
		return nil
	}
	var value ast.Expr
	switch st := stmt.(type) {
	case *ast.AssignStmt:
		value = st.Rhs[0]
	case *ast.DeclStmt:
		spec := st.Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
		if len(spec.Values) != 1 {
			return nil
		}
		value = spec.Values[0]
	}
	literal, ok := ast.Unparen(value).(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return nil
	}
	v, ok := e.info.Defs[id].(*types.Var)
	if !ok || types.Unalias(v.Type()) != types.Typ[types.String] {
		return nil
	}
	return v
}

func (e *emitter) literalStringPrintArg(stmt *ast.ExprStmt) *ast.Ident {
	call := asCall(stmt.X)
	if call == nil || len(call.Args) != 1 {
		return nil
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Println" {
		return nil
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "fmt" {
		return nil
	}
	obj, ok := e.info.Uses[pkg].(*types.PkgName)
	if !ok || obj.Imported().Path() != "fmt" {
		return nil
	}
	id, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
	return id
}
