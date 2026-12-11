package main

import (
	"path/filepath"
	"testing"
)

func TestSelectBreakOracle(t *testing.T) {
	cases := []struct{ name, program string }{
		{name: "direct_break_in_arm_keeps_outer_loop", program: `
func main() {
    ch := make(chan int, 2)
    ch <- 1
    ch <- 2
    close(ch)
    i := 0
    for i < 2 {
        i++
        select {
        case v := <-ch:
            fmt.Println(v)
            break
            fmt.Println(999)
        }
        fmt.Println(10+i)
    }
    fmt.Println(99)
}
`},
		{name: "direct_break_at_top_level", program: `
func main() {
    ch := make(chan int, 1)
    ch <- 7
    close(ch)
    select {
        case v := <-ch: fmt.Println(v); break
    }
    fmt.Println(9)
}
`},
		{name: "guard_break_only_exits_select", program: `
func stop(v int) bool { fmt.Println(30+v); return v == 1 }
func main() {
    ch := make(chan int, 2)
    ch <- 1
    ch <- 2
    close(ch)
    i := 0
    for i < 2 {
        i++
        select {
        case v := <-ch:
            fmt.Println(v)
            if stop(v) { break }
            fmt.Println(8)
        }
        fmt.Println(10+i)
    }
    fmt.Println(99)
}
`},
		{name: "default_only_break_preserves_outer_loop", program: `
func main() {
    for i := 0; i < 2; i++ {
        select { default: fmt.Println(i); break; fmt.Println(999) }
        fmt.Println(50+i)
    }
}
`},
		{name: "nonblocking_receive_break_with_closed_channel", program: `
func main() {
    ch := make(chan bool, 1)
    ch <- false
    close(ch)
    for i := 0; i < 2; i++ {
        select {
        case v, ok := <-ch: fmt.Println(v); fmt.Println(ok); break
        default: fmt.Println(999)
        }
        fmt.Println(10+i)
    }
}
`},
		{name: "ordinary_continue_in_guarded_tail_still_runs_for_post", program: `
func main() {
    ch := make(chan int, 3)
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch)
    for i := 0; i < 3; i++ {
        select {
        case v := <-ch:
            if v == 1 { break }
            if v == 2 { continue }
            fmt.Println(v)
        default:
            fmt.Println(88)
        }
        fmt.Println(10+i)
    }
}
`},
		{name: "guard_still_runs_with_empty_tail", program: `
func stop() bool { fmt.Println(3); return true }
func main() {
    select { default: if stop() { break } }
    fmt.Println(9)
}
`},
		{name: "nested_loop_owns_its_break", program: `
func main() {
    ch := make(chan int, 1)
    ch <- 6
    select {
    case v := <-ch:
        k := 0
        for k < 2 {
            k++
            if k == 1 { break }
            fmt.Println(777)
        }
        fmt.Println(v)
    }
    fmt.Println(9)
}
`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}

func TestBlockingSelectEntryOrderOracle(t *testing.T) {
	cases := []struct{ name, program string }{
		{name: "channel_and_payload_effects_precede_unique_ready_receive", program: `
func handle(c chan int, n int) chan int { fmt.Println(n); return c }
func marker(n int) int { fmt.Println(n); return n }
func main() {
    blocked := make(chan int, 1)
    available := make(chan int, 1)
    empty := make(chan int, 1)
    blocked <- 9
    available <- 8
    select {
        case handle(blocked, 1) <- marker(2): fmt.Println(99)
        case v := <-handle(available, 3): fmt.Println(v)
        case <-handle(empty, 4): fmt.Println(98)
    }
}
`},
		{name: "unselected_send_still_evaluates_payload_in_arm_order", program: `
func marker(n int) int { fmt.Println(n); return n }
func main() {
    first := make(chan int, 1)
    second := make(chan int, 1)
    third := make(chan int, 1)
    first <- 33
    select {
        case first <- marker(1): fmt.Println(90)
        case second <- marker(2): fmt.Println(8)
        case <-third: fmt.Println(91)
    }
    v := <-second
    w := <-first
    fmt.Println(v)
    fmt.Println(w)
}
`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", goPrintProgram+tc.program)
			oracle := goOracle(t, dir, source)
			emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}

// Multiple simultaneously ready arms are a separate compatibility profile,
// not a byte-exact oracle: the pinned native backend scans in source order,
// while Go specifies a uniform pseudorandom choice among ready arms.
func TestBlockingSelectChoiceProfile(t *testing.T) {
	const program = `
func main() {
    first := make(chan int, 1)
    second := make(chan int, 1)
    first <- 1
    second <- 2
    select {
    case v := <-first: fmt.Println(v)
    case v := <-second: fmt.Println(v)
    }
}
`
	dir := t.TempDir()
	source := writeSemanticInput(t, dir, "main.go", goPrintProgram+program)
	checkReady := func(t *testing.T, label string, trace []byte) {
		t.Helper()
		switch string(trace) {
		case "1\n", "2\n":
			t.Logf("%s chose ready arm %q", label, trace)
		default:
			t.Errorf("%s must choose exactly one of the two ready arms, got %q", label, trace)
		}
	}
	checkReady(t, "Go", goOracle(t, dir, source))
	emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
	t.Run("native_profile", func(t *testing.T) {
		checkReady(t, "native", nativeSemanticOutput(t, dir))
	})
}
