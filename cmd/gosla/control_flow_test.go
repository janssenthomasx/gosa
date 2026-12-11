package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestForContinueOracle(t *testing.T) {
	cases := []struct{ name, program, required string }{
		{
			name: "post_before_retesting_condition_and_not_after_break",
			program: `
func step(i int) int { fmt.Println(i + 10); return i + 1 }
func below(i int) bool { fmt.Println(i + 40); return i < 5 }
func main() {
	for i := 0; below(i); i = step(i) {
		if i == 1 { i++; continue }
		if i == 4 { break }
		fmt.Println(i)
	}
}
`,
			required: "while true {",
		},
		{
			name: "condition_only_inner_loop_does_not_advance_outer_range",
			program: `
func main() {
	xs := [3]int{1, 2, 3}
	sum := 0
	for _, v := range xs {
		j := 0
		for j < 2 {
			j++
			if j == 1 { continue }
			sum += v
		}
	}
	fmt.Println(sum)
}
`,
			required: "continue;",
		},
		{
			name: "inner_post_without_condition_stays_in_inner_loop",
			program: `
func main() {
	xs := [3]int{5, 6, 7}
	for _, v := range xs {
		for i := 0; ; i++ {
			if i == 0 { i++; continue }
			fmt.Println(10*v + i)
			break
		}
	}
}
`,
			required: "while true {",
		},
		{
			name: "post_not_run_on_initial_condition_failure",
			program: `
func step(i int) int { fmt.Println(i + 10); return i + 1 }
func main() {
	for i := 2; i < 2; i = step(i) { continue }
	for i := 0; i < 2; i = step(i) {
		if i == 0 { i++; continue }
		fmt.Println(i)
	}
	fmt.Println(99)
}
`,
			required: "while true {",
		},
		{
			name: "range_continue_inside_ordinary_loop",
			program: `
func main() {
	a := [3]int{1, 2, 3}
	for i := 0; i < 2; i++ {
		sum := 0
		for _, v := range a {
			if v == 2 { continue }
			sum += v
		}
		fmt.Println(sum + i)
	}
}
`,
			required: "while (i < 2) {", // the outer loop needs no special lowering
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, path)
			target := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
			if !strings.Contains(target, tc.required) {
				t.Errorf("missing %q in translated loop:\n%s", tc.required, target)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}

func TestGoArgumentEvaluationOracle(t *testing.T) {
	prefix := goPrintProgram + `
func marker(n int) int { fmt.Println(n); return n }
func worker(x int, y int, ready chan int, result chan int) {
	permit := <-ready
	result <- (100*x + y + permit)
}
func main() {
	ready := make(chan int)
	result := make(chan int)
`
	suffix := `
	fmt.Println(9)
	ready <- 0
	sum := <-result
	fmt.Println(sum)
}
`
	check := func(t *testing.T, goStmt string, checkPrelude bool) []byte {
		t.Helper()
		dir := t.TempDir()
		path := writeSemanticInput(t, dir, "main.go", prefix+goStmt+suffix)
		oracle := goOracle(t, dir, path)
		target := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
		if checkPrelude {
			m1, m2, spawn := strings.Index(target, "= marker(7);"), strings.Index(target, "= marker(8);"), strings.Index(target, "thread::spawn")
			if m1 < 0 || m2 < m1 || spawn < m2 || strings.Count(target, "marker(7)") != 1 || strings.Count(target, "marker(8)") != 1 {
				t.Errorf("arguments must be evaluated once, in source order before spawn:\n%s", target)
			}
		}
		t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		return oracle
	}

	original := check(t, "go worker(marker(7), marker(8), ready, result)", true)
	t.Run("explicit_caller_evaluation_control", func(t *testing.T) {
		control := check(t, "x := marker(7); y := marker(8); go worker(x, y, ready, result)", false)
		if !bytes.Equal(control, original) {
			t.Fatalf("Go original and explicit control disagree: %q vs %q", original, control)
		}
	})
}
