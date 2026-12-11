package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestChannelRangeOracle(t *testing.T) {
	tests := []struct{ name, program string }{
		{
			name: "closed_buffer_drains_in_order",
			program: `
func main() {
	ch := make(chan int, 3)
	ch <- 3
	ch <- 4
	ch <- 0
	close(ch)
	for v := range ch { fmt.Println(v) }
}
`,
		},
		{
			name: "empty_closed_channel_has_no_iteration",
			program: `
func main() {
	ch := make(chan int)
	close(ch)
	for v := range ch { fmt.Println(v) }
	fmt.Println(17)
}
`,
		},
		{
			name: "false_payload_does_not_signal_close",
			program: `
func main() {
	ch := make(chan bool, 2)
	ch <- false
	ch <- true
	close(ch)
	for v := range ch { fmt.Println(v) }
}
`,
		},
		{
			name: "assignment_reuses_loop_variable_without_closed_overwrite",
			program: `
func main() {
	ch := make(chan int, 1)
	ch <- 8
	close(ch)
	v := 99
	for v = range ch { fmt.Println(v) }
	fmt.Println(v)
}
`,
		},
		{
			name: "continue_receives_next_and_break_leaves_remaining_payload",
			program: `
func main() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	for v := range ch {
		if v == 1 { continue }
		fmt.Println(v)
		break
	}
	last, ok := <-ch
	fmt.Println(last)
	fmt.Println(ok)
}
`,
		},
		{
			name: "range_without_variable_consumes_messages",
			program: `
func main() {
	ch := make(chan int, 2)
	ch <- 3
	ch <- 4
	close(ch)
	n := 0
	for range ch { n++; continue }
	fmt.Println(n)
}
`,
		},
		{
			name: "receive_only_parameter_uses_same_scalar_contract",
			program: `
func drain(ch <-chan int) {
	for v := range ch { fmt.Println(v) }
}
func main() {
	ch := make(chan int, 2)
	ch <- 3
	ch <- 4
	close(ch)
	drain(ch)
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
			if strings.Count(sla, `@import "sa_std/mem.sa"`) != 1 || !strings.Contains(sla, ".recv();") {
				t.Errorf("wanted one scoped receive macro import and an SLA receive loop:\n%s", sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
