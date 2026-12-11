package main

import (
	"path/filepath"
	"testing"
)

func TestScalarTupleResultOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "int_bool_order_and_reused_storage", program: `
func stamp(n int) int { fmt.Println(n);return n }
func pair(n int) (int,bool) { return stamp(n+1),stamp(n+2)>0 }
func main() {
    n:=6
    ok:=false
    n,ok=pair(n)
    fmt.Println(n)
    fmt.Println(ok)
    n,more:=pair(n+3)
    fmt.Println(n)
    fmt.Println(more)
}
`, want: "7\n8\n7\ntrue\n11\n12\n11\ntrue\n"},
		{name: "bool_int_blank_and_mixed_width", program: `
func observe(b bool) bool {fmt.Println(b);return b}
func stamp(n int) int {fmt.Println(n);return n}
func pair(n int) (bool,int) { return observe(n>0),stamp(n-8589934597) }
func main() {
    prev:=7
    seen,_:=pair(0)
    fmt.Println(seen)
    seen,prev=pair(prev)
    fmt.Println(seen)
    fmt.Println(prev)
}
`, want: "false\n-8589934597\nfalse\ntrue\n-8589934590\ntrue\n-8589934590\n"},
		{name: "repeated_store_keeps_last_element", program: `
func stamp(n int) int {fmt.Println(n);return n}
func pair(n int) (int,int) { return stamp(n),stamp(n+1) }
func main(){n:=7;n,n=pair(n);fmt.Println(n)}
`, want: "7\n8\n8\n"},
		{name: "signed_argument_return_and_existing_slot", program: `
func pair(n int) (int,bool) { return (n-6)/2,n>0 }
func main() {
    xs:=[]int{8}
    n:=len(xs)
    ok:=false
    n,ok=pair(n)
    fmt.Println(n)
    fmt.Println(ok)
    other,which:=pair((len(xs)-6)/2)
    fmt.Println(other)
    fmt.Println(which)
}
`, want: "-2\ntrue\n-4\nfalse\n"},
		{name: "arguments_staged_before_outputs_in_order", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims() [2]int {fmt.Println(8);return [2]int{1,2}}
func pair(a,b int) (int,bool) { return stamp(a+b),stamp(b)>0 }
func main(){n,ok:=pair(stamp(7),len(dims()));fmt.Println(n);fmt.Println(ok)}
`, want: "7\n8\n9\n2\n9\ntrue\n"},
		{name: "whole_effectful_return_operand_staged", program: `
func dims() [2]int {fmt.Println(7);return [2]int{1,2}}
func observe(b bool) bool {fmt.Println(b);return b}
func pair() (int,bool) { return len(dims()),observe(true) }
func main(){n,ok:=pair();fmt.Println(n);fmt.Println(ok)}
`, want: "7\ntrue\n2\ntrue\n"},
		{name: "ordinary_short_circuit_in_return", program: `
func stamp(n int) int {fmt.Println(n);return n}
func probe() bool {fmt.Println(90);return true}
func pair() (int,bool) { return stamp(7),false&&probe() }
func main(){n,ok:=pair();fmt.Println(n);fmt.Println(ok)}
`, want: "7\n7\nfalse\n"},
		{name: "conditional_tuple_returns_and_shadowed_destination", program: `
func mark(n int) int {fmt.Println(n);return n}
func pair(n int) (int,bool) {
    switch key:=mark(n); key { case 7:return 8,true;default:return -2,false }
}
func main(){
    n:=7
    if n>0 { n,ok:=pair(n);fmt.Println(n);fmt.Println(ok) }
    fmt.Println(n)
    n,ok:=pair(0)
    fmt.Println(n)
    fmt.Println(ok)
}
`, want: "7\n8\ntrue\n7\n0\n-2\nfalse\n"},
		{name: "existing_named_result_as_tuple_destination", program: `
func pair() (int,bool) { return -7,true }
func choose() (out int) {
    out,ok:=pair()
    if ok {return}
    return 90
}
func main(){fmt.Println(choose())}
`, want: "-7\n"},
		{name: "receive_comma_ok_path_and_tuple_in_same_source", program: `
func pair() (int,bool) { return 7,true }
func main() {
    ch:=make(chan int,1)
    ch<-8
    close(ch)
    n,ok:=<-ch
    fmt.Println(n)
    fmt.Println(ok)
    n,ok=pair()
    fmt.Println(n)
    fmt.Println(ok)
}
`, want: "8\ntrue\n7\ntrue\n"},
		{name: "discard_both_tuple_values_not_effects", program: `
func pair() (int,bool) {fmt.Println(7);return 8,true}
func main(){_,_=pair();fmt.Println(99)}
`, want: "7\n99\n"},
		{name: "direct_recursion_uses_typed_immediate_assignment", program: `
func pair(n int) (int,bool) {
    if n==0{return 0,false}
    depth,toggle:=pair(n-1)
    return depth+1,!toggle
}
func main(){n,b:=pair(3);fmt.Println(n);fmt.Println(b)}
`, want: "3\ntrue\n"},
		{name: "bool_bool_and_ignored_parameter_evaluates_argument", program: `
func stamp(n int) int { fmt.Println(n);return n }
func pair(_ int,b bool) (bool,bool) {return b,!b}
func main(){
    a,b:=pair(stamp(7),true)
    fmt.Println(a)
    fmt.Println(b)
    a,b=pair(stamp(8),false)
    fmt.Println(a)
    fmt.Println(b)
}`, want: "7\ntrue\nfalse\n8\nfalse\ntrue\n"},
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
