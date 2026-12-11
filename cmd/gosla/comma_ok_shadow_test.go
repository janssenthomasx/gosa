package main

import (
	"path/filepath"
	"testing"
)

func TestBareCommaOKShadowOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "archived_closed_int_receive_shadows_outer_ok", program: `func main(){ok:=true;{ch:=make(chan int,1);close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)};fmt.Println(ok)}`, want: "0\nfalse\ntrue\n"},
		{name: "two_buffered_receive_targets_shadow_outer_scalars", program: `
func main() {
    n:=90;ok:=false
    {ch:=make(chan int,1);ch<-7;close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)}
    fmt.Println(n);fmt.Println(ok)
}
`, want: "7\ntrue\n90\nfalse\n"},
		{name: "false_payload_not_closed_and_both_outer_bools_restored", program: `
func main() {
    value:=true; ok:=false
    {
        ch:=make(chan bool,1);ch<-false;close(ch)
        value,ok:=<-ch;fmt.Println(value);fmt.Println(ok)
        next,open:=<-ch;fmt.Println(next);fmt.Println(open)
    }
    fmt.Println(value);fmt.Println(ok)
}
`, want: "false\ntrue\nfalse\nfalse\ntrue\nfalse\n"},
		{name: "blank_value_does_not_create_or_rewrite_a_go_object", program: `
func main(){
    ok:=true
    {ch:=make(chan int,1);close(ch);_,ok:=<-ch;fmt.Println(ok)}
    fmt.Println(ok)
}
`, want: "false\ntrue\n"},
		{name: "blank_ok_keeps_scalar_value_shadow_local", program: `
func main(){
    n:=90
    {ch:=make(chan int,1);ch<-7;close(ch);n,_:=<-ch;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n90\n"},
		{name: "selected_inner_block_only_then_returns_outer_value", program: `
func value(take bool) int {
    n:=90
    if take {
        {ch:=make(chan int,1);ch<-7;close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)}
    }
    return n
}
func main(){fmt.Println(value(false));fmt.Println(value(true))}
`, want: "90\n7\ntrue\n90\n"},
		{name: "control_unshadowed_bare_comma_ok_receive", program: `
func main(){
    {ch:=make(chan int,1);close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)}
    fmt.Println(99)
}
`, want: "0\nfalse\n99\n"},
		{name: "control_prior_single_receive_shadow", program: `
func main(){
    n:=90
    {ch:=make(chan int,1);ch<-7;close(ch);n:=<-ch;fmt.Println(n)}
    fmt.Println(n)
}
`, want: "7\n90\n"},
		{name: "control_unscoped_receive_with_inferred_import", program: `
func main(){
    ch:=make(chan bool,1);ch<-false;close(ch);n,ok:=<-ch;fmt.Println(n);fmt.Println(ok)
}
`, want: "false\ntrue\n"},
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
