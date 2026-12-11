package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPlainEmptyStringIntMapMakeOracle(t *testing.T) {
	cases := []struct {
		name, program, want string
		typed               []string
		inserts             int
	}{
		{name: "frozen_empty_plain_read_without_an_insert", program: `
func main() {
    m := make(map[string]int)
    fmt.Println(m["missing"])
}
`, want: "0\n", typed: []string{"m"}},
		{name: "empty_plain_binding_keeps_go_signed_int", program: `
func main() {
    m := make(map[string]int)
    value := m["missing"]
    fmt.Println(value);fmt.Println(value-4)
}
`, want: "0\n-4\n", typed: []string{"m"}},
		{name: "empty_plain_reads_in_local_function_and_block", program: `
func read(branch bool) int {
    m := make(map[string]int)
    if branch {
        { fmt.Println(m["café"]) }
    }
    return m[""]
}
func main() { fmt.Println(read(true)); fmt.Println(read(false)) }
`, want: "0\n0\n0\n", typed: []string{"m"}},
		{name: "annotation_is_per_resident_object", program: `
func main() {
    empty := make(map[string]int)
    filled := make(map[string]int)
    filled["zero"] = 0
    filled["item"] = 7
    fmt.Println(empty["item"]);fmt.Println(filled["item"])
    filled["item"] = -5
    fmt.Println(filled["item"]);fmt.Println(filled["zero"]);fmt.Println(empty["zero"])
}
`, want: "0\n7\n-5\n0\n0\n", typed: []string{"empty"}, inserts: 3},
		{name: "two_empty_definitions_do_not_change_each_other", program: `
func main() {
    first := make(map[string]int)
    second := make(map[string]int)
    fmt.Println(first[""]);fmt.Println(second["missing"])
}
`, want: "0\n0\n", typed: []string{"first", "second"}},
		{name: "control_existing_present_update_and_zero", program: `
func main() {
    m := make(map[string]int)
    m["zero"]=0
    m["item"]=7
    fmt.Println(m["item"])
    fmt.Println(m["zero"])
    fmt.Println(m["missing"])
    m["item"]=-5
    fmt.Println(m["item"])
}
`, want: "7\n0\n0\n-5\n", inserts: 3},
		{name: "control_existing_string_key_delete_after_insertion", program: `
func main() {
    m := make(map[string]int)
    m["zero"] = 0
    m["item"] = 7
    fmt.Println(m["item"])
    delete(m,"item")
    fmt.Println(m["item"])
    fmt.Println(m["zero"])
    fmt.Println(len(m))
}
`, want: "7\n0\n0\n1\n", inserts: 2},
		{name: "control_existing_empty_comma_ok_keeps_inference", program: `
func main() {
    m := make(map[string]int)
    v,ok := m["missing"]
    fmt.Println(v);fmt.Println(ok)
}
`, want: "0\nfalse\n"},
		{name: "control_existing_empty_literal_keeps_its_annotation", program: `
func main() {
    m := map[string]int{}
    fmt.Println(m["missing"])
}
`, want: "0\n", typed: []string{"m"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, want %q", got, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			for _, name := range tc.typed {
				if !strings.Contains(sla, "let "+name+": HashMap<String, i64> = HashMap::new();") {
					t.Errorf("expected the existing typed constructor only for %s:\n%s", name, sla)
				}
			}
			if got := strings.Count(sla, ": HashMap<String, i64> = HashMap::new();"); got != len(tc.typed) {
				t.Errorf("got %d explicitly typed constructors, want %d:\n%s", got, len(tc.typed), sla)
			}
			if got := strings.Count(sla, ".insert("); got != tc.inserts {
				t.Errorf("got %d inserts, want %d:\n%s", got, tc.inserts, sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
