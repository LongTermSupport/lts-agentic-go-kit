package gittree

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
)

// fake answers every command with one result, git version excepted while res is a success, and
// remembers the commands it was given.
type fake struct {
	res     proc.Result
	err     error
	version string
	cmds    []proc.Cmd
}

func (f *fake) Run(_ context.Context, c proc.Cmd) (proc.Result, error) {
	f.cmds = append(f.cmds, c)
	if slices.Equal(c.Argv, []string{"git", "version"}) {
		version := f.version
		if version == "" {
			version = "git version 2.55.0\n"
		}
		return proc.Result{Stdout: version}, nil
	}
	return f.res, f.err
}

// git 2.54 runs a config hook and nothing switches it off, and Tree.Cmd takes any verb.
func TestOpenRefusesAGitThatCannotSwitchHooksOff(t *testing.T) {
	for _, printed := range []string{"git version 2.54.0\n", "git version junk\n"} {
		run := &fake{res: proc.Result{Stdout: "/work/repo\n"}, version: printed}
		_, err := Open(context.Background(), run, identity, "/work/repo")
		if !errors.Is(err, ErrUnpinnableHooks) || len(run.cmds) != 1 {
			t.Errorf("%q: err %v after %d runs", printed, err, len(run.cmds))
		}
	}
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
	if len(run.cmds) != 2 {
		t.Fatalf("asked %+v", run.cmds)
	}
	requireGit(t, run.cmds[0], []string{"git", "version"}, "/work/repo")
	requireGit(t, run.cmds[1], []string{"git", "rev-parse", "--show-toplevel"}, "/work/repo")
}

// requireGit is that c runs argv in dir with the variables that redirect git dropped, and the
// rest of the caller's environment kept.
func requireGit(t *testing.T, c proc.Cmd, argv []string, dir string) {
	t.Helper()
	if !reflect.DeepEqual(c.Argv, argv) || c.Dir != dir {
		t.Fatalf("command %+v %q, want %v in %q", c.Argv, c.Dir, argv, dir)
	}
	if c.Drop == nil {
		t.Fatal("the command drops no variable: GIT_DIR or GIT_WORK_TREE would steer git")
	}
	for _, key := range []string{"GIT_DIR", "GIT_WORK_TREE"} {
		if !c.Drop(key) {
			t.Errorf("%s is not dropped", key)
		}
	}
	for _, key := range []string{"PATH", "HOME", "GIT_AUTHOR_NAME"} {
		if c.Drop(key) {
			t.Errorf("%s is dropped", key)
		}
	}
}

// git, run for real, with the variables a hook in a linked work tree has set: a directory inside
// another checkout must still be refused, not taken for a top level because GIT_WORK_TREE says so.
func TestOpenIgnoresTheVariablesThatRedirectGit(t *testing.T) {
	for name, set := range map[string]func(t *testing.T, outer, inner string){
		// What a hook in a linked work tree has: GIT_DIR alone, git's own setting (CHECKED with
		// git 2.47: a post-index-change hook there has GIT_DIR and no GIT_WORK_TREE or
		// GIT_COMMON_DIR). Without GIT_WORK_TREE git calls the current directory the top.
		"GIT_DIR alone": func(t *testing.T, outer, _ string) {
			t.Helper()
			t.Setenv("GIT_DIR", filepath.Join(outer, ".git"))
		},
		"GIT_DIR and GIT_WORK_TREE": func(t *testing.T, outer, inner string) {
			t.Helper()
			t.Setenv("GIT_DIR", filepath.Join(outer, ".git"))
			t.Setenv("GIT_WORK_TREE", inner)
		},
	} {
		t.Run(name, func(t *testing.T) {
			outer := t.TempDir()
			initRepo(t, outer)
			inner := filepath.Join(outer, "copy")
			if err := os.Mkdir(inner, 0o750); err != nil {
				t.Fatal(err)
			}
			set(t, outer, inner)
			_, err := Open(context.Background(), proc.OS{}, filepath.EvalSymlinks, inner)
			var notTop *NotTopLevelError
			if !errors.As(err, &notTop) {
				t.Fatalf("err = %v, want a NotTopLevelError for a directory inside another checkout", err)
			}
		})
	}
}

// The commands a Tree runs ask the Tree's own repository, whatever GIT_DIR says.
func TestATreesCommandsIgnoreGitDir(t *testing.T) {
	mine, other := t.TempDir(), t.TempDir()
	initRepo(t, mine)
	initRepo(t, other)
	tree, err := Open(context.Background(), proc.OS{}, filepath.EvalSymlinks, mine)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	res, err := proc.OS{}.Run(context.Background(), tree.Cmd("rev-parse", "--absolute-git-dir"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(mine, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(res.Stdout); got != want {
		t.Fatalf("git answered for %s, want %s", got, want)
	}
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	res, err := proc.OS{}.Run(context.Background(), proc.Cmd{Argv: []string{"git", "init", "-q"}, Dir: dir})
	if err != nil || res.Code != 0 || res.CutShort() != nil {
		t.Fatalf("git init in %s: %+v %v", dir, res, err)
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
	requireGit(t, tree.Cmd("ls-files", "-z", "--deleted"), []string{"git", "ls-files", "-z", "--deleted"}, "/work/repo")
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
