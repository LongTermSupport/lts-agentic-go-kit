package gitx_test

import (
	"context"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
)

// The value no caller means git to read as an option.
const injected = "--injected"

// A method that refuses one parameter never reaches git with the next, so the others are tried
// as a directory, as a remote and as a plain name.
var fillers = []string{dir, "https://example.invalid/org/repo", "x"}

// A caller's value that reaches git where git reads options is an option the caller never
// meant to give. Every exported method is called with such a value in each of its string
// parameters in turn, so a new method is covered without being listed here.
func TestNoCallerValueReachesGitAsAnOption(t *testing.T) {
	for method := range reflect.TypeFor[*gitx.Git]().Methods() {
		for target := 1; target < method.Type.NumIn(); target++ {
			if method.Type.In(target).Kind() != reflect.String {
				continue
			}
			found := map[string]bool{}
			for combo := range combos(method.Type) {
				for _, c := range callsWith(method, target, combo) {
					if readsAsOption(c.Args) {
						found[strings.Join(c.Args, " ")] = true
					}
				}
			}
			for line := range found {
				t.Errorf("%s, parameter %d: git reads it as an option: git %s", method.Name, target, line)
			}
		}
	}
}

// combos is how many ways the fillers go into a method's string parameters.
func combos(method reflect.Type) int {
	n := 1
	for i := 1; i < method.NumIn(); i++ {
		if method.In(i).Kind() == reflect.String {
			n *= len(fillers)
		}
	}
	return n
}

// callsWith calls method with injected as its target parameter and the combo'th choice of
// fillers as its other strings, and returns the git commands it ran.
func callsWith(method reflect.Method, target, combo int) []execx.Cmd {
	f := &execx.Fake{}
	f.OnFunc([]string{"git"}, func(c execx.Cmd) (execx.Result, error) {
		if slices.Contains(c.Args, "--list") && slices.Contains(c.Args, "--show-scope") {
			return execx.Result{}, nil
		}
		return execx.Result{Stdout: []byte("x\n")}, nil
	})
	args := []reflect.Value{reflect.ValueOf(gitx.New(f))}
	for i := 1; i < method.Type.NumIn(); i++ {
		in := method.Type.In(i)
		switch {
		case i == target:
			args = append(args, reflect.ValueOf(injected).Convert(in))
		case in == reflect.TypeFor[context.Context]():
			args = append(args, reflect.ValueOf(context.Background()))
		case in.Kind() == reflect.String:
			args = append(args, reflect.ValueOf(fillers[combo%len(fillers)]).Convert(in))
			combo /= len(fillers)
		default:
			args = append(args, reflect.Zero(in))
		}
	}
	method.Func.Call(args)
	return f.Calls()
}

// readsAsOption reports whether git would read the injected value in args as an option.
func readsAsOption(args []string) bool {
	// The word before an argument that git takes as that option's value, whatever it holds.
	takesValue := []string{"--message", "--initial-branch"}
	for i, arg := range args {
		switch {
		case arg == "--" || arg == "--end-of-options":
			return false // git reads no further options
		case strings.HasPrefix(arg, injected) && (i == 0 || !slices.Contains(takesValue, args[i-1])):
			return true
		}
	}
	return false
}

// A config value may start with a dash and is stored as given.
func TestSetLocalConfigKeepsADashValue(t *testing.T) {
	folder := t.TempDir()
	g := gitx.New(execx.OS{})
	if err := g.InitRepo(context.Background(), folder, "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.SetLocalConfig(context.Background(), folder, "user.name", "--injected"); err != nil {
		t.Fatal(err)
	}
	read := execx.Cmd{Name: "git", Args: []string{"config", "--file", filepath.Join(folder, ".git", "config"), "--get", "user.name"}}
	res, err := execx.OS{}.Run(context.Background(), read)
	if err != nil || strings.TrimSpace(string(res.Stdout)) != "--injected" {
		t.Fatalf("user.name = %q, %v", res.Stdout, err)
	}
}
