package gittree

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
	"github.com/LongTermSupport/lts-agentic-go-kit/shellword"
)

// marking is a program that leaves a file behind when git starts it.
func marking(t *testing.T) (program, marker string) {
	t.Helper()
	dir := t.TempDir()
	program, marker = filepath.Join(dir, "program"), filepath.Join(dir, "ran")
	body := "#!/bin/sh\n: >" + shellword.Quote(marker) + "\n"
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(root.WriteFile(filepath.Base(program), []byte(body), 0o700), root.Close()); err != nil {
		t.Fatal(err)
	}
	return program, marker
}

// askBoth asks a tree at dir the two ways a gate asks git, and requires that nothing was started.
func askBoth(t *testing.T, dir, marker string) {
	t.Helper()
	tree, err := Open(t.Context(), proc.OS{}, filepath.EvalSymlinks, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}, {"status", "--porcelain"}} {
		res, err := proc.OS{}.Run(t.Context(), tree.Cmd(args...))
		if err != nil || res.Code != 0 {
			t.Fatalf("git %v: %+v %v", args, res, err)
		}
		if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("git %v started the program (stat: %v)", args, err)
		}
	}
}

// A checkout's config is its writer's: nothing it names starts when a gate asks git.
func TestTheCheckoutsConfigStartsNoProgram(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	initRepo(t, dir)
	program, marker := marking(t)
	res, err := proc.OS{}.Run(t.Context(), proc.Cmd{Argv: []string{"git", "config", "core.fsmonitor", program}, Dir: dir})
	if err != nil || res.Code != 0 {
		t.Fatalf("git config: %+v %v", res, err)
	}
	askBoth(t, dir, marker)
}

// Configuration inherited from the environment outranks a repository's, so it is dropped.
func TestInheritedCommandScopeConfigurationIsDropped(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	initRepo(t, dir)
	program, marker := marking(t)
	t.Setenv("GIT_CONFIG_PARAMETERS", "'core.fsmonitor'='"+program+"'")
	askBoth(t, dir, marker)
}
