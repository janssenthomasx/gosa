package main

import (
	"path/filepath"
	"testing"
)

func TestBareScalarShadowOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "shadow_initializer_uses_outer_int_once", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main() {
    n:=90
    {n:=stamp(n-83);n++;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n8\n90\n"},
		{name: "shadow_bool_and_inner_assignment_stay_local", program: `
func toggle(b bool) bool {fmt.Println(b);return !b}
func main() {
    b:=false
    {b:=toggle(b);fmt.Println(b);b=false;fmt.Println(b)}
    fmt.Println(b)
}
`, want: "false\ntrue\nfalse\nfalse\n"},
		{name: "three_live_int_bindings_and_restored_outer", program: `
func main() {
    n:=40
    {n:=n+2;{n:=n+5;fmt.Println(n)};fmt.Println(n)}
    fmt.Println(n)
}
`, want: "47\n42\n40\n"},
		{name: "bool_shadow_of_int_parameter_and_outer_return", program: `
func score(n int) int {
    {n:=n>0;fmt.Println(n)}
    return n
}
func main(){fmt.Println(score(7))}
`, want: "true\n7\n"},
		{name: "future_middle_declaration_is_not_visible_to_inner_rhs", program: `
func main() {
    n:=40
    {
        {n:=n+2;fmt.Println(n)}
        n:=7
        fmt.Println(n)
    }
    fmt.Println(n)
}
`, want: "42\n7\n40\n"},
		{name: "explicit_bare_scope_in_selected_switch_case", program: `
func main() {
    n:=90
    switch 7 {
    case 7:
        {n:=n-83;fmt.Println(n)}
        fmt.Println(n)
    default:fmt.Println(92)
    }
    fmt.Println(n)
}
`, want: "7\n90\n90\n"},
		{name: "single_receive_binds_scalar_not_channel_owner", program: `
func main() {
    n:=90
    {ch:=make(chan int,1);ch<-7;close(ch);n:=<-ch;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n90\n"},
		{name: "control_unrelated_distinct_names_in_bare_block", program: `
func main() {
    n:=7
    {other:=n+1;fmt.Println(other)}
    fmt.Println(n)
}
`, want: "8\n7\n"},
		{name: "control_assignment_in_inner_block_still_targets_outer", program: `
func main() {
    n:=7
    {n=n+1;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "8\n8\n"},
		{name: "control_scalar_init_already_has_distinct_emitted_name", program: `
func main() {
    if n:=7;n==7 {
        {n:=n+1;fmt.Println(n)}
        fmt.Println(n)
    }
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
