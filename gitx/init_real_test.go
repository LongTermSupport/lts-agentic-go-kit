package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// head is the branch dir's HEAD names, read by a real git.
func head(t *testing.T, dir string) string {
	t.Helper()
	res, err := (execx.OS{}).Run(context.Background(), execx.Cmd{Name: "git", Args: []string{"-C", dir, "symbolic-ref", "--short", "HEAD"}})
	if err != nil {
		t.Fatalf("symbolic-ref in %s: %v", dir, err)
	}
	return strings.TrimSpace(string(res.Stdout))
}

// The pinned git directory ends in "/.", which git cannot create: InitRepo on a folder with no
// .git must still make one. A fake runner never ran the real git that refuses the path.
func TestRealInitRepoMakesARepositoryInAFolderWithNoGit(t *testing.T) {
	dir := t.TempDir()
	g := New(execx.OS{})
	if err := g.InitRepo(context.Background(), dir, "trunk"); err != nil {
		t.Fatal(err)
	}
	if got := head(t, dir); got != "trunk" {
		t.Fatalf("HEAD names %q", got)
	}
	if err := g.InitRepo(context.Background(), dir, "trunk"); err != nil {
		t.Fatalf("a second init of the same folder: %v", err)
	}
}

// makeGitDir tolerates an existing directory and nothing else that is there: a link or a file
// that appeared between the walk and the Mkdir is an error, never followed.
func TestMakeGitDirMakesOrAcceptsADirectoryAndRefusesAnythingElse(t *testing.T) {
	top := t.TempDir()
	path := filepath.Join(top, ".git")
	for i := range 2 {
		if err := makeGitDir(path); err != nil {
			t.Fatalf("round %d: %v", i, err)
		}
	}
	for name, plant := range map[string]func(p string) error{
		"link": func(p string) error { return os.Symlink(top, p) },
		"file": func(p string) error { return os.WriteFile(p, nil, 0o600) },
	} {
		planted := filepath.Join(t.TempDir(), ".git")
		if err := plant(planted); err != nil {
			t.Fatal(err)
		}
		if err := makeGitDir(planted); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if err := makeGitDir(filepath.Join(top, "none", ".git")); err == nil {
		t.Error("a missing parent: want an error")
	}
}

// Making the git directory first must not open a way round the pin: a .git that is already a
// link or a gitfile is refused, and what it names is left untouched.
func TestRealInitRepoRefusesAGitThatIsALinkOrAGitfile(t *testing.T) {
	for name, plant := range map[string]func(dir, elsewhere string) error{
		"link": func(dir, elsewhere string) error { return os.Symlink(elsewhere, filepath.Join(dir, ".git")) },
		"gitfile": func(dir, elsewhere string) error {
			return os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: "+elsewhere+"\n"), 0o600)
		},
	} {
		dir, elsewhere := t.TempDir(), t.TempDir()
		if err := plant(dir, elsewhere); err != nil {
			t.Fatal(err)
		}
		if err := New(execx.OS{}).InitRepo(context.Background(), dir, "trunk"); err == nil {
			t.Errorf("%s: want an error", name)
		}
		if entries, err := os.ReadDir(elsewhere); err != nil || len(entries) != 0 {
			t.Errorf("%s: %s was written to: %v, %v", name, elsewhere, entries, err)
		}
	}
}
