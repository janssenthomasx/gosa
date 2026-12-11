package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/layola13/gosa/internal/gosla"
)

func TestScalarTupleForwardingOracle(t *testing.T) {
	cases := []struct{ name, program, want string }{
		{name: "forwarding_order_and_tuple_header_caller", program: `
func stamp(n int) int {fmt.Println(n);return n}
func observe(b bool) bool {fmt.Println(b);return b}
func pair(n int,b bool) (int,bool) {return stamp(n+1),observe(b)}
func forward(n int) (int,bool) { return pair(stamp(n+1),observe(n>0)) }
func main(){if n,ok:=forward(stamp(7));ok {fmt.Println(n)}}
`, want: "7\n8\ntrue\n9\ntrue\n9\n"},
		{name: "forward_mixed_bool_int_signed_layout", program: `
func pair(n int) (bool,int) {fmt.Println(n);return n>0,n-8589934597}
func forward(n int) (bool,int) {return pair(n)}
func main(){n:=7;b:=false;b,n=forward(n);fmt.Println(b);fmt.Println(n)}
`, want: "7\ntrue\n-8589934590\n"},
		{name: "forward_chain_and_repeated_assignment_target", program: `
func stamp(n int) int {fmt.Println(n);return n}
func pair(n int) (int,int) {return stamp(n),stamp(n+1)}
func mid(n int) (int,int) {return pair(stamp(n))}
func forward(n int) (int,int) {return mid(stamp(n+1))}
func main(){n:=6;n,n=forward(n);fmt.Println(n)}
`, want: "7\n7\n7\n8\n8\n"},
		{name: "parenthesized_direct_symbol_in_scoped_return", program: `
func stamp(n int) int {fmt.Println(n);return n}
func pair(n int) (int,bool) {return stamp(n),true}
func forward(n int) (int,bool) {
    if key:=stamp(n); key>=0 {return (pair)(stamp(key+1))}
    return -7,false
}
func main(){n,b:=forward(7);fmt.Println(n);fmt.Println(b);n,b=forward(-1);fmt.Println(n);fmt.Println(b)}
`, want: "7\n8\n8\n8\ntrue\n-1\n-7\nfalse\n"},
		{name: "recursive_forwarding_finite_base_case", program: `
func stamp(n int) int {fmt.Println(n);return n}
func down(n int) (int,bool) {
    if n==0 {return 7,true}
    return down(stamp(n-1))
}
func main(){n,b:=down(3);fmt.Println(n);fmt.Println(b)}
`, want: "2\n1\n0\n7\ntrue\n"},
		{name: "whole_array_length_argument_evaluates_after_left_arg", program: `
func stamp(n int) int {fmt.Println(n);return n}
func dims() [2]int {fmt.Println(8);return [2]int{1,2}}
func pair(a,b int) (int,bool) {return stamp(a+b),stamp(b)>1}
func forward() (int,bool) {return pair(stamp(7),len(dims()))}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`, want: "7\n8\n9\n2\n9\ntrue\n"},
		{name: "signed_and_short_circuit_forwarded_arguments", program: `
func probe() bool {fmt.Println(90);return true}
func pair(n int,b bool) (int,bool) {return n,b}
func forward() (int,bool) {
    xs:=[]int{9}
    return pair((len(xs)-6)/2,false&&probe())
}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`, want: "-2\nfalse\n"},
		{name: "discard_forwarded_outputs_not_effects", program: `
func pair(n int) (int,bool) {fmt.Println(n);return n,true}
func forward(n int) (int,bool) {return pair(n+1)}
func main(){_,_=forward(7);fmt.Println(99)}
`, want: "8\n99\n"},
		{name: "control_ordinary_tuple_path_unchanged", program: `
func stamp(n int) int {fmt.Println(n);return n}
func pair(n int) (int,bool) {return stamp(n+1),n==7}
func main(){if n,b:=pair(stamp(7)); b {fmt.Println(n)}}
`, want: "7\n8\n8\n"},
		{name: "completed_channel_scope_before_forward_is_allowed", program: `
func pair(n int) (int,bool) {return n,true}
func forward() (int,bool) {
    {c:=make(chan int,1);close(c);fmt.Println(7)}
    return pair(8)
}
func main(){n,b:=forward();fmt.Println(n);fmt.Println(b)}
`, want: "7\n8\ntrue\n"},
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

func TestScalarTupleForwardingTypeOrderRejected(t *testing.T) {
	dir := t.TempDir()
	source := writeSemanticInput(t, dir, "main.go", `package main
func pair() (bool,int) {return true,7}
func forward() (int,bool) {return pair()}
func main(){_,_=forward()}
`)
	want := "as int value in return statement"
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBin += ".exe"
	}
	cmd := exec.Command(goBin, "build", "-o", filepath.Join(dir, "program"), source)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), want) {
		t.Fatalf("expected official Go to reject reversed types: %v\n%s", err, out)
	}
	if _, err := gosla.Transpile(source); err == nil || !strings.Contains(err.Error(), "go/types:") || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected GSA Go type checking to reject reversed types: %v", err)
	}
}
