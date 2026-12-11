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

func TestComputedChannelRangeOracle(t *testing.T) {
	tests := []struct{ name, call, program string }{
		{
			name: "drains_borrowed_int_channel_and_keeps_original_handle",
			call: "source(ch)",
			program: `
func source(ch chan int) chan int { fmt.Println(7); return ch }
func main() {
	ch := make(chan int, 3)
	ch <- 3
	ch <- 0
	ch <- 4
	close(ch)
	for v := range source(ch) { fmt.Println(v) }
	rest, ok := <-ch
	fmt.Println(rest)
	fmt.Println(ok)
}
`,
		},
		{
			name: "parenthesized_receive_only_bool_call",
			call: "source(ch)",
			program: `
func main() {
	ch := make(chan bool, 2)
	ch <- false
	ch <- true
	close(ch)
	for v := range (source(ch)) { fmt.Println(v) }
}
func source(ch <-chan bool) <-chan bool { fmt.Println(8); return ch }
`,
		},
		{
			name: "empty_channel_still_evaluates_operand_without_variable",
			call: "source(ch)",
			program: `
func source(ch chan int) chan int { fmt.Println(7); return ch }
func main() {
	ch := make(chan int)
	close(ch)
	for range source(ch) { fmt.Println(99) }
	fmt.Println(17)
}
`,
		},
		{
			name: "selection_and_scalar_argument_once_before_continue_and_break",
			call: "source(first, second, choose())",
			program: `
func choose() bool { fmt.Println(6); return true }
func source(first, second chan int, takeFirst bool) chan int {
	fmt.Println(7)
	if takeFirst { return first }
	return second
}
func main() {
	first := make(chan int, 3)
	second := make(chan int, 1)
	first <- 1
	first <- 2
	first <- 3
	second <- 4
	close(first)
	close(second)
	for first := range source(first, second, choose()) {
		if first == 1 { continue }
		fmt.Println(first)
		break
	}
	v := <-first
	w := <-second
	fmt.Println(v)
	fmt.Println(w)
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
			if strings.Count(sla, tc.call) != 1 || call < 0 || loop <= call {
				t.Errorf("wanted one channel operand evaluation before the receive loop:\n%s", sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
