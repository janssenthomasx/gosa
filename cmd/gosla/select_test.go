package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectDefaultOracle(t *testing.T) {
	const sendSelect = `
	select {
	default:
		fmt.Println(0)
	case ch <- marker(7):
		fmt.Println(1)
	}
	v := <-ch
	fmt.Println(v)
`
	const recvSelect = `
	select {
	case v, ok := <-ch:
		fmt.Println(v)
		fmt.Println(ok)
	default:
		fmt.Println(0)
	}
`
	cases := []struct {
		name, setup, selection, control string
	}{
		{
			name:      "send_ready_prefers_communication",
			selection: sendSelect,
			control:   "v := marker(7); ch <- v; fmt.Println(1); actual := <-ch; fmt.Println(actual)",
		},
		{
			name:      "send_full_selects_default_but_evaluates_rhs",
			setup:     "ch <- 99",
			selection: sendSelect,
			control:   "_ = marker(7); fmt.Println(0); actual := <-ch; fmt.Println(actual)",
		},
		{
			name:      "receive_ready_prefer_communication",
			setup:     "ch <- 8",
			selection: recvSelect,
			control:   "actual := <-ch; fmt.Println(actual); fmt.Println(true)",
		},
		{
			name:      "receive_absent_selects_default",
			selection: recvSelect,
			control:   "_ = ch; fmt.Println(0)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			prefix := goPrintProgram + `
func marker(x int) int { fmt.Println(x); return x }
func main() {
	ch := make(chan int, 1)
` + tc.setup + "\n"
			path := writeSemanticInput(t, dir, "main.go", prefix+tc.selection+"}\n")
			controlPath := writeSemanticInput(t, dir, "control.go", prefix+tc.control+"\n}\n")
			oracle := goOracle(t, dir, path)
			if control := goOracle(t, dir, controlPath); !bytes.Equal(control, oracle) {
				t.Fatalf("Go select and explicit control disagree: %q vs %q", oracle, control)
			}
			target := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
			if !strings.Contains(target, "default {") {
				t.Errorf("missing SLA default arm:\n%s", target)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
	t.Run("default_without_communication", func(t *testing.T) {
		dir := t.TempDir()
		path := writeSemanticInput(t, dir, "main.go", goPrintProgram+`
func main() { select { default: fmt.Println(1) }; fmt.Println(2) }
`)
		oracle := goOracle(t, dir, path)
		target := emitSemanticInput(t, path, filepath.Join(dir, "main.sla"))
		if strings.Contains(target, "select {") || strings.Contains(target, "sa_std/task.sai") {
			t.Errorf("default-only select should lower to a block without a runtime call:\n%s", target)
		}
		t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
	})
}
