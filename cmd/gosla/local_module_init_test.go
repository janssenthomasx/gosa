package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestOrdinaryLocalModuleInitOracle(t *testing.T) {
	offlineProjectGo(t)
	cases := []struct {
		name, main, leaf, want string
		inits                  int
	}{
		{
			name: "companion_then_main_then_entry",
			main: `package main

import (
    "fmt"
    "example.test/gsa_c08/mathbox"
)

func init(){ fmt.Println(9) }

func main() {
    fmt.Println(mathbox.Score(4, 3))
}
`,
			leaf: `package mathbox

import "fmt"

func init(){ fmt.Println(8) }

func Score(base, factor int) int {
    return base*factor + 2
}
`,
			want: "8\n9\n14\n", inits: 2,
		},
		{
			name: "main_init_only_after_entry_declaration",
			main: `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
func main(){fmt.Println(mathbox.Score(7));return}
func init(){fmt.Println(8)}
`,
			leaf: `package mathbox
func Score(n int) int {return n}
`,
			want: "8\n7\n", inits: 1,
		},
		{
			name: "companion_init_only",
			main: `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
func main(){fmt.Println(mathbox.Score(7))}
`,
			leaf: `package mathbox
import "fmt"
func init(){fmt.Println(8)}
func Score(n int) int{return n}
`,
			want: "8\n7\n", inits: 1,
		},
		{
			name: "ordered_statements_alias_repeated_export_and_fresh_names",
			main: `package main
import ("fmt"; box "example.test/gsa_c08/mathbox")
func __t1(n int) int{return n+1}
func main(){fmt.Println(box.Score(7));fmt.Println(box.Score(8));fmt.Println(__t1(8))}
func init(){fmt.Println(false);fmt.Println(9)}
`,
			leaf: `package mathbox
import "fmt"
func Score(n int) int {return n}
func init(){fmt.Println(-8);fmt.Println(true)}
`,
			want: "-8\ntrue\nfalse\n9\n7\n8\n9\n", inits: 2,
		},
		{
			name: "empty_companion_init",
			main: `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
func main(){fmt.Println(mathbox.Score(7))}
`,
			leaf: `package mathbox
func init(){}
func Score(n int) int{return n}
`,
			want: "7\n", inits: 1,
		},
	}
	helperRE := regexp.MustCompile(`(?m)^fn (__t[0-9]+)\(\) -> void \{$`)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeLeafModule(t, dir, tc.main, tc.leaf)
			oracle := projectGoOracle(t, dir)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, want %q", got, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			calls := helperRE.FindAllStringSubmatch(sla, -1)
			_, entry, found := strings.Cut(sla, "fn main() -> i32 {\n")
			if !found || len(calls) != tc.inits || strings.Contains(sla, "fn init(") {
				t.Fatalf("expected one private void helper per initializer and a real main entry:\n%s", sla)
			}
			for _, match := range calls {
				call := "    " + match[1] + "();\n"
				if !strings.HasPrefix(entry, call) || strings.Count(sla, call) != 1 {
					t.Fatalf("entry should call each init once in dependency order:\n%s", sla)
				}
				entry = strings.TrimPrefix(entry, call)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}
