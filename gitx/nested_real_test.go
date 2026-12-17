package gitx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// plainGit runs a real git in dir, with an identity, and returns its stdout.
func plainGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)
	res, err := (execx.OS{}).Run(context.Background(), execx.Cmd{Name: "git", Args: full})
	if err != nil {
		t.Fatalf("git %v in %s: %v", args, dir, err)
	}
	return string(res.Stdout)
}

// folderWithNested is a repository made by InitRepo that holds a plain untracked folder and a
// nested repository (with a commit, so git would stage it as a gitlink) at nested.
func folderWithNested(t *testing.T, nested string) string {
	t.Helper()
	dir := t.TempDir()
	if err := New(execx.OS{}).InitRepo(context.Background(), dir, "main"); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{"file": "top\n", "plain/f": "plain\n"} {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	inner := filepath.Join(dir, nested)
	if err := os.MkdirAll(inner, 0o750); err != nil {
		t.Fatal(err)
	}
	plainGit(t, inner, "init", "--quiet", "--initial-branch", "main")
	plainGit(t, inner, "commit", "--quiet", "--allow-empty", "--message", "inner")
	return dir
}

// The control: plain git stages a nested repository as a gitlink without a word of refusal. This
// is the hazard CommitAll must stop short of.
func TestRealPlainGitStagesANestedRepositoryAsAGitlink(t *testing.T) {
	dir := folderWithNested(t, "inner")
	plainGit(t, dir, "add", "--all")
	if staged := plainGit(t, dir, "ls-files", "--stage"); !strings.Contains(staged, "160000 ") {
		t.Fatalf("expected a gitlink in the index, got %q", staged)
	}
}

func TestRealCommitAllRefusesANestedRepositoryAndStagesNothing(t *testing.T) {
	for _, nested := range []string{"inner", "deep/er/inner"} {
		dir := folderWithNested(t, nested)
		err := New(execx.OS{}).CommitAll(context.Background(), dir, "snapshot")
		if !errors.Is(err, ErrRepositoryProgram) || !strings.Contains(err.Error(), nested) {
			t.Fatalf("%s: err %v", nested, err)
		}
		if staged := plainGit(t, dir, "ls-files", "--stage"); staged != "" {
			t.Errorf("%s: the index holds %q", nested, staged)
		}
	}
}

// Dirty stages nothing, so a nested repository is a reason for it to say "dirty" and not to fail.
func TestRealDirtyCallsAFolderWithANestedRepositoryDirty(t *testing.T) {
	dir := folderWithNested(t, "inner")
	if dirty, err := New(execx.OS{}).Dirty(context.Background(), dir); err != nil || !dirty {
		t.Fatalf("dirty %v, err %v", dirty, err)
	}
}

// A nested repository with no commit is not staged by git (add fails); one whose .git is a
// gitfile is. CommitAll refuses both before add runs.
func TestRealCommitAllRefusesANestedRepositoryWithNoCommitOrWithAGitfile(t *testing.T) {
	for name, plant := range map[string]func(dir string){
		"no commit": func(dir string) {
			inner := filepath.Join(dir, "bare")
			if err := os.MkdirAll(inner, 0o750); err != nil {
				t.Fatal(err)
			}
			plainGit(t, inner, "init", "--quiet", "--initial-branch", "main")
		},
		"gitfile": func(dir string) {
			plainGit(t, dir, "init", "--quiet", "--initial-branch", "main", "--separate-git-dir", filepath.Join(t.TempDir(), "elsewhere.git"), filepath.Join(dir, "linked"))
		},
	} {
		dir := t.TempDir()
		if err := New(execx.OS{}).InitRepo(context.Background(), dir, "main"); err != nil {
			t.Fatal(err)
		}
		plant(dir)
		if err := New(execx.OS{}).CommitAll(context.Background(), dir, "snapshot"); !errors.Is(err, ErrRepositoryProgram) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

// What git itself would not stage is not a refusal: an ignored nested repository, and plain
// untracked folders, still commit.
func TestRealCommitAllStillCommitsPlainFoldersAndAnIgnoredNestedRepository(t *testing.T) {
	dir := folderWithNested(t, "inner")
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("inner/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	g := New(execx.OS{})
	if err := g.SetLocalConfig(context.Background(), dir, "user.name", "t"); err != nil {
		t.Fatal(err)
	}
	if err := g.SetLocalConfig(context.Background(), dir, "user.email", "t@example.invalid"); err != nil {
		t.Fatal(err)
	}
	if err := g.CommitAll(context.Background(), dir, "snapshot"); err != nil {
		t.Fatal(err)
	}
	if files := plainGit(t, dir, "ls-files"); !strings.Contains(files, "plain/f") || strings.Contains(files, "inner") {
		t.Fatalf("committed files: %q", files)
	}
}
