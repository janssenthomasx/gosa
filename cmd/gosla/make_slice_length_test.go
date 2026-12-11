package main

import (
	"path/filepath"
	"testing"
)

func TestMakeSliceLengthOracle(t *testing.T) {
	cases := []struct{ name, program string }{
		{name: "bound_call_on_named_make", program: `
func length() int { fmt.Println(7); return 3 }
func main() {
    xs := make([]int, length())
    for i, v := range xs { fmt.Println(i+v) }
}
`},
		{name: "rebind_make_reads_old_length", program: `
func main() {
    xs := []int{8, 9, 11}
    xs = make([]int, len(xs))
    for i, v := range xs { fmt.Println(i+v) }
    fmt.Println(len(xs))
}
`},
		{name: "direct_make_bound_from_effectful_slice_len", program: `
func dimensions() []int { fmt.Println(7); xs := []int{6, 8, 9}; return xs }
func main() {
    for i, v := range make([]int, len(dimensions())) { fmt.Println(i+v) }
}
`},
		{name: "direct_bool_make_bound_from_initial_slice", program: `
func main() {
    source := []int{6, 8, 9}
    for i, v := range make([]bool, len(source)) {
        if i == 0 { source = []int{1} }
        fmt.Println(v)
    }
    fmt.Println(len(source))
}
`},
		{name: "computed_zero_length_control", program: `
func length() int { fmt.Println(7); return 0 }
func main() {
    xs := make([]int, length())
    for i, v := range xs { fmt.Println(i+v) }
    fmt.Println(9)
}
`},
		{name: "named_length_no_effect_control", program: `
func main() {
    length := 3
    xs := make([]int, length)
    for i, v := range xs { fmt.Println(i+v) }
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
