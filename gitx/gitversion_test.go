package gitx_test

import (
	"context"
	"errors"
	"io/fs"

	"os"
	"path/filepath"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
)

var versionArgv = []string{"git", "version"}

func TestUnpinnableHooksRefuseEveryCheckedVerb(t *testing.T) {
	gitx.ProbeVersion(t)
	for _, printed := range []string{"git version 2.54.0\n", "git version 2.54.2 (Apple Git-1)\n", "no version here\n", "git version junk\n"} {
		f := &execx.Fake{}
		f.On(versionArgv, execx.Result{Stdout: []byte(printed)})
		_, err := gitx.New(f).Dirty(context.Background(), dir)
		if !errors.Is(err, gitx.ErrUnpinnableHooks) || len(f.Calls()) != 1 {
			t.Errorf("%q: err %v after %d runs", printed, err, len(f.Calls()))
		}
	}
	if _, err := gitx.New(errRunner{}).Dirty(context.Background(), dir); err == nil {
		t.Error("a version that could not be asked let status run")
	}
}

// init runs a hook of a half-made .git, so it is refused too, before anything is made.
func TestUnpinnableHooksRefuseInit(t *testing.T) {
	gitx.ProbeVersion(t)
	f := &execx.Fake{}
	f.On([]string{"git"}, execx.Result{})
	f.On(versionArgv, execx.Result{Stdout: []byte("git version 2.54.0\n")})
	folder := t.TempDir()
	err := gitx.New(f).InitRepo(context.Background(), folder, "main")
	if !errors.Is(err, gitx.ErrUnpinnableHooks) || len(f.Calls()) != 1 {
		t.Fatalf("err %v after %d runs", err, len(f.Calls()))
	}
	if _, err := os.Lstat(filepath.Join(folder, ".git")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused init made .git (stat: %v)", err)
	}
}

func TestUnpinnableHooksAreAskedOnceWhenPinnable(t *testing.T) {
	gitx.ProbeVersion(t)
	for _, printed := range []string{"git version 2.47.3\n", "git version 2.55.0\n"} {
		f := &execx.Fake{}
		f.On([]string{"git"}, execx.Result{})
		f.On(versionArgv, execx.Result{Stdout: []byte(printed)})
		g := gitx.New(f)
		for range 2 {
			if _, err := g.Dirty(context.Background(), dir); err != nil {
				t.Fatalf("%q: %v", printed, err)
			}
		}
		// One version, then a config read and a status each time.
		if n := len(f.Calls()); n != 5 {
			t.Errorf("%q: %d runs", printed, n)
		}
	}
}
