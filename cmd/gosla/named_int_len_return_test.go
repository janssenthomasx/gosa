package main

import (
	"path/filepath"
	"testing"
)

func TestOrderedNamedIntLenReturnOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_effectful_array_len_plus_one", program: `func dims() [2]int { fmt.Println(7); return [2]int{3,4} }
func value() (out int) { return len(dims())+1 }
func main(){fmt.Println(value())}
`, want: "7\n3\n"},
		{name: "both_scalar_and_array_calls_keep_source_order", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims(n int) [2]int {fmt.Println(n);return [2]int{3,4}}
func value() (out int) {return stamp(7)+len(dims(8))*stamp(9)-len(dims(10))}
func main(){fmt.Println(value())}
`, want: "7\n8\n9\n10\n23\n"},
		{name: "array_call_before_right_scalar_call", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims(n int) [2]int {fmt.Println(n);return [2]int{3,4}}
func value() (out int) {return len(dims(7))+stamp(8)}
func main(){fmt.Println(value())}
`, want: "7\n8\n10\n"},
		{name: "two_lengths_of_distinct_scalar_array_types", program: `
func first() [3]bool {fmt.Println(7);return [3]bool{false,true,false}}
func second() [2]int {fmt.Println(8);return [2]int{3,4}}
func value() (out int) {return len(first())-len(second())}
func main(){fmt.Println(value())}
`, want: "7\n8\n1\n"},
		{name: "negative_signed_result_with_parentheses_and_local_input", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value(n int) (out int) {return -(len(dims())*2)+n}
func main(){fmt.Println(value(3))}
`, want: "7\n-1\n"},
		{name: "prelude_stays_inside_selected_return_branch", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value(take bool) (out int) {
    if take {return 1+len(dims())}
    return 8
}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`, want: "8\n7\n3\n"},
		{name: "control_whole_effectful_length_unchanged", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() (out int) {return len(dims())}
func main(){fmt.Println(value())}
`, want: "7\n2\n"},
		{name: "control_true_constant_array_length_still_folds", program: `
func value(i int) (out int) {var rows [1][2]int;return len(rows[i])+1}
func main(){fmt.Println(value(0))}
`, want: "3\n"},
		{name: "control_ordinary_signed_slice_arithmetic_unchanged", program: `
func value() (out int) {xs:=[]int{9};return (len(xs)-6)/2}
func main(){fmt.Println(value())}
`, want: "-2\n"},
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
