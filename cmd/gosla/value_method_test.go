package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDirectScalarValueMethodOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "frozen_c05_value_receiver", program: `
type Score struct { Base int; Bonus int }
func (value Score) total(factor int) int { return value.Base*factor+value.Bonus }
func main() { value:=Score{Base:4,Bonus:2};fmt.Println(value.total(3)) }
`, want: "14\n"},
		{name: "repeated_value_calls_leave_local_record_intact", program: `
type Score struct { Base int; Bonus int }
func (value Score) total(factor int) int { return value.Base*factor+value.Bonus }
func main() {
    value:=Score{Base:4,Bonus:2}
    fmt.Println(value.total(3))
    fmt.Println(value.Base)
    value.Base=6
    fmt.Println(value.total(3))
    fmt.Println(value.Bonus)
}
`, want: "14\n4\n20\n2\n"},
		{name: "mixed_bool_and_int_receiver_with_pure_args", program: `
type Flag struct { Count int; Enabled bool }
func (value Flag) allowed(mask bool) bool { return value.Enabled && mask && value.Count>0 }
func main() {
    value:=Flag{Count:4,Enabled:true}
    fmt.Println(value.allowed(false))
    fmt.Println(value.allowed(true))
    fmt.Println(value.Count)
}
`, want: "false\ntrue\n4\n"},
		{name: "same_method_name_on_distinct_types_is_static", program: `
type Score struct { Score int }
type Flag struct { Count int; Active bool }
func (value Score) total() int { return value.Score }
func (value Flag) total() int { return value.Count+5 }
func total(n int) int { return n+10 }
func main() {
    x:=Score{Score:2}
    y:=Flag{Count:3,Active:true}
    fmt.Println(x.total());fmt.Println(y.total());fmt.Println(total(5))
}
`, want: "2\n8\n15\n"},
		{name: "projection_and_generated_helper_names_do_not_collide", program: `
type Score struct { Count int }
func (value Score) total(n int) int { return value.Count+n }
func __t1(n int) int { return n+2 }
func main() {
    value:=Score{Count:7}
    fmt.Println(value.total(3))
    fmt.Println(__t1(5))
}
`, want: "10\n7\n"},
		{name: "signed_ordinary_scalar_argument_from_length", program: `
type Score struct { Count int }
func (value Score) total(n int) int { return value.Count+n }
func main() {
    value:=Score{Count:3}
    xs:=[]int{7,8}
    length:=len(xs)
    fmt.Println(value.total(length-6))
}
`, want: "-1\n"},
		{name: "plain_method_call_in_an_ordinary_bool_branch", program: `
type Flag struct { Enabled bool; Count int }
func (value Flag) usable(n int, required bool) bool { return value.Enabled && required && n>value.Count }
func main() {
    value:=Flag{Enabled:true,Count:3}
    n:=4
    if value.usable(n+1,true) {fmt.Println(7)}
    if value.usable(n-1,true) {fmt.Println(90)} else {fmt.Println(8)}
}
`, want: "7\n8\n"},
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
			if strings.Contains(sla, "(value: Score") || strings.Contains(sla, "(value: Flag") ||
				strings.Contains(sla, "impl Score") || strings.Contains(sla, "impl Flag") {
				t.Errorf("value method must use existing scalar parameter slots, not a record receiver ABI:\n%s", sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
