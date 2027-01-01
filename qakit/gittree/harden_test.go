package gittree

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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

// A hook the config names runs when git writes an index or a ref: the stale file here would
// have status write one. git 2.54 has nothing that switches it off, so there no Tree is given.
func TestAConfigHookDoesNotRunForAGate(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	initRepo(t, dir)
	program, marker := marking(t)
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"add", "f"},
		{"config", "hook.x.command", program},
		{"config", "--add", "hook.x.event", "post-index-change"},
		{"config", "--add", "hook.x.event", "reference-transaction"},
	} {
		res, err := proc.OS{}.Run(t.Context(), proc.Cmd{Argv: append([]string{"git"}, args...), Dir: dir})
		if err != nil || res.Code != 0 {
			t.Fatalf("git %v: %+v %v", args, res, err)
		}
	}
	// git add above may have run the hook: only what the gate asks counts.
	if err := errors.Join(removeIfThere(marker), os.Chtimes(file, time.Unix(1, 0), time.Unix(1, 0))); err != nil {
		t.Fatal(err)
	}
	res, err := proc.OS{}.Run(t.Context(), proc.Cmd{Argv: []string{"git", "version"}, Dir: dir})
	if err != nil || res.Code != 0 {
		t.Fatalf("git version: %+v %v", res, err)
	}
	if strings.HasPrefix(res.Stdout, "git version 2.54.") {
		if _, err := Open(t.Context(), proc.OS{}, filepath.EvalSymlinks, dir); !errors.Is(err, ErrUnpinnableHooks) {
			t.Fatalf("Open under %s: %v", res.Stdout, err)
		}
		return
	}
	askBoth(t, dir, marker)
}

// removeIfThere removes path, which need not exist.
func removeIfThere(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// promisor is a checkout whose config and index make git fetch a missing object through a remote
// helper that is an alias of the checkout's own.
func promisor(t *testing.T) (dir, marker string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir, marker = t.TempDir(), filepath.Join(t.TempDir(), "ran")
	initRepo(t, dir)
	for _, args := range [][]string{
		{"config", "core.repositoryformatversion", "1"},
		{"config", "extensions.partialClone", "x"},
		{"config", "remote.x.promisor", "true"},
		{"config", "remote.x.url", "a"},
		{"config", "remote.x.vcs", "foo"},
		{"config", "protocol.foo.allow", "always"},
		{"config", "alias.remote-foo", "!: >" + shellword.Quote(marker)},
		{"update-index", "--add", "--cacheinfo", "100644,1111111111111111111111111111111111111111,.gitignore"},
		{"update-index", "--skip-worktree", ".gitignore"},
	} {
		mustGit(t, dir, args...)
	}
	// git reads the skipped .gitignore only once there is a path to judge against it.
	if err := os.WriteFile(filepath.Join(dir, "untracked"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, marker
}

// mustGit is the test's own git, under no hardening.
func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	res, err := proc.OS{}.Run(t.Context(), proc.Cmd{Argv: append([]string{"git"}, args...), Dir: dir})
	if err != nil || res.Code != 0 {
		t.Fatalf("git %v: %+v %v", args, res, err)
	}
}

// Neither a missing object nor a remote named on the command line reaches a transport, so no
// remote helper of the checkout's naming starts.
func TestNoTransportStartsAHelperOfTheCheckoutsNaming(t *testing.T) {
	for _, args := range [][]string{
		{"ls-files", "-z", "--others", "--exclude-standard"},
		{"ls-remote", "x"},
	} {
		t.Run(args[0], func(t *testing.T) {
			dir, marker := promisor(t)
			tree, err := Open(t.Context(), proc.OS{}, filepath.EvalSymlinks, dir)
			if err != nil {
				t.Fatal(err)
			}
			res, err := proc.OS{}.Run(t.Context(), tree.Cmd(args...))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("git %v started the alias (exit %d, stat: %v)", args, res.Code, err)
			}
		})
	}
}

// A status that rewrites the index fires the post-index-change hook, which newer git takes from
// config under a name of the checkout's choosing: the gates' git writes no index.
func TestStatusLeavesTheIndexAsItWas(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	initRepo(t, dir)
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustGit(t, dir, "add", "file")
	old := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	index := func() []byte {
		data, err := fs.ReadFile(os.DirFS(dir), ".git/index")
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := index()
	tree, err := Open(t.Context(), proc.OS{}, filepath.EvalSymlinks, dir)
	if err != nil {
		t.Fatal(err)
	}
	res, err := proc.OS{}.Run(t.Context(), tree.Cmd("status", "--porcelain"))
	if err != nil || res.Code != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if !bytes.Equal(before, index()) {
		t.Fatal("status rewrote the index")
	}
}

// A gate's git has no ssh, no credential helper and none of the caller's ssh choice.
func TestAGatesGitHasNoSSHAndNoHelper(t *testing.T) {
	c := gitCmd("/work/repo", "ls-files")
	for _, want := range []string{"=core.sshCommand", "=false", "=credential.helper"} {
		if !slices.ContainsFunc(c.Env, func(e string) bool { return strings.HasSuffix(e, want) }) {
			t.Errorf("no entry ending %q in %q", want, c.Env)
		}
	}
	for _, key := range []string{"GIT_SSH", "GIT_SSH_COMMAND", "GIT_SSL_NO_VERIFY", "GIT_TRACE_CURL"} {
		if !c.Drop(key) {
			t.Errorf("%s is not dropped", key)
		}
	}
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
