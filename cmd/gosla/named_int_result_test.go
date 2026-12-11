package main

import (
	"path/filepath"
	"testing"
)

func TestNamedIntResultOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "zero_before_first_write_and_each_invocation", program: `
func value(flag bool) (out int) {
    fmt.Println(out)
    if flag { out=7 }
    return
}
func main() { fmt.Println(value(true)); fmt.Println(value(false)) }
`, want: "0\n7\n0\n0\n"},
		{name: "named_assignment_two_naked_paths", program: `
func value(flag bool) (out int) {
    if flag { out=7; return }
    out=9
    return
}
func main() { fmt.Println(value(true)); fmt.Println(value(false)) }
`, want: "7\n9\n"},
		{name: "explicit_return_ignores_named_slot_value", program: `
func stamp(n int) int { fmt.Println(n); return n }
func value() (out int) {
    out=9
    return stamp(out+2)
}
func main() { fmt.Println(value()) }
`, want: "11\n11\n"},
		{name: "nested_shadow_explicit_or_outside_naked_return", program: `
func stamp(n int) int { fmt.Println(n); return n }
func value(which int) (out int) {
    out=7
    if out:=stamp(8); which==0 { return out }
    return
}
func main() { fmt.Println(value(0)); fmt.Println(value(1)) }
`, want: "8\n8\n8\n7\n"},
		{name: "mixed_declaration_reuses_named_result", program: `
func stamp(n int) int { fmt.Println(n); return n }
func value() (out int) {
    out, ok := stamp(out+7), stamp(out+8)>0
    fmt.Println(ok)
    return
}
func main() { fmt.Println(value()) }
`, want: "7\n8\ntrue\n7\n"},
		{name: "named_result_does_not_use_reserved_temp_name", program: `
func value(n int) (__t1 int) {
    __t2:=7
    __t1=n+__t2
    return
}
func main() { fmt.Println(value(2)) }
`, want: "9\n"},
		{name: "blank_named_result_naked_and_explicit", program: `
func observe(n int) int { fmt.Println(n); return n }
func blank(flag bool) (_ int) {
    if flag { return observe(9) }
    _=observe(7)
    return
}
func main() { fmt.Println(blank(false)); fmt.Println(blank(true)) }
`, want: "7\n0\n9\n9\n"},
		{name: "recursive_named_result_uses_fresh_zero", program: `
func sum(n int) (out int) {
    if n==0 { return }
    out=sum(n-1)+n
    return
}
func main() { fmt.Println(sum(3));fmt.Println(sum(0)) }
`, want: "6\n0\n"},
		{name: "named_assignment_signed_len_arithmetic", program: `
func value() (out int) {
    xs:=[]int{4}
    out=(len(xs)-6)/2
    return
}
func main(){fmt.Println(value())}
`, want: "-2\n"},
		{name: "explicit_named_return_signed_len_arithmetic", program: `
func value() (out int) {
    xs:=[]int{4}
    return (len(xs)-6)/2
}
func main(){fmt.Println(value())}
`, want: "-2\n"},
		{name: "compound_assignment_to_named_result", program: `
func value() (out int) {
    xs:=[]int{4}
    out+= (len(xs)-6)/2
    out++
    return
}
func main(){fmt.Println(value())}
`, want: "-1\n"},
		{name: "explicit_named_result_keeps_array_len_operand", program: `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { return len(dims()) }
func main(){fmt.Println(value())}
`, want: "7\n2\n"},
		{name: "naked_return_after_direct_array_len_assignment", program: `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { out=len(dims()); return }
func main(){fmt.Println(value())}
`, want: "7\n2\n"},
		{name: "both_paths_terminal_initialized_if", program: `
func mark(n int) int { fmt.Println(n); return n }
func value(n int) (out int) {
    if key:=mark(n); key==0 { out=7; return } else { return key+8 }
}
func main(){fmt.Println(value(0));fmt.Println(value(1))}
`, want: "0\n7\n1\n9\n"},
		{name: "named_result_in_both_switch_arms", program: `
func mark(n int) int { fmt.Println(n); return n }
func value(n int) (out int) {
    switch key:=mark(n); key {
    case 0: out=7; return
    default: return key+8
    }
}
func main(){fmt.Println(value(0));fmt.Println(value(1))}
`, want: "0\n7\n1\n9\n"},
		{name: "named_result_return_after_continue", program: `
func value() (out int) {
    for i:=0;i<2;i++ {
        if i==0 { continue }
        out+=i
        return
    }
    return
}
func main(){fmt.Println(value())}
`, want: "1\n"},
		{name: "prior_explicit_named_bool_and_string_unchanged", program: `
func truth() (ready bool) { return true }
func word() (label string) { return "pear" }
func main(){fmt.Println(truth());fmt.Println(word())}
`, want: "true\npear\n"},
		{name: "named_context_does_not_leak_to_main_or_other_functions", program: `
func first() (n int) { n=7; return }
func main() {
    fmt.Println(first())
    other()
    fmt.Println(plain())
    if plain()==9 { return }
    fmt.Println(90)
}
func other() { if true { fmt.Println(8); return }; fmt.Println(90) }
func plain() int { return 9 }
`, want: "7\n8\n9\n"},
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
