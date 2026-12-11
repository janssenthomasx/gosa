package main

import (
	"path/filepath"
	"testing"
)

func TestSwitchGuardBreakOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "ordinary_switch_guard_only_exits_switch", program: `
func main() {
    for i := 0; i < 2; i++ {
        switch i {
        case 0:
            if i == 0 { break }
            fmt.Println(90)
        default: fmt.Println(20)
        }
        fmt.Println(10+i)
    }
    fmt.Println(99)
}
`, want: "10\n20\n11\n99\n"},
		{name: "selected_guard_effect_once_and_default_position", program: `
func choose(n int) int { fmt.Println(50+n); return n }
func stop(n int) bool { fmt.Println(40+n); return n == 0 }
func main() {
    for i := 0; i < 2; i++ {
        switch choose(i) {
        default:
            fmt.Println(90)
        case 0, 1:
            if stop(i) { break }
            fmt.Println(10)
        }
        fmt.Println(20+i)
    }
}
`, want: "50\n40\n20\n51\n41\n10\n21\n"},
		{name: "continue_after_guard_runs_outer_post", program: `
func next(i int) int { fmt.Println(30+i); return i+1 }
func main() {
    for i := 0; i < 3; i = next(i) {
        switch i {
        case 0, 1, 2:
            if i == 0 { break }
            if i == 1 { continue }
            fmt.Println(i)
        default:
            fmt.Println(90)
        }
        fmt.Println(10+i)
    }
}
`, want: "10\n30\n31\n2\n12\n32\n"},
		{name: "default_guard_with_empty_tail_keeps_effect", program: `
func stop() bool { fmt.Println(7); return true }
func main() {
    switch 5 {
    default: if stop() { break }
    case 1: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "7\n99\n"},
		{name: "guard_preserves_ordinary_returns", program: `
func choose(n int) int {
    switch n {
    case 1, 2:
        if n == 1 { break }
        return 70+n
    default:
        return 80+n
    }
    return 99
}
func main() {
    fmt.Println(choose(1))
    fmt.Println(choose(2))
    fmt.Println(choose(3))
}
`, want: "99\n72\n83\n"},
		{name: "nested_loop_owns_its_break", program: `
func main() {
    switch 0 {
    case 0:
        j := 0
        for j < 2 {
            j++
            if j == 1 { break }
            fmt.Println(91)
        }
        fmt.Println(23)
    default:
        fmt.Println(90)
    }
    fmt.Println(22)
}
`, want: "23\n22\n"},
		{name: "straight_switch_break_still_truncates_dead_tail", program: `
func main() {
    switch 0 {
    case 0:
        fmt.Println(7)
        break
        fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "7\n99\n"},
		{name: "nested_switch_owns_its_guard_break", program: `
func main() {
    switch 0 {
    case 0:
        switch 1 {
        case 1:
            if true { break }
            fmt.Println(90)
        }
        fmt.Println(7)
    }
    fmt.Println(99)
}
`, want: "7\n99\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("unexpected Go trace: got %q, want %q", got, tc.want)
			}
			emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
