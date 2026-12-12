package main

import (
	"path/filepath"
	"testing"
)

func TestSimpleIntegerSwitchFallthroughOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_c04_two_label_arms", program: `
func main() { switch 1 { case 1: fmt.Println(7); fallthrough; case 2: fmt.Println(8) }; fmt.Println(99) }
`, want: "7\n8\n99\n"},
		{name: "next_label_is_not_evaluated_again_or_on_fallthrough", program: `
func note(n int) int {fmt.Println(n);return n}
func run(n int) {
    switch note(n) {
    default: fmt.Println(9)
    case note(1):
        fmt.Println(7)
        fallthrough
    case note(2):
        fmt.Println(8)
    }
    fmt.Println(99)
}
func main(){run(1);run(2);run(3)}
`, want: "1\n1\n7\n8\n99\n2\n1\n2\n8\n99\n3\n1\n2\n9\n99\n"},
		{name: "two_arms_update_the_preexisting_scalar_once", program: `
func main() {
    n:=1
    switch n {
    case 1:
        n=7
        fallthrough
    case 2:
        n+=2
        fmt.Println(n)
    }
    fmt.Println(n)
}
`, want: "9\n9\n"},
		{name: "trailing_target_break_does_not_exit_outer_for", program: `
func main() {
    total:=0
    for i:=0;i<3;i++ {
        switch i {
        case 0:
            total+=10
            fallthrough
        case 1:
            total+=3
            break
        default:
            total++
        }
        fmt.Println(total)
    }
    fmt.Println(99)
}
`, want: "13\n16\n17\n99\n"},
		{name: "ordinary_scalar_body_calls_run_once_in_order", program: `
func mark(n int) int {fmt.Println(n);return n}
func main() {
    n:=0
    switch 1 {
    case 1:
        n=mark(7)
        fallthrough
    case 2:
        n=mark(n+1)
    }
    fmt.Println(n)
}
`, want: "7\n8\n8\n"},
		{name: "empty_source_prefix_still_reaches_next_body", program: `
func main() {
    switch 1 {
    case 1: fallthrough
    case 2: fmt.Println(5)
    }
    fmt.Println(6)
}
`, want: "5\n6\n"},
		{name: "signed_integer_scrutinee_uses_the_ordinary_dispatch", program: `
func main() {
    n:=3
    switch -n {
    case -3: fmt.Println(7); fallthrough
    case -2: fmt.Println(8)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "7\n8\n99\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, want %q", got, tc.want)
			}
			emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
