package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestIntegerRangeOracle(t *testing.T) {
	cases := []struct{ name, program, want, once string }{
		{name: "assign_existing_variable_without_reusing_it_as_counter", program: `
func count(n int) int { fmt.Println(n+70); return n }
func main() {
    limit := 4
    i := 44
    s := 0
    for i = range count(limit) {
        limit = 0
        if i == 1 { continue }
        s += i
        i += 10
    }
    fmt.Println(s)
    fmt.Println(i)
    for range count(-1) { fmt.Println(90) }
    fmt.Println(99)
}
`, want: "74\n5\n13\n69\n99\n"},
		{name: "definition_shadows_only_after_evaluating_outer_limit", program: `
func count(n int) int { fmt.Println(n+70); return n }
func main() {
    n := 3
    for n := range count(n) {
        fmt.Println(n)
        n += 10
        fmt.Println(n)
    }
    fmt.Println(n)
}
`, want: "73\n0\n10\n1\n11\n2\n12\n3\n"},
		{name: "assignment_to_bound_and_zero_trips", program: `
func main() {
    n := 3
    for n = range n { fmt.Println(n) }
    fmt.Println(n)
    for n = range 0 { fmt.Println(90) }
    fmt.Println(n)
}
`, want: "0\n1\n2\n2\n2\n"},
		{name: "blank_and_omitted_binders_keep_evaluation_on_zero_and_negative", program: `
func count(n int) int { fmt.Println(10+n); return n }
func main() {
    i := 0
    for _ = range count(4) { i++; if i == 2 { break } }
    for range count(0) { fmt.Println(95) }
    for _ = range count(-1) { fmt.Println(96) }
    fmt.Println(i)
}
`, want: "14\n10\n9\n2\n"},
		{name: "nested_targets_and_generated_name_does_not_shadow_user", program: `
func main() {
    __t1 := 99
    for i := range 3 {
        for j := range 3 {
            if j == 0 { continue }
            if i == 1 { break }
            fmt.Println(i*10+j)
        }
        if i == 1 { continue }
        fmt.Println(i+30)
    }
    fmt.Println(__t1)
}
`, want: "1\n2\n30\n21\n22\n32\n99\n"},
		{name: "unconditional_break_and_continue_have_no_dead_counter_tail", program: `
func main() {
    for i := range 3 { fmt.Println(i+10); break }
    for i := range 3 { fmt.Println(i+20); continue }
    fmt.Println(99)
}
`, want: "10\n20\n21\n22\n99\n"},
		{name: "left_to_right_operands_evaluated_once", program: `
func mark(x int) int { fmt.Println(x); return x }
func main() { for i := range mark(8)-mark(6) { fmt.Println(i) } }
`, want: "8\n6\n0\n1\n"},
		{name: "constant_integer_expression_folds", program: `
func main() {
    const shift = 2
    for i := range 1<<shift { fmt.Println(i) }
}
`, want: "0\n1\n2\n3\n"},
		{name: "whole_array_length_preserves_only_required_evaluation", program: `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func main() {
    for i := range len(dims()) { fmt.Println(i+20) }
    first := 1
    for i := range len([2]int{first,2}) { fmt.Println(i+30) }
    fmt.Println(99)
}
`, want: "7\n20\n21\n30\n31\n99\n", once: "= dims();"},
		{name: "slice_length_is_stable_even_after_append", program: `
func main() {
    xs := []int{1,2,3}
    for i := range len(xs) {
        xs = append(xs, 4)
        fmt.Println(i)
    }
    fmt.Println(len(xs))
}
`, want: "0\n1\n2\n6\n"},
		{name: "signed_go_int_operands_before_subtraction_and_division", program: `
func bound(n int) int { fmt.Println(n); return n }
func main() {
    xs := []int{2}
    n := len(xs)
    for range (len(xs)-6)/2 { fmt.Println(90); break }
    for range (n-6)/2 { fmt.Println(91); break }
    for range bound((len(xs)-6)/2) { fmt.Println(92); break }
    fmt.Println(99)
}
`, want: "-2\n99\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, fixture expects %q", got, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			if tc.once != "" && strings.Count(sla, tc.once) != 1 {
				t.Errorf("want one evaluation of %q in SLA:\n%s", tc.once, sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
