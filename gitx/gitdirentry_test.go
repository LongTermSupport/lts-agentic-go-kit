package gitx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// The kinds an unprivileged test cannot plant.
func TestEntryKindNamesADeviceAndTheRest(t *testing.T) {
	for mode, want := range map[fs.FileMode]string{
		fs.ModeDevice | fs.ModeCharDevice: "a device",
		fs.ModeIrregular:                  "a special file",
	} {
		if got := entryKind(mode); got != want {
			t.Errorf("entryKind(%v) = %q; want %q", mode, got, want)
		}
	}
}

// An entry git would follow or wait on is refused in words a person can act on: its full path,
// what it is, and what to do about it. A link may stand for a directory git needs, so the advice
// for one allows for that. The names are a container's to write, so they are quoted.
func TestLinkFreeGitDirNamesTheEntryAndTheFix(t *testing.T) {
	const forLink = "replace it with a real file or directory, or remove it if the repository does not need it"
	const forOther = "replace it with a regular file or remove it"
	for _, c := range []struct {
		name, entry, kind, fix string
		plant                  func(path string) error
	}{
		{"a linked hook", "hooks/pre-commit", "a symbolic link", forLink, func(p string) error { return os.Symlink("elsewhere", p) }},
		{"a linked directory", "objects", "a symbolic link", forLink, func(p string) error { return os.Symlink("..", p) }},
		{"a name that forges a line", "a\n\x1b[2Kb", "a symbolic link", forLink, func(p string) error { return os.Symlink("x", p) }},
		{"a pipe", "hooks/pre-commit", "a named pipe", forOther, func(p string) error { return syscall.Mkfifo(p, 0o600) }},
		{"a socket", "hooks/pre-commit", "a socket", forOther, func(p string) error { return syscall.Mknod(p, syscall.S_IFSOCK|0o600, 0) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, c.entry)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := c.plant(path); err != nil {
				t.Fatal(err)
			}
			err := linkFreeGitDir(dir)
			if !errors.Is(err, ErrRepositoryRedirect) {
				t.Fatalf("linkFreeGitDir = %v; want ErrRepositoryRedirect", err)
			}
			want := "holds " + strconv.Quote(path) + ", " + c.kind + ", which git would follow or wait on: " + c.fix
			if got := err.Error(); !strings.Contains(got, want) || strings.ContainsAny(got, "\n\x1b") {
				t.Errorf("linkFreeGitDir = %q; want it to say %q on one line", got, want)
			}
		})
	}
}

// A directory past the depth bound is named quoted too.
func TestLinkFreeGitDirQuotesTheDeepDirectory(t *testing.T) {
	dir := t.TempDir()
	deep := "a\nb" + strings.Repeat("/d", gitDirMaxDepth)
	if err := os.MkdirAll(filepath.Join(dir, deep), 0o700); err != nil {
		t.Fatal(err)
	}
	err := linkFreeGitDir(dir)
	if !errors.Is(err, ErrRepositoryRedirect) || strings.Contains(err.Error(), "\n") {
		t.Errorf("linkFreeGitDir = %q; want ErrRepositoryRedirect on one line", err)
	}
}
