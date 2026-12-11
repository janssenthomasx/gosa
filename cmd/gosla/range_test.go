package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRangeSnapshotOracle(t *testing.T) {
	tests := []struct {
		name, program string
		wantInSLA     []string
		singleCall    string
	}{
		{
			name: "slice_growth_does_not_extend_index_range",
			program: `
func main() {
	xs := []int{1, 2}
	for i := range xs {
		if i == 0 { xs = append(xs, 3) }
		fmt.Println(i)
	}
	fmt.Println(len(xs))
}
`,
			wantInSLA: []string{"let __t1 = len(xs);", "while __t2 < __t1 {"},
		},
		{
			name: "slice_growth_does_not_extend_value_range",
			program: `
func main() {
	xs := []int{1, 2}
	for i, v := range xs {
		if i == 0 { xs = append(xs, 3) }
		fmt.Println(v)
	}
	fmt.Println(len(xs))
}
`,
			wantInSLA: []string{"let __t1 = len(xs);", "while __t2 < __t1 {", "let v = xs[__t2];"},
		},
		{
			name: "slice_rebind_does_not_shorten_index_range",
			program: `
func main() {
	xs := []int{1, 2, 3}
	for i := range xs {
		if i == 0 { xs = []int{8} }
		fmt.Println(i)
	}
	fmt.Println(len(xs))
}
`,
			wantInSLA: []string{"let __t1 = len(xs);", "while __t2 < __t1 {"},
		},
		{
			name: "slice_rebind_keeps_original_values",
			program: `
func main() {
	xs := []int{1, 2, 3}
	for i, v := range xs {
		if i == 0 { xs = []int{8, 9, 10} }
		fmt.Println(v)
	}
	fmt.Println(xs[0])
}
`,
			wantInSLA: []string{"let __t1 = xs.clone();", "let v = __t1[__t3];"},
		},
		{
			name: "computed_slice_is_evaluated_once",
			program: `
func values() []int { fmt.Println(99); xs := []int{1, 2}; return xs }
func main() { for _, v := range values() { fmt.Println(v) } }
`,
			wantInSLA:  []string{"let __t1 = values();"},
			singleCall: "= values()",
		},
		{
			name: "slice_range_reads_live_values_without_header_change",
			program: `
func main() {
	xs := []int{1, 2, 3}
	for i, v := range xs {
		if i == 0 { xs[1] = 8 }
		fmt.Println(v)
	}
}
`,
			wantInSLA: []string{"let v = xs[__t2];"},
		},
		{
			name: "array_range_keeps_its_value_copy_after_element_write",
			program: `
func main() {
	a := [3]int{1, 2, 3}
	for i, v := range a {
		if i == 0 { a[1] = 8 }
		fmt.Println(v)
	}
	fmt.Println(a[1])
}
`,
			wantInSLA: []string{"let __t1: [i64; 3] = [0; 3];", "let v = __t1[__t3];"},
		},
		{
			name: "computed_array_evaluates_once_for_values",
			program: `
func values() [2]int { fmt.Println(99); return [2]int{1, 2} }
func main() { for _, v := range values() { fmt.Println(v) } }
`,
			wantInSLA:  []string{"let __t1 = values();"},
			singleCall: "= values()",
		},
		{
			name: "computed_array_evaluates_once_for_indices_when_nonconstant",
			program: `
func mark() int { fmt.Println(99); return 1 }
func main() { for i, _ := range [2]int{mark(), -2} { fmt.Println(i) } }
`,
			wantInSLA:  []string{"let __t1 = [mark(), (-2)];"},
			singleCall: "[mark(),",
		},
		{
			name: "index_only_constant_length_array_does_not_materialize",
			program: `
func main() { for i := range [2]int{11, 12} { fmt.Println(i) } }
`,
			wantInSLA: []string{"while __t1 < 2 {"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, src)
			target := emitSemanticInput(t, src, filepath.Join(dir, "main.sla"))
			for _, required := range tc.wantInSLA {
				if !strings.Contains(target, required) {
					t.Errorf("go range lost %q in generated SLA:\n%s", required, target)
				}
			}
			if tc.singleCall != "" && strings.Count(target, tc.singleCall) != 1 {
				t.Errorf("go range should evaluate %q once:\n%s", tc.singleCall, target)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
