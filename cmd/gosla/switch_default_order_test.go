package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSwitchDefaultOrderOracle(t *testing.T) {
	cases := []struct{ name, program, lastCase, want string }{
		{name: "switch_dynamic_keys_stop_after_first_match", program: `
func tag() int { fmt.Println(4); return 2 }
func mark(n int) int { fmt.Println(n); return n }
func main() {
    switch tag() {
    default: fmt.Println(90)
    case mark(1), mark(2): fmt.Println(20)
    case mark(3): fmt.Println(30)
    }
    fmt.Println(99)
}
`, lastCase: "mark(3) =>", want: "4\n1\n2\n20\n99\n"},
		{name: "switch_dynamic_keys_default_is_last_resort", program: `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    input := 5
    switch input {
    case mark(1): fmt.Println(11)
    default: fmt.Println(99)
    case mark(2), mark(3): fmt.Println(22)
    }
}
`, lastCase: "mark(3) =>", want: "1\n2\n3\n99\n"},
		{name: "switch_native_string_default_first", program: `
func main() {
    text := "pear"
    switch text {
    default: fmt.Println(90)
    case "pear": fmt.Println(20)
    case "plum": fmt.Println(30)
    }
}
`, lastCase: `"plum" =>`, want: "20\n"},
		{name: "switch_boolean_default_middle", program: `
func mark(value bool) bool { fmt.Println(value); return value }
func main() {
    switch mark(true) {
    case mark(false): fmt.Println(1)
    default: fmt.Println(90)
    case mark(true): fmt.Println(2)
    }
}
`, lastCase: "mark(true) =>", want: "true\nfalse\ntrue\n2\n"},
		{name: "switch_default_only_keeps_tag_evaluation", program: `
func tag() int { fmt.Println(7); return 3 }
func main() { switch tag() { default: fmt.Println(90) } }
`, want: "7\n90\n"},
		{name: "switch_no_default_control", program: `
func tag() int { fmt.Println(7); return 3 }
func main() {
    switch tag() { case 1: fmt.Println(10); case 3: fmt.Println(30) }
}
`, lastCase: "3 =>", want: "7\n30\n"},
		{name: "switch_constant_cases_control", program: `
func tag() int { fmt.Println(4); return 2 }
func main() {
    switch tag() {
    case 1, 2: fmt.Println(20)
    case 3: fmt.Println(30)
    default: fmt.Println(90)
    }
    fmt.Println(99)
}
`, lastCase: "3 =>", want: "4\n20\n99\n"},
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
			fallback := strings.LastIndex(sla, "default =>")
			last := strings.LastIndex(sla, tc.lastCase)
			if fallback < 0 || (tc.lastCase != "" && (last < 0 || fallback <= last)) {
				t.Errorf("default must follow all labeled arms:\n%s", sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
