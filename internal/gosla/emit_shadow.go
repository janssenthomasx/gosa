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
	reserve := func(id *ast.Ident) {
		if id == nil || id.Name == "_" {
			return
		}
		v, ok := e.info.Defs[id].(*types.Var)
		if ok && parallelScalar(v.Type()) != "" && names[v] == "" && unrenamedScalarAncestor(v, names) {
			names[v] = e.tmp()
		}
	}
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
				if id := bareScalarDeclIdent(sub); id != nil {
					reserve(id)
					continue
				}
				// Only this scalar hygiene pass admits a single inferred
				// var. The separate String pass retains its own shape.
				if spec := singleLocalVarSpec(sub); spec != nil && spec.Type == nil && len(spec.Values) == 1 {
					id := spec.Names[0]
					if v, ok := e.info.Defs[id].(*types.Var); ok && scalarOuterBindingsOnly(v) {
						reserve(id)
					}
					continue
				}
				for _, id := range e.bareCommaOKScalarDecls(sub) {
					reserve(id)
				}
			}
		}
		return true
	})
}

// Match a single short declaration or an explicit, ungrouped typed var.
// The caller uses the checked object to restrict the admitted types.
func bareScalarDeclIdent(stmt ast.Stmt) *ast.Ident {
	if st, ok := stmt.(*ast.AssignStmt); ok && st.Tok == token.DEFINE && len(st.Lhs) == 1 && len(st.Rhs) == 1 {
		id, _ := st.Lhs[0].(*ast.Ident)
		return id
	}
	if spec := singleLocalVarSpec(stmt); spec != nil && spec.Type != nil {
		return spec.Names[0]
	}
	return nil
}

func singleLocalVarSpec(stmt ast.Stmt) *ast.ValueSpec {
	st, ok := stmt.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	decl, ok := st.Decl.(*ast.GenDecl)
	if !ok || decl.Tok != token.VAR || decl.Lparen.IsValid() || len(decl.Specs) != 1 {
		return nil
	}
	spec, ok := decl.Specs[0].(*ast.ValueSpec)
	if ok && len(spec.Names) == 1 && len(spec.Values) <= 1 {
		return spec
	}
	return nil
}

// Receive lowering already binds two locals for v, ok := <-ch. Restrict
// hygiene to plain int/bool channels and pairs whose nonblank targets all
// really are new Go scalars; never rewrite a mixed assignment or owner.
func (e *emitter) bareCommaOKScalarDecls(stmt ast.Stmt) (ids [2]*ast.Ident) {
	as, ok := stmt.(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 2 || len(as.Rhs) != 1 {
		return ids
	}
	channel, _ := recvChan(as.Rhs[0])
	ch, ok := channel.(*ast.Ident)
	if !ok {
		return ids
	}
	source, ok := e.info.Uses[ch].(*types.Var)
	if !ok {
		return ids
	}
	ct, ok := source.Type().Underlying().(*types.Chan)
	if !ok || ct.Dir() != types.SendRecv {
		return ids
	}
	elem := types.Unalias(ct.Elem())
	if elem != types.Typ[types.Int] && elem != types.Typ[types.Bool] {
		return ids
	}
	expected := [2]types.Type{elem, types.Typ[types.Bool]}
	for i, lhs := range as.Lhs {
		id, ok := lhs.(*ast.Ident)
		if !ok {
			return [2]*ast.Ident{}
		}
		if id.Name == "_" {
			continue
		}
		v, ok := e.info.Defs[id].(*types.Var)
		if !ok || types.Unalias(v.Type()) != expected[i] || !scalarOuterBindingsOnly(v) {
			return [2]*ast.Ident{}
		}
		ids[i] = id
	}
	return ids
}

func scalarOuterBindingsOnly(v *types.Var) bool {
	if v.Parent() == nil {
		return false
	}
	for parent := v.Parent().Parent(); parent != nil; {
		scope, obj := parent.LookupParent(v.Name(), v.Pos())
		if obj == nil {
			break
		}
		outer, ok := obj.(*types.Var)
		if !ok || parallelScalar(outer.Type()) == "" || (outer.Pkg() != nil && outer.Parent() == outer.Pkg().Scope()) {
			return false
		}
		parent = scope.Parent()
	}
	return true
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
