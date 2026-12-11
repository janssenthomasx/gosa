package main

import (
	"path/filepath"
	"testing"
)

func TestParallelAssignmentOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "swap_mixed_short_declaration_and_blank_effects", program: `
func note(n int) int { fmt.Println(n); return n }
func main() {
    a := 7
    b := 8
    a,b = b,a
    fmt.Println(a)
    fmt.Println(b)
    a,c := note(3), note(4)
    _,c = note(5), note(c+2)
    fmt.Println(a)
    fmt.Println(c)
}
`, want: "8\n7\n3\n4\n5\n6\n3\n6\n"},
		{name: "repeated_target_reads_old_value_and_last_store_wins", program: `
func note(n int) int { fmt.Println(n); return n }
func main() {
    a := 4
    a,a = note(a+1), note(a+2)
    fmt.Println(a)
}
`, want: "5\n6\n6\n"},
		{name: "mixed_short_declaration_reuses_parameter_and_short_circuits", program: `
func flag(n int) bool { fmt.Println(n); return true }
func note(n int) int { fmt.Println(n); return n }
func run(a int) int {
    a,b,_ := note(a+1), false && flag(90), flag(6)
    fmt.Println(b)
    a,b = note(a+1), true || flag(91)
    fmt.Println(b)
    return a
}
func main() { fmt.Println(run(7)) }
`, want: "8\n6\nfalse\n9\ntrue\n9\n"},
		{name: "shadow_is_distinct_from_outer_variable_read_during_stage", program: `
func note(n int) int { fmt.Println(n); return n }
func main() {
    x := 4
    {
        x,y := note(x+3), note(x+4)
        fmt.Println(x)
        fmt.Println(y)
        x,y = note(y+2), note(x+2)
        fmt.Println(x)
        fmt.Println(y)
    }
    fmt.Println(x)
}
`, want: "7\n8\n7\n8\n10\n9\n10\n9\n4\n"},
		{name: "bool_swap_and_reserved_temp_names", program: `
func main() {
    __t1 := 91
    left,right := true,false
    left,right = right,left
    fmt.Println(left)
    fmt.Println(right)
    fmt.Println(__t1)
}
`, want: "false\ntrue\n91\n"},
		{name: "blanks_evaluate_calls_but_do_not_move_live_scalar_names", program: `
func note(n int) int { fmt.Println(n); return n }
func main() {
    _,_ = note(7),note(8)
    keep := true
    _,n := (keep),note(9)
    fmt.Println(keep)
    fmt.Println(n)
}
`, want: "7\n8\n9\ntrue\n9\n"},
		{name: "signed_target_even_if_first_inferred_from_slice_length", program: `
func main() {
    xs := []int{1,2}
    n := len(xs)
    a := 0
    n,a = -2,n
    fmt.Println(n)
    fmt.Println(a)
    m := len(xs)
    m,b := -3,m
    fmt.Println(m)
    fmt.Println(b)
}
`, want: "-2\n2\n-3\n2\n"},
		{name: "signed_rhs_operands_in_arithmetic_and_comparison", program: `
func observe(n int) int { fmt.Println(n); return n }
func main() {
    xs := []int{5}
    n := len(xs)
    a := 9
    b := false
    a,b = observe((n-6)/2), (len(xs)-6)/2 < 0
    fmt.Println(a)
    fmt.Println(b)
}
`, want: "-2\n-2\ntrue\n"},
		{name: "array_length_operand_evaluates_at_its_rhs_position_even_for_blank", program: `
func dims() [2]int { fmt.Println(8); return [2]int{1,2} }
func note(n int) int { fmt.Println(n); return n }
func main() {
    _,n,k := note(7),len(dims()),note(9)
    fmt.Println(n)
    fmt.Println(k)
    _,k = len(dims()),note(10)
    fmt.Println(k)
}
`, want: "7\n8\n9\n2\n9\n8\n10\n10\n"},
		{name: "for_init_and_parallel_post_after_continue", program: `
func main() {
    for i,j := 0,10; i<3; i,j = i+1,j+i {
        if i == 1 { continue }
        fmt.Println(i)
        fmt.Println(j)
    }
    fmt.Println(99)
}
`, want: "0\n10\n2\n11\n99\n"},
		{name: "signed_countdown_initialization_for_a_parallel_target", program: `
func main() {
    xs := []int{3}
    k := 7
    for i := (len(xs)-6)/2; i>=0; i-- {
        i,k = i,1
        fmt.Println(i)
        if k==1 { break }
    }
    fmt.Println(k)
}
`, want: "7\n"},
		{name: "constants_use_go_assignment_types", program: `
func main() {
    n := 0
    v := false
    n,v = 'A', 1<<3 > 2
    fmt.Println(n)
    fmt.Println(v)
}
`, want: "65\ntrue\n"},
		{name: "existing_receive_path_can_feed_parallel_assignment", program: `
func main() {
    ch := make(chan int,1)
    ch <- 8
    close(ch)
    n,ok := <-ch
    fmt.Println(n)
    fmt.Println(ok)
    n,ok = -2,!ok
    fmt.Println(n)
    fmt.Println(ok)
}
`, want: "8\ntrue\n-2\nfalse\n"},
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
