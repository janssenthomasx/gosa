package main

import (
	"path/filepath"
	"testing"
)

func TestNamedScalarRecordZeroOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_c07_zero_fields", program: `type Score struct { Base int; Bonus int }
func main() { var value Score; fmt.Println(value.Base); value.Base = 8; fmt.Println(value.Base); fmt.Println(value.Bonus) }
`, want: "0\n8\n0\n"},
		{name: "mixed_bool_and_int_zero_fields_and_mutations", program: `
type Flag struct { Ready bool; Count int; Stale bool }
func main() {
    var v Flag
    fmt.Println(v.Ready);fmt.Println(v.Count);fmt.Println(v.Stale)
    v.Count=7;v.Ready=true
    fmt.Println(v.Ready);fmt.Println(v.Count);fmt.Println(v.Stale)
}
`, want: "false\n0\nfalse\ntrue\n7\nfalse\n"},
		{name: "two_zero_bindings_have_independent_fields", program: `
type Score struct { Base int; Valid bool }
func main() {
    var first Score
    var second Score
    first.Base=7;first.Valid=true
    fmt.Println(first.Base);fmt.Println(first.Valid);fmt.Println(second.Base);fmt.Println(second.Valid)
}
`, want: "7\ntrue\n0\nfalse\n"},
		{name: "bare_local_record_uses_the_named_field_order", program: `
type Pair struct { Left int; Enabled bool; Right int }
func main() {
    if true {
        {var v Pair; v.Right=8; v.Enabled=true; fmt.Println(v.Left);fmt.Println(v.Enabled);fmt.Println(v.Right)}
    }
    fmt.Println(99)
}
`, want: "0\ntrue\n8\n99\n"},
		{name: "control_explicit_zero_value_record_literal", program: `type Score struct { Base int; Bonus int }
func main() { value := Score{Base: 0, Bonus: 0}; fmt.Println(value.Base); value.Base = 8; fmt.Println(value.Base); fmt.Println(value.Bonus) }
`, want: "0\n8\n0\n"},
		{name: "control_scalar_and_array_zero_declarations_unchanged", program: `
func main() {
    var n int
    var b bool
    var a [2]int
    n=7; a[1]=8
    fmt.Println(n);fmt.Println(b);fmt.Println(a[0]);fmt.Println(a[1])
}
`, want: "7\nfalse\n0\n8\n"},
		{name: "control_nested_named_record_literal_and_field_write", program: `type Score struct { Base int; Bonus int }
type Sheet struct { Active bool; Mark Score }
func main() { v := Sheet{Active: true, Mark: Score{Base:4, Bonus:2}}; fmt.Println(v.Mark.Base); v.Mark.Bonus = 3; fmt.Println(v.Mark.Bonus) }
`, want: "4\n3\n"},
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
