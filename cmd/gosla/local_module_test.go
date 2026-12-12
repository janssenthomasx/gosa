package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/layola13/gosa/internal/gosla"
)

const leafModuleHeader = "module example.test/gsa_c08\n\ngo 1.24\n"

func writeLeafModule(t *testing.T, dir, main, leaf string) string {
	t.Helper()
	writeSemanticInput(t, dir, "go.mod", leafModuleHeader)
	sub := filepath.Join(dir, "mathbox")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSemanticInput(t, sub, "mathbox.go", leaf)
	return writeSemanticInput(t, dir, "main.go", main)
}

func projectGoOracle(t *testing.T, dir string) []byte {
	t.Helper()
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	exe := "go-oracle"
	if runtime.GOOS == "windows" {
		goBin += ".exe"
		exe += ".exe"
	}
	checkCommand(t, dir, goBin, "build", "-o", exe, ".")
	return checkCommand(t, dir, filepath.Join(dir, exe))
}

func offlineProjectGo(t *testing.T) {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOTOOLCHAIN", "local")
}

func TestOrdinaryLocalModuleScalarOracle(t *testing.T) {
	offlineProjectGo(t)
	cases := []struct{ name, main, leaf, want string }{
		{
			name: "qualified_export_with_existing_entry_point",
			main: `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
func main(){fmt.Println(mathbox.Score(4,3))}
`,
			leaf: `package mathbox
func Score(base,factor int) int {return base*factor+2}
`, want: "14\n",
		},
		{
			name: "checked_package_alias_and_bool_result",
			main: `package main
import ("fmt"; m "example.test/gsa_c08/mathbox")
func main(){fmt.Println(m.Ready(7,true));fmt.Println(m.Ready(2,true));fmt.Println(m.Ready(7,false))}
`,
			leaf: `package checker
func Ready(n int, enabled bool) bool {return enabled && n>4}
`, want: "true\nfalse\nfalse\n",
		},
		{
			name: "same_exported_name_and_generated_name_stay_distinct",
			main: `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
func Score(n int) int {return n+5}
func __t1(n int) int {return n+2}
func main(){fmt.Println(Score(7));fmt.Println(mathbox.Score(7));fmt.Println(__t1(7))}
`,
			leaf: `package mathbox
func Score(n int) int {return n*2}
`, want: "12\n14\n9\n",
		},
		{
			name: "pure_integer_argument_retains_go_signed_arithmetic",
			main: `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
func main(){xs:=[]int{7,8};n:=len(xs);fmt.Println(mathbox.Offset(n-5))}
`,
			leaf: `package mathbox
func Offset(n int) int {return n-2}
`, want: "-5\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeLeafModule(t, dir, tc.main, tc.leaf)
			oracle := projectGoOracle(t, dir)
			if got := string(oracle); got != tc.want {
				t.Fatalf("Go stdout = %q, want %q", got, tc.want)
			}
			sla := emitSemanticInput(t, source, filepath.Join(dir, "main.sla"))
			if strings.Contains(sla, "example.test/") || strings.Contains(sla, "mathbox.") {
				t.Errorf("the resolved function should be an internal ordinary SLA function:\n%s", sla)
			}
			t.Run("native", func(t *testing.T) { checkNativeOracle(t, dir, oracle) })
		})
	}
}

func TestLocalModuleProfileBoundaries(t *testing.T) {
	offlineProjectGo(t)
	const head = `package main
import ("fmt"; "example.test/gsa_c08/mathbox")
`
	const normal = head + "func main(){fmt.Println(mathbox.Score(7))}\n"
	const pure = "package mathbox\nfunc Score(n int) int {return n}\n"
	cases := []struct {
		name, main, leaf, want, fingerprint string
		moreFile                            bool
	}{
		{name: "dependency_global", main: normal, leaf: "package mathbox\nvar n = 7\nfunc Score(k int) int{return n+k}\n",
			want: "14\n", fingerprint: "without imports, globals or compiler directives"},
		{name: "dependency_build_directive", main: normal, leaf: "//go:build !ignore\n\n" + pure,
			want: "7\n", fingerprint: "without imports, globals or compiler directives"},
		{name: "multiple_companion_sources", main: normal, leaf: pure, moreFile: true,
			want: "7\n", fingerprint: "one platform-neutral Go source file"},
		{name: "qualified_function_value", main: head + "func main(){f:=mathbox.Score;fmt.Println(f(7))}\n", leaf: pure,
			want: "7\n", fingerprint: "local module function values are not yet supported"},
		{name: "effectful_argument", main: head + "func mark() int {fmt.Println(8);return 7}\nfunc main(){fmt.Println(mathbox.Score(mark()))}\n",
			leaf: pure, want: "8\n7\n", fingerprint: "local module call arguments currently require pure int/bool expressions"},
		{name: "unqualified_dot_import", main: "package main\nimport (\"fmt\"; . \"example.test/gsa_c08/mathbox\")\nfunc main(){fmt.Println(Score(7))}\n",
			leaf: pure, want: "7\n", fingerprint: "local module package requires a named qualified import"},
		{name: "multiple_main_initializers", main: head + "func init(){fmt.Println(8)}\nfunc init(){fmt.Println(9)}\nfunc main(){fmt.Println(mathbox.Score(7))}\n",
			leaf: pure, want: "8\n9\n7\n", fingerprint: "at most one init per package"},
		{name: "multiple_companion_initializers", main: normal,
			leaf: "package mathbox\nimport \"fmt\"\nfunc init(){fmt.Println(8)}\nfunc Score(n int) int {return n}\nfunc init(){fmt.Println(9)}\n",
			want: "8\n9\n7\n", fingerprint: "at most one init per package"},
		{name: "computed_init_argument", main: head + "func mark() int{fmt.Println(8);return 9}\nfunc init(){fmt.Println(mark())}\nfunc main(){fmt.Println(mathbox.Score(7))}\n",
			leaf: pure, want: "8\n9\n7\n", fingerprint: "init body requires only fmt.Println"},
		{name: "wide_print_in_init", main: head + "func init(){fmt.Println(8,9)}\nfunc main(){fmt.Println(mathbox.Score(7))}\n",
			leaf: pure, want: "8 9\n7\n", fingerprint: "init body requires only fmt.Println"},
		{name: "referenced_entry_would_repeat_init", main: head + "func init(){fmt.Println(8)}\nfunc callback(){main()}\nfunc main(){fmt.Println(mathbox.Score(7))}\n",
			leaf: pure, want: "8\n7\n", fingerprint: "source references to the main entry function"},
		{name: "unresolved_additional_main_import", main: "package main\nimport (\"fmt\"; _ \"strings\"; \"example.test/gsa_c08/mathbox\")\nfunc init(){fmt.Println(8)}\nfunc main(){fmt.Println(mathbox.Score(7))}\n",
			leaf: pure, want: "8\n7\n", fingerprint: "init permits only the companion and ordinary fmt imports"},
		{name: "alias_of_standard_fmt_in_companion_init", main: normal,
			leaf: "package mathbox\nimport f \"fmt\"\nfunc init(){f.Println(8)}\nfunc Score(n int) int{return n}\n",
			want: "8\n7\n", fingerprint: "except fmt for a supported init"},
		{name: "package_variable_initializer", main: head + "var score=mathbox.Score(7)\nfunc init(){fmt.Println(8)}\nfunc main(){fmt.Println(score)}\n",
			leaf: pure, want: "8\n7\n", fingerprint: "top-level var declarations not yet supported"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := writeLeafModule(t, dir, tc.main, tc.leaf)
			if tc.moreFile {
				writeSemanticInput(t, filepath.Join(dir, "mathbox"), "other.go", "package mathbox\nfunc Extra() int {return 8}\n")
			}
			if got := string(projectGoOracle(t, dir)); got != tc.want {
				t.Fatalf("Go stdout = %q, want %q", got, tc.want)
			}
			_, err := gosla.Transpile(source)
			var refuse *gosla.Refusal
			if !errors.As(err, &refuse) || !refuse.Pos.IsValid() || !strings.Contains(refuse.Msg, tc.fingerprint) {
				t.Errorf("wanted a positioned refusal containing %q, got %v", tc.fingerprint, err)
			}
			out := filepath.Join(dir, "main.sla")
			if rc := runMain([]string{"emit", source, "-o", out}); rc != 1 {
				t.Errorf("gosla emit exit = %d, want 1", rc)
			}
			if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("refused project wrote output: %v", err)
			}
		})
	}
}
