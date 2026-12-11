package gosla

import (
	"go/ast"
	"go/token"
)

// Only structured main bodies with an explicit return use this proof.
// Do not hide a label, goto, fallthrough or defer behind tail pruning.
func canPruneMain(body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}
	safe, hasReturn := true, false
	ast.Inspect(body, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.LabeledStmt, *ast.DeferStmt:
			safe = false
		case *ast.BranchStmt:
			if st.Label != nil || st.Tok == token.GOTO || st.Tok == token.FALLTHROUGH {
				safe = false
			}
		case *ast.ReturnStmt:
			hasReturn = hasReturn || len(st.Results) == 0
		}
		return safe
	})
	return safe && hasReturn
}

func (e *emitter) mainStops(s ast.Stmt) bool {
	return e.fnMainFlow && mainStmtStops(s)
}

// Prove only that control cannot fall through this statement in its
// block. Unproved constructs keep their existing continuation. Do not
// infer termination of loops or switches without a returning default.
func mainStmtStops(s ast.Stmt) bool {
	switch st := s.(type) {
	case *ast.ReturnStmt:
		return len(st.Results) == 0
	case *ast.BlockStmt:
		return st != nil && mainListStops(st.List)
	case *ast.IfStmt:
		return mainListStops(st.Body.List) && mainStmtStops(st.Else)
	case *ast.SwitchStmt:
		hasDefault := false
		for _, c := range st.Body.List {
			clause := c.(*ast.CaseClause)
			if hasSelectionBreak(clause.Body) || !mainListStops(clause.Body) {
				return false
			}
			hasDefault = hasDefault || clause.List == nil
		}
		return hasDefault
	}
	return false
}

func mainListStops(list []ast.Stmt) bool {
	for _, s := range list {
		if mainStmtStops(s) {
			return true
		}
	}
	return false
}
