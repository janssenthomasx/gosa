package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestScopedReceiveOracle(t *testing.T) {
	cases := []struct {
		name, program, want string
		imports             int
	}{
		{name: "bare_buffered_int_single_binding", program: `
func main(){
    outside:=90
    {ch:=make(chan int,1);ch<-7;close(ch);n:=<-ch;fmt.Println(n)}
    fmt.Println(outside)
}
`, want: "7\n90\n", imports: 1},
		{name: "bare_single_receive_after_close_with_no_send", program: `
func main(){
    {ch:=make(chan int,1);close(ch);n:=<-ch;fmt.Println(n)}
    fmt.Println(99)
}
`, want: "0\n99\n", imports: 1},
		{name: "bare_bool_comma_ok_distinguishes_false_payload_and_close", program: `
func main(){
    {ch:=make(chan bool,1);ch<-false;close(ch);b,ok:=<-ch;fmt.Println(b);fmt.Println(ok);v,open:=<-ch;fmt.Println(v);fmt.Println(open)}
    fmt.Println(99)
}
`, want: "false\ntrue\nfalse\nfalse\n99\n", imports: 1},
		{name: "receive_under_generated_if_initializer_scope", program: `
func main(){
    ch:=make(chan int,1);close(ch)
    if k:=1;k==1 {v,ok:=<-ch;fmt.Println(v);fmt.Println(ok)} else {fmt.Println(90)}
    fmt.Println(99)
}
`, want: "0\nfalse\n99\n", imports: 1},
		{name: "receive_under_generated_for_initializer_scope", program: `
func main(){
    ch:=make(chan int,1);close(ch)
    for i:=0;i<2;i++ {v,ok:=<-ch;fmt.Println(v);fmt.Println(ok)}
    fmt.Println(99)
}
`, want: "0\nfalse\n0\nfalse\n99\n", imports: 1},
		{name: "receive_before_tuple_argument_expansion_after_channel_scope", program: `
func pair(n int) (int,bool) {fmt.Println(n);return n,true}
func sink(n int,b bool) (int,bool) {return n+1,b}
func forward() (int,bool) {
    {ch:=make(chan int,1);ch<-7;close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)}
    return sink(pair(8))
}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`, want: "7\ntrue\n8\n9\ntrue\n", imports: 1},
		{name: "top_level_receive_retains_inferred_import", program: `
func main(){
    ch:=make(chan int,1);close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)
}
`, want: "0\nfalse\n", imports: 0},
		{name: "bare_channel_close_without_io_needs_no_import", program: `
func main(){
    {ch:=make(chan int,1);close(ch);fmt.Println(8)}
    fmt.Println(99)
}
`, want: "8\n99\n", imports: 0},
		{name: "bare_scalar_block_needs_no_import", program: `
func main(){ {n:=7;fmt.Println(n)};fmt.Println(99) }
`, want: "7\n99\n", imports: 0},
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
