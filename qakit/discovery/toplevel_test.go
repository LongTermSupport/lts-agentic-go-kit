package discovery

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/gittree"
	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
)

// A directory inside another checkout is refused, not listed from that checkout.
func TestListRefusesARootInsideAnotherCheckout(t *testing.T) {
	outer := t.TempDir()
	if res, err := (proc.OS{}).Run(context.Background(), proc.Cmd{Argv: []string{"git", "init", "-q"}, Dir: outer}); err != nil || res.Code != 0 {
		t.Fatalf("git init: %v %+v", err, res)
	}
	inner := filepath.Join(outer, "copy")
	if err := os.MkdirAll(filepath.Join(inner, filepath.Dir(treesFile)), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inner, treesFile), []byte(defaultTrees), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	env := Env{Stdout: &stdout, Stderr: &stderr, Cwd: inner, Runner: proc.OS{}, TreesFile: treesFile}
	var notTop *gittree.NotTopLevelError
	if _, err := list(context.Background(), env, inner, listings["shell"]); !errors.As(err, &notTop) {
		t.Fatalf("err = %v, want the root refused as not its work tree's top level", err)
	}
}
