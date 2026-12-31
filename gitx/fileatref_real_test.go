package gitx

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// A path is read from the directory asked about, as TrackedUnder names it, not from the top of
// the work tree.
func TestFileAtRefFromASubdirectory(t *testing.T) {
	top := t.TempDir()
	sub := filepath.Join(top, "sub")
	if err := os.Mkdir(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		filepath.Join(top, "f.txt"):    "top\n",
		filepath.Join(sub, "f.txt"):    "sub\n",
		filepath.Join(sub, "only.txt"): "only\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	plainGit(t, top, "init", "--quiet", "--initial-branch", "main")
	plainGit(t, top, "add", "--all")
	plainGit(t, top, "commit", "--quiet", "--message", "one")
	g := New(execx.OS{})
	for path, want := range map[string]string{"f.txt": "sub\n", "only.txt": "only\n"} {
		got, found, err := g.FileAtRef(context.Background(), sub, "HEAD", path)
		if err != nil || !found || got != want {
			t.Errorf("%s from sub: got %q, %v, %v; want %q", path, got, found, err, want)
		}
	}
}
