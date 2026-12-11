package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalStringIntMapCommaOKOracle(t *testing.T) {
	cases := []struct {
		name, program, want       string
		lookups, checks, defaults int
	}{
		{name: "present_zero_missing_and_rewrite", program: `
func main() {
    m := make(map[string]int)
    m["zero"] = 0
    m["seven"] = 7
    v,ok := m["zero"];fmt.Println(v);fmt.Println(ok)
    missing,found := m["missing"];fmt.Println(missing);fmt.Println(found)
    m["zero"] = 9
    later,exists := m["zero"];fmt.Println(later);fmt.Println(exists)
}
`, want: "0\ntrue\n0\nfalse\n9\ntrue\n", lookups: 3, checks: 3, defaults: 3},
		{name: "signed_copied_value_does_not_follow_rewrite", program: `
func main() {
    m := make(map[string]int)
    m["item"] = -5
    before,found := m["item"]
    m["item"] = -8
    after,stillFound := m["item"]
    fmt.Println(before);fmt.Println(found);fmt.Println(after);fmt.Println(stillFound)
}
`, want: "-5\ntrue\n-8\ntrue\n", lookups: 2, checks: 2, defaults: 2},
		{name: "empty_map_and_empty_key", program: `
func main() {
    m := make(map[string]int)
    _,onlyPresence := m[""]
    zero,exists := m[""]
    fmt.Println(onlyPresence);fmt.Println(zero);fmt.Println(exists)
}
`, want: "false\n0\nfalse\n", lookups: 2, checks: 2, defaults: 1},
		{name: "fresh_names_shadow_outer_go_scalars", program: `
func main() {
    m := make(map[string]int)
    m["x"] = 7
    value := 71
    ok := false
    {
        value,ok := (m[("x")])
        fmt.Println(value);fmt.Println(ok)
    }
    fmt.Println(value);fmt.Println(ok)
}
`, want: "7\ntrue\n71\nfalse\n", lookups: 1, checks: 1, defaults: 1},
		{name: "plain_if_body_keeps_lookup_after_conditional_write", program: `
func read(ready bool) {
    m := make(map[string]int)
    if ready {
        m["key"] = 8
        v,ok := m["key"]
        fmt.Println(v);fmt.Println(ok)
    } else {
        v,ok := m["key"]
        fmt.Println(v);fmt.Println(ok)
    }
}
func main() { read(false); read(true) }
`, want: "0\nfalse\n8\ntrue\n", lookups: 2, checks: 2, defaults: 2},
		{name: "blank_components_do_not_duplicate_lookup", program: `
func main() {
    m := make(map[string]int)
    m[""] = 19
    v,_ := m[""]
    _,present := m[""]
    _,absent := m["missing"]
    fmt.Println(v);fmt.Println(present);fmt.Println(absent)
}
`, want: "19\ntrue\nfalse\n", lookups: 3, checks: 2, defaults: 1},
		{name: "plain_utf8_key_and_independent_local_maps", program: `
func main() {
    first := make(map[string]int)
    second := make(map[string]int)
    first["café"] = 6
    second["café"] = 0
    a,existsA := first["café"];fmt.Println(a);fmt.Println(existsA)
    b,existsB := second["café"];fmt.Println(b);fmt.Println(existsB)
}
`, want: "6\ntrue\n0\ntrue\n", lookups: 2, checks: 2, defaults: 2},
		{name: "control_existing_single_value_map_index", program: `
func main() {
    m := make(map[string]int)
    m["zero"] = 0
    m["seven"] = 7
    fmt.Println(m["zero"])
    fmt.Println(m["missing"])
    fmt.Println(m["seven"])
}
`, want: "0\n0\n7\n", lookups: 3, checks: 0, defaults: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, fixture expects %q", got, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			for _, item := range []struct {
				snippet string
				count   int
			}{{".get(", tc.lookups}, {".is_some()", tc.checks}, {".copied().unwrap_or_default()", tc.defaults}} {
				if got := strings.Count(sla, item.snippet); got != item.count {
					t.Errorf("emitted %d %q calls, want %d:\n%s", got, item.snippet, item.count, sla)
				}
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
