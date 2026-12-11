package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/layola13/gosa/internal/gosla"
)

func TestLocalStringIntMapLiteralOracle(t *testing.T) {
	cases := []struct {
		name, literal, explicit, body, want, emptyName string
		explicitTyped                                  bool
	}{
		{
			name:     "one_zero_value_and_presence",
			literal:  `m := map[string]int{"item": 0}`,
			explicit: `m := make(map[string]int); m["item"] = 0`,
			body: `
func main() {
    BIND
    v,ok := m["item"]
    fmt.Println(v);fmt.Println(ok)
}
`, want: "0\ntrue\n",
		},
		{
			name:     "empty_literal_without_later_type_inference",
			literal:  `m := map[string]int{}`,
			explicit: `m := make(map[string]int)`,
			body: `
func main() {
    BIND
    fmt.Println(m["missing"])
}
`, want: "0\n", emptyName: "m", explicitTyped: true,
		},
		{
			name:     "empty_missing_status_then_insert",
			literal:  `m := map[string]int{}`,
			explicit: `m := make(map[string]int)`,
			body: `
func main() {
    BIND
    _, absent := m["item"]
    fmt.Println(absent)
    m["item"] = -2
    value, found := m["item"]
    fmt.Println(value);fmt.Println(found)
}
`, want: "false\n-2\ntrue\n", emptyName: "m",
		},
		{
			name:     "several_plain_keys_inserted_once_in_source_order",
			literal:  `m := (map[string]int{"z": 7, "": -8, "café": 0, "a": -6})`,
			explicit: `m := make(map[string]int); m["z"]=7; m[""]=-8; m["café"]=0; m["a"]=-6`,
			body: `
func main() {
    BIND
    fmt.Println(m["z"]);fmt.Println(m[""]);fmt.Println(m["a"])
    value,found := m["café"]
    fmt.Println(value);fmt.Println(found)
    absent,exists := m["missing"]
    fmt.Println(absent);fmt.Println(exists)
}
`, want: "7\n-8\n-6\n0\ntrue\n0\nfalse\n",
		},
		{
			name:     "two_literal_maps_and_rewrite_are_independent",
			literal:  `first := map[string]int{"k": -8}; second := map[string]int{"k": 17}`,
			explicit: `first := make(map[string]int); first["k"]=-8; second := make(map[string]int); second["k"]=17`,
			body: `
func main() {
    BIND
    old,existed := first["k"]
    first["k"]=0
    fmt.Println(old);fmt.Println(existed);fmt.Println(first["k"]);fmt.Println(second["k"])
}
`, want: "-8\ntrue\n0\n17\n",
		},
		{
			name:     "literal_then_lexical_comma_ok_inside_bare_block",
			literal:  `m := map[string]int{"item": 6}`,
			explicit: `m := make(map[string]int); m["item"]=6`,
			body: `
func main() {
    BIND
    v := 9
    ok := false
    { v,ok := m["item"];fmt.Println(v);fmt.Println(ok) }
    fmt.Println(v);fmt.Println(ok)
}
`, want: "6\ntrue\n9\nfalse\n",
		},
		{
			name:     "each_local_function_call_starts_a_fresh_map",
			literal:  `m := map[string]int{"count": 4}`,
			explicit: `m := make(map[string]int); m["count"]=4`,
			body: `
func check(rewrite bool) {
    BIND
    if rewrite { m["count"]=8 }
    fmt.Println(m["count"])
}
func main() { check(true);check(false) }
`, want: "8\n4\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			program := goPrintProgram + strings.Replace(tc.body, "BIND", tc.literal, 1)
			ordinary := goPrintProgram + strings.Replace(tc.body, "BIND", tc.explicit, 1)
			source := writeSemanticInput(t, dir, "main.go", program)
			control := writeSemanticInput(t, dir, "control.go", ordinary)
			oracle := goOracle(t, dir, source)
			if alternative := goOracle(t, dir, control); string(oracle) != tc.want || string(alternative) != tc.want {
				t.Fatalf("literal Go = %q, explicit Go = %q, want %q", oracle, alternative, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			ordinarySLA := emitSemanticInput(t, control, filepath.Join(dir, "control.sla"))
			if tc.emptyName != "" {
				typed := "let " + tc.emptyName + ": HashMap<String, i64> = HashMap::new();"
				if strings.Count(sla, typed) != 1 {
					t.Fatalf("empty literal must pin exactly one type: %s", sla)
				}
				if !tc.explicitTyped {
					sla = strings.Replace(sla, typed, "let "+tc.emptyName+" = HashMap::new();", 1)
				}
			}
			// A read-only empty make now shares the empty literal's
			// annotation. Otherwise only an empty literal may differ
			// in its annotation. Preserve insert order and count.
			if sla != ordinarySLA {
				t.Errorf("map literal lowered differently from the explicit constructor and inserts:\n%s\nexplicit:\n%s", sla, ordinarySLA)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}

func TestMapLiteralDuplicateKeyRejectedByGoTypes(t *testing.T) {
	dir := t.TempDir()
	source := writeSemanticInput(t, dir, "main.go", `package main
func main() {
    m := map[string]int{"same": 0, "same": 1}
    _ = m["same"]
}
`)
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBin += ".exe"
	}
	cmd := exec.Command(goBin, "build", "-o", filepath.Join(dir, "program"), source)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "duplicate key") {
		t.Fatalf("expected official Go to reject the duplicated literal key: %v\n%s", err, out)
	}
	if _, err := gosla.Transpile(source); err == nil || !strings.Contains(err.Error(), "go/types:") ||
		!strings.Contains(err.Error(), "duplicate key") {
		t.Fatalf("expected GSA Go type checking to reject the duplicated literal key: %v", err)
	}
}
