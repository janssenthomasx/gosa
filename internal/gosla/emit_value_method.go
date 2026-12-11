package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type valueMethod struct {
	name, result string
	record       *types.Struct
	receiver     *ast.Ident
	receiverType *types.Named
	fieldSlots   []string
	params       []*ast.Ident
	body         ast.Expr
}

// Reuse ordinary scalar expressions only. In a method body, a checked
// direct field read of the receiver is also a scalar operand.
func (e *emitter) pureMethodScalar(x ast.Expr, receiver *types.Var) bool {
	if x == nil || parallelScalar(e.info.TypeOf(x)) == "" {
		return false
	}
	switch ex := ast.Unparen(x).(type) {
	case *ast.BasicLit:
		return ex.Kind == token.INT
	case *ast.Ident:
		switch e.info.Uses[ex].(type) {
		case *types.Var, *types.Const:
			return true
		}
	case *ast.SelectorExpr:
		_, v := e.directRecordField(ex)
		return receiver != nil && v == receiver
	case *ast.UnaryExpr:
		return (ex.Op == token.SUB || ex.Op == token.NOT) && e.pureMethodScalar(ex.X, receiver)
	case *ast.BinaryExpr:
		switch ex.Op {
		case token.ADD, token.SUB, token.MUL, token.EQL, token.NEQ,
			token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return e.pureMethodScalar(ex.X, receiver) && e.pureMethodScalar(ex.Y, receiver)
		}
	}
	return false
}

func (e *emitter) directRecordField(x ast.Expr) (*ast.Ident, *types.Var) {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	member := e.info.Selections[sel]
	if member == nil || member.Kind() != types.FieldVal || member.Indirect() || len(member.Index()) != 1 {
		return nil, nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, _ := e.info.Uses[id].(*types.Var)
	return id, v
}

func (e *emitter) planValueMethod(fn *ast.FuncDecl) *valueMethod {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || len(fn.Recv.List[0].Names) != 1 ||
		fn.Body == nil || len(fn.Body.List) != 1 || fn.Type.Results == nil ||
		len(fn.Type.Results.List) != 1 || len(fn.Type.Results.List[0].Names) != 0 {
		return nil
	}
	receiver := fn.Recv.List[0].Names[0]
	v, ok := e.info.Defs[receiver].(*types.Var)
	if !ok || receiver.Name == "_" {
		return nil
	}
	named, record := localNamedScalarRecord(v.Type())
	result := parallelScalar(e.info.TypeOf(fn.Type.Results.List[0].Type))
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if record == nil || result == "" || !ok || len(ret.Results) != 1 || !e.pureMethodScalar(ret.Results[0], v) {
		return nil
	}
	var params []*ast.Ident
	for _, p := range fn.Type.Params.List {
		if len(p.Names) == 0 || parallelScalar(e.info.TypeOf(p.Type)) == "" {
			return nil
		}
		for _, id := range p.Names {
			if id.Name == "_" {
				return nil
			}
			params = append(params, id)
		}
	}
	m := &valueMethod{
		name: e.tmp(), result: result, record: record, receiverType: named,
		receiver: receiver, params: params, body: ret.Results[0],
		fieldSlots: make([]string, record.NumFields()),
	}
	for i := range m.fieldSlots {
		m.fieldSlots[i] = e.tmp()
	}
	return m
}

func (e *emitter) directValueMethod(sel *ast.SelectorExpr) (*valueMethod, *ast.Ident, *types.Var) {
	member := e.info.Selections[sel]
	if member == nil || member.Kind() != types.MethodVal || member.Indirect() || len(member.Index()) != 1 {
		return nil, nil, nil
	}
	obj, ok := member.Obj().(*types.Func)
	if !ok {
		return nil, nil, nil
	}
	m := e.valueMethods[obj]
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if m == nil || !ok {
		return nil, nil, nil
	}
	v, ok := e.info.Uses[id].(*types.Var)
	if !ok || !types.Identical(m.receiverType, v.Type()) {
		return nil, nil, nil
	}
	return m, id, v
}

func (e *emitter) localMethodReceiver(stmt ast.Stmt, records map[*types.Named]bool) *types.Var {
	as, ok := stmt.(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}
	id, ok := as.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	v, ok := e.info.Defs[id].(*types.Var)
	if !ok {
		return nil
	}
	named, _ := v.Type().(*types.Named)
	lit, ok := ast.Unparen(as.Rhs[0]).(*ast.CompositeLit)
	if !ok || !records[named] || !types.Identical(named, e.info.TypeOf(lit)) {
		return nil
	}
	for _, entry := range lit.Elts {
		if kv, ok := entry.(*ast.KeyValueExpr); ok {
			entry = kv.Value
		}
		if !e.pureMethodScalar(entry, nil) {
			return nil
		}
	}
	return v
}

// Only known fresh local records may supply a receiver. Direct field
// uses and static calls don't expose a record owner to another scope.
func (e *emitter) checkMethodReceivers(fn *ast.FuncDecl, locals map[string]*types.Var) {
	allowed := make(map[*ast.Ident]bool)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch ex := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.SelectorExpr:
			if id, v := e.directRecordField(ex); id != nil && v != nil && locals[id.Name] == v {
				allowed[id] = true
			}
		case *ast.CallExpr:
			if sel, ok := ast.Unparen(ex.Fun).(*ast.SelectorExpr); ok {
				if _, id, v := e.directValueMethod(sel); id != nil && v != nil && locals[id.Name] == v {
					allowed[id] = true
				}
			}
		case *ast.UnaryExpr:
			if ex.Op == token.AND {
				if id, v := e.directRecordField(ex.X); id != nil && v != nil && locals[id.Name] == v {
					delete(locals, id.Name)
				}
			}
		}
		return true
	})
	ast.Inspect(fn, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v := locals[id.Name]; v != nil {
				def, use := e.info.Defs[id], e.info.Uses[id]
				if (def != nil && def != v) || (use == v && !allowed[id]) {
					delete(locals, id.Name)
				}
			}
		}
		return true
	})
}

func (e *emitter) prepareValueMethods(file *ast.File) {
	e.valueMethods = make(map[*types.Func]*valueMethod)
	e.valueMethodReceivers = make(map[*types.Var]bool)
	records := make(map[*types.Named]bool)
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if m := e.planValueMethod(fn); m != nil {
				e.valueMethods[e.info.Defs[fn.Name].(*types.Func)] = m
				records[m.receiverType] = true
			}
		}
	}
	if len(records) == 0 {
		return
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		locals := make(map[string]*types.Var)
		for _, stmt := range fn.Body.List {
			if v := e.localMethodReceiver(stmt, records); v != nil {
				locals[v.Name()] = v
			}
		}
		if len(locals) != 0 {
			e.checkMethodReceivers(fn, locals)
			for _, v := range locals {
				e.valueMethodReceivers[v] = true
			}
		}
	}
}

func (e *emitter) emitValueMethod(fn *ast.FuncDecl) error {
	obj, _ := e.info.Defs[fn.Name].(*types.Func)
	m := e.valueMethods[obj]
	if m == nil {
		return e.refuse(fn.Pos(), "methods not yet supported except read-only value methods on local flat int/bool records with a single scalar return")
	}
	params := make([]string, 0, len(m.fieldSlots)+len(m.params))
	for i, slot := range m.fieldSlots {
		params = append(params, slot+": "+parallelScalar(m.record.Field(i).Type()))
	}
	for _, id := range m.params {
		params = append(params, id.Name+": "+parallelScalar(e.info.Defs[id].Type()))
	}
	e.line("fn %s(%s) -> %s {", m.name, strings.Join(params, ", "), m.result)
	e.ind++
	// Reconstruct the Go value copy locally. A method never gets the
	// caller's record owner, and only the existing scalar ABI is used.
	e.line("let %s = %s;", m.receiver.Name, namedRecordLiteral(m.receiverType.Obj().Name(), m.record, m.fieldSlots))
	value, err := e.exprWithSignedInt(m.body)
	if err != nil {
		return err
	}
	e.line("return %s;", value)
	e.ind--
	e.line("}")
	e.sb.WriteString("\n")
	return nil
}

func (e *emitter) callValueMethod(call *ast.CallExpr, sel *ast.SelectorExpr) (string, error) {
	m, id, v := e.directValueMethod(sel)
	if m == nil || !e.valueMethodReceivers[v] {
		return "", e.refuse(sel.Pos(), "value method calls require a direct nonescaping local record initialized by a flat scalar literal")
	}
	if len(call.Args) != len(m.params) || call.Ellipsis.IsValid() {
		return "", e.refuse(call.Pos(), "value method calls require explicit scalar arguments")
	}
	args := make([]string, 0, len(m.fieldSlots)+len(call.Args))
	for i := range m.fieldSlots {
		args = append(args, id.Name+"."+fieldName(m.record.Field(i).Name()))
	}
	for _, arg := range call.Args {
		if !e.pureMethodScalar(arg, nil) {
			return "", e.refuse(arg.Pos(), "value method arguments currently require side-effect-free int/bool expressions")
		}
		value, err := e.exprWithSignedInt(arg)
		if err != nil {
			return "", err
		}
		args = append(args, value)
	}
	return m.name + "(" + strings.Join(args, ", ") + ")", nil
}
