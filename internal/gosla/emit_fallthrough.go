package gosla

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Prove one lexical edge between adjacent labeled arms. Flat scalar
// bodies can share an emitted arm without changing a Go binding's
// scope or moving a value. Other fallthrough forms retain their old
// positioned refusal rather than trying to approximate dispatch.
func (e *emitter) simpleSwitchFallthrough(st *ast.SwitchStmt) (*ast.CaseClause, *ast.CaseClause) {
	if st.Init != nil || st.Tag == nil || parallelScalar(e.info.TypeOf(st.Tag)) != "i64" {
		return nil, nil
	}
	var source, next *ast.CaseClause
	for i, c := range st.Body.List {
		clause := c.(*ast.CaseClause)
		if len(clause.Body) == 0 {
			continue
		}
		last, ok := clause.Body[len(clause.Body)-1].(*ast.BranchStmt)
		if !ok || last.Tok != token.FALLTHROUGH {
			continue
		}
		if source != nil || i+1 == len(st.Body.List) || len(clause.List) != 1 {
			return nil, nil
		}
		source, next = clause, st.Body.List[i+1].(*ast.CaseClause)
		if len(next.List) != 1 {
			return nil, nil
		}
	}
	if source == nil || !e.fallthroughScalarValue(st.Tag) {
		return nil, nil
	}
	for _, c := range st.Body.List {
		for _, key := range c.(*ast.CaseClause).List {
			if parallelScalar(e.info.TypeOf(key)) != "i64" || !e.fallthroughScalarValue(key) {
				return nil, nil
			}
		}
	}
	if !e.flatFallthroughBody(source.Body[:len(source.Body)-1]) {
		return nil, nil
	}
	body := next.Body
	if len(body) != 0 && isUnlabelledSelectionBreak(body[len(body)-1]) {
		body = body[:len(body)-1] // normal switch-relative exit
	}
	if !e.flatFallthroughBody(body) {
		return nil, nil
	}
	return source, next
}

func (e *emitter) fallthroughScalarCall(call *ast.CallExpr) bool {
	if call == nil || !e.selectionInitCall(call) {
		return false
	}
	if _, ok := call.Fun.(*ast.Ident); !ok {
		return false
	}
	for _, arg := range call.Args {
		if !e.pureMethodScalar(arg, nil) {
			return false
		}
	}
	return true
}

func (e *emitter) fallthroughScalarValue(x ast.Expr) bool {
	return parallelScalar(e.info.TypeOf(x)) != "" &&
		(e.pureMethodScalar(x, nil) || e.fallthroughScalarCall(asCall(ast.Unparen(x))))
}

func (e *emitter) fallthroughScalarTarget(x ast.Expr) string {
	if id, ok := x.(*ast.Ident); ok && id.Name != "_" {
		if v, ok := e.info.Uses[id].(*types.Var); ok {
			return parallelScalar(v.Type())
		}
	}
	return ""
}

func (e *emitter) flatFallthroughBody(body []ast.Stmt) bool {
	for _, stmt := range body {
		switch st := stmt.(type) {
		case *ast.AssignStmt:
			switch st.Tok {
			case token.ASSIGN, token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN:
			default:
				return false
			}
			if len(st.Lhs) != 1 || len(st.Rhs) != 1 || e.fallthroughScalarTarget(st.Lhs[0]) == "" ||
				!e.fallthroughScalarValue(st.Rhs[0]) {
				return false
			}
		case *ast.IncDecStmt:
			if e.fallthroughScalarTarget(st.X) != "i64" {
				return false
			}
		case *ast.ExprStmt:
			call := asCall(ast.Unparen(st.X))
			if e.fallthroughScalarCall(call) {
				continue
			}
			if call == nil || len(call.Args) != 1 || !e.fallthroughScalarValue(call.Args[0]) {
				return false
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Println" || !e.selectionInitCall(call) {
				return false
			}
		default:
			return false
		}
	}
	return true
}
