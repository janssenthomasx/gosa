package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSwitchArrayLengthTagOracle(t *testing.T) {
	cases := []struct {
		name, program, want, untouched string
		staged                         bool
	}{
		{name: "admitted_switch_tag_effectful_array_len", program: `func dimensions() [3]int { fmt.Println(7); return [3]int{6,8,9} }
func main() {
    switch len(dimensions()) {

    case 3: fmt.Println(30)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "7\n30\n99\n", staged: true, untouched: ""},
		{name: "tag_runs_before_labels_later_labels_skip_after_match", program: `
func dimensions() [3]int { fmt.Println(7); return [3]int{6,8,9} }
func marker(n int) int { fmt.Println(n); return n }
func main() {
    switch len(dimensions()) {
    default: fmt.Println(90)
    case marker(1), marker(3): fmt.Println(30)
    case marker(4): fmt.Println(40)
    }
    fmt.Println(99)
}
`, want: "7\n1\n3\n30\n99\n", staged: true, untouched: ""},
		{name: "tag_runs_before_every_label_before_default", program: `
func dimensions() [3]int { fmt.Println(7); return [3]int{6,8,9} }
func marker(n int) int { fmt.Println(n); return n }
func main() {
    switch len(dimensions()) {
    case marker(1): fmt.Println(10)
    default: fmt.Println(90)
    case marker(2), marker(4): fmt.Println(20)
    }
    fmt.Println(99)
}
`, want: "7\n1\n2\n4\n90\n99\n", staged: true, untouched: ""},
		{name: "tag_evaluates_each_time_without_changing_guard_break_target", program: `
func dimensions() [3]int { fmt.Println(7); return [3]int{6,8,9} }
func main() {
    for i := 0; i < 2; i++ {
        switch len(dimensions()) {
        case 3:
            if i == 0 { break }
            fmt.Println(40)
        default: fmt.Println(90)
        }
        fmt.Println(10+i)
    }
}
`, want: "7\n10\n7\n40\n11\n", staged: true, untouched: ""},
		{name: "constant_array_len_tag_control", program: `func main() {
    switch len([3]int{6,8,9}) {

    case 3: fmt.Println(30)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "30\n99\n", staged: false, untouched: "len([6, 8, 9])"},
		{name: "constant_len_of_array_with_named_values_does_not_stage_operand", program: `
func main() {
    first := 6
    switch len([3]int{first,8,9}) {
    case 3: fmt.Println(30)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "30\n99\n", staged: false, untouched: "len([first, 8, 9])"},
		{name: "effectful_slice_len_tag_control", program: `func dimensions() []int { fmt.Println(7); xs := []int{6,8,9}; return xs }
func main() {
    switch len(dimensions()) {

    case 3: fmt.Println(30)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "7\n30\n99\n", staged: false, untouched: "len(dimensions())"},
		{name: "ordinary_effectful_scalar_tag_control", program: `
func tag() int { fmt.Println(7); return 3 }
func main() {
    switch tag() {
    case 3: fmt.Println(30)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, want: "7\n30\n99\n", staged: false, untouched: " = tag();"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("unexpected Go trace: got %q, want %q", got, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			save := " = dimensions();"
			if tc.staged {
				i, dispatch := strings.Index(sla, save), strings.Index(sla, "switch ")
				if strings.Count(sla, save) != 1 || i < 0 || dispatch <= i {
					t.Errorf("want one operand evaluation before the switch:\n%s", sla)
				}
			} else if strings.Contains(sla, save) || !strings.Contains(sla, tc.untouched) {
				t.Errorf("want original constant or non-array tag form %q:\n%s", tc.untouched, sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
