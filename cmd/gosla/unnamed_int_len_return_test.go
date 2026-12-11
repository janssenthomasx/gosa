package main

import (
	"path/filepath"
	"testing"
)

func TestOrderedUnnamedIntLenReturnOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_unnamed_int_effectful_length", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int {return len(dims())+1}
func main(){fmt.Println(value())}
`, want: "7\n3\n"},
		{name: "whole_unnamed_int_length_evaluates_producer", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int {return len(dims())}
func main(){fmt.Println(value())}
`, want: "7\n2\n"},
		{name: "left_scalar_then_array_then_right_scalar", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims(n int) [2]int {fmt.Println(n);return [2]int{3,4}}
func value() int {return stamp(7)+len(dims(8))*stamp(9)}
func main(){fmt.Println(value())}
`, want: "7\n8\n9\n25\n"},
		{name: "array_producer_not_run_in_unselected_return_branch", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value(take bool) int {
    if take {return 1+len(dims())}
    return 8
}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`, want: "8\n7\n3\n"},
		{name: "two_array_length_operands_evaluate_in_order", program: `
func first() [3]bool {fmt.Println(7);return [3]bool{false,true,false}}
func second() [2]int {fmt.Println(8);return [2]int{3,4}}
func value() int {return len(first())-len(second())}
func main(){fmt.Println(value())}
`, want: "7\n8\n1\n"},
		{name: "control_existing_named_int_return_staging", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() (out int) {return len(dims())+1}
func main(){fmt.Println(value())}
`, want: "7\n3\n"},
		{name: "control_statically_unreached_and_constant_length_keep_original_lowering", program: `
func dims() [2]int {fmt.Println(90);return [2]int{3,4}}
func choose(b bool) int {fmt.Println(b);return 8}
func value() int {return choose(false&&len(dims())==2)+len([2]int{3,4})}
func main(){fmt.Println(value())}
`, want: "false\n10\n"},
		{name: "control_distinct_bool_and_tuple_signatures", program: `
func dims() [2]int {fmt.Println(90);return [2]int{3,4}}
func ready() bool {return false&&len(dims())==2}
func pair() (int,bool) {return 7,true}
func main(){fmt.Println(ready());n,b:=pair();fmt.Println(n);fmt.Println(b)}
`, want: "false\n7\ntrue\n"},
		{name: "control_explicit_stage_in_unnamed_int_function", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value() int {n:=len(dims());return n+1}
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
