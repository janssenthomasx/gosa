package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/layola13/gosa/internal/gosla"
)

const goPrintProgram = "package main\nimport \"fmt\"\n"

func checkCommand(t *testing.T, dir string, exe string, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v (context: %v)\nstdout: %s\nstderr: %s", exe, args, err, ctx.Err(), out, &stderr)
	}
	return out
}

func writeSemanticInput(t *testing.T, dir, file, text string) string {
	t.Helper()
	path := filepath.Join(dir, file)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func emitSemanticInput(t *testing.T, source, out string) string {
	t.Helper()
	if rc := runMain([]string{"emit", source, "-o", out}); rc != 0 {
		t.Fatalf("gosla emit exited %d", rc)
	}
	sla, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(sla)
}

func goOracle(t *testing.T, dir, source string) []byte {
	t.Helper()
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBin += ".exe"
	}
	return checkCommand(t, dir, goBin, "run", source)
}

func checkNativeOracle(t *testing.T, dir string, oracle []byte) {
	t.Helper()
	if got := nativeSemanticOutput(t, dir); !bytes.Equal(got, oracle) {
		t.Errorf("native stdout = %q, Go stdout = %q", got, oracle)
	}
}

func nativeSemanticOutput(t *testing.T, dir string) []byte {
	t.Helper()
	if os.Getenv("GOSLA_NATIVE") != "1" {
		t.Skip("set GOSLA_NATIVE=1 with matching sla, sa and native link tools on PATH")
	}
	checkCommand(t, dir, "sla", "check", "main.sla")
	checkCommand(t, dir, "sla", "build", "main.sla", "--out", "main.sa")
	checkCommand(t, dir, "sa", "check", "main.sa")
	exe := "program"
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	checkCommand(t, dir, "sa", "build-exe", "main.sa", "--no-incremental", "-o", exe)
	return checkCommand(t, dir, filepath.Join(dir, exe))
}

func TestSemanticOracle(t *testing.T) {
	cases := []struct {
		name      string
		source    string
		control   string
		wantInSLA []string // Fragments required in this order, not a generated golden.
	}{
		{
			name: "blank_assignment_evaluates_rhs",
			source: goPrintProgram + `
func marker() int { fmt.Println(7); return 1 }
func main() { _ = (marker() + 2); v := 9; _ = v; fmt.Println(v) }
`,
			control: goPrintProgram + `
func marker() int { fmt.Println(7); return 1 }
func main() { v := 9; _ = v; fmt.Println(v) }
`,
			wantInSLA: []string{"let _ = (marker() + 2);", `println("{}", v);`},
		},
		{
			name: "mixed_array_advances_from_last_explicit_index",
			source: goPrintProgram + `
const slot = 1 << 1
func main() { a := [4]int{slot: 7, 8}; fmt.Println(a[0]); fmt.Println(a[3]) }
`,
			// This is the array the old two-pass emitter produced.
			control: goPrintProgram + `
const slot = 1 << 1
func main() { a := [4]int{8, 0, 7, 0}; fmt.Println(a[0]); fmt.Println(a[3]) }
`,
			wantInSLA: []string{"let a = [0, 0, 7, 8];"},
		},
		{
			name: "reordered_array_values_keep_source_order",
			source: goPrintProgram + `
func marker(x int) int { fmt.Println(x); return x }
func main() {
	__t1 := 99
	a := ([5]int{0x2: marker(7), marker(8), 0: marker(5), marker(6)})
	fmt.Println(a[0])
	fmt.Println(a[1])
	fmt.Println(a[2])
	fmt.Println(a[3])
	fmt.Println(a[4])
	fmt.Println(__t1)
}
`,
			wantInSLA: []string{
				"let __t1 = 99;",
				"let __t2 = marker(7);", "let __t3 = marker(8);", "let __t4 = marker(5);", "let __t5 = marker(6);",
				"let a = [__t4, __t5, __t2, __t3, 0];",
			},
		},
		{
			name: "blank_does_not_force_short_circuit_rhs",
			source: goPrintProgram + `
func marker() bool { fmt.Println(7); return true }
func main() { _ = false && marker(); _ = true || marker(); _ = true && marker(); fmt.Println(9) }
`,
			wantInSLA: []string{"let _ = (false && marker());", "let _ = (true || marker());", "let _ = (true && marker());"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeSemanticInput(t, dir, "main.go", tc.source)
			oracle := goOracle(t, dir, path)
			sla := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
			if tc.control != "" {
				control := writeSemanticInput(t, dir, "control.go", tc.control)
				controlOracle := goOracle(t, dir, control)
				controlSLA := emitSemanticInput(t, control, filepath.Join(dir, "control.sla"))
				if bytes.Equal(oracle, controlOracle) {
					t.Fatalf("invalid differential fixture: Go outputs were both %q", oracle)
				}
				if sla == controlSLA {
					t.Errorf("different Go outputs (%q and %q) produced identical SLA:\n%s", oracle, controlOracle, sla)
				}
			}
			rest := sla
			for _, fragment := range tc.wantInSLA {
				i := strings.Index(rest, fragment)
				if i < 0 {
					t.Errorf("missing or out-of-order %q in emitted SLA:\n%s", fragment, sla)
					break
				}
				rest = rest[i+len(fragment):]
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}

func TestUnsupportedSemanticShapesRefuse(t *testing.T) {
	cases := []struct{ name, source, fingerprint string }{
		{
			name:        "discard_append_is_not_in_place_assignment",
			source:      "package main\nfunc main() { s := []int{1}; _ = append(s, 2) }\n",
			fingerprint: "append is only supported in statement position",
		},
		{
			name: "nested_keyed_effects_are_not_hoisted",
			source: goPrintProgram + `
func marker(x int) int { fmt.Println(x); return x }
func main() { fmt.Println(([2]int{1: marker(1), 0: marker(2)})[0]) }
`,
			fingerprint: "bind a reordered array literal with nonconstant values before using it in an expression",
		},
		{
			name:        "computed_go_aggregate_requires_explicit_binding",
			source:      "package main\nfunc worker(xs []int) {}\nfunc main() { go worker([]int{1}) }\n",
			fingerprint: "computed go arguments currently require int or bool",
		},
		{
			name:        "go_in_loop_still_refused",
			source:      "package main\nfunc worker() {}\nfunc main() { for i := 0; i < 1; i++ { go worker(); continue } }\n",
			fingerprint: "go statement inside a loop body not yet supported",
		},
		{
			name: "multiple_communication_arms_with_default_need_go_policy",
			source: `package main
func main() {
	first := make(chan int, 1); second := make(chan int, 1)
	first <- 1; second <- 2
	select { case <-first: case <-second: default: }
}
`,
			fingerprint: "select with default and multiple communication arms requires Go's ready-arm selection policy",
		},
		{
			name:        "complex_default_select_break_refuses",
			source:      "package main\nfunc main() { for i := 0; i < 1; i++ { select { default: if i == 0 { i++; break } } } }\n",
			fingerprint: "break targeting a select with default is not yet supported",
		},
		{
			name: "complex_blocking_select_break_must_not_exit_enclosing_loop",
			source: goPrintProgram + `
func main() {
    ch := make(chan int, 2)
    ch <- 1
    ch <- 2
    close(ch)
    i := 0
    for i < 2 {
        i++
        select {
        case v := <-ch:
            fmt.Println(v)
            if v == 1 { fmt.Println(30); break } else { fmt.Println(88) }
            fmt.Println(80)
        }
        fmt.Println(10+i)
    }
    fmt.Println(99)
}
`,
			fingerprint: "complex break targeting a select is not yet supported",
		},
		{
			name: "computed_default_select_channel_requires_explicit_binding",
			source: `package main
func choice(c chan int) chan int { return c }
func main() { c := make(chan int, 1); select { case <-choice(c): default: } }
`,
			fingerprint: "select with default requires a named channel",
		},
		{
			name: "complex_switch_break_does_not_exit_the_outer_loop",
			source: goPrintProgram + `
func main() {
	for i := 0; i < 2; i++ {
		switch i {
		case 0:
			if i == 0 { fmt.Println(31); break } else { fmt.Println(88) }
			fmt.Println(90)
		default: fmt.Println(20)
		}
		fmt.Println(10+i)
	}
	fmt.Println(99)
}
`,
			fingerprint: "complex break targeting a switch is not yet supported",
		},
		{
			name: "labelled_switch_break_keeps_existing_refusal",
			source: goPrintProgram + `
func main() {
outer:
	for i := 0; i < 2; i++ {
		switch i { case 0: if i == 0 { break outer } }
	}
	fmt.Println(99)
}
`,
			fingerprint: "unsupported statement *ast.LabeledStmt",
		},
		{
			name: "str_switch_guard_break_keeps_existing_refusal",
			source: goPrintProgram + `
func word() string { return "x" }
func main() {
	switch word() {
	case "x":
		if true { break }
		fmt.Println(90)
	}
	fmt.Println(99)
}
`,
			fingerprint: "switch on string with break not yet supported (I5)",
		},
		{
			name: "switch_fallthrough_into_default_still_refuses",
			source: goPrintProgram + `
func main() {
	switch 1 {
	case 1: fmt.Println(7); fallthrough
	default: fmt.Println(8)
	}
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "switch_default_fallthrough_to_next_still_refuses",
			source: goPrintProgram + `
func main() {
	switch 0 {
	default: fmt.Println(7); fallthrough
	case 1: fmt.Println(8)
	}
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name:        "tagless_switch_fallthrough_still_refuses",
			source:      "package main\nfunc main() { switch { case true: fallthrough; default: } }\n",
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_keeps_source_arm_declarations_outside_profile",
			source: goPrintProgram + `
func main() {
    switch 1 {
    case 1: n:=7;fmt.Println(n);fallthrough
    case 2: fmt.Println(8)
    }
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_keeps_destination_arm_declarations_outside_profile",
			source: goPrintProgram + `
func main() {
    switch 1 {
    case 1: fmt.Println(7);fallthrough
    case 2: n:=8;fmt.Println(n)
    }
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_does_not_chain_edges",
			source: goPrintProgram + `
func main() {
    switch 1 {
    case 1: fmt.Println(7);fallthrough
    case 2: fmt.Println(8);fallthrough
    case 3: fmt.Println(9)
    }
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_does_not_approximate_guarded_early_break",
			source: goPrintProgram + `
func stop() bool {fmt.Println(7);return true}
func main() {
    switch 1 {
    case 1: if stop() {break};fallthrough
    case 2: fmt.Println(90)
    }
    fmt.Println(99)
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_does_not_approximate_destination_continue",
			source: goPrintProgram + `
func main() {
    for n:=0;n<2;n++ {
        switch n {
        case 0: fmt.Println(7);fallthrough
        case 1: continue
        }
        fmt.Println(90)
    }
    fmt.Println(99)
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_keeps_comma_labels_outside_profile",
			source: goPrintProgram + `
func main() {
    switch 1 {
    case 1,2: fmt.Println(7);fallthrough
    case 3: fmt.Println(8)
    }
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "simple_fallthrough_is_not_a_string_switch",
			source: goPrintProgram + `
func main() {
    switch "a" {
    case "a": fmt.Println(7);fallthrough
    case "b": fmt.Println(8)
    }
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "tagless_case_len_must_not_drop_or_hoist_its_effect",
			source: goPrintProgram + `
func dims() [3]int { fmt.Println(7); return [3]int{6,8,9} }
func main() {
    switch {
    case false: fmt.Println(90)
    case len(dims()) == 3: fmt.Println(30)
    }
}
`,
			fingerprint: "nonconstant array len in tagless switch case not yet supported",
		},
		{
			name:        "tagless_switch_initializer_does_not_admit_string_bindings",
			source:      "package main\nfunc main() { switch text := \"pear\"; { case text == \"pear\": } }\n",
			fingerprint: "switch with init statement not yet supported",
		},
		{
			name:        "if_initializer_does_not_admit_channel_receive",
			source:      "package main\nfunc main() { c:=make(chan int,1); c<-7; close(c); if n:=<-c; n==7 {} }\n",
			fingerprint: "if with init statement not yet supported",
		},
		{
			name:        "switch_initializer_does_not_approximate_complex_lvalue",
			source:      "package main\nfunc main() { a:=[1]int{9}; switch a[0]=7; a[0] {case 7:} }\n",
			fingerprint: "switch with init statement not yet supported",
		},
		{
			name:        "switch_initializer_does_not_admit_compound_assignment",
			source:      "package main\nfunc main() { n:=4; switch n+=3; n { case 7: } }\n",
			fingerprint: "switch with init statement not yet supported",
		},
		{
			name:        "initialized_switch_fallthrough_remains_positioned",
			source:      "package main\nfunc main() { switch n:=7; n { case 7: fallthrough; default: } }\n",
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "initialized_if_does_not_drop_effectful_len_from_condition",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(8); return [2]int{1,2} }
func main() { if n:=7; len(dims())==2 { fmt.Println(n) } }
`,
			fingerprint: "nonconstant array len in an if condition with init not yet supported",
		},
		{
			name: "initialized_switch_does_not_hoist_effectful_len_from_case",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(8); return [2]int{1,2} }
func main() { switch n:=2; n { case len(dims()): fmt.Println(7) } }
`,
			fingerprint: "nonconstant array len in a switch case with init not yet supported",
		},
		{
			name:        "bare_main_exit_does_not_skip_live_channel_rule",
			source:      "package main\nfunc main() { c:=make(chan int,1); close(c); return }\n",
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name:        "bare_main_exit_does_not_hide_a_label_target",
			source:      "package main\nfunc main() { goto reached; return; reached: }\n",
			fingerprint: "unsupported branch statement goto",
		},
		{
			name:        "main_flow_keeps_defer_outside_its_tail_proof",
			source:      "package main\nfunc cleanup() {}\nfunc main() { return; defer cleanup() }\n",
			fingerprint: "unsupported statement *ast.DeferStmt",
		},
		{
			name:        "main_flow_does_not_approximate_fallthrough",
			source:      "package main\nfunc main() { switch n:=7; n { case 0: return; case 7: fallthrough; default: } }\n",
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name:        "named_tuple_results_remain_explicitly_unsupported",
			source:      "package main\nfunc pair() (n int, ok bool) { n=7; ok=true; return }\nfunc main() { n,ok:=pair(); _,_=n,ok }\n",
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_three_results",
			source: goPrintProgram + `
func pair() (int,bool,int) {return 7,true,8}
func main(){n,b,m:=pair();fmt.Println(n);fmt.Println(b);fmt.Println(m)}
`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_non_int_numeric_width",
			source: goPrintProgram + `
func pair() (int64,bool) {return 7,true}
func main(){n,b:=pair();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_str_result",
			source: goPrintProgram + `
func pair() (string,bool) {return "pear",true}
func main(){n,b:=pair();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_channel_arg",
			source: goPrintProgram + `
func pair(ch chan int) (int,bool) {return <-ch,true}
func main(){c:=make(chan int,1);c<-7;close(c);n,b:=pair(c);fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_tuple_forward_from_complex_callee",
			source: goPrintProgram + `
func forward() (int,bool) {return func() (int,bool) {return 7,true}()}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "tuple forwarding in return is not yet supported",
		},
		{
			name: "refuse_dynamic_callee_in_forwarding",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func forward() (int,bool) {fn:=pair;return fn()}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multi-result function values not yet supported",
		},
		{
			name: "generic_symbol_even_without_generic_param_or_result",
			source: goPrintProgram + `
func pair[T int](n int) (int,bool) {return n,true}
func forward(n int) (int,bool) {return pair[int](n)}
func main(){n,b:=forward(7);fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_more_than_one_tuple_argument_expansion_in_return",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func sink(n int,b bool) (int,bool) {return n+1,b}
func forward() (int,bool) {return sink(sink(pair()))}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "tuple forwarding in call arguments not yet supported",
		},
		{
			name: "refuse_live_channel_before_forwarding",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func forward() (int,bool) {c:=make(chan int,1);close(c);return pair()}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "refuse_nested_effectful_array_len_in_forwarded_argument",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{1,2}}
func pair(n int) (int,bool) {return n,true}
func forward() (int,bool) {return pair(len(dims())+1)}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "nonconstant array len inside a tuple operand must be the whole scalar value",
		},
		{
			name: "refuse_dynamic_inner_call_in_tuple_argument_position",
			source: goPrintProgram + `
func other(n int,b bool) (int,bool) {return n+1,b}
func main(){n,b:=other(func() (int,bool) {return 7,true}());fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "tuple forwarding in call arguments not yet supported",
		},
		{
			name: "refuse_tuple_arguments_in_arbitrary_scalar_expression",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func other(n int,b bool) bool {return b&&n>0}
func main(){fmt.Println(false&&other(pair()))}
`,
			fingerprint: "multi-result calls require a direct two-scalar assignment",
		},
		{
			name: "refuse_tuple_arguments_to_variadic_tuple_callee",
			source: goPrintProgram + `
func pair() (int,int) {return 7,8}
func other(v ...int) (int,bool) {return v[0]+v[1],true}
func main(){n,b:=other(pair());fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name: "refuse_expanded_return_with_live_channel",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func sink(n int,b bool) (int,bool) {return n+1,b}
func forward() (int,bool) {ch:=make(chan int,1);close(ch);return sink(pair())}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "refuse_nested_effectful_array_len_in_expanded_arguments",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{1,2}}
func pair(n int) (int,bool) {return n,true}
func sink(n int,b bool) (int,bool) {return n+1,b}
func main(){n,b:=sink(pair(len(dims())+1));fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "nonconstant array len inside a tuple operand must be the whole scalar value",
		},
		{
			name: "refuse_function_value_dynamic_interop",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){fn:=pair;n,b:=fn();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multi-result function values not yet supported",
		},
		{
			name: "refuse_call_as_statement",
			source: goPrintProgram + `
func pair() (int,bool) {fmt.Println(7);return 8,true}
func main(){pair();fmt.Println(99)}
`,
			fingerprint: "multi-result calls require a direct two-scalar assignment",
		},
		{
			name: "refuse_field_target",
			source: goPrintProgram + `
type Box struct {Num int}
func pair() (int,bool) {return 7,true}
func main(){b:=Box{Num:8};ok:=false;b.Num,ok=pair();fmt.Println(b.Num);fmt.Println(ok)}
`,
			fingerprint: "parallel assignment targets must be plain int or bool names",
		},
		{
			name: "refuse_var_tuple_initializer",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){var n,b=pair();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "multi-result var initializers not yet supported",
		},
		{
			name: "refuse_complex_tuple_init_target",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){ a:=[1]int{9}; ok:=false; if a[0],ok=pair();ok {fmt.Println(a[0])} }
`,
			fingerprint: "if with init statement not yet supported",
		},
		{
			name: "refuse_scoped_receive_into_existing_binding",
			source: goPrintProgram + `
func main(){
    ch:=make(chan int,1);close(ch)
    n:=7
    {n=<-ch}
    fmt.Println(n)
}
`,
			fingerprint: "receive assignment to existing variables not yet supported",
		},
		{
			name: "comma_ok_assignment_to_existing_targets_remains_refused",
			source: goPrintProgram + `
func main(){
    ch:=make(chan int,1);close(ch)
    n:=7;ok:=true
    {n,ok=<-ch}
    fmt.Println(n);fmt.Println(ok)
}
`,
			fingerprint: "receive assignment to existing variables not yet supported",
		},
		{
			name: "refuse_double_channel_init",
			source: goPrintProgram + `
func main(){
    ch:=make(chan int,1);ch<-7;close(ch)
    if n,ok:=<-ch;ok {fmt.Println(n)}
}
`,
			fingerprint: "if with init statement not yet supported",
		},
		{
			name: "refuse_more_than_one_tuple_argument_expansion_in_init",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func other(n int,b bool) (int,bool) {return n+1,b}
func main(){ if n,b:=other(other(pair()));b {fmt.Println(n)} }
`,
			fingerprint: "tuple forwarding in call arguments not yet supported",
		},
		{
			name: "refuse_dynamic_callee_in_tuple_initializer",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){f:=pair;if n,ok:=f();ok {fmt.Println(n)}}
`,
			fingerprint: "multi-result function values not yet supported",
		},
		{
			name: "refuse_guard_break_with_its_own_tuple_init",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){
    switch 7 {
    case 7:
        if n,ok:=pair();ok {fmt.Println(n);break}
        fmt.Println(90)
    }
    fmt.Println(99)
}
`,
			fingerprint: "complex break targeting a switch is not yet supported",
		},
		{
			name: "refuse_fallthrough_even_with_tuple_initializer",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){
    switch n,ok:=pair();n {
    case 7:fmt.Println(ok);fallthrough
    default:fmt.Println(n)
    }
}
`,
			fingerprint: "unsupported branch statement fallthrough",
		},
		{
			name: "refuse_ignored_tuple_in_initializer",
			source: goPrintProgram + `
func pair() (int,bool) {fmt.Println(7);return 8,true}
func main(){if pair();true {fmt.Println(99)}}
`,
			fingerprint: "if with init statement not yet supported",
		},
		{
			name: "refuse_spawn_tuple_function",
			source: goPrintProgram + `
func pair() (int,bool) {return 7,true}
func main(){go pair();fmt.Println(8)}
`,
			fingerprint: "go of a multi-result function not yet supported",
		},
		{
			name: "refuse_live_channel_returning_tuple",
			source: goPrintProgram + `
func pair() (int,bool) {c:=make(chan int,1);close(c);return 7,true}
func main(){n,b:=pair();fmt.Println(n);fmt.Println(b)}
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "refuse_nested_effectful_tuple_operand",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{1,2}}
func pair() (int,bool) {return len(dims())+1,true}
func main(){n,b:=pair();fmt.Println(n);fmt.Println(b)}`,
			fingerprint: "nonconstant array len inside a tuple operand must be the whole scalar value",
		},
		{
			name: "refuse_unnamed_input_parameters",
			source: goPrintProgram + `
func pair(int) (int,bool) {return 7,true}
func main(){n,b:=pair(3);fmt.Println(n);fmt.Println(b)}`,
			fingerprint: "multiple results not yet supported",
		},
		{
			name:        "named_int_naked_return_does_not_skip_live_channel_guard",
			source:      "package main\nfunc value() (n int) { ch:=make(chan int,1); close(ch); n=7; return }\nfunc main() { _=value() }\n",
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "named_int_return_does_not_extend_ordered_len_to_division",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { return len(dims())/2 }
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a named int result must be the whole value",
		},
		{
			name: "unnamed_int_return_does_not_stage_array_len_division",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int {return len(dims())/2}
func main(){fmt.Println(value())}
`,
			fingerprint: "nonconstant array len in an unnamed int return requires supported ordered int arithmetic",
		},
		{
			name: "unnamed_int_return_remains_fail_closed_for_lazy_call_argument",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func choose(b bool) int {fmt.Println(b);return 9}
func value(take bool) int {return choose(take&&len(dims())==2)}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`,
			fingerprint: "nonconstant array len in an unnamed int return requires supported ordered int arithmetic",
		},
		{
			name: "unnamed_int_ordered_return_does_not_skip_live_channel_guard",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int {ch:=make(chan int,1);close(ch);return len(dims())+1}
func main(){fmt.Println(value())}
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "unnamed_int64_is_not_an_unnamed_go_int",
			source: goPrintProgram + `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int64 {return int64(len(dims())+1)}
func main(){fmt.Println(value())}
`,
			fingerprint: "unsupported result type",
		},
		{
			name: "named_int_assignment_remains_fail_closed_for_division",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { out = len(dims())/2; return }
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a signed int assignment requires supported ordered int arithmetic",
		},
		{
			name: "named_int_compound_assignment_does_not_use_plain_staging",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { out += len(dims())+1; return }
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a named int result must be the whole value",
		},
		{
			name: "parallel_assignment_does_not_use_plain_nested_len_staging",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) {
    ok:=false
    out,ok=len(dims())+1,true
    fmt.Println(ok)
    return
}
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a parallel assignment must be a whole right-hand expression",
		},
		{
			name: "named_int_assignment_does_not_hoist_lazy_call_argument",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func choose(b bool) int {fmt.Println(b);return 8}
func value(take bool) (out int) {out=choose(take&&len(dims())==2);return}
func main() { fmt.Println(value(false));fmt.Println(value(true)) }
`,
			fingerprint: "nonconstant array len in a signed int assignment requires supported ordered int arithmetic",
		},
		{
			name: "ordered_signed_int_assignment_does_not_skip_live_channel_return_guard",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) {ch:=make(chan int,1);close(ch);out=len(dims())+1;return}
func main() { fmt.Println(value()) }
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "named_int_return_does_not_hoist_lazy_call_argument",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func choose(b bool) int { fmt.Println(b);return 9 }
func value() (out int) { return choose(false&&len(dims())==2) }
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a named int result must be the whole value",
		},
		{
			name: "named_int_return_does_not_reorder_nested_effectful_call_argument",
			source: goPrintProgram + `
func stamp() int { fmt.Println(7); return 2 }
func dims(n int) [2]int { fmt.Println(n); return [2]int{3,4} }
func value() (out int) { return len(dims(stamp()))+1 }
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a named int result must be the whole value",
		},
		{
			name: "named_int_return_does_not_stage_owned_array_producer_argument",
			source: goPrintProgram + `
func dims(s string) [2]int { fmt.Println(s); return [2]int{3,4} }
func value() (out int) { return len(dims("pear"))+1 }
func main() { fmt.Println(value()) }
`,
			fingerprint: "nonconstant array len in a named int result must be the whole value",
		},
		{
			name:        "named_bool_naked_return_does_not_skip_live_channel_guard",
			source:      "package main\nfunc ready() (out bool) { ch:=make(chan int,1); close(ch); out=true; return }\nfunc main() { _=ready() }\n",
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "named_bool_return_does_not_drop_effectful_comparison_operand",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func ready() (out bool) { return len(dims())==2 }
func main() { fmt.Println(ready()) }
`,
			fingerprint: "nonconstant array len inside a named bool result is not yet supported",
		},
		{
			name:        "parallel_assignment_does_not_approximate_index_eval_order",
			source:      "package main\nfunc main() { arr := [2]int{8,9}; i := 0; i,arr[i] = 1,7; _,_ = i,arr[0] }\n",
			fingerprint: "parallel assignment targets must be plain int or bool names",
		},
		{
			name:        "parallel_assignment_field_target_remains_explicitly_unsupported",
			source:      "package main\ntype Box struct { Value int }\nfunc main() { box := Box{Value:8}; i := 3; i,box.Value = 7,i; _,_ = i,box.Value }\n",
			fingerprint: "parallel assignment targets must be plain int or bool names",
		},
		{
			name:        "parallel_assignment_does_not_admit_array_moves",
			source:      "package main\nfunc main() { a := [1]int{1}; b := [1]int{2}; a,b = b,a; _,_ = a[0],b[0] }\n",
			fingerprint: "parallel assignment currently requires int or bool targets",
		},
		{
			name:        "parallel_assignment_does_not_skip_unsupported_blank_value",
			source:      "package main\nfunc main() { _,n := \"text\",7; _ = n }\n",
			fingerprint: "parallel assignment currently requires int or bool right-hand values",
		},
		{
			name: "zero_named_record_does_not_infer_owned_string_fields",
			source: goPrintProgram + `
type Record struct { Label string; Count int }
func main() { var value Record; fmt.Println(value.Label); fmt.Println(value.Count) }
`,
			fingerprint: "var without value of this type not yet supported",
		},
		{
			name: "zero_named_record_does_not_widen_nested_layout",
			source: goPrintProgram + `
type Mark struct { Count int }
type Record struct { Live bool; Mark Mark }
func main() { var value Record; fmt.Println(value.Live); fmt.Println(value.Mark.Count) }
`,
			fingerprint: "var without value of this type not yet supported",
		},
		{
			name: "zero_named_record_does_not_handle_group_declarations",
			source: goPrintProgram + `
type Mark struct { Count int }
func main() { var (value Mark); fmt.Println(value.Count) }
`,
			fingerprint: "var without value of this type not yet supported",
		},
		{
			name: "zero_named_record_does_not_handle_anonymous_records",
			source: goPrintProgram + `
func main() { var value struct { Count int }; fmt.Println(value.Count) }
`,
			fingerprint: "var without value of this type not yet supported",
		},
		{
			name:        "parallel_assignment_does_not_change_map_comma_ok_results",
			source:      "package main\nfunc main() { m := make(map[int]int); v,ok := m[1]; _,_ = v,ok }\n",
			fingerprint: "multiple assignment not yet supported",
		},
		{
			name: "map_comma_ok_rejects_an_aliased_receiver",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["key"] = 0
    alias := m
    v,ok := m["key"]
    fmt.Println(v);fmt.Println(ok);fmt.Println(alias["key"])
}
`,
			fingerprint: "non-escaping local make(map[string]int)",
		},
		{
			name: "map_comma_ok_rejects_a_rebound_local",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["key"] = 0
    m = make(map[string]int)
    v,ok := m["key"]
    fmt.Println(v);fmt.Println(ok)
}
`,
			fingerprint: "non-escaping local make(map[string]int)",
		},
		{
			name: "map_comma_ok_does_not_lower_computed_keys",
			source: goPrintProgram + `
func key() string { fmt.Println(88); return "item" }
func main() {
    m := make(map[string]int)
    m["item"] = 0
    v,ok := m[key()]
    fmt.Println(v);fmt.Println(ok)
}
`,
			fingerprint: "plain literal keys",
		},
		{
			name: "map_comma_ok_does_not_change_capacity_argument_evaluation",
			source: goPrintProgram + `
func hint() int { fmt.Println(88); return 2 }
func main() {
    m := make(map[string]int, hint())
    m["item"] = 0
    v,ok := m["item"]
    fmt.Println(v);fmt.Println(ok)
}
`,
			fingerprint: "non-escaping local make(map[string]int)",
		},
		{
			name: "map_comma_ok_does_not_retype_computed_slot_writes",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    xs := []int{2,4}
    m["item"] = len(xs)
    v,ok := m["item"]
    fmt.Println(v);fmt.Println(ok)
}
`,
			fingerprint: "non-escaping local make(map[string]int)",
		},
		{
			name: "map_comma_ok_does_not_mix_existing_targets",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["item"] = 7
    v := 0
    v,ok := m["item"]
    fmt.Println(v);fmt.Println(ok)
}
`,
			fingerprint: "map comma-ok lookup currently requires fresh int/bool targets",
		},
		{
			name: "map_comma_ok_is_not_an_existing_assignment",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["item"] = 7
    v := 0
    ok := false
    v,ok = m["item"]
    fmt.Println(v);fmt.Println(ok)
}
`,
			fingerprint: "ordinary short declaration",
		},
		{
			name: "map_comma_ok_does_not_shadow_a_non_scalar_owner",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["item"] = 7
    v := "outer"
    { v,ok := m["item"]; fmt.Println(v);fmt.Println(ok) }
    fmt.Println(v)
}
`,
			fingerprint: "fresh int/bool targets or blanks without non-scalar shadowing",
		},
		{
			name: "map_comma_ok_does_not_expand_selection_initializers",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["item"] = 7
    if v,ok := m["item"]; ok { fmt.Println(v) }
}
`,
			fingerprint: "if with init statement not yet supported",
		},
		{
			name: "map_comma_ok_does_not_accept_a_captured_receiver",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["item"] = 7
    v,ok := m["item"]
    fmt.Println(v);fmt.Println(ok)
    report := func() { fmt.Println(m["item"]) }
    report()
}
`,
			fingerprint: "non-escaping local make(map[string]int)",
		},
		{
			name: "map_comma_ok_keeps_unprepared_owner_shadow_rejected",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["item"] = 7
    v,ok := m["item"]
    fmt.Println(v);fmt.Println(ok)
    { m := 9; fmt.Println(m) }
    fmt.Println(m["item"])
}
`,
			fingerprint: "non-escaping local make(map[string]int)",
		},
		{
			name: "map_literal_refuses_calculated_keys_instead_of_dropping_effects",
			source: goPrintProgram + `
func key() string { fmt.Println(88); return "key" }
func main() {
    m := map[string]int{key(): 7}
    fmt.Println(m["key"])
}
`,
			fingerprint: "local map literal keys currently require unescaped quoted string literals",
		},
		{
			name: "map_literal_refuses_calculated_integer_values",
			source: goPrintProgram + `
func marker() int { fmt.Println(88); return 7 }
func main() {
    m := map[string]int{"key": marker()}
    fmt.Println(m["key"])
}
`,
			fingerprint: "local map literal values currently require signed decimal integer literals",
		},
		{
			name: "map_literal_refuses_escaped_keys_outside_the_plain_string_profile",
			source: goPrintProgram + `
func main() {
    m := map[string]int{"\x6bey": 7}
    fmt.Println(m["key"])
}
`,
			fingerprint: "local map literal keys currently require unescaped quoted string literals",
		},
		{
			name: "map_literal_does_not_admit_aliases",
			source: goPrintProgram + `
func main() {
    m := map[string]int{"key": 7}
    other := m
    fmt.Println(other["key"])
}
`,
			fingerprint: "map literal requires a fresh, non-escaping local",
		},
		{
			name: "map_literal_cannot_rebind_the_owner",
			source: goPrintProgram + `
func main() {
    m := map[string]int{"key": 7}
    m = make(map[string]int)
    fmt.Println(m["key"])
}
`,
			fingerprint: "map literal requires a fresh, non-escaping local",
		},
		{
			name: "map_literal_does_not_replace_an_existing_map",
			source: goPrintProgram + `
func main() {
    m := make(map[string]int)
    m["key"] = 6
    m = map[string]int{"key": 7}
    fmt.Println(m["key"])
}
`,
			fingerprint: "composite literal of *types.Map not yet supported",
		},
		{
			name: "map_literal_does_not_introduce_a_map_return_abi",
			source: goPrintProgram + `
func fresh() map[string]int { return map[string]int{"key": 7} }
func main() { fmt.Println(fresh()["key"]) }
`,
			fingerprint: "composite literal of *types.Map not yet supported",
		},
		{
			name: "map_literal_keeps_other_map_layouts_refused",
			source: goPrintProgram + `
func main() {
    m := map[int]int{1: 7}
    fmt.Println(m[1])
}
`,
			fingerprint: "composite literal of *types.Map not yet supported",
		},
		{
			name: "map_literal_keeps_nested_initialization_refused",
			source: goPrintProgram + `
func main() {
    if true { m := map[string]int{"key": 7}; fmt.Println(m["key"]) }
}
`,
			fingerprint: "declared directly in the function body",
		},
		{
			name: "map_literal_keeps_var_initialization_refused",
			source: goPrintProgram + `
func main() {
    var m = map[string]int{"key": 7}
    fmt.Println(m["key"])
}
`,
			fingerprint: "composite literal of *types.Map not yet supported",
		},
		{
			name: "value_method_does_not_enable_pointer_receivers",
			source: goPrintProgram + `
type Score struct { Count int }
func (value *Score) total() int { return value.Count }
func main(){v:=Score{Count:7};fmt.Println(v.total())}
`,
			fingerprint: "methods not yet supported except read-only value methods",
		},
		{
			name: "value_method_does_not_take_ownership_through_a_pointer",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) total() int { return value.Count }
func main(){v:=Score{Count:7};fmt.Println((&v).total())}
`,
			fingerprint: "value method calls require a direct nonescaping local record",
		},
		{
			name: "value_method_does_not_admit_record_copies_or_parameters",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) total() int { return value.Count }
func main(){v:=Score{Count:7}; w:=v;fmt.Println(w.total());fmt.Println(v.Count)}
`,
			fingerprint: "value method calls require a direct nonescaping local record",
		},
		{
			name: "value_method_keeps_mutable_receiver_bodies_outside_profile",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) bump() int { value.Count++;return value.Count }
func main(){v:=Score{Count:7};fmt.Println(v.bump());fmt.Println(v.Count)}
`,
			fingerprint: "methods not yet supported except read-only value methods",
		},
		{
			name: "value_method_does_not_pass_owning_fields",
			source: goPrintProgram + `
type Score struct { Count int; Label string }
func (value Score) total() int { return value.Count }
func main(){v:=Score{Count:7,Label:"score"};fmt.Println(v.total())}
`,
			fingerprint: "methods not yet supported except read-only value methods",
		},
		{
			name: "value_method_is_not_a_method_value",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) total() int { return value.Count }
func main(){v:=Score{Count:7};f:=v.total;fmt.Println(f())}
`,
			fingerprint: "method values and expressions not yet supported",
		},
		{
			name: "value_method_is_not_a_method_expression",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) total() int { return value.Count }
func main(){v:=Score{Count:7};fmt.Println(Score.total(v))}
`,
			fingerprint: "value method calls require a direct nonescaping local record",
		},
		{
			name: "value_method_does_not_repeat_a_computed_receiver",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) total() int { return value.Count }
func fresh() Score {fmt.Println(88);return Score{Count:7}}
func main(){fmt.Println(fresh().total())}
`,
			fingerprint: "value method calls require a direct nonescaping local record",
		},
		{
			name: "value_method_does_not_hoist_argument_effects",
			source: goPrintProgram + `
type Score struct { Count int }
func (value Score) total(n int) int { return value.Count+n }
func mark() int { fmt.Println(88);return 2 }
func main(){v:=Score{Count:7};fmt.Println(v.total(mark()))}
`,
			fingerprint: "value method arguments currently require side-effect-free int/bool expressions",
		},
		{
			name: "value_method_does_not_admit_promoted_dispatch",
			source: goPrintProgram + `
type Score struct { Count int }
type Wrapper struct { Score }
func (value Score) total() int { return value.Count }
func main(){v:=Wrapper{Score:Score{Count:7}};fmt.Println(v.total())}
`,
			fingerprint: "value method calls require a direct nonescaping local record",
		},
		{
			name: "parallel_assignment_does_not_hoist_array_len_within_rhs",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(8); return [2]int{1,2} }
func main() { n,q := len(dims())+1,6; fmt.Println(n); fmt.Println(q) }
`,
			fingerprint: "nonconstant array len in a parallel assignment must be a whole right-hand expression",
		},
		{
			name:        "integer_range_typed_bound_does_not_silently_widen",
			source:      "package main\nfunc main() { var n int32 = 2; for range n {} }\n",
			fingerprint: "integer range bound currently requires int",
		},
		{
			name:        "integer_range_assignment_destination_must_be_native_int",
			source:      "package main\nfunc main() { var i uint8; for i = range 2 {}; _ = i }\n",
			fingerprint: "integer range iteration variable currently requires int",
		},
		{
			name:        "integer_range_does_not_approximate_field_lvalue",
			source:      "package main\ntype Box struct { Value int }\nfunc main() { b := Box{Value: 9}; for b.Value = range 2 {}; _ = b }\n",
			fingerprint: "integer range assignment target must be a plain int name",
		},
		{
			name: "integer_range_nested_effectful_array_len_refuses_instead_of_hoisting",
			source: goPrintProgram + `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func main() { for i := range len(dims())+1 { fmt.Println(i) } }
`,
			fingerprint: "nonconstant array len in an integer range must be the entire bound and use int or bool elements",
		},
		{
			name: "range_with_growth_and_possible_backing_write_refuses",
			source: goPrintProgram + `
func main() {
	xs := []int{1, 2}
	for i, v := range xs {
		if i == 0 { xs = append(xs, 3); xs[1] = 8 }
		fmt.Println(v)
	}
}
`,
			fingerprint: "slice range cannot preserve shared backing after growth or reassignment with possible element writes",
		},
		{
			name: "range_over_computed_slice_that_may_be_alias_refuses",
			source: goPrintProgram + `
func alias(xs []int) []int { return xs }
func main() { xs := []int{1, 2}; for _, v := range alias(xs) { fmt.Println(v) } }
`,
			fingerprint: "bind this computed slice before ranging; its backing cannot be captured here",
		},
		{
			name: "direct_make_range_does_not_admit_unknown_sign",
			source: `package main
func bound(n int) int { return n }
func main() { for range make([]int, bound(2)) {} }
`,
			fingerprint: "bind this computed slice before ranging; its backing cannot be captured here",
		},
		{
			name: "direct_make_range_does_not_hide_array_len_effects",
			source: goPrintProgram + `
func dimensions() [2]int { fmt.Println(7); return [2]int{1, 2} }
func main() { for range make([]int, len(dimensions())) {} }
`,
			fingerprint: "bind this computed slice before ranging; its backing cannot be captured here",
		},
		{
			name: "direct_make_range_keeps_aliased_len_operand_refused",
			source: goPrintProgram + `
func alias(xs []int) []int { return xs }
func main() {
	xs := []int{1, 2}
	for range make([]int, len(alias(xs))) {}
	fmt.Println(len(xs))
}
`,
			fingerprint: "bind this computed slice before ranging; its backing cannot be captured here",
		},
		{
			name: "computed_go_string_does_not_expand_capture_profile",
			source: goPrintProgram + `
func label() string { fmt.Println(6); return "immutable" }
func worker(text string, done chan bool) { fmt.Println(text); done <- true }
func main() {
	done := make(chan bool)
	go worker(label(), done)
	ok := <-done
	fmt.Println(ok)
}
`,
			fingerprint: "computed go arguments currently require int or bool; bind the argument explicitly",
		},
		{
			name: "channel_range_non_scalar_payload_is_not_admitted",
			source: `package main
func main() { ch := make(chan string); close(ch); for range ch {} }
`,
			fingerprint: "channel range currently requires a receiving int or bool channel",
		},
		{
			name: "channel_range_factory_does_not_transfer_channel_ownership",
			source: `package main
func source() chan int {
	ch := make(chan int)
	close(ch)
	return ch
}
func main() { for range source() {} }
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "computed_channel_range_requires_unchanged_channel_return",
			source: `package main
func source(ch, other chan int) chan int { ch = other; return ch }
func main() {
	ch := make(chan int); other := make(chan int)
	close(ch); close(other)
	for range source(ch, other) {}
}
`,
			fingerprint: "computed channel range requires a direct call returning an unchanged caller-owned channel parameter",
		},
		{
			name: "computed_channel_range_cannot_rebind_aliased_owner",
			source: `package main
func identity(ch chan int) chan int { return ch }
func main() {
	ch := make(chan int, 1); other := make(chan int)
	ch <- 1; close(ch); close(other)
	borrow := ch
	for range identity(borrow) { ch = other }
}
`,
			fingerprint: "computed channel range cannot reassign channels in the loop body",
		},
		{
			name: "computed_channel_range_cannot_use_selector",
			source: `package main
type Holder struct { C chan int }
func main() {
	ch := make(chan int); close(ch)
	holder := Holder{C: ch}
	for range holder.C {}
}
`,
			fingerprint: "channel range requires a named channel or a supported direct call",
		},
		{
			name: "computed_channel_range_does_not_follow_two_wrappers",
			source: `package main
func source(ch chan int) chan int { return ch }
func forward(ch chan int) chan int { return source(ch) }
func wrap(ch chan int) chan int { return forward(ch) }
func main() {
	ch := make(chan int); close(ch)
	for range wrap(ch) {}
}
`,
			fingerprint: "computed channel range requires a direct call returning an unchanged caller-owned channel parameter",
		},
		{
			name: "computed_channel_range_rejects_rebind_before_forwarding",
			source: `package main
func source(ch chan int) chan int { return ch }
func wrap(ch, other chan int) chan int { ch = other; return source(ch) }
func main() {
	ch := make(chan int); other := make(chan int)
	close(ch); close(other)
	for range wrap(ch, other) {}
}
`,
			fingerprint: "computed channel range requires a direct call returning an unchanged caller-owned channel parameter",
		},
		{
			name: "computed_channel_range_rejects_rebind_in_forwarded_function",
			source: `package main
func source(ch chan int) chan int { alias := ch; ch = alias; return ch }
func wrap(ch chan int) chan int { return source(ch) }
func main() {
	ch := make(chan int); close(ch)
	for range wrap(ch) {}
}
`,
			fingerprint: "computed channel range requires a direct call returning an unchanged caller-owned channel parameter",
		},
		{
			name: "computed_channel_range_forward_is_single_argument",
			source: `package main
func source(ch, other chan int) chan int { return ch }
func wrap(ch, other chan int) chan int { return source(ch, other) }
func main() {
	ch := make(chan int); other := make(chan int)
	close(ch); close(other)
	for range wrap(ch, other) {}
}
`,
			fingerprint: "computed channel range requires a direct call returning an unchanged caller-owned channel parameter",
		},
		{
			name: "computed_channel_range_no_factory_transfer_through_wrapper",
			source: `package main
func factory() chan int { ch := make(chan int); close(ch); return ch }
func wrap() chan int { return factory() }
func main() { for range wrap() {} }
`,
			fingerprint: "return with live goroutines/channels not yet supported",
		},
		{
			name: "reassignment_cannot_redirect_owned_channel_cleanup",
			source: `package main
func main() {
	ch := make(chan int, 1); other := make(chan int)
	ch <- 1; close(ch); close(other)
	for range ch { ch = other }
}
`,
			fingerprint: "channel range cannot reassign its operand in the loop body",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeSemanticInput(t, dir, "main.go", tc.source)
			goOracle(t, dir, path) // Make sure this is legal Go, not go/types rejecting it for us.
			_, err := gosla.Transpile(path)
			var refuse *gosla.Refusal
			if !errors.As(err, &refuse) || !refuse.Pos.IsValid() || !strings.Contains(refuse.Msg, tc.fingerprint) {
				t.Errorf("wanted a positioned refusal containing %q; got %v", tc.fingerprint, err)
			}
			target := filepath.Join(dir, "main.sla")
			if rc := runMain([]string{"emit", path, "-o", target}); rc != 1 {
				t.Errorf("gosla emit exit = %d; want 1", rc)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Errorf("failed translation left an output at %s: stat error %v", target, err)
			}
		})
	}
}
