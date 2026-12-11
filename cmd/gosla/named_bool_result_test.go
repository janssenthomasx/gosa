package main

import (
	"path/filepath"
	"testing"
)

func TestNamedBoolResultOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "zero_and_per_call_reinitialization", program: `
func ready(flag bool) (out bool) {
    fmt.Println(out)
    if flag { out=true }
    return
}
func main(){fmt.Println(ready(true));fmt.Println(ready(false))}
`, want: "false\ntrue\nfalse\nfalse\n"},
		{name: "switch_with_naked_and_explicit_arms", program: `
func stamp(n int) int { fmt.Println(n);return n }
func ready(n int) (out bool) {
    switch key:=stamp(n); key {
    case 0: out=true;return
    default: return key>1
    }
}
func main(){fmt.Println(ready(0));fmt.Println(ready(1));fmt.Println(ready(2))}
`, want: "0\ntrue\n1\nfalse\n2\ntrue\n"},
		{name: "lexical_shadow_in_initialized_if", program: `
func observe(b bool) bool { fmt.Println(b);return b }
func ready(n int) (out bool) {
    out=false
    if out:=observe(true); n==0 { return out }
    return
}
func main(){fmt.Println(ready(0));fmt.Println(ready(1))}
`, want: "true\ntrue\ntrue\nfalse\n"},
		{name: "parallel_short_declaration_reuses_slot", program: `
func observe(b bool) bool { fmt.Println(b);return b }
func mark(n int) int { fmt.Println(n);return n }
func ready() (out bool) {
    out,n:=observe(!out),mark(7)
    fmt.Println(n)
    return
}
func main(){fmt.Println(ready())}
`, want: "true\n7\n7\ntrue\n"},
		{name: "blank_named_bool_bare_and_explicit", program: `
func log(b bool) bool { fmt.Println(b);return b }
func ready(which bool) (_ bool) {
    if which { return log(true) }
    _=log(true)
    return
}
func main(){fmt.Println(ready(false));fmt.Println(ready(true))}
`, want: "true\nfalse\ntrue\ntrue\n"},
		{name: "explicit_return_keeps_short_circuit_and_overrides_slot", program: `
func observe(b bool) bool { fmt.Println(b);return b }
func probe() bool { fmt.Println(90);return true }
func ready(which bool) (out bool) {
    out=observe(which)
    if which { return false && probe() }
    return true || probe()
}
func main(){fmt.Println(ready(true));fmt.Println(ready(false))}
`, want: "true\nfalse\nfalse\ntrue\n"},
		{name: "signed_arithmetic_in_assignment_to_named_bool", program: `
func ready() (out bool) {
    xs:=[]int{1}
    n:=len(xs)
    out=(n-6)/2<0
    return
}
func main(){fmt.Println(ready())}
`, want: "true\n"},
		{name: "signed_arithmetic_in_explicit_named_bool_return", program: `
func ready() (out bool) {
    xs:=[]int{1}
    return (len(xs)-6)/2<0
}
func main(){fmt.Println(ready())}
`, want: "true\n"},
		{name: "recursive_bool_result_each_frame_zero", program: `
func ready(n int) (out bool) {
    if n==0 { return }
    out=!ready(n-1)
    return
}
func main(){fmt.Println(ready(3));fmt.Println(ready(0))}
`, want: "true\nfalse\n"},
		{name: "bool_result_shadows_predeclared_true", program: `
const yes=true
func ready() (true bool) {
    fmt.Println(true)
    true=yes
    return
}
func main(){fmt.Println(ready())}
`, want: "false\ntrue\n"},
		{name: "bound_effectful_length_keeps_order", program: `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func ready() (out bool) {
    n:=len(dims())
    out=n==2
    return
}
func main(){fmt.Println(ready())}
`, want: "7\ntrue\n"},
		{name: "bool_result_context_does_not_leak", program: `
func ready() (ok bool) { ok=true;return }
func main(){
    fmt.Println(ready())
    fmt.Println(next())
    helper()
    if ready() { return }
    fmt.Println(90)
}
func next() (phase int) { phase=7;return }
func helper(){if true {fmt.Println(8);return};fmt.Println(90)}
`, want: "true\n7\n8\n"},
		{name: "control_prior_int_and_str_paths", program: `
func seven() (value int) {value=7;return}
func word() (label string) {return "pear"}
func plain() bool {return true}
func main(){fmt.Println(seven());fmt.Println(word());fmt.Println(plain())}
`, want: "7\npear\ntrue\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, fixture expects %q", got, tc.want)
			}
			emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
