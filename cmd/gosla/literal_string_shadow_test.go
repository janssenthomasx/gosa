package main

import (
	"path/filepath"
	"testing"
)

func TestBareLiteralStringShadowOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_read_only_literal_string_shadow", program: `func main(){s:="pear";{s:="apple";fmt.Println(s)};fmt.Println(s)}`, want: "apple\npear\n"},
		{name: "typed_var_literals_keep_object_names_distinct", program: `
func main(){
    var s string="longer outer"
    {var s string="inner";fmt.Println(s)}
    fmt.Println(s)
}
`, want: "inner\nlonger outer\n"},
		{name: "three_immutable_literals_and_repeated_print_use", program: `
func main(){
    s:="outer"
    {s:="middle";{s:="deep";fmt.Println(s);fmt.Println(s)};fmt.Println(s)}
    fmt.Println(s)
}
`, want: "deep\ndeep\nmiddle\nouter\n"},
		{name: "bare_shadow_stays_in_selected_branch", program: `
func value(take bool){
    s:="outer"
    if take {{s:="inner";fmt.Println(s)}}
    fmt.Println(s)
}
func main(){value(false);value(true)}
`, want: "outer\ninner\nouter\n"},
		{name: "sibling_bare_scopes_have_independent_literals", program: `
func main(){
    s:="outer"
    {s:="first";fmt.Println(s)}
    {s:="second";fmt.Println(s)}
    fmt.Println(s)
}
`, want: "first\nsecond\nouter\n"},
		{name: "control_manual_alpha_matches_without_copy_or_str", program: `
func main(){s:="pear";{inner:="apple";fmt.Println(inner)};fmt.Println(s)}
`, want: "apple\npear\n"},
		{name: "control_unrelated_owned_string_path_unchanged", program: `
func word() string {return "pear"}
func main(){fmt.Println(word())}
`, want: "pear\n"},
		{name: "control_previous_scalar_shadow_unchanged", program: `
func main(){n:=90;{n:=7;fmt.Println(n)};fmt.Println(n)}
`, want: "7\n90\n"},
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
