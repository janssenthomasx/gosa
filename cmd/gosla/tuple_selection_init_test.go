package main

import (
	"path/filepath"
	"testing"
)

func TestTupleSelectionInitOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "if_tuple_lexical_shadow_both_arms", program: `
func pair(n int, flag bool) (int,bool) {fmt.Println(n);return n,flag}
func one(n int, flag bool) int {
    if n,ok:=pair(n+3,flag); ok {fmt.Println(n+10)} else {fmt.Println(n+20)}
    return n
}
func main(){fmt.Println(one(4,true));fmt.Println(one(5,false))}
`, want: "7\n17\n4\n8\n28\n5\n"},
		{name: "else_if_tuple_runs_only_when_reached", program: `
func pair(n int) (int,bool) {fmt.Println(n);return n,true}
func main(){
    if true {fmt.Println(7)} else if n,ok:=pair(90);ok {fmt.Println(n)}
    if false {fmt.Println(91)} else if n,ok:=pair(8);ok {fmt.Println(n+10)}
}
`, want: "7\n8\n18\n"},
		{name: "next_else_if_sees_prior_tuple_initializer_scope", program: `
func pair(n int, flag bool) (int,bool) {fmt.Println(n);return n,flag}
func main(){
    n:=4
    if n,ok:=pair(n+3,false);ok {fmt.Println(90)} else if n,ok:=pair(n+1,true);ok {fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n8\n8\n4\n"},
		{name: "tuple_assignment_reuses_signed_existing_bindings", program: `
func pair(n int) (int,bool) { return (n-6)/2,n>0 }
func main(){
    xs:=[]int{1}
    n:=len(xs)
    ok:=false
    if n,ok=pair(n); ok && n<0 {fmt.Println(n)}
    fmt.Println(n)
    fmt.Println(ok)
}
`, want: "-2\n-2\ntrue\n"},
		{name: "argument_result_condition_effect_order", program: `
func mark(n int) int {fmt.Println(n);return n}
func check(b bool) bool {fmt.Println(40);return b}
func pair(n int) (int,bool) {return mark(n+1),mark(n+2)>0}
func main(){if n,ok:=pair(mark(7));check(ok) {fmt.Println(n)}; fmt.Println(99)}
`, want: "7\n8\n9\n40\n8\n99\n"},
		{name: "blank_and_repeated_tuple_targets", program: `
func pair(n int) (int,int) {fmt.Println(n);return n,n+1}
func main() {
    target:=0
    if target,target=pair(7);target==8 {fmt.Println(target)}
    if n,_:=pair(9);n==9 {fmt.Println(n+10)}
    if _,_=pair(10);true {fmt.Println(99)}
    fmt.Println(target)
}
`, want: "7\n8\n9\n19\n10\n99\n8\n"},
		{name: "if_tuple_continue_preserves_for_post", program: `
func pair(i int) (int,bool) {fmt.Println(i+70);return i,i==0}
func main(){
    for i:=0;i<3;i++ {
        if n,skip:=pair(i);skip {continue} else {fmt.Println(n+7)}
    }
    fmt.Println(99)
}
`, want: "70\n71\n8\n72\n9\n99\n"},
		{name: "tuple_if_main_bare_return", program: `
func pair() (int,bool) {fmt.Println(7);return 8,true}
func main(){if n,ok:=pair();ok {fmt.Println(n);return}; fmt.Println(90)}
`, want: "7\n8\n"},
		{name: "switch_tuple_initializer_before_tag_and_labels", program: `
func mark(n int) int {fmt.Println(n);return n}
func pair(n int) (int,bool) {return mark(n+1),mark(n+2)>0}
func main(){
    switch n,ok:=pair(mark(7));mark(n+1) {
    default:fmt.Println(90)
    case mark(1),mark(9):fmt.Println(ok)
    case mark(11):fmt.Println(91)
    }
    fmt.Println(99)
}
`, want: "7\n8\n9\n9\n1\n9\ntrue\n99\n"},
		{name: "tagless_switch_tuple_initializer_preserves_guarded_break", program: `
func pair(n int) (int,bool) {fmt.Println(n);return n,n>=7}
func main(){
    for i:=0;i<2;i++ {
        switch n,ok:=pair(i+7); {
        default: fmt.Println(90)
        case ok:
            if n==7 { break }
            fmt.Println(n+10)
        }
        fmt.Println(i+20)
    }
}
`, want: "7\n20\n8\n18\n21\n"},
		{name: "switch_tuple_initializer_str_tag_control", program: `
func pair(n int) (int,bool) {fmt.Println(n);return n,true}
func word() string {fmt.Println(8);return "pear"}
func main(){
    switch n,ok:=pair(7);word() {
    case "pear":fmt.Println(n);fmt.Println(ok)
    default:fmt.Println(90)
    }
}
`, want: "7\n8\n7\ntrue\n"},
		{name: "switch_initializer_tuple_updates_outer_values", program: `
func pair(n int) (int,bool) {fmt.Println(n);return -n,true}
func main(){
    n:=7
    ok:=false
    switch n,ok=pair(n); n {case -7:fmt.Println(n);fmt.Println(ok)}
    fmt.Println(n)
}
`, want: "7\n-7\ntrue\n-7\n"},
		{name: "control_scalar_initializers_unchanged", program: `
func mark(n int) int {fmt.Println(n);return n}
func main(){
   if n:=mark(7); n==7 {fmt.Println(n)}
   switch n:=mark(8); n {case 8:fmt.Println(n)}
}
`, want: "7\n7\n8\n8\n"},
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
