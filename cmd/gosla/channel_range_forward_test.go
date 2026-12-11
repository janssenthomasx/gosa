package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestForwardedChannelRangeOracle(t *testing.T) {
	tests := []struct{ name, call, program string }{
		{
			name: "effects_once_before_first_receive_preserving_caller_handle",
			call: "wrap(ch, marker())",
			program: `
func marker() int { fmt.Println(5); return 6 }
func source(ch chan int) chan int { fmt.Println(7); return ch }
func wrap(ch chan int, value int) chan int {
	fmt.Println(value)
	return source(ch)
}
func main() {
	ch := make(chan int, 3)
	ch <- 0
	ch <- 2
	ch <- 3
	close(ch)
	for v := range wrap(ch, marker()) {
		if v == 0 { continue }
		fmt.Println(v)
		break
	}
	rest, ok := <-ch
	fmt.Println(rest)
	fmt.Println(ok)
}
`,
		},
		{
			name: "receive_only_bool_keeps_false_payload",
			call: "wrap(ch)",
			program: `
func main() {
	ch := make(chan bool, 2)
	ch <- false
	ch <- true
	close(ch)
	for v := range (wrap(ch)) { fmt.Println(v) }
}
func wrap(ch <-chan bool) <-chan bool { fmt.Println(8); return (source(ch)) }
func source(ch <-chan bool) <-chan bool { fmt.Println(9); return ch }
`,
		},
		{
			name: "empty_closed_channel_still_calls_both_functions",
			call: "wrap(ch)",
			program: `
func source(ch chan int) chan int { fmt.Println(7); return ch }
func wrap(ch chan int) chan int { fmt.Println(6); return source(ch) }
func main() {
	ch := make(chan int)
	close(ch)
	for range wrap(ch) { fmt.Println(99) }
	fmt.Println(17)
}
`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, path)
			sla := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
			call := strings.Index(sla, tc.call)
			loop := strings.Index(sla, "while true {")
			if strings.Count(sla, tc.call) != 1 || call < 0 || loop <= call ||
				strings.Count(sla, "return source(ch);") != 1 {
				t.Errorf("wanted one forwarding call and one evaluation of the operand before the receive loop:\n%s", sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
