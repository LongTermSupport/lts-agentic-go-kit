package gitx_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
)

func argvs(f *execx.Fake) [][]string {
	calls := f.Calls()
	got := make([][]string, 0, len(calls))
	for _, c := range calls {
		got = append(got, c.Args)
	}
	return got
}

func TestInitRepoNamesTheBranchAndRunsInTheDirectory(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "init"}, execx.Result{})
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := gitx.New(f).InitRepo(context.Background(), folder, "main"); err != nil {
		t.Fatal(err)
	}
	c := f.Calls()[0]
	if !slices.Equal(c.Args, []string{"init", "--quiet", "--initial-branch", "main"}) || c.Dir != folder {
		t.Fatalf("got %v in %q", c.Args, c.Dir)
	}
	if info, err := os.Stat(filepath.Join(folder, ".git")); err != nil || !info.IsDir() {
		t.Fatalf("the git directory must exist before git runs: %v", err)
	}
}

func TestInitRepoReportsGitsWords(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "init"}, gitFail("fatal: cannot mkdir"))
	if err := gitx.New(f).InitRepo(context.Background(), t.TempDir(), "main"); err == nil {
		t.Fatal("want an error")
	}
}

func TestInitRepoWithAFolderThatCannotHoldAGitDirectoryIsAnErrorBeforeGitRuns(t *testing.T) {
	f := &execx.Fake{}
	file := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := gitx.New(f).InitRepo(context.Background(), filepath.Join(file, "sub"), "main"); err == nil {
		t.Fatal("want an error")
	}
	if len(f.Calls()) != 0 {
		t.Fatalf("git ran: %v", f.Calls())
	}
}

func TestSetLocalConfigWritesTheRepositorysOwnConfig(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "config"}, execx.Result{})
	if err := gitx.New(f).SetLocalConfig(context.Background(), dir, "user.name", "A B"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"config", "--local", "user.name", "A B"}; !slices.Equal(f.Calls()[0].Args, want) {
		t.Fatalf("got %v", f.Calls()[0].Args)
	}
}

func TestDirty(t *testing.T) {
	for _, c := range []struct {
		out  string
		want bool
	}{{"", false}, {"?? notes.txt\n", true}} {
		f := probed()
		f.On([]string{"git", "status"}, execx.Result{Stdout: []byte(c.out)})
		f.On([]string{"git", "ls-files"}, execx.Result{})
		got, err := gitx.New(f).Dirty(context.Background(), dir)
		if err != nil || got != c.want {
			t.Fatalf("%q: got %v, %v", c.out, got, err)
		}
		if want := []string{"status", "--porcelain", "--untracked-files=all", "--ignore-submodules=dirty"}; !slices.Equal(f.Calls()[len(f.Calls())-2].Args, want) {
			t.Fatalf("got %v", argvs(f))
		}
	}
}

// A repository nested in the work tree is listed by git as a directory with a trailing slash; a
// status that finds only it would call the folder dirty, and the next add would stage it.
func TestDirtyAndCommitAllRefuseANestedRepository(t *testing.T) {
	for name, run := range map[string]func(g *gitx.Git) error{
		"Dirty":     func(g *gitx.Git) error { _, err := g.Dirty(context.Background(), dir); return err },
		"CommitAll": func(g *gitx.Git) error { return g.CommitAll(context.Background(), dir, "snapshot") },
	} {
		f := probed()
		f.On([]string{"git", "status"}, execx.Result{Stdout: []byte("?? vendor/\n")})
		f.On([]string{"git", "ls-files", "--stage"}, execx.Result{})
		f.On([]string{"git", "ls-files", "--others"}, execx.Result{Stdout: []byte("notes.txt\x00vendor/\x00")})
		err := run(gitx.New(f))
		if !errors.Is(err, gitx.ErrRepositoryProgram) || !strings.Contains(err.Error(), "the repository vendor,") {
			t.Fatalf("%s: err %v", name, err)
		}
		for _, argv := range argvs(f) {
			if argv[0] == "add" || argv[0] == "commit" {
				t.Fatalf("%s ran %v", name, argv)
			}
		}
	}
}

func TestDirtyReportsGitsWords(t *testing.T) {
	f := probed()
	f.On([]string{"git", "status"}, gitFail("fatal: not a git repository"))
	if _, err := gitx.New(f).Dirty(context.Background(), dir); err == nil {
		t.Fatal("want an error")
	}
}

func TestCommitAllStagesEverythingThenCommitsUnsigned(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git"}, execx.Result{})
	if err := gitx.New(f).CommitAll(context.Background(), dir, "snapshot"); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		configList[1:],
		{"ls-files", "--stage", "-z"},
		{"ls-files", "--others", "--exclude-standard", "-z"},
		{"add", "--all"},
		configList[1:],
		{"commit", "--quiet", "--message", "snapshot"},
	}
	if got := argvs(f); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("got %v", got)
	}
}

func TestCommitAllStopsWhenTheAddFails(t *testing.T) {
	f := probed()
	f.On([]string{"git", "ls-files"}, execx.Result{})
	f.On([]string{"git", "add"}, gitFail("fatal: unable to index"))
	if err := gitx.New(f).CommitAll(context.Background(), dir, "snapshot"); err == nil {
		t.Fatal("want an error")
	}
	if len(f.Calls()) != 4 {
		t.Fatalf("ran on after the failed add: %v", argvs(f))
	}
}

// A checkout whose index holds a gitlink is refused before add, which would start git in the
// submodule under its own config.
func TestCommitAllRefusesASubmodule(t *testing.T) {
	f := probed()
	f.On([]string{"git", "ls-files"}, execx.Result{Stdout: []byte("100644 " + strings.Repeat("a", 40) + " 0\tfile\x00160000 " + strings.Repeat("b", 40) + " 0\tsub\x00")})
	err := gitx.New(f).CommitAll(context.Background(), dir, "snapshot")
	if !errors.Is(err, gitx.ErrRepositoryProgram) || !strings.Contains(err.Error(), "the submodule sub,") {
		t.Fatalf("err %v", err)
	}
	for _, argv := range argvs(f) {
		if argv[0] == "add" || argv[0] == "commit" {
			t.Fatalf("ran %v", argv)
		}
	}
}
