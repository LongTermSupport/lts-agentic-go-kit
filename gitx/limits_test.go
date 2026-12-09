package gitx

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// filesIn makes n empty regular files in dir.
func filesIn(t *testing.T, dir string, n int) {
	t.Helper()
	for i := range n {
		if err := os.WriteFile(filepath.Join(dir, "f"+strconv.Itoa(i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// The walk of a git directory counts the directory itself and every entry in it, and refuses the
// one past the bound, saying the bound.
func TestLinkFreeGitDirRefusesTheEntryPastTheBound(t *testing.T) {
	dir := t.TempDir()
	filesIn(t, dir, 3)
	if err := linkFreeGitDirUpTo(dir, 4); err != nil {
		t.Errorf("the directory and 3 files are 4 entries, the bound: %v", err)
	}
	filesIn(t, dir, 4)
	err := linkFreeGitDirUpTo(dir, 4)
	if !errors.Is(err, ErrRepositoryRedirect) || !strings.Contains(err.Error(), "holds over 4 entries") {
		t.Errorf("the directory and 4 files are 5 entries: %v", err)
	}
}

// The bound a real walk uses is the constant, so a small directory passes it.
func TestLinkFreeGitDirTakesASmallDirectory(t *testing.T) {
	dir := t.TempDir()
	filesIn(t, dir, 3)
	if err := linkFreeGitDir(dir); err != nil {
		t.Errorf("a directory of 3 files: %v", err)
	}
}

// GIT_CEILING_DIRECTORIES entries are kept as given when they cannot be resolved, resolved
// through any link when they can, and a relative entry is dropped, as git drops it.
func TestCeilingDirsResolveLinksAndKeepWhatTheyCannotResolve(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "gone", "away")
	t.Setenv("GIT_CEILING_DIRECTORIES", strings.Join([]string{link, missing, "relative/dir"}, string(os.PathListSeparator)))
	got := ceilingDirs()
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != resolved || got[1] != missing {
		t.Errorf("ceiling directories %q, want [%q %q]", got, resolved, missing)
	}
}
