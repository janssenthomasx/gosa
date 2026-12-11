package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBoundArrayLengthOracle(t *testing.T) {
	cases := []struct {
		name, program string
		materialized  string
		untouched     string
	}{
		{
			name: "scalar_array_function_call_is_evaluated_before_short_declaration",
			program: `
func dimensions() [3]int { fmt.Println(7); return [3]int{6, 8, 9} }
func main() { n := len(dimensions()); fmt.Println(n) }
`,
			materialized: " = dimensions();",
		},
		{
			name: "reassignment_snapshots_the_returned_bool_array",
			program: `
func dimensions() [2]bool { fmt.Println(7); return [2]bool{false, true} }
func main() {
	n := 99
	n = (len((dimensions())))
	fmt.Println(n)
}
`,
			materialized: " = dimensions();",
		},
		{
			name: "explicit_var_initializer_keeps_operand_effect",
			program: `
func dimensions() [3]int { fmt.Println(7); return [3]int{6, 8, 9} }
func main() {
	var n int = len(dimensions())
	fmt.Println(n)
}
`,
			materialized: " = dimensions();",
		},
		{
			name: "array_literal_operand_keeps_call_order_inside_binding",
			program: `
func marker(n int) int { fmt.Println(n); return n }
func main() {
	n := len([3]int{marker(7), marker(8), 9})
	fmt.Println(n)
}
`,
			materialized: " = [marker(7), marker(8), 9];",
		},
		{
			name: "true_constant_array_length_keeps_original_form",
			program: `
func main() {
	first := 6
	n := len([3]int{first, 8, 9})
	fmt.Println(n)
}
`,
			untouched: "let n = len([first, 8, 9]);",
		},
		{
			name: "effectful_slice_length_keeps_original_form",
			program: `
func dimensions() []int { fmt.Println(7); xs := []int{6, 8, 9}; return xs }
func main() { n := len(dimensions()); fmt.Println(n) }
`,
			untouched: "let n = len(dimensions());",
		},
		{
			name: "nested_short_circuit_context_is_not_hoisted",
			program: `
func dimensions() [3]int { fmt.Println(7); return [3]int{6, 8, 9} }
func main() {
	left := false && len(dimensions()) > 0
	right := true || len(dimensions()) == 3
	fmt.Println(left)
	fmt.Println(right)
}
`,
			untouched: "len(dimensions())",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, path)
			sla := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
			if tc.materialized != "" && strings.Count(sla, tc.materialized) != 1 {
				t.Errorf("wanted one array operand binding %q:\n%s", tc.materialized, sla)
			}
			if tc.untouched != "" &&
				(!strings.Contains(sla, tc.untouched) || strings.Contains(sla, " = dimensions();")) {
				t.Errorf("wanted the original length context %q without an eager binding:\n%s", tc.untouched, sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
