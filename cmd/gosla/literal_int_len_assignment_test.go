package main

import (
	"path/filepath"
	"testing"
)

func TestOrderedLiteralIntAssignmentOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_plain_literal_int_local", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){n:=90;n=len(dims())+1;fmt.Println(n)}
`, want: "7\n3\n"},
		{name: "explicit_typed_var_keeps_old_value_and_rhs_order", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims(n int) [2]int {fmt.Println(n);return [2]int{3,4}}
func main(){var n int=20;n=n+stamp(7)*len(dims(8))-stamp(9);fmt.Println(n)}
`, want: "7\n8\n9\n25\n"},
		{name: "inferred_var_with_genuine_int_literal", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){var n=90;n=n-len(dims());fmt.Println(n)}
`, want: "7\n88\n"},
		{name: "negative_integer_literal_binds_signed_storage", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){n:=-7;n=n-len(dims());fmt.Println(n)}
`, want: "7\n-9\n"},
		{name: "literal_marker_follows_existing_lexical_identity", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){n:=90;{n:=7;n=n+len(dims());fmt.Println(n)};fmt.Println(n)}
`, want: "7\n9\n90\n"},
		{name: "literal_target_write_remains_in_branch", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func value(take bool) int {n:=90;if take {n=len(dims())+1};return n}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`, want: "90\n7\n3\n"},
		{name: "control_literal_initializer_without_nested_length_unchanged", program: `
func main(){n:=-7;var m int=9;n=n+1;fmt.Println(n);fmt.Println(m)}
`, want: "-6\n9\n"},
		{name: "control_whole_length_assignment_keeps_legacy_path", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){n:=90;n=len(dims());fmt.Println(n)}
`, want: "7\n2\n"},
		{name: "control_prior_prepared_local_staging_is_unchanged", program: `
func dims() [2]int {fmt.Println(7);return [2]int{3,4}}
func main(){xs:=[]int{4};n,ok:=len(xs),true;n=n-len(dims());fmt.Println(n);fmt.Println(ok)}
`, want: "7\n-1\ntrue\n"},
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
