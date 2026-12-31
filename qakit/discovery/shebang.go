package discovery

import (
	"path"
	"slices"
	"strings"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/qatrees"
)

// shebang is the program a first line names as the script's interpreter, and the arguments after
// it. A line that is not a shebang names none.
type shebang struct {
	name string
	args []string
}

// parseShebang reads a first line; which of its words is the program is qatrees.ShebangProgram's
// answer, so `env` and its options are looked through.
func parseShebang(line string) shebang {
	rest, ok := strings.CutPrefix(line, "#!")
	if !ok {
		return shebang{}
	}
	program, args := qatrees.ShebangProgram(strings.Fields(rest))
	if program == "" {
		return shebang{}
	}
	return shebang{name: path.Base(program), args: args}
}

// ShellShebang is a first line that runs bash or sh as a script interpreter, without -c (an
// inline one-liner in another kind of file, such as a playbook). It is the one shell predicate:
// every gate that must agree on what a shell script is calls it.
func ShellShebang(line string) bool {
	s := parseShebang(line)
	return (s.name == "bash" || s.name == "sh") && !slices.ContainsFunc(s.args, hasCFlag)
}

// hasCFlag is whether an argument is -c or a combined short-flag group containing c (-ec, -xc).
func hasCFlag(arg string) bool {
	flags, ok := strings.CutPrefix(arg, "-")
	return ok && !strings.HasPrefix(flags, "-") && strings.Contains(flags, "c")
}

// PythonShebang is a first line whose interpreter is python, python3, python3.12 and the like. It
// is the one Python predicate, as ShellShebang is the shell one.
func PythonShebang(line string) bool {
	return strings.HasPrefix(parseShebang(line).name, "python")
}
