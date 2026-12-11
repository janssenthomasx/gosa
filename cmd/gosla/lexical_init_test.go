package main

import (
	"path/filepath"
	"testing"
)

func TestLexicalInitializerOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "if_nested_shadow", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    n := 4
    if n := mark(n+3); n==1 { fmt.Println(90) } else if n := mark(n+1); n==8 { fmt.Println(n) } else { fmt.Println(91) }
    fmt.Println(n)
}
`, want: "7\n8\n8\n4\n"},
		{name: "if_else_if_laziness", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    if true { fmt.Println(7) } else if n := mark(90); n==90 { fmt.Println(91) }
    if false { fmt.Println(92) } else if n := mark(8); n==8 { fmt.Println(n+10) } else { fmt.Println(93) }
    fmt.Println(99)
}
`, want: "7\n8\n18\n99\n"},
		{name: "if_signed_existing_assignment", program: `
func main() {
    xs := []int{1}
    n := len(xs)
    if n = (n-6)/2; n<0 { fmt.Println(n) } else { fmt.Println(90) }
    fmt.Println(n)
}
`, want: "-2\n-2\n"},
		{name: "if_multi_simple_assignment", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    x := 2
    if x,ok := mark(x+2), mark(x+4)>0; ok { fmt.Println(x) }
    fmt.Println(x)
}
`, want: "4\n6\n4\n2\n"},
		{name: "if_effect_before_cond_and_short_circuit", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    if mark(7); false && mark(90)>0 { fmt.Println(91) } else { fmt.Println(8) }
    if fmt.Println(9); false || mark(10)>0 { fmt.Println(11) }
}
`, want: "7\n8\n9\n10\n11\n"},
		{name: "if_loop_continue_and_return", program: `
func mark(n int) int { fmt.Println(n); return n }
func choose(i int) int {
    if a := mark(i+20); a==21 { return a }
    return i
}
func main() {
    for i:=0;i<3;i++ {
        if v:=mark(i+7); v==7 { continue }
        fmt.Println(choose(i))
    }
    fmt.Println(99)
}
`, want: "7\n8\n21\n21\n9\n22\n2\n99\n"},
		{name: "if_terminal_both_return", program: `
func mark(n int) int { fmt.Println(n); return n }
func choose(n int) int {
    if copied:=mark(n+5); copied==7 { return copied } else { return copied+10 }
}
func main() { fmt.Println(choose(2)); fmt.Println(choose(3)) }
`, want: "7\n7\n8\n18\n"},
		{name: "if_plain_int_with_signed_condition", program: `
func main() {
    xs := []int{5}
    if a:=7; (len(xs)-6)/2<0 { fmt.Println(a) } else { fmt.Println(90) }
}
`, want: "7\n"},
		{name: "if_scoped_existing_select", program: `
func main() {
    ch:=make(chan int,1)
    ch<-7
    close(ch)
    if enabled:=true; enabled {
       select { case v:=<-ch: fmt.Println(v); default: fmt.Println(90) }
    }
    fmt.Println(99)
}
`, want: "7\n99\n"},
		{name: "switch_scalar_shadow", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    n := 4
    switch n:=mark(n+3); n { case 7: n++;fmt.Println(n); default: fmt.Println(90) }
    fmt.Println(n)
}
`, want: "7\n8\n4\n"},
		{name: "switch_label_effect_and_default_position", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    switch n:=mark(7); mark(n+1) {
    default: fmt.Println(90)
    case mark(1),mark(8): fmt.Println(20)
    case mark(9): fmt.Println(30)
    }
    fmt.Println(99)
}
`, want: "7\n8\n1\n8\n20\n99\n"},
		{name: "switch_tagless_guard_break", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    for i:=0;i<2;i++ {
        switch n:=mark(i+7); {
        default: fmt.Println(88)
        case n>=7:
            if n==7 { break }
            fmt.Println(n+10)
        }
        fmt.Println(i+20)
    }
}
`, want: "7\n20\n8\n18\n21\n"},
		{name: "switch_tag_array_len_after_init", program: `
func dims() [3]int { fmt.Println(9); return [3]int{1,2,3} }
func main() {
    switch fmt.Println(7); len(dims()) { default:fmt.Println(90); case 3:fmt.Println(30) }
}
`, want: "7\n9\n30\n"},
		{name: "switch_incdec_signed_tag", program: `
func main() {
    xs:=[]int{8}
    n:=len(xs)
    switch n--; (len(xs)-6)/2 {
    case -2: fmt.Println(n)
    default: fmt.Println(90)
    }
    fmt.Println(n)
}
`, want: "0\n0\n"},
		{name: "switch_terminal_both_return", program: `
func mark(n int) int { fmt.Println(n); return n }
func choose(n int) int {
    switch copied:=mark(n+5); copied { case 7: return copied; default: return copied+10 }
}
func main() { fmt.Println(choose(2)); fmt.Println(choose(3)) }
`, want: "7\n7\n8\n18\n"},
		{name: "switch_native_string_tag_scalar_init", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    label:="pear"
    switch seen:=mark(7); label { case "pear":fmt.Println(seen); default:fmt.Println(90) }
}
`, want: "7\n7\n"},
		{name: "switch_str_tag_scalar_init", program: `
func mark(n int) int { fmt.Println(n); return n }
func word() string { fmt.Println(8); return "pear" }
func main() {
    switch seen:=mark(7); word() { case "pear":fmt.Println(seen); default:fmt.Println(90) }
}
`, want: "7\n8\n7\n"},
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
