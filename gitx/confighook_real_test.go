package gitx_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
	"github.com/LongTermSupport/lts-agentic-go-kit/shellword"
)

// lateWriter runs git, and before the named verb has another writer name a hook in the
// checkout's config: after every read gitx made of it.
type lateWriter struct {
	t            *testing.T
	verb, marker string
}

func (w lateWriter) Run(ctx context.Context, c execx.Cmd) (execx.Result, error) {
	if len(c.Args) > 0 && c.Args[0] == w.verb {
		for _, args := range [][]string{
			{"config", "hook.x.command", ": >" + shellword.Quote(w.marker)},
			{"config", "--add", "hook.x.event", "post-index-change"},
			{"config", "--add", "hook.x.event", "pre-commit"},
			{"config", "--add", "hook.x.event", "reference-transaction"},
		} {
			plainGit(w.t, c.Dir, args...)
		}
	}
	return (execx.OS{}).Run(ctx, c)
}

func plainGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	if _, err := (execx.OS{}).Run(context.Background(), execx.Cmd{Name: "git", Args: args, Dir: dir}); err != nil {
		t.Fatal(err)
	}
}

// A .git holding a config and no HEAD: init writes HEAD, and a hook of that config is there
// before git starts, with no read to race.
func TestAHalfMadeRepositorysHookDoesNotRunAtInit(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	gitx.ProbeVersion(t)
	dir, marker := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"config", "--file", ".git/config", "hook.x.command", ": >" + shellword.Quote(marker)},
		{"config", "--file", ".git/config", "--add", "hook.x.event", "reference-transaction"},
	} {
		plainGit(t, dir, args...)
	}
	err := gitx.New(execx.OS{}).InitRepo(context.Background(), dir, "main")
	if err != nil && !errors.Is(err, gitx.ErrUnpinnableHooks) {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the hook ran (stat: %v)", err)
	}
}

func TestAHookNamedAfterTheReadDoesNotRun(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, key := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(key, "t@example.invalid")
	}
	// A git with no way to stop these hooks is refused instead, before the verb.
	gitx.ProbeVersion(t)
	res, err := (execx.OS{}).Run(context.Background(), execx.Cmd{Name: "git", Args: []string{"version"}})
	if err != nil {
		t.Fatal(err)
	}
	refused := strings.HasPrefix(string(res.Stdout), "git version 2.54.")
	for _, verb := range []string{"status", "commit"} {
		t.Run(verb, func(t *testing.T) {
			dir, marker := t.TempDir(), filepath.Join(t.TempDir(), "ran")
			plainGit(t, dir, "init", "-q")
			if err := os.WriteFile(filepath.Join(dir, "f"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			// A tracked file with a stale time makes status write the index.
			plainGit(t, dir, "add", "f")
			if err := os.Chtimes(filepath.Join(dir, "f"), time.Unix(1, 0), time.Unix(1, 0)); err != nil {
				t.Fatal(err)
			}
			g := gitx.New(lateWriter{t: t, verb: verb, marker: marker})
			var err error
			if verb == "status" {
				_, err = g.Dirty(context.Background(), dir)
			} else {
				err = g.CommitAll(context.Background(), dir, "one")
			}
			if refused != errors.Is(err, gitx.ErrUnpinnableHooks) || !refused && err != nil {
				t.Fatalf("refused %v: %v", refused, err)
			}
			if _, err := os.Stat(marker); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the hook ran (stat: %v)", err)
			}
		})
	}
}
