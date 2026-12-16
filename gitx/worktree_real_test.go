package gitx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// worktreeScene is upstreamPair's real checkout with a second, linked worktree on branch topic.
type worktreeScene struct {
	upstreamPair
	linked string
}

func newWorktreeScene(t *testing.T) worktreeScene {
	t.Helper()
	s := worktreeScene{upstreamPair: newUpstreamPair(t)}
	s.linked = filepath.Join(filepath.Dir(s.checkout), "linked")
	s.git(t, s.checkout, "worktree", "add", "--quiet", "-b", "topic", s.linked)
	return s
}

// linkFree is a path as git prints it, links resolved.
func linkFree(t *testing.T, path string) string {
	t.Helper()
	got, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestRealWorktreesListsTheMainAndTheLinkedOne(t *testing.T) {
	s := newWorktreeScene(t)
	got, err := s.g.Worktrees(context.Background(), s.checkout)
	if err != nil {
		t.Fatal(err)
	}
	want := []Worktree{{Path: linkFree(t, s.checkout), Branch: "main"}, {Path: linkFree(t, s.linked), Branch: "topic"}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	s.git(t, s.checkout, "worktree", "lock", "--reason", "keep me", s.linked)
	s.git(t, s.linked, "checkout", "--quiet", "--detach")
	got, err = s.g.Worktrees(context.Background(), s.linked)
	if err != nil {
		t.Fatal(err)
	}
	want[1] = Worktree{Path: linkFree(t, s.linked), Detached: true, Locked: true, LockReason: "keep me"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestRealBranchesMergedIntoFollowsTheCommits(t *testing.T) {
	s := newWorktreeScene(t)
	ctx := context.Background()
	got, err := s.g.BranchesMergedInto(ctx, s.checkout, "main")
	if err != nil || !slices.Equal(got, []string{"main", "topic"}) {
		t.Fatalf("topic starts at main: got %v, %v", got, err)
	}
	s.commit(t, s.linked, "on-topic")
	got, err = s.g.BranchesMergedInto(ctx, s.checkout, "main")
	if err != nil || !slices.Equal(got, []string{"main"}) {
		t.Fatalf("topic is ahead: got %v, %v", got, err)
	}
	got, err = s.g.BranchesMergedInto(ctx, s.checkout, "topic")
	if err != nil || !slices.Equal(got, []string{"main", "topic"}) {
		t.Fatalf("main is behind topic: got %v, %v", got, err)
	}
	if _, err := s.g.BranchesMergedInto(ctx, s.checkout, "no-such-branch"); err == nil {
		t.Fatal("a ref that is not there must be an error")
	}
}

func TestRealRemoveWorktreeRemovesACleanOne(t *testing.T) {
	s := newWorktreeScene(t)
	if err := s.g.RemoveWorktree(context.Background(), s.checkout, s.linked); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.linked); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the worktree is still there: %v", err)
	}
	got, err := s.g.Worktrees(context.Background(), s.checkout)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if merged, err := s.g.BranchesMergedInto(context.Background(), s.checkout, "main"); err != nil || !slices.Contains(merged, "topic") {
		t.Fatalf("the branch is the caller's to delete, and stays: %v, %v", merged, err)
	}
}

// git's own cleanliness check does not count ignored files, so they go with the directory; the
// doc of RemoveWorktree says so, and this holds it.
func TestRealRemoveWorktreeTakesIgnoredFilesWithIt(t *testing.T) {
	s := newWorktreeScene(t)
	exclude := filepath.Join(s.checkout, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("*.log\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.linked, "build.log"), []byte("output\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.g.RemoveWorktree(context.Background(), s.checkout, s.linked); err != nil {
		t.Fatalf("an ignored file made the worktree refused: %v", err)
	}
	if _, err := os.Stat(s.linked); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the worktree is still there: %v", err)
	}
}

// A worktree whose directory is gone cannot be looked at, so git's own words come back, not
// ErrWorktreeUnknown: it is listed, and prune is the verb for it.
func TestRealRemoveWorktreeOfAMissingDirectoryIsRefused(t *testing.T) {
	s := newWorktreeScene(t)
	gone := linkFree(t, s.linked)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	err := s.g.RemoveWorktree(context.Background(), s.checkout, gone)
	if err == nil || errors.Is(err, ErrWorktreeUnknown) {
		t.Fatalf("err %v", err)
	}
}

func TestRealRemoveWorktreeRefusesDirtyLockedAndMain(t *testing.T) {
	s := newWorktreeScene(t)
	ctx := context.Background()
	if err := os.WriteFile(filepath.Join(s.linked, "wip.txt"), []byte("wip\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.g.RemoveWorktree(ctx, s.checkout, s.linked); !errors.Is(err, ErrWorktreeDirty) {
		t.Fatalf("dirty: %v", err)
	}
	if err := os.Remove(filepath.Join(s.linked, "wip.txt")); err != nil {
		t.Fatal(err)
	}
	s.git(t, s.checkout, "worktree", "lock", s.linked)
	if err := s.g.RemoveWorktree(ctx, s.checkout, s.linked); !errors.Is(err, ErrWorktreeLocked) {
		t.Fatalf("locked: %v", err)
	}
	if err := s.g.RemoveWorktree(ctx, s.linked, s.checkout); !errors.Is(err, ErrWorktreeMain) {
		t.Fatalf("main: %v", err)
	}
	if _, err := os.Stat(s.linked); err != nil {
		t.Fatalf("a refused removal left the worktree gone: %v", err)
	}
}

// A link to the worktree names it as git prints it, so it is the same worktree.
func TestRealRemoveWorktreeFollowsALinkToTheWorktree(t *testing.T) {
	s := newWorktreeScene(t)
	via := filepath.Join(t.TempDir(), "via")
	if err := os.Symlink(s.linked, via); err != nil {
		t.Fatal(err)
	}
	if err := s.g.RemoveWorktree(context.Background(), s.checkout, via); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.linked); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the worktree is still there: %v", err)
	}
}
