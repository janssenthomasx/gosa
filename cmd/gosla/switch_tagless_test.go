package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTaglessSwitchOracle(t *testing.T) {
	cases := []struct{ name, program, explicit, want string }{
		{name: "comma_cases_stop_at_first_match", program: `
func mark(n int, ok bool) bool { fmt.Println(n); return ok }
func main() {
    switch {
    default: fmt.Println(90)
    case mark(1, false), mark(2, true), mark(3, true): fmt.Println(20)
    case mark(4, true): fmt.Println(40)
    }
    fmt.Println(99)
}
`, want: "1\n2\n20\n99\n"},
		{name: "misses_preserve_short_circuit_and_default_position", program: `
func mark(n int, ok bool) bool { fmt.Println(n); return ok }
func main() {
    switch {
    case mark(1, false) && mark(2, true): fmt.Println(10)
    default: fmt.Println(90)
    case mark(3, true) && mark(4, false), mark(5, false) || mark(6, false): fmt.Println(60)
    }
}
`, want: "1\n3\n4\n5\n6\n90\n"},
		{name: "guarded_break_and_continue_keep_their_targets", program: `
func keep(n int) bool { fmt.Println(50+n); return n == 0 }
func main() {
    for i := 0; i < 3; i++ {
        switch {
        case i < 2:
            fmt.Println(i+10)
            if keep(i) { break }
            continue
        default: fmt.Println(89)
        }
        fmt.Println(i+20)
    }
}
`, want: "10\n50\n20\n11\n51\n89\n22\n"},
		{name: "implicit_true_is_not_a_shadowable_name", program: `
const always = true
func main() {
    const true = false
    switch {
    default: fmt.Println(90)
    case true: fmt.Println(10)
    case !true: fmt.Println(20)
    }
}
`, explicit: "always", want: "20\n"},
		{name: "empty_default_only_and_arm_scope", program: `
func main() {
    switch {}
    switch { default: local := 8; fmt.Println(local) }
    local := 99
    fmt.Println(local)
}
`, want: "8\n99\n"},
		{name: "terminal_case_and_default_return", program: `
func choose(x int) int {
    switch { default: return 9; case x == 0: return 7 }
}
func main() { fmt.Println(choose(0)); fmt.Println(choose(1)) }
`, want: "7\n9\n"},
		{name: "unmatched_no_default_returns_to_following_statement", program: `
func choose(x int) int {
    switch { case x == 0: return 7 }
    return 9
}
func main() { fmt.Println(choose(0)); fmt.Println(choose(1)) }
`, want: "7\n9\n"},
		{name: "constant_array_length_and_effect_within_reached_case", program: `
func dims() [3]int { fmt.Println(7); return [3]int{6,8,9} }
func hasThree() bool { n := len(dims()); return n == 3 }
func main() {
    switch {
    case len([2]int{1,2}) == 3: fmt.Println(90)
    case hasThree(): fmt.Println(30)
    case hasThree(): fmt.Println(91)
    }
}
`, want: "7\n30\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, path)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, fixture expects %q", got, tc.want)
			}
			sla := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
			explicit := tc.explicit
			if explicit == "" {
				explicit = "true"
			}
			control := strings.ReplaceAll(tc.program, "switch {", "switch "+explicit+" {")
			controlPath := writeSemanticInput(t, dir, "control.go", goPrintProgram+control)
			if got := string(goOracle(t, dir, controlPath)); got != tc.want {
				t.Fatalf("invalid explicit-tag control: Go stdout = %q, fixture expects %q", got, tc.want)
			}
			if tagged := emitSemanticInput(t, controlPath, filepath.Join(dir, "control.sla")); tagged != sla {
				t.Errorf("implicit and explicit boolean switches lower differently:\n%s\n%s", sla, tagged)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
