package main

import (
	"path/filepath"
	"testing"
)

func TestBareInferredVarShadowOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "frozen_c03_inferred_int_shadow", program: `func main(){n:=90;{var n=7;fmt.Println(n)};fmt.Println(n)}
`, want: "7\n90\n"},
		{name: "inferred_int_rhs_reads_outer_and_runs_once", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main() {
    n:=90
    {var n=stamp(n-83); n++; fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n8\n90\n"},
		{name: "inferred_bool_rhs_and_local_assignment", program: `
func flip(b bool) bool {fmt.Println(b);return !b}
func main() {
    b:=true
    {var b=flip(b); fmt.Println(b); b=false; fmt.Println(b)}
    fmt.Println(b)
}
`, want: "true\nfalse\nfalse\ntrue\n"},
		{name: "inferred_bool_reads_but_does_not_replace_outer_int_parameter", program: `
func score(n int) int {
    {var n=n>0; fmt.Println(n)}
    return n
}
func main(){fmt.Println(score(7))}
`, want: "true\n7\n"},
		{name: "nested_inferred_declarations_resolve_three_objects", program: `
func main() {
    n:=20
    {var n=n+7; {var n=n+2; fmt.Println(n)}; fmt.Println(n)}
    fmt.Println(n)
}
`, want: "29\n27\n20\n"},
		{name: "generated_shadow_name_cannot_collide_with_a_source_name", program: `
func main() {
    __t1:=41
    n:=90
    {var n=__t1+1; fmt.Println(n)}
    fmt.Println(n); fmt.Println(__t1)
}
`, want: "42\n90\n41\n"},
		{name: "control_unshadowed_inferred_var", program: `
func main() {
    n:=7
    {var other=n+1; var ready=true; fmt.Println(other);fmt.Println(ready)}
    fmt.Println(n)
}
`, want: "8\ntrue\n7\n"},
		{name: "control_explicit_var_and_short_shadow", program: `
func main() {
    n:=7
    {var n int=n+1; fmt.Println(n)}
    {n:=n+2; fmt.Println(n)}
    fmt.Println(n)
}
`, want: "8\n9\n7\n"},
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
