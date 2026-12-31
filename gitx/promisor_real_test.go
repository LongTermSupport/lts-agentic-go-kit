package gitx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/shellword"
)

// A checkout whose config and index make git fetch a missing object through a remote helper that
// is an alias of its own: no verb starts it.
func TestRealGitFetchesNoMissingObjectThroughTheCheckoutsHelper(t *testing.T) {
	g, p, checkout, _ := redirectScene(t)
	marker := filepath.Join(t.TempDir(), "ran")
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
		p.git(t, checkout, args...)
	}
	// git reads the skipped .gitignore only once there is a path to judge against it.
	if err := os.WriteFile(filepath.Join(checkout, "untracked"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// The verb may fail for want of the object; what matters is what it started.
	_, err := g.ChangedPaths(context.Background(), checkout)
	t.Logf("changed paths: %v", err)
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("status started the alias (stat: %v)", err)
	}
}

// git 2.54 runs a hook the config names, under a name of the repository's choosing.
func TestRealGitRefusesACheckoutHookCommand(t *testing.T) {
	g, p, checkout, _ := redirectScene(t)
	p.git(t, checkout, "config", "hook.planted.command", "true")
	p.git(t, checkout, "config", "hook.planted.event", "post-index-change")
	if _, err := g.Dirty(context.Background(), checkout); !errors.Is(err, ErrRepositoryProgram) {
		t.Fatalf("status: %v, want a refusal", err)
	}
}
