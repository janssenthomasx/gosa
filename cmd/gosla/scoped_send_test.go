package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestScopedSendOracle(t *testing.T) {
	cases := []struct {
		name, program, want string
		imports             int
	}{
		{name: "bare_buffered_send_keeps_operand_effect", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main(){
    {ch:=make(chan int,1);ch<-stamp(7);close(ch);fmt.Println(8)}
    fmt.Println(99)
}
`, want: "7\n8\n99\n", imports: 1},
		{name: "bare_bool_sends_keep_short_circuit_and_order", program: `
func stamp(v bool) bool {fmt.Println(v);return v}
func skip() bool {fmt.Println(90);return true}
func main(){
    {ch:=make(chan bool,2);ch<-stamp(false&&skip());ch<-stamp(true||skip());close(ch)}
    fmt.Println(99)
}
`, want: "false\ntrue\n99\n", imports: 1},
		{name: "send_under_generated_if_scopes_stays_conditional", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main(){
    ch:=make(chan int,1)
    if k:=stamp(7);k==7 {ch<-stamp(8)}
    if k:=stamp(9);k==7 {ch<-stamp(90)}
    close(ch)
    fmt.Println(99)
}
`, want: "7\n8\n9\n99\n", imports: 1},
		{name: "send_under_generated_for_scope_occurs_each_iteration", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main(){
    ch:=make(chan int,2)
    for i:=0;i<2;i++ {ch<-stamp(i+7)}
    close(ch)
    fmt.Println(99)
}
`, want: "7\n8\n99\n", imports: 1},
		{name: "send_under_generated_switch_scope_only_in_selected_arm", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main(){
    ch:=make(chan int,1)
    switch n:=stamp(7); n {
    default: ch<-stamp(90)
    case 7: ch<-stamp(8)
    }
    close(ch)
    fmt.Println(99)
}
`, want: "7\n8\n99\n", imports: 1},
		{name: "control_top_level_send_retains_inferred_import", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main(){
    ch:=make(chan int,1);ch<-stamp(7);close(ch);fmt.Println(99)
}
`, want: "7\n99\n", imports: 0},
		{name: "control_bare_channel_close_without_io_needs_no_import", program: `
func main() {
    {ch:=make(chan int,1);close(ch);fmt.Println(7)}
    fmt.Println(99)
}
`, want: "7\n99\n", imports: 0},
		{name: "control_p26_receive_keeps_one_import_and_original_payload", program: `
func stamp(n int) int {fmt.Println(n);return n}
func main(){
    {ch:=make(chan int,1);ch<-stamp(7);close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)}
    fmt.Println(99)
}
`, want: "7\n7\ntrue\n99\n", imports: 1},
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
			if got := strings.Count(sla, `@import "sa_std/mem.sa"`); got != tc.imports {
				t.Errorf("explicit mem.sa imports = %d, want %d:\n%s", got, tc.imports, sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
