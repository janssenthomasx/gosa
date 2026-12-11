package gosla

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Increment 3: goroutines, channels and select, emitted onto SLA's
// native surface (Chan<T>, thread::spawn, select) per gosa AGENTS.md
// rule 2 — the frontend re-invents no concurrency machinery.
//
// Lifetime discipline (v1): a channel made or a goroutine spawned in a
// block is joined/destroyed at the end of that same block, in spawn
// order (join handles first, then destroy channels). Returning from a
// function with live handles/channels is refused, as is creating them
// inside a loop body (a break could skip the block-end cleanup).

type goScope struct {
	handles []string
	chans   []string
}

func (e *emitter) pushScope() {
	e.scopes = append(e.scopes, goScope{})
}

func (e *emitter) popScopeEmitCleanup() {
	sc := e.scopes[len(e.scopes)-1]
	e.scopes = e.scopes[:len(e.scopes)-1]
	for _, h := range sc.handles {
		e.line("let %s_jr = %s.join();", h, h)
	}
	for _, c := range sc.chans {
		e.line("%s.destroy();", c)
	}
}

func (e *emitter) curScope() *goScope {
	return &e.scopes[len(e.scopes)-1]
}

// liveGo reports whether any scope of the current function still holds
// unjoined handles or undestroyed channels.
func (e *emitter) liveGo() bool {
	for i := e.fnBase; i < len(e.scopes); i++ {
		if len(e.scopes[i].handles) > 0 || len(e.scopes[i].chans) > 0 {
			return true
		}
	}
	return false
}

// makeChan binds `name = Chan::new(cap)` for make(chan T[, cap]) and
// registers the channel for block-end destruction.
func (e *emitter) makeChan(name string, c *ast.CallExpr, define bool) error {
	if !define {
		return e.refuse(c.Pos(), "channel re-make (assignment form) not yet supported")
	}
	if len(e.loopContinue) > 0 {
		return e.refuse(c.Pos(), "make(chan) inside a loop body not yet supported")
	}
	ct := e.info.TypeOf(c)
	u, ok := ct.Underlying().(*types.Chan)
	if !ok {
		return e.refuse(c.Pos(), "make: not a channel type")
	}
	if u.Dir() != types.SendRecv {
		return e.refuse(c.Pos(), "directed channel types (chan<-, <-chan) not yet supported")
	}
	et, ok := e.slaType(u.Elem())
	if !ok {
		return e.refuse(c.Pos(), "unsupported channel element type")
	}
	if len(c.Args) < 1 || len(c.Args) > 2 {
		return e.refuse(c.Pos(), "make(chan) with %d args not yet supported", len(c.Args))
	}
	capStr := "0"
	if len(c.Args) == 2 {
		v, err := e.expr(c.Args[1])
		if err != nil {
			return err
		}
		capStr = v
	}
	e.useChan = true
	e.line("let %s: Chan<%s> = Chan::new(%s);", name, et, capStr)
	e.curScope().chans = append(e.curScope().chans, name)
	return nil
}

// goStmt emits `go f(args)` as a thread::spawn with a generated handle
// registered for block-end join.
func (e *emitter) goStmt(st *ast.GoStmt) error {
	if len(e.loopContinue) > 0 {
		return e.refuse(st.Pos(), "go statement inside a loop body not yet supported")
	}
	c := st.Call
	id, ok := c.Fun.(*ast.Ident)
	if !ok {
		return e.refuse(st.Pos(), "go of a method value or builtin not yet supported")
	}
	fn, ok := e.info.Uses[id].(*types.Func)
	if !ok {
		return e.refuse(st.Pos(), "go of a builtin or indirect function not yet supported")
	}
	sig := fn.Type().(*types.Signature)
	if sig.Results().Len() > 1 {
		return e.refuse(st.Pos(), "go of a multi-result function not yet supported")
	}
	if sig.Variadic() || len(c.Args) != sig.Params().Len() {
		return e.refuse(st.Pos(), "go with variadic or multi-result arguments not yet supported")
	}
	var args []string
	for _, a := range c.Args {
		tv := e.info.Types[a]
		_, isName := ast.Unparen(a).(*ast.Ident)
		materialize := tv.Value == nil && !isName
		if materialize {
			// We can snapshot these Copy values without guessing how
			// an aggregate owner should be captured by the SLA closure.
			if tv.Type == nil {
				return e.refuse(a.Pos(), "unknown go argument type")
			}
			bt, ok := tv.Type.Underlying().(*types.Basic)
			if !ok || (bt.Kind() != types.Int && bt.Kind() != types.Bool) {
				return e.refuse(a.Pos(), "computed go arguments currently require int or bool; bind the argument explicitly")
			}
		}
		v, err := e.expr(a)
		if err != nil {
			return err
		}
		if v == "" {
			return e.refuse(a.Pos(), "unsupported go argument value")
		}
		if materialize {
			// Source expressions are evaluated in the caller in
			// argument order. The closure receives the saved values.
			name := e.tmp()
			e.line("let %s = %s;", name, v)
			v = name
		}
		args = append(args, v)
	}
	e.useChan = true
	h := e.tmp()
	e.line("let %s = thread::spawn(^|| %s(%s));", h, id.Name, strings.Join(args, ", "))
	e.curScope().handles = append(e.curScope().handles, h)
	return nil
}

// sendStmt emits `ch <- v` as ch.send(v);
func (e *emitter) sendStmt(st *ast.SendStmt) error {
	ch, err := e.expr(st.Chan)
	if err != nil {
		return err
	}
	v, err := e.expr(st.Value)
	if err != nil {
		return err
	}
	e.line("%s.send(%s);", ch, v)
	if e.bareBlockDepth > 0 {
		// Like receive, send retires a slot via the standard memory macro.
		// SLA's inferred import can miss this below a bare block.
		e.needScopedChanMem = true
	}
	return nil
}

// recvParts decomposes a receive expression `<-ch`.
func recvChan(x ast.Expr) (ast.Expr, bool) {
	u, ok := x.(*ast.UnaryExpr)
	if !ok || u.Op != token.ARROW {
		return nil, false
	}
	return u.X, true
}

// recvAssign emits a receive assignment `v := <-ch` / `v, ok := <-ch`.
// SLA recv yields (value, closed); Go's ok is the inverse of closed,
// so ok is bound inside from a fresh closed temporary.
func (e *emitter) recvAssign(lhs []ast.Expr, chExpr ast.Expr, define bool, pos token.Pos) error {
	if !define {
		return e.refuse(pos, "receive assignment to existing variables not yet supported")
	}
	if len(lhs) < 1 || len(lhs) > 2 {
		return e.refuse(pos, "receive with %d targets not yet supported", len(lhs))
	}
	name := func(x ast.Expr) (string, error) {
		id, ok := x.(*ast.Ident)
		if !ok {
			return "", e.refuse(pos, "receive target must be a plain name")
		}
		if id.Name == "_" {
			return e.tmp(), nil
		}
		return id.Name, nil
	}
	ch, err := e.expr(chExpr)
	if err != nil {
		return err
	}
	vn, err := name(lhs[0])
	if err != nil {
		return err
	}
	cl := e.tmp()
	e.line("let (%s, %s) = %s.recv();", vn, cl, ch)
	if len(lhs) == 2 {
		okn, err := name(lhs[1])
		if err != nil {
			return err
		}
		e.line("let %s = %s == false;", okn, cl)
	}
	if e.bareBlockDepth > 0 {
		// The inferred SLA import can miss receive slot cleanup beneath
		// a bare block. Keep the existing receive and supply its macro.
		e.needScopedChanMem = true
	}
	return nil
}

// rangeChan receives one message before each iteration. Only the closed
// bit (not a zero or false payload) ends the loop. Capture the channel once
// and use the same result shape as an ordinary comma-ok receive.
func (e *emitter) rangeChan(st *ast.RangeStmt, ty *types.Chan) error {
	if ty.Dir() == types.SendOnly || rangeScalar(ty.Elem()) == "" {
		return e.refuse(st.X.Pos(), "channel range currently requires a receiving int or bool channel")
	}
	var key *ast.Ident
	if st.Key != nil {
		var ok bool
		key, ok = st.Key.(*ast.Ident)
		if !ok {
			return e.refuse(st.Key.Pos(), "channel range variable must be a plain name")
		}
	}
	if st.Value != nil {
		return e.refuse(st.Value.Pos(), "channel range accepts at most one variable")
	}

	e.openBareBlock()
	operand, err := e.rangeChanOperand(st)
	if err != nil {
		return err
	}
	e.useChan = true
	e.needScopedChanMem = true
	carrier, item, closed := e.tmp(), e.tmp(), e.tmp()
	e.line("let %s = %s;", carrier, operand)
	e.line("while true {")
	e.ind++
	e.line("let (%s, %s) = %s.recv();", item, closed, carrier)
	e.line("if %s { break; };", closed)
	if key != nil && key.Name != "_" {
		e.bind(key.Name, item, st.Tok == token.DEFINE)
	}
	if err := e.loopBody(st.Body, ""); err != nil {
		return err
	}
	e.ind--
	e.line("}")
	e.closeBareBlock()
	return nil
}

func (e *emitter) rangeChanOperand(st *ast.RangeStmt) (string, error) {
	// Scope cleanup destroys locally made channels by their binding
	// names. A rebind could change the owner but not the saved operand.
	switch x := ast.Unparen(st.X).(type) {
	case *ast.Ident:
		if x.Name == "nil" {
			break
		}
		if e.writesRangePlace(st.Body, e.info.Uses[x]) {
			return "", e.refuse(st.X.Pos(), "channel range cannot reassign its operand in the loop body")
		}
		return x.Name, nil
	case *ast.CallExpr:
		if !e.borrowsRangeChannel(x, true) {
			return "", e.refuse(st.X.Pos(), "computed channel range requires a direct call returning an unchanged caller-owned channel parameter")
		}
		// The returned handle (or its argument) may alias another
		// local channel. Keep the existing owner bindings stable;
		// checking only the argument names could miss a rebind.
		if writesRangeBinding(st.Body, func(id *ast.Ident) bool {
			v, ok := e.info.Uses[id].(*types.Var)
			if !ok {
				return false
			}
			_, ok = v.Type().Underlying().(*types.Chan)
			return ok
		}) {
			return "", e.refuse(st.X.Pos(), "computed channel range cannot reassign channels in the loop body")
		}
		return e.expr(x)
	}
	return "", e.refuse(st.X.Pos(), "channel range requires a named channel or a supported direct call")
}

// A direct call can return an existing scalar channel without transferring
// cleanup responsibility. Permit a single forwarding return only if its
// sole argument is an unchanged channel parameter and the inner function
// directly returns that same borrowed argument.
func (e *emitter) borrowsRangeChannel(call *ast.CallExpr, allowForward bool) bool {
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := e.info.Uses[id].(*types.Func)
	if !ok {
		return false
	}
	decl := e.funcDecls[fn]
	if decl == nil || decl.Body == nil {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || len(call.Args) != sig.Params().Len() {
		return false
	}
	borrowed := make(map[types.Object]bool)
	for i, arg := range call.Args {
		ty := e.info.TypeOf(arg)
		if ty == nil {
			return false
		}
		if rangeScalar(ty) != "" {
			continue
		}
		channel, isChannel := ty.Underlying().(*types.Chan)
		name, _ := ast.Unparen(arg).(*ast.Ident)
		_, isVar := e.info.Uses[name].(*types.Var)
		if !isChannel || !isVar || rangeScalar(channel.Elem()) == "" {
			return false
		}
		borrowed[sig.Params().At(i)] = true
	}
	returned := make(map[types.Object]bool)
	valid := true
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(st.Results) != 1 {
				valid = false
				return false
			}
			var obj types.Object
			switch result := ast.Unparen(st.Results[0]).(type) {
			case *ast.Ident:
				obj = e.info.Uses[result]
			case *ast.CallExpr:
				if allowForward && len(result.Args) == 1 {
					name, _ := ast.Unparen(result.Args[0]).(*ast.Ident)
					arg := e.info.Uses[name]
					if borrowed[arg] && e.borrowsRangeChannel(result, false) {
						obj = arg
					}
				}
			}
			if !borrowed[obj] {
				valid = false
				return false
			}
			returned[obj] = true
		}
		return valid
	})
	return valid && len(returned) > 0 && !writesRangeBinding(decl.Body, func(id *ast.Ident) bool {
		return returned[e.info.Uses[id]]
	})
}

// selectStmt emits a Go select onto an SLA select. Case forms:
//
//	case v := <-ch:    -> case let (v, __cl) = ch.recv() {
//	case v, ok := <-ch:-> same, plus `let ok = __cl == false;` inside
//	case <-ch:         -> case let (__t, __cl) = ch.recv() {
//	case ch <- v:      -> case ch.send(v) {
//
// With default, admit at most one communication arm. The SLA runtime
// can try it without parking, but cannot duplicate Go's uniform choice
// among multiple ready arms.
func (e *emitter) selectStmt(st *ast.SelectStmt) error {
	fallback, err := e.selectDefault(st)
	if err != nil {
		return err
	}
	if fallback != nil && len(st.Body.List) == 1 {
		// Without a communication arm the fallback always runs. Keep
		// its Go clause scope without calling the channel runtime.
		e.openBareBlock()
		e.pushScope()
		if err := e.selectArmStatements(fallback.Body, true); err != nil {
			return err
		}
		e.popScopeEmitCleanup()
		e.closeBareBlock()
		return nil
	}
	if fallback != nil && e.bareBlockDepth > 0 {
		// SLA lowers a communication arm through slot temporaries
		// whose retirement emits MEM_FORGET_U64. Its inferred import
		// walker misses these calls under our bare scope blocks.
		// Use the standard macro, without changing dispatch.
		e.needScopedChanMem = true
	}
	e.useChan = true
	e.line("select {")
	e.ind++
	for _, s := range st.Body.List {
		cc, ok := s.(*ast.CommClause)
		if !ok {
			return e.refuse(s.Pos(), "unsupported select clause %T", s)
		}
		if cc.Comm == nil {
			e.line("default {")
			if err := e.selectBody(cc.Body, nil, true); err != nil {
				return err
			}
			continue
		}
		var preBody []string
		switch comm := cc.Comm.(type) {
		case *ast.AssignStmt:
			chX, isRecv := recvChan(comm.Rhs[0])
			if len(comm.Rhs) != 1 || !isRecv {
				return e.refuse(comm.Pos(), "unsupported select comm %T", comm)
			}
			if comm.Tok != token.DEFINE {
				return e.refuse(comm.Pos(), "select receive assignment (not :=) not yet supported")
			}
			if len(comm.Lhs) < 1 || len(comm.Lhs) > 2 {
				return e.refuse(comm.Pos(), "select receive with %d targets not yet supported", len(comm.Lhs))
			}
			idOf := func(x ast.Expr) (string, error) {
				id, ok := x.(*ast.Ident)
				if !ok {
					return "", e.refuse(comm.Pos(), "select receive target must be a plain name")
				}
				if id.Name == "_" {
					return e.tmp(), nil
				}
				return id.Name, nil
			}
			ch, err := e.selectChannel(chX, fallback != nil)
			if err != nil {
				return err
			}
			vn, err := idOf(comm.Lhs[0])
			if err != nil {
				return err
			}
			cl := e.tmp()
			e.line("case let (%s, %s) = %s.recv() {", vn, cl, ch)
			if len(comm.Lhs) == 2 {
				okn, err := idOf(comm.Lhs[1])
				if err != nil {
					return err
				}
				preBody = append(preBody, fmt.Sprintf("let %s = %s == false;", okn, cl))
			}
		case *ast.ExprStmt:
			chX, isRecv := recvChan(comm.X)
			if !isRecv {
				return e.refuse(comm.Pos(), "unsupported select comm expression")
			}
			ch, err := e.selectChannel(chX, fallback != nil)
			if err != nil {
				return err
			}
			e.line("case let (%s, %s) = %s.recv() {", e.tmp(), e.tmp(), ch)
		case *ast.SendStmt:
			ch, err := e.selectChannel(comm.Chan, fallback != nil)
			if err != nil {
				return err
			}
			v, err := e.expr(comm.Value)
			if err != nil {
				return err
			}
			e.line("case %s.send(%s) {", ch, v)
		default:
			return e.refuse(cc.Comm.Pos(), "unsupported select comm %T", cc.Comm)
		}
		if err := e.selectBody(cc.Body, preBody, fallback != nil); err != nil {
			return err
		}
	}
	e.ind--
	e.line("}")
	return nil
}

func (e *emitter) selectDefault(st *ast.SelectStmt) (*ast.CommClause, error) {
	var fallback *ast.CommClause
	for _, stmt := range st.Body.List {
		cc, ok := stmt.(*ast.CommClause)
		if !ok {
			return nil, e.refuse(stmt.Pos(), "unsupported select clause %T", stmt)
		}
		if cc.Comm == nil {
			fallback = cc
		}
	}
	if fallback == nil {
		return nil, nil
	}
	if len(st.Body.List) > 2 {
		return nil, e.refuse(fallback.Pos(), "select with default and multiple communication arms requires Go's ready-arm selection policy")
	}
	return fallback, nil
}

func (e *emitter) selectChannel(x ast.Expr, nonblocking bool) (string, error) {
	if nonblocking {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok || id.Name == "nil" {
			return "", e.refuse(x.Pos(), "select with default requires a named channel")
		}
		t := e.info.TypeOf(x)
		if t == nil {
			return "", e.refuse(x.Pos(), "select with default has unknown channel type")
		}
		ch, ok := t.Underlying().(*types.Chan)
		if !ok {
			return "", e.refuse(x.Pos(), "select with default requires a channel operand")
		}
		elem, ok := ch.Elem().Underlying().(*types.Basic)
		if !ok || (elem.Kind() != types.Int && elem.Kind() != types.Bool) {
			return "", e.refuse(x.Pos(), "select with default currently requires int or bool channel elements")
		}
	}
	return e.expr(x)
}

func (e *emitter) selectBody(body []ast.Stmt, preBody []string, withDefault bool) error {
	e.ind++
	if withDefault {
		e.pushScope()
	}
	for _, l := range preBody {
		e.line("%s", l)
	}
	if err := e.selectArmStatements(body, withDefault); err != nil {
		return err
	}
	if withDefault {
		e.popScopeEmitCleanup()
	}
	e.ind--
	e.line("}")
	return nil
}

func (e *emitter) selectArmStatements(body []ast.Stmt, withDefault bool) error {
	if withDefault {
		return e.selectionArmStatements(body, "select with default")
	}
	return e.selectionArmStatements(body, "select")
}

// SLA switch and select arms do not have a Go break target. A bare
// target-side break would exit an enclosing loop (or fail outside one).
// Finish a straight-line arm at its break; a simple guard instead skips
// the rest of this arm when true, without introducing a new loop target.
func (e *emitter) selectionArmStatements(body []ast.Stmt, target string) error {
	for i, stmt := range body {
		if isUnlabelledSelectionBreak(stmt) {
			return nil
		}
		if stmtHasSelectionBreak(stmt) {
			guard, ok := stmt.(*ast.IfStmt)
			if !ok || guard.Init != nil || guard.Else != nil ||
				len(guard.Body.List) != 1 || !isUnlabelledSelectionBreak(guard.Body.List[0]) {
				return e.refuse(stmt.Pos(), "complex break targeting a %s is not yet supported", target)
			}
			cond, err := e.expr(guard.Cond)
			if err != nil {
				return err
			}
			if i+1 == len(body) {
				// An empty tail still evaluates the guard's side effects.
				e.line("let _ = %s;", cond)
				return nil
			}
			e.line("if !(%s) {", cond)
			e.ind++
			e.pushScope()
			if err := e.selectionArmStatements(body[i+1:], target); err != nil {
				return err
			}
			e.popScopeEmitCleanup()
			e.ind--
			e.line("};")
			return nil
		}
		if err := e.stmt(stmt); err != nil {
			return err
		}
		if target == "switch" && e.mainStops(stmt) {
			return nil
		}
	}
	return nil
}

func isUnlabelledSelectionBreak(s ast.Stmt) bool {
	branch, ok := s.(*ast.BranchStmt)
	return ok && branch.Tok == token.BREAK && branch.Label == nil
}
