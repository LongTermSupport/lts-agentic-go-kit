package gitx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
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
// what it is, and what to do about it.
func TestLinkFreeGitDirNamesTheEntryAndTheFix(t *testing.T) {
	for _, c := range []struct {
		name, want string
		plant      func(path string) error
	}{
		{"a linked hook", "a symbolic link", func(p string) error { return os.Symlink("elsewhere", p) }},
		{"a pipe", "a named pipe", func(p string) error { return syscall.Mkfifo(p, 0o600) }},
		{"a socket", "a socket", func(p string) error { return syscall.Mknod(p, syscall.S_IFSOCK|0o600, 0) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "hooks", "pre-commit")
			if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := c.plant(path); err != nil {
				t.Fatal(err)
			}
			err := linkFreeGitDir(dir)
			if !errors.Is(err, ErrRepositoryRedirect) {
				t.Fatalf("linkFreeGitDir = %v; want ErrRepositoryRedirect", err)
			}
			want := "holds " + path + ", " + c.want + ", which git would follow or wait on: replace it with a regular file or remove it"
			if !strings.Contains(err.Error(), want) {
				t.Errorf("linkFreeGitDir = %q; want it to say %q", err, want)
			}
		})
	}
}
