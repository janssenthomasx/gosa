package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

type projectInitializer struct {
	decl   *ast.FuncDecl
	target string
}

func (leaf *projectLeaf) initializers() [2]*projectInitializer {
	// The companion has no local dependencies; Go initializes this import
	// first irrespective of the relative declaration locations.
	return [2]*projectInitializer{&leaf.depInit, &leaf.mainInit}
}

func (e *emitter) projectInit(file *ast.File) (*ast.FuncDecl, error) {
	var found *ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != "init" {
			continue
		}
		if found != nil {
			return nil, e.refuse(fn.Pos(), "local module init profile allows at most one init per package")
		}
		found = fn
	}
	return found, nil
}

func plainProjectFmt(spec *ast.ImportSpec) bool {
	path, _ := strconv.Unquote(spec.Path.Value)
	return spec.Name == nil && path == "fmt"
}

func (e *emitter) validateProjectInitializers(file *ast.File) error {
	leaf := e.projectLeaf
	if leaf == nil || (leaf.depInit.decl == nil && leaf.mainInit.decl == nil) {
		return nil // preserve the pure module and standalone paths
	}
	for _, init := range leaf.initializers() {
		fn := init.decl
		if fn == nil {
			continue
		}
		if fn.Body == nil || fn.Type.Params.NumFields() != 0 || fn.Type.Results != nil || fn.Type.TypeParams != nil {
			return e.refuse(fn.Pos(), "local module init requires an ordinary zero-argument, zero-result body")
		}
		for _, s := range fn.Body.List {
			if !e.projectInitPrint(s) {
				return e.refuse(s.Pos(), "local module init body requires only fmt.Println of one signed decimal int or bool literal per statement")
			}
		}
	}

	// The generated calls run at the start of the real entry point.
	// Reject source references to that entry: if Go called main again,
	// injecting those calls into every invocation would repeat init.
	var entry types.Object
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
			entry = e.info.Defs[fn.Name]
			break
		}
	}
	if entry == nil {
		return e.refuse(file.Pos(), "local module init requires a single main entry function")
	}
	var reference *ast.Ident
	ast.Inspect(file, func(n ast.Node) bool {
		if reference != nil {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && e.info.Uses[id] == entry {
			reference = id
		}
		return true
	})
	if reference != nil {
		return e.refuse(reference.Pos(), "local module init cannot be combined with source references to the main entry function")
	}
	return nil
}

func (e *emitter) projectInitPrint(s ast.Stmt) bool {
	stmt, ok := s.(*ast.ExprStmt)
	if !ok {
		return false
	}
	c, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 || c.Ellipsis.IsValid() {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Println" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Name != "fmt" {
		return false
	}
	pkg, ok := e.info.Uses[id].(*types.PkgName)
	if !ok || pkg.Imported().Path() != "fmt" {
		return false
	}
	println, ok := pkg.Imported().Scope().Lookup("Println").(*types.Func)
	if !ok || e.info.Uses[sel.Sel] != println {
		return false
	}
	arg := ast.Unparen(c.Args[0])
	switch parallelScalar(e.info.TypeOf(c.Args[0])) {
	case "bool":
		b, ok := arg.(*ast.Ident)
		return ok && (b.Name == "true" || b.Name == "false") && e.info.Uses[b] == types.Universe.Lookup(b.Name)
	case "i64":
		if u, ok := arg.(*ast.UnaryExpr); ok && u.Op == token.SUB {
			arg = ast.Unparen(u.X)
		}
		b, ok := arg.(*ast.BasicLit)
		if !ok || b.Kind != token.INT {
			return false
		}
		// The existing SLA emitter can read a decimal token with this
		// magnitude; notably it cannot parse the magnitude of MinInt64.
		n, err := strconv.ParseInt(b.Value, 10, 64)
		return err == nil && strconv.FormatInt(n, 10) == b.Value
	}
	return false
}
