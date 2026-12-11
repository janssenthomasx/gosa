package main

import (
	"path/filepath"
	"testing"
)

func TestBareTypedVarShadowOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "typed_int_initializer_observes_outer_once", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main() {
    n:=90
    {var n int=stamp(n-83);n++;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n8\n90\n"},
		{name: "typed_bool_initializer_and_assignment_stay_local", program: `
func toggle(b bool) bool {fmt.Println(b);return !b}
func main() {
    b:=false
    {var b bool=toggle(b);fmt.Println(b);b=false;fmt.Println(b)}
    fmt.Println(b)
}
`, want: "false\ntrue\nfalse\nfalse\n"},
		{name: "typed_zero_int_starts_at_zero_and_has_own_mutation", program: `
func main() {
    var n int=90
    {var n int;fmt.Println(n);n=n+7;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "0\n7\n90\n"},
		{name: "typed_zero_bool_starts_false_and_preserves_outer", program: `
func main() {
    b:=true
    {var b bool;fmt.Println(b);b=true;fmt.Println(b)}
    fmt.Println(b)
}
`, want: "false\ntrue\ntrue\n"},
		{name: "typed_bool_sees_outer_int_parameter_and_return_is_int", program: `
func score(n int) int {
    {var n bool=n>0;fmt.Println(n)}
    return n
}
func main(){fmt.Println(score(7))}
`, want: "true\n7\n"},
		{name: "typed_and_short_nested_shadows_keep_three_identities", program: `
func main() {
    n:=40
    {var n int=n+2;{n:=n+5;fmt.Println(n)};fmt.Println(n)}
    fmt.Println(n)
}
`, want: "47\n42\n40\n"},
		{name: "two_typed_shadows_read_preexisting_lexical_values", program: `
func main() {
    n:=20
    {var n int=n+7;{var n int=n+2;fmt.Println(n)};fmt.Println(n)}
    fmt.Println(n)
}
`, want: "29\n27\n20\n"},
		{name: "control_unshadowed_typed_var_and_zero_unchanged", program: `
func main() {
    n:=7
    {var other int=n+1;var b bool;fmt.Println(other);fmt.Println(b)}
    fmt.Println(n)
}
`, want: "8\nfalse\n7\n"},
		{name: "control_preexisting_short_declaration_hygiene_unchanged", program: `
func main() {
    n:=7
    {n:=n+1;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "8\n7\n"},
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
