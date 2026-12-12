package gosla

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type projectLeaf struct {
	pkg      *types.Package
	file     *ast.File
	decl     *ast.FuncDecl
	fn       *types.Func
	target   string
	depInit  projectInitializer
	mainInit projectInitializer
}

type projectLeafImporter struct {
	leaf     *types.Package
	fallback types.Importer
}

func (i projectLeafImporter) Import(path string) (*types.Package, error) {
	if path == i.leaf.Path() {
		return i.leaf, nil
	}
	return i.fallback.Import(path)
}

// This is deliberately not a go.mod resolver. Only a plain module and
// optional language version are part of the two-file, offline profile.
func simpleModuleHeader(data []byte) (module string, simple bool) {
	simple = true
	versionSeen := false
	for _, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			simple = false
			continue
		}
		switch fields[0] {
		case "module":
			if module != "" {
				simple = false
			} else {
				module = fields[1]
			}
		case "go":
			if versionSeen || (fields[1] != "1.24" && fields[1] != "1.24.0") {
				simple = false
			}
			versionSeen = true
		default:
			simple = false
		}
	}
	for _, part := range strings.Split(module, "/") {
		if part == "" || part == "." || part == ".." {
			simple = false
		}
		for _, ch := range part {
			if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
				ch >= '0' && ch <= '9' || ch == '-' || ch == '_' || ch == '.') {
				simple = false
			}
		}
	}
	return module, simple
}

func neutralProjectName(s string) bool {
	if s == "" || !((s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		ch := s[i]
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9') {
			return false
		}
	}
	return true
}

func readProjectFile(root *os.Root, name string) ([]byte, error) {
	const ceiling = 1 << 20
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > ceiling {
		return nil, errors.New("expected a small regular source file")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, ceiling+1))
	if err == nil && len(data) > ceiling {
		err = errors.New("source file exceeds the local module profile limit")
	}
	return data, err
}

func projectGoSources(root *os.Root, dir string) ([]string, error) {
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") &&
			!strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_") {
			names = append(names, name)
		}
	}
	return names, nil
}

func hasProjectDirective(file *ast.File) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			s := comment.Text
			if strings.HasPrefix(s, "//go:") || strings.HasPrefix(s, "// +build") ||
				strings.HasPrefix(s, "//line ") || strings.HasPrefix(s, "/*line ") {
				return true
			}
		}
	}
	return false
}

func (e *emitter) loadProjectLeaf(mainFile *ast.File, path string, fallback types.Importer) (*projectLeaf, error) {
	// Do not look for a module beside ordinary unqualified std imports.
	hasPath := false
	for _, spec := range mainFile.Imports {
		hasPath = hasPath || strings.Contains(spec.Path.Value, "/")
	}
	if !hasPath {
		return nil, nil
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, nil // leave ordinary non-module imports unchanged
	}
	defer root.Close()
	mod, err := readProjectFile(root, "go.mod")
	if err != nil {
		return nil, nil
	}
	module, simple := simpleModuleHeader(mod)
	if module == "" {
		return nil, nil
	}
	var imported *ast.ImportSpec
	var importPath, child string
	for _, spec := range mainFile.Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		dir, ok := strings.CutPrefix(p, module+"/")
		if !ok {
			continue
		}
		if imported != nil {
			return nil, e.refuse(spec.Pos(), "local module profile requires exactly one local companion package")
		}
		imported, importPath, child = spec, p, dir
	}
	if imported == nil {
		return nil, nil
	}
	pos := imported.Pos()
	if !simple || !neutralProjectName(child) {
		return nil, e.refuse(pos, "local module profile requires a plain go.mod and one direct child package")
	}
	if imported.Name != nil && (imported.Name.Name == "." || imported.Name.Name == "_") {
		return nil, e.refuse(pos, "local module package requires a named qualified import")
	}
	names, err := projectGoSources(root, ".")
	mainInfo, mainErr := root.Lstat("main.go")
	if err != nil || filepath.Base(path) != "main.go" || len(names) != 1 || names[0] != "main.go" ||
		mainErr != nil || !mainInfo.Mode().IsRegular() {
		return nil, e.refuse(pos, "local module profile requires one regular root main.go")
	}
	mainInit, err := e.projectInit(mainFile)
	if err != nil {
		return nil, err
	}
	if hasProjectDirective(mainFile) {
		return nil, e.refuse(pos, "compiler directives are outside the pure local module profile")
	}
	info, err := root.Lstat(child)
	if err != nil || !info.IsDir() {
		return nil, e.refuse(pos, "local module companion must be a real direct child directory")
	}
	if _, err := root.Lstat(filepath.Join(child, "go.mod")); !errors.Is(err, fs.ErrNotExist) {
		return nil, e.refuse(pos, "nested modules are outside the pure local module profile")
	}
	names, err = projectGoSources(root, child)
	if err != nil || len(names) != 1 || !neutralProjectName(strings.TrimSuffix(names[0], ".go")) {
		return nil, e.refuse(pos, "local module companion requires one platform-neutral Go source file")
	}
	relative := filepath.Join(child, names[0])
	src, err := readProjectFile(root, relative)
	if err != nil {
		return nil, e.refuse(pos, "local module companion requires a regular Go source file: %v", err)
	}
	file, err := parser.ParseFile(e.fset, filepath.Join(filepath.Dir(path), relative), src, parser.ParseComments)
	if err != nil {
		return nil, e.refuse(pos, "local package Go syntax: %v", err)
	}
	depInit, err := e.projectInit(file)
	if err != nil {
		return nil, err
	}
	initProfile := mainInit != nil || depInit != nil
	if initProfile {
		for _, spec := range mainFile.Imports {
			if spec != imported && !plainProjectFmt(spec) {
				return nil, e.refuse(spec.Pos(), "local module init permits only the companion and ordinary fmt imports in main")
			}
		}
	}
	// Preserve the exact one-declaration pure companion profile when it
	// has no initializer. Otherwise only fmt can accompany its init.
	const shape = "local module companion requires one pure scalar function, without imports, globals or compiler directives"
	badCompanion := func() error {
		if depInit != nil {
			return e.refuse(file.Pos(), "%s (except fmt for a supported init)", shape)
		}
		return e.refuse(file.Pos(), shape)
	}
	if file.Name.Name == "main" || hasProjectDirective(file) {
		return nil, badCompanion()
	}
	var decl *ast.FuncDecl
	if depInit == nil {
		if len(file.Imports) != 0 || len(file.Decls) != 1 {
			return nil, badCompanion()
		}
		var ok bool
		decl, ok = file.Decls[0].(*ast.FuncDecl)
		if !ok {
			return nil, e.refuse(file.Decls[0].Pos(), "local module companion requires one exported plain int/bool function with a single return")
		}
	} else {
		if len(file.Imports) > 1 || (len(file.Imports) == 1 && !plainProjectFmt(file.Imports[0])) {
			return nil, badCompanion()
		}
		for _, d := range file.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT && len(g.Specs) == 1 {
				continue
			}
			if d == depInit {
				continue
			}
			fn, ok := d.(*ast.FuncDecl)
			if !ok || decl != nil {
				return nil, badCompanion()
			}
			decl = fn
		}
		if decl == nil {
			return nil, badCompanion()
		}
	}
	if decl.Recv != nil || !ast.IsExported(decl.Name.Name) || decl.Type.TypeParams != nil ||
		decl.Body == nil || len(decl.Body.List) != 1 || decl.Type.Results == nil ||
		len(decl.Type.Results.List) != 1 || len(decl.Type.Results.List[0].Names) != 0 {
		return nil, e.refuse(decl.Pos(), "local module companion requires one exported plain int/bool function with a single return")
	}
	cfg := types.Config{Importer: fallback}
	pkg, err := cfg.Check(importPath, e.fset, []*ast.File{file}, e.info)
	if err != nil {
		return nil, e.refuse(file.Pos(), "go/types: %s", err)
	}
	ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || parallelScalar(e.info.TypeOf(decl.Type.Results.List[0].Type)) == "" ||
		!e.pureMethodScalar(ret.Results[0], nil) {
		return nil, e.refuse(decl.Body.Pos(), "local module function must return a pure int/bool expression")
	}
	for _, param := range decl.Type.Params.List {
		if len(param.Names) == 0 || parallelScalar(e.info.TypeOf(param.Type)) == "" {
			return nil, e.refuse(param.Pos(), "local module function requires named int/bool parameters")
		}
		for _, name := range param.Names {
			if name.Name == "_" {
				return nil, e.refuse(name.Pos(), "local module function requires nonblank parameter names")
			}
		}
	}
	return &projectLeaf{
		pkg: pkg, file: file, decl: decl, fn: e.info.Defs[decl.Name].(*types.Func),
		depInit: projectInitializer{decl: depInit}, mainInit: projectInitializer{decl: mainInit},
	}, nil
}

func (e *emitter) localModuleSelector(sel *ast.SelectorExpr) bool {
	if e.projectLeaf == nil {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	pkg, ok := e.info.Uses[id].(*types.PkgName)
	return ok && pkg.Imported() == e.projectLeaf.pkg
}

func (e *emitter) callLocalModule(c *ast.CallExpr, sel *ast.SelectorExpr) (string, error) {
	leaf := e.projectLeaf
	if e.info.Uses[sel.Sel] != leaf.fn || c.Ellipsis.IsValid() ||
		len(c.Args) != leaf.fn.Type().(*types.Signature).Params().Len() {
		return "", e.refuse(c.Pos(), "local module calls require the direct exported function and explicit scalar arguments")
	}
	args := make([]string, 0, len(c.Args))
	for _, arg := range c.Args {
		if !e.pureMethodScalar(arg, nil) {
			return "", e.refuse(arg.Pos(), "local module call arguments currently require pure int/bool expressions")
		}
		s, err := e.exprWithSignedInt(arg)
		if err != nil {
			return "", err
		}
		args = append(args, s)
	}
	return leaf.target + "(" + strings.Join(args, ", ") + ")", nil
}
