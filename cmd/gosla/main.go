// gosla — go → sla frontend CLI (thin dispatch).
// Usage: gosla emit <file.go> [-o <out.sla>]
//        gosla check <file.gsa>
// Exit: 0 ok, 1 refused (positioned diagnostic on stderr), 2 usage/IO error.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/layola13/gosa/internal/gosla"
)

func main() {
	os.Exit(runMain(os.Args[1:]))
}

func runMain(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gosla emit <file.go> [-o <out.sla>]")
		fmt.Fprintln(os.Stderr, "       gosla check <file.gsa>")
		return 2
	}
	switch args[0] {
	case "emit":
		return runEmit(args[1:])
	case "check":
		return runCheck(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "gosla: unknown command %q\n", args[0])
		fmt.Fprintln(os.Stderr, "usage: gosla emit <file.go> [-o <out.sla>]")
		fmt.Fprintln(os.Stderr, "       gosla check <file.gsa>")
		return 2
	}
}

func runEmit(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: gosla emit <file.go> [-o <out.sla>]")
		return 2
	}
	src := args[0]
	out := ""
	for i := 1; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			out = args[i+1]
			i++
		} else {
			fmt.Fprintf(os.Stderr, "gosla: unknown flag %q\n", args[i])
			return 2
		}
	}
	if out == "" {
		out = src[:len(src)-3] + ".sla"
	}
	sla, err := gosla.Transpile(src)
	if err != nil {
		if re, ok := err.(*gosla.Refusal); ok {
			fmt.Fprintln(os.Stderr, re.Error())
			return 1
		}
		fmt.Fprintln(os.Stderr, "gosla:", err)
		return 2
	}
	if err := os.WriteFile(out, []byte(sla), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gosla:", err)
		return 2
	}
	return 0
}

// runCheck verifies a .gsa corpus source. The .gsa extension belongs to
// this frontend: the sa host dispatches host verbs by extension and owns
// only .sa/.sla, so a .gsa file is checked here, by routing it to the sla
// frontend through its explicit plugin path (sa sla check). The sla
// compiler's own diagnostic is passed through unchanged; a failed check
// is a refusal (exit 1), a wrong extension or a missing frontend is a
// usage/IO error (exit 2). The sa host binary is GOSLA_SA when set
// (the demos/run.sh convention), else "sa" from PATH.
func runCheck(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: gosla check <file.gsa>")
		return 2
	}
	path := args[0]
	if !strings.HasSuffix(path, ".gsa") {
		fmt.Fprintf(os.Stderr, "gosla: check: %s: not a .gsa source: gosla check owns .gsa files; .sla/.sa sources belong to the sla/sa frontends\n", path)
		return 2
	}
	if info, err := os.Stat(path); err != nil {
		fmt.Fprintln(os.Stderr, "gosla:", err)
		return 2
	} else if info.IsDir() {
		fmt.Fprintf(os.Stderr, "gosla: check: %s: is a directory\n", path)
		return 2
	}
	sa := os.Getenv("GOSLA_SA")
	if sa == "" {
		sa = "sa"
	}
	cmd := exec.Command(sa, "sla", "check", path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return 1
		}
		fmt.Fprintf(os.Stderr, "gosla: check: cannot run sla frontend via %q: %v\n", sa, err)
		return 2
	}
	return 0
}
