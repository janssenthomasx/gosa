package main

import (
	"path/filepath"
	"testing"
)

func TestScalarTupleArgumentsOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "two_argument_and_body_effects_before_the_outer_call", program: `
func stamp(n int) int {fmt.Println(n);return n}
func observe(b bool) bool {fmt.Println(b);return b}
func pair(n int,b bool) (int,bool) {return stamp(n+1),observe(b)}
func sink(n int,b bool) (int,bool) {fmt.Println(40);return stamp(n+1),!b}
func main(){n,b:=sink(pair(stamp(7),observe(false)));fmt.Println(n);fmt.Println(b)}
`, want: "7\nfalse\n8\nfalse\n40\n9\n9\ntrue\n"},
		{name: "bool_int_order_and_wide_signed_scalar_reassignment", program: `
func pair(n int) (bool,int) {fmt.Println(n);return n>0,n-8589934597}
func sink(b bool,n int) (bool,int) {fmt.Println(b);fmt.Println(n);return !b,n-1}
func main(){n:=7;b:=true;b,n=sink(pair(n));fmt.Println(b);fmt.Println(n)}
`, want: "7\ntrue\n-8589934590\nfalse\n-8589934591\n"},
		{name: "no_inner_args_and_repeated_and_blank_stores", program: `
func stamp(n int) int {fmt.Println(n);return n}
func pair() (int,int) {return stamp(7),stamp(8)}
func sink(a,b int) (int,int) {return stamp(a+10),stamp(b+10)}
func main(){n:=0;n,n=sink(pair());fmt.Println(n);_,_=sink(pair());fmt.Println(99)}
`, want: "7\n8\n17\n18\n18\n7\n8\n17\n18\n99\n"},
		{name: "forwarded_result_with_parenthesized_calls_and_array_length", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims() [2]int {fmt.Println(8);return [2]int{1,2}}
func pair(a,b int) (int,bool) {return stamp(a+b),b>1}
func sink(n int,b bool) (int,bool) {return stamp(n+1),b}
func forward() (int,bool) {return (sink)((pair)(stamp(7),len(dims())))}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`, want: "7\n8\n9\n10\n10\ntrue\n"},
		{name: "lexical_if_and_lazy_else_if_with_short_circuit", program: `
func stamp(n int) int {fmt.Println(n);return n}
func probe() bool {fmt.Println(90);return true}
func pair(n int,b bool) (int,bool) {fmt.Println(n+10);return n,b}
func sink(n int,b bool) (int,bool) {fmt.Println(n+20);return n+1,b}
func main(){
    n:=4
    if n,b:=sink(pair(stamp(n+3),false&&probe()));b {
        fmt.Println(91)
    } else if n,b:=sink(pair(stamp(n+1),true||probe()));b {
        fmt.Println(n)
    }
    fmt.Println(n)
    if true {fmt.Println(99)} else if n,b:=sink(pair(stamp(92),true));b {fmt.Println(n)}
}
`, want: "7\n17\n27\n9\n19\n29\n10\n4\n99\n"},
		{name: "switch_init_before_tag_and_case_labels", program: `
func stamp(n int) int {fmt.Println(n);return n}
func pair(n int) (int,bool) {return stamp(n),true}
func sink(n int,b bool) (int,bool) {return stamp(n+1),b}
func main(){
    switch n,b:=sink(pair(stamp(7)));stamp(n+1) {
    default:fmt.Println(90)
    case stamp(1),stamp(9):fmt.Println(b)
    case stamp(11):fmt.Println(91)
    }
    fmt.Println(99)
}
`, want: "7\n7\n8\n9\n1\n9\ntrue\n99\n"},
		{name: "arguments_match_formals_not_outer_result_shape", program: `
func mark(b bool) bool {fmt.Println(b);return b}
func pair() (bool,bool) {return mark(true),mark(false)}
func sink(_ bool,b bool) (int,int) {
    if b {return 10,11}
    fmt.Println(7);return 8,9
}
func main(){n,m:=sink(pair());fmt.Println(n);fmt.Println(m)}
`, want: "true\nfalse\n7\n8\n9\n"},
		{name: "done_channel_scope_can_precede_expanded_forwarding", program: `
func pair(n int) (int,bool) {fmt.Println(n);return n,true}
func sink(n int,b bool) (int,bool) {return n+1,b}
func forward() (int,bool) {
    {ch:=make(chan int,1);close(ch);fmt.Println(7)}
    return sink(pair(8))
}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`, want: "7\n8\n9\ntrue\n"},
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
