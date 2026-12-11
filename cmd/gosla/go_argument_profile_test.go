package main

import (
	"path/filepath"
	"testing"
)

// These existing argument forms are positive controls, not expanded capture
// support. In particular, the static conversion constructs Str at the literal
// use site and does not require a runtime-bound string to cross the closure.
func TestGoArgumentExistingProfileOracle(t *testing.T) {
	cases := []struct{ name, program string }{
		{name: "named_int_capture_with_computed_value_and_bool_control", program: `
func marker(n int) int { fmt.Println(n); return n }
func ok(n int) bool { fmt.Println(n); return true }
func worker(x int, n int, b bool, permit chan int, result chan int) {
    p := <-permit
    fmt.Println(b)
    result <- 100*x+n+p
}
func main() {
    permit := make(chan int)
    result := make(chan int)
    value := 31
    go worker(value, marker(7), ok(8), permit, result)
    value = 90
    fmt.Println(value)
    permit <- 0
    n := <-result
    fmt.Println(n)
}
`},
		{name: "identical_explicit_static_string_conversion_control", program: `
func marker(n int) int { fmt.Println(n); return n }
func worker(text string, n int, permit chan int, result chan int) {
    p := <-permit
    fmt.Println(text)
    result <- n+p
}
func main() {
    permit := make(chan int)
    result := make(chan int)

    go worker(string("immutable"), marker(7), permit, result)
    fmt.Println(9)
    permit <- 0
    n := <-result
    fmt.Println(n)
}
`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, src)
			emitSemanticInput(t, src, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
