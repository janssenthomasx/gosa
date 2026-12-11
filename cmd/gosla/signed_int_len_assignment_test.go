package main

import (
	"path/filepath"
	"testing"
)

func TestOrderedSignedIntLenAssignmentOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_named_result_assignment_then_naked_return", program: `
func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { out = len(dims())+1; return }
func main() { fmt.Println(value()) }
`, want: "7\n3\n"},
		{name: "named_target_reads_old_value_and_orders_rhs_calls", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims(n int) [2]int {fmt.Println(n);return [2]int{3,4}}
func value() (out int) {out=20;out=out+stamp(7)*len(dims(8))-stamp(9);return}
func main(){fmt.Println(value())}
`, want: "7\n8\n9\n25\n"},
		{name: "prepared_ordinary_local_keeps_other_binding", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){n,ok:=90,true;n=n-len(dims());fmt.Println(n);fmt.Println(ok)}
`, want: "7\n88\ntrue\n"},
		{name: "prepared_local_from_slice_length_stores_negative_int", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){xs:=[]int{4};n,ok:=len(xs),true;n=n-len(dims());fmt.Println(n);fmt.Println(ok)}
`, want: "7\n-1\ntrue\n"},
		{name: "prepared_lexical_shadow_does_not_update_named_outer", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() (out int) {
    out=90
    if out:=7;out==7 {out=out+len(dims());fmt.Println(out)}
    return
}
func main(){fmt.Println(value())}
`, want: "7\n9\n90\n"},
		{name: "assignment_prelude_is_not_run_on_unselected_branch", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value(take bool) (out int) {
    out=90
    if take {out=len(dims())+1}
    return
}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`, want: "90\n7\n3\n"},
		{name: "control_whole_named_result_assignment_unchanged", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() (out int) {out=len(dims());return}
func main(){fmt.Println(value())}
`, want: "7\n2\n"},
		{name: "control_plain_local_and_named_scalar_arithmetic_unchanged", program: `
func value() (out int) {xs:=[]int{4};out=(len(xs)-6)/2;return}
func main(){n:=7;n=n+1;fmt.Println(n);fmt.Println(value())}
`, want: "8\n-2\n"},
		{name: "control_existing_unnamed_return_staging_unchanged", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int {return len(dims())+1}
func main(){fmt.Println(value())}
`, want: "7\n3\n"},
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
