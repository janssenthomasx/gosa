package main

import (
	"path/filepath"
	"testing"
)

func TestMainReturnOracle(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{name: "only_bare_return", source: "package main\nfunc main() { return }\n"},
		{name: "initialized_if_early_return", source: goPrintProgram + `
func stamp() int { fmt.Println(7); return 8 }
func main() {
    if n:=stamp(); n==8 { fmt.Println(n); return }
    fmt.Println(90)
}
`, want: "7\n8\n"},
		{name: "ordinary_if_early_return", source: goPrintProgram + `
func main() {
    n:=7
    if n==7 { fmt.Println(n); return }
    fmt.Println(90)
}
`, want: "7\n"},
		{name: "unmatched_if_still_continues", source: goPrintProgram + `
func main() {
    n:=7
    if n==0 { fmt.Println(90); return }
    fmt.Println(n)
}
`, want: "7\n"},
		{name: "main_last_statement_bare_return", source: goPrintProgram + `
func main() { fmt.Println(7); return }
`, want: "7\n"},
		{name: "main_dead_statement_after_return", source: goPrintProgram + `
func main() { fmt.Println(7); return; fmt.Println(90) }
`, want: "7\n"},
		{name: "bare_block_with_return", source: goPrintProgram + `
func main() {
    { fmt.Println(7); return }
    fmt.Println(90)
}
`, want: "7\n"},
		{name: "both_if_branches_return", source: goPrintProgram + `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    if n:=mark(7); n==7 { fmt.Println(n+1); return } else { fmt.Println(90); return }
}
`, want: "7\n8\n"},
		{name: "both_if_branches_return_with_dead_tail", source: goPrintProgram + `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    if n:=mark(7); n==0 { fmt.Println(90); return } else { fmt.Println(n+1); return }
    fmt.Println(91)
}
`, want: "7\n8\n"},
		{name: "ordinary_if_arm_dead_after_return", source: goPrintProgram + `
func main() {
    n:=7
    if n==7 { fmt.Println(n); return; fmt.Println(90) }
    fmt.Println(91)
}
`, want: "7\n"},
		{name: "switch_all_return_default_and_labels", source: goPrintProgram + `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    switch n:=mark(7); n { default: fmt.Println(90); return; case 7: fmt.Println(n+1); return }
    fmt.Println(91)
}
`, want: "7\n8\n"},
		{name: "switch_empty_default_falls_to_following_code", source: goPrintProgram + `
func main() {
    switch n:=7; n { case 0: fmt.Println(90); return }
    fmt.Println(7)
}
`, want: "7\n"},
		{name: "loop_conditional_return_and_continue", source: goPrintProgram + `
func main() {
    for i:=0;i<2;i++ {
        if i==0 { fmt.Println(7); continue }
        if i==1 { fmt.Println(8); return }
    }
    fmt.Println(90)
}
`, want: "7\n8\n"},
		{name: "loop_direct_return_followed_by_post", source: goPrintProgram + `
func main() {
    for i:=0;i<2;i++ { fmt.Println(i+7); return }
    fmt.Println(90)
}
`, want: "7\n"},
		{name: "loop_may_skip_direct_return", source: goPrintProgram + `
func main() {
    for i:=0;i<0;i++ { fmt.Println(90); return }
    fmt.Println(7)
}
`, want: "7\n"},
		{name: "integer_range_return", source: goPrintProgram + `
func mark(n int) int { fmt.Println(n); return n }
func main() {
    for i:=range mark(2) {
        if i==1 { fmt.Println(8); return }
        fmt.Println(i+7)
    }
    fmt.Println(90)
}
`, want: "2\n7\n8\n"},
		{name: "other_functions_no_main_abi", source: goPrintProgram + `
func before(n int) { if n>0 { fmt.Println(7); return }; fmt.Println(90) }
func main() {
    before(1)
    after(1)
    fmt.Println(answer())
    fmt.Println(word())
    if answer()==9 { return }
    fmt.Println(90)
}
func after(n int) { if n>0 { fmt.Println(8); return }; fmt.Println(90) }
func answer() int { return 9 }
func word() string { return "pear" }
`, want: "7\n8\n9\npear\n"},
		{name: "implicit_exit_control", source: goPrintProgram + `
func main() { fmt.Println(7) }
`, want: "7\n"},
		{name: "switch_guard_break_can_continue_main", source: goPrintProgram + `
func main() {
 n:=7
 switch n {
 case 7:
   if n==7 { break }
   fmt.Println(90)
   return
 default: return
 }
 fmt.Println(n)
}`, want: "7\n"},
		{name: "loop_post_still_runs_for_conditional_nonreturn", source: goPrintProgram + `
func main() {
 count:=0
 for i:=0;i<2;i++ {
   if i<0 { return }
   count++
 }
 fmt.Println(count)
}`, want: "2\n"},
		{name: "completed_channel_scope_then_return", source: goPrintProgram + `
func main() {
 {
  ch:=make(chan int,1)
  close(ch)
  fmt.Println(7)
 }
 return
}`, want: "7\n"},
		{name: "completed_scoped_select_then_return", source: goPrintProgram + `
func main() {
 {
  ch:=make(chan int,1)
  ch<-7
  close(ch)
  select { case v:=<-ch:fmt.Println(v); default:fmt.Println(90) }
 }
 return
}`, want: "7\n"},
		{name: "ordinary_infinite_form_exits_first_pass", source: goPrintProgram + `
func main() { for { fmt.Println(7); return } }`, want: "7\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeSemanticInput(t, dir, "main.go", tc.source)
			oracle := goOracle(t, dir, source)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, fixture expects %q", got, tc.want)
			}
			emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
