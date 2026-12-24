package gittree

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
)

// fake answers every command with one result and remembers the commands it was given.
type fake struct {
	res  proc.Result
	err  error
	cmds []proc.Cmd
}

func (f *fake) Run(_ context.Context, c proc.Cmd) (proc.Result, error) {
	f.cmds = append(f.cmds, c)
	return f.res, f.err
}

func identity(p string) (string, error) { return p, nil }

func TestOpenTakesARootThatIsTheTopLevel(t *testing.T) {
	run := &fake{res: proc.Result{Stdout: "/work/repo\n"}}
	tree, err := Open(context.Background(), run, identity, "/work/repo")
	if err != nil {
		t.Fatal(err)
	}
	if tree.Top() != "/work/repo" {
		t.Fatalf("Top = %q", tree.Top())
	}
	want := proc.Cmd{Argv: []string{"git", "rev-parse", "--show-toplevel"}, Dir: "/work/repo"}
	if len(run.cmds) != 1 || !reflect.DeepEqual(run.cmds[0], want) {
		t.Fatalf("asked %+v, want %+v", run.cmds, want)
	}
}

func TestOpenRefusesARootBelowTheTopLevelNamingBoth(t *testing.T) {
	run := &fake{res: proc.Result{Stdout: "/work/outer\n"}}
	_, err := Open(context.Background(), run, identity, "/work/outer/copy")
	var notTop *NotTopLevelError
	if !errors.As(err, &notTop) {
		t.Fatalf("err = %v, want a NotTopLevelError", err)
	}
	for _, path := range []string{"/work/outer/copy", "/work/outer"} {
		if !strings.Contains(err.Error(), path) {
			t.Errorf("the refusal %q does not name %s", err, path)
		}
	}
}

func TestOpenJudgesTheTwoFreeOfSymlinks(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	run := &fake{res: proc.Result{Stdout: target + "\n"}}
	if _, err := Open(context.Background(), run, filepath.EvalSymlinks, link); err != nil {
		t.Fatalf("a root reached through a link to the top level was refused: %v", err)
	}
}

func TestOpenCannotAnswerWhenGitCannot(t *testing.T) {
	for name, run := range map[string]*fake{
		"cannot run":  {err: errors.New("no git")},
		"timed out":   {res: proc.Result{TimedOut: true}},
		"leftover":    {res: proc.Result{Stdout: "/r\n", Leftover: true}},
		"exit 128":    {res: proc.Result{Code: 128, Stderr: "fatal: not a git repository\n"}},
		"empty reply": {res: proc.Result{Stdout: "\n"}},
	} {
		if _, err := Open(context.Background(), run, identity, "/r"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestOpenCannotAnswerWhenAPathCannotBeResolved(t *testing.T) {
	run := &fake{res: proc.Result{Stdout: "/top\n"}}
	for name, eval := range map[string]func(string) (string, error){
		"top":  func(p string) (string, error) { return failOn(p, "/top") },
		"root": func(p string) (string, error) { return failOn(p, "/root") },
	} {
		if _, err := Open(context.Background(), run, eval, "/root"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func failOn(p, bad string) (string, error) {
	if p == bad {
		return "", errors.New("cannot resolve " + p)
	}
	return p, nil
}

func TestCmdRunsGitInTheTreesTopLevel(t *testing.T) {
	tree := Tree{top: "/work/repo"}
	want := proc.Cmd{Argv: []string{"git", "ls-files", "-z", "--deleted"}, Dir: "/work/repo"}
	if got := tree.Cmd("ls-files", "-z", "--deleted"); !reflect.DeepEqual(got, want) {
		t.Fatalf("Cmd = %+v, want %+v", got, want)
	}
}

// A Tree written by hand, not returned by Open, would run git in the process's own directory:
// the defect Open refuses. It panics instead of building a command.
func TestCmdPanicsOnATreeOpenDidNotReturn(t *testing.T) {
	defer func() {
		if got := recover(); got != "git asked through a Tree that Open did not make" {
			t.Fatalf("recovered %v, want the refusal naming Open", got)
		}
	}()
	var tree Tree
	t.Fatalf("a zero Tree built %+v", tree.Cmd("ls-files"))
}
