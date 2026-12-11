package main

import (
	"path/filepath"
	"testing"
)

func TestOrderedConstantIntAssignmentOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_direct_constant_name_local", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
const base=90
func main(){n:=base;n=len(dims())+1;fmt.Println(n)}`, want: "7\n3\n"},
		{name: "typed_var_initialized_from_checked_int_const_orders_rhs", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims(n int) [2]int {fmt.Println(n);return [2]int{3,4}}
const base int=20
func main(){var n int=base;n=n+stamp(7)*len(dims(8))-stamp(9);fmt.Println(n)}
`, want: "7\n8\n9\n25\n"},
		{name: "inferred_var_from_negative_int_const", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
const base int=-7
func main(){var n=base;n=n-len(dims());fmt.Println(n)}
`, want: "7\n-9\n"},
		{name: "same_name_constants_and_locals_resolve_by_go_object", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
const base=40
func main(){
    n:=base
    {const base=7;n:=base;n=n+len(dims());fmt.Println(n)}
    n=n+len(dims());fmt.Println(n)
}
`, want: "7\n9\n7\n42\n"},
		{name: "resolved_value_of_constant_declaration_inside_selected_branch", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
const base=6*7
func value(take bool) int {n:=base;if take {n=n-len(dims())};return n}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`, want: "42\n7\n40\n"},
		{name: "representable_upper_bound_retains_signed_arithmetic", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
const base int=9223372036854775807
func main(){n:=base;n=n+len(dims());fmt.Println(n)}
`, want: "7\n-9223372036854775807\n"},
		{name: "control_prior_signed_literal_marker_unchanged", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){n:=-7;n=n-len(dims());fmt.Println(n)}
`, want: "7\n-9\n"},
		{name: "control_whole_length_assignment_keeps_original_lowering", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
const base=90
func main(){n:=base;n=len(dims());fmt.Println(n)}
`, want: "7\n2\n"},
		{name: "control_prior_comma_ok_shadow_unchanged", program: `
func main(){ok:=true;{ch:=make(chan int,1);close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)};fmt.Println(ok)}
`, want: "0\nfalse\ntrue\n"},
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
