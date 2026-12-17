package gitx_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
)

// listing is git worktree list --porcelain -z: NUL ends each attribute and an empty one ends a record.
func worktreeListing(records ...[]string) execx.Result {
	var b strings.Builder
	for _, rec := range records {
		for _, attr := range rec {
			b.WriteString(attr + "\x00")
		}
		b.WriteString("\x00")
	}
	return execx.Result{Stdout: []byte(b.String())}
}

var (
	mainTree   = []string{"worktree " + dir, "HEAD " + strings.Repeat("a", 40), "branch refs/heads/main"}
	topicTree  = []string{"worktree /srv/wt-topic", "HEAD " + strings.Repeat("b", 40), "branch refs/heads/topic"}
	loneTree   = []string{"worktree /srv/wt-detached", "HEAD " + strings.Repeat("c", 40), "detached", "locked on a usb stick"}
	bareTree   = []string{"worktree /srv/bare.git", "bare"}
	prunedTree = []string{"worktree /srv/wt-gone", "HEAD " + strings.Repeat("d", 40), "detached", "prunable gitdir file points to non-existent location"}
)

func TestWorktreesParsesEveryKindOfEntry(t *testing.T) {
	f := probed()
	f.On([]string{"git", "worktree", "list"}, worktreeListing(mainTree, topicTree, loneTree, bareTree, prunedTree))
	got, err := gitx.New(f).Worktrees(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []gitx.Worktree{
		{Path: dir, Branch: "main"},
		{Path: "/srv/wt-topic", Branch: "topic"},
		{Path: "/srv/wt-detached", Detached: true, Locked: true, LockReason: "on a usb stick"},
		{Path: "/srv/bare.git", Bare: true},
		{Path: "/srv/wt-gone", Detached: true},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if args := last(f).Args; !slices.Equal(args, []string{"worktree", "list", "--porcelain", "-z"}) {
		t.Fatalf("ran %v", args)
	}
}

func TestWorktreesLockedWithNoReasonIsStillLocked(t *testing.T) {
	f := probed()
	f.On([]string{"git", "worktree", "list"}, worktreeListing([]string{"worktree /srv/w", "HEAD " + strings.Repeat("a", 40), "branch refs/heads/x", "locked"}))
	got, err := gitx.New(f).Worktrees(context.Background(), dir)
	if err != nil || len(got) != 1 || !got[0].Locked || got[0].LockReason != "" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// A listing git printed in a shape this reading does not know is an error, never a worktree
// quietly taken for an unlocked, clean one.
func TestWorktreesRefusesWhatItCannotRead(t *testing.T) {
	for name, listing := range map[string]execx.Result{
		"an attribute it does not know":     worktreeListing([]string{"worktree /srv/w", "frobnicated yes"}),
		"a record that names no worktree":   worktreeListing([]string{"HEAD " + strings.Repeat("a", 40)}),
		"a branch that is not a local one":  worktreeListing([]string{"worktree /srv/w", "branch refs/remotes/origin/x"}),
		"a branch and a detached HEAD":      worktreeListing([]string{"worktree /srv/w", "branch refs/heads/x", "detached"}),
		"a worktree line with no path":      worktreeListing([]string{"worktree "}),
		"text git never ends with its NULs": {Stdout: []byte("worktree /srv/w")},
		"no worktree at all":                {},
	} {
		f := probed()
		f.On([]string{"git", "worktree", "list"}, listing)
		if got, err := gitx.New(f).Worktrees(context.Background(), dir); err == nil {
			t.Errorf("%s: got %+v, want an error", name, got)
		}
	}
}

func TestWorktreesReportsGitsWords(t *testing.T) {
	f := probed()
	f.On([]string{"git", "worktree"}, gitFail("fatal: not a git repository"))
	if _, err := gitx.New(f).Worktrees(context.Background(), dir); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("err %v", err)
	}
}

func TestBranchesMergedIntoNamesTheLocalBranchesAtOrBehindRef(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "rev-parse"}, execx.Result{})
	f.On([]string{"git", "for-each-ref"}, execx.Result{Stdout: []byte("refs/heads/main\nrefs/heads/feature/x\n")})
	got, err := gitx.New(f).BranchesMergedInto(context.Background(), dir, "origin/main")
	if err != nil || !slices.Equal(got, []string{"main", "feature/x"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	want := [][]string{
		{"rev-parse", "--verify", "--quiet", "origin/main^{commit}"},
		{"for-each-ref", "--merged=origin/main", "--format=%(refname)", "refs/heads/"},
	}
	if got := argvs(f); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("ran %v", got)
	}
}

func TestBranchesMergedIntoNoneIsEmptyNotAnError(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "rev-parse"}, execx.Result{})
	f.On([]string{"git", "for-each-ref"}, execx.Result{})
	got, err := gitx.New(f).BranchesMergedInto(context.Background(), dir, "main")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

// A ref that is not there, or that git would read as an option, stops before any listing: a typo
// must not read as "nothing is merged", nor as "everything is".
func TestBranchesMergedIntoRefusesARefThatDoesNotResolve(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "rev-parse"}, gitFail(""))
	if _, err := gitx.New(f).BranchesMergedInto(context.Background(), dir, "nope"); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("err %v", err)
	}
	for _, argv := range argvs(f) {
		if argv[0] == "for-each-ref" {
			t.Fatalf("listed anyway: %v", argv)
		}
	}
}

func TestBranchesMergedIntoRefusesARefThatIsAnOption(t *testing.T) {
	f := &execx.Fake{}
	for _, ref := range []string{"", "--all", "-x"} {
		if _, err := gitx.New(f).BranchesMergedInto(context.Background(), dir, ref); err == nil {
			t.Errorf("ref %q: want an error", ref)
		}
	}
	if len(f.Calls()) != 0 {
		t.Fatalf("ran git: %v", argvs(f))
	}
}

func TestBranchesMergedIntoRefusesAnAnswerItCannotRead(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"git", "rev-parse"}, execx.Result{})
	f.On([]string{"git", "for-each-ref"}, execx.Result{Stdout: []byte("refs/tags/v1\n")})
	if got, err := gitx.New(f).BranchesMergedInto(context.Background(), dir, "main"); err == nil {
		t.Fatalf("got %v, want an error", got)
	}
}

// removeFake answers the worktree listing and, for the worktree's own status, the given porcelain.
func removeFake(status string, worktrees ...[]string) *execx.Fake {
	f := probed()
	f.On([]string{"git", "worktree", "list"}, worktreeListing(worktrees...))
	f.On([]string{"git", "status"}, execx.Result{Stdout: []byte(status)})
	f.On([]string{"git", "ls-files"}, execx.Result{})
	f.On([]string{"git", "worktree", "remove"}, execx.Result{})
	return f
}

// ranGit is whether f ran a git whose arguments start with args.
func ranGit(f *execx.Fake, args ...string) bool {
	for _, argv := range argvs(f) {
		if len(argv) >= len(args) && slices.Equal(argv[:len(args)], args) {
			return true
		}
	}
	return false
}

func TestRemoveWorktreeRemovesACleanOneWithoutForce(t *testing.T) {
	f := removeFake("", mainTree, topicTree)
	if err := gitx.New(f).RemoveWorktree(context.Background(), dir, "/srv/wt-topic"); err != nil {
		t.Fatal(err)
	}
	c := last(f)
	if want := []string{"worktree", "remove", "/srv/wt-topic"}; !slices.Equal(c.Args, want) {
		t.Fatalf("ran %v", c.Args)
	}
	for _, argv := range argvs(f) {
		for _, a := range argv {
			if a == "--force" || a == "-f" {
				t.Fatalf("forced: %v", argv)
			}
		}
	}
}

func TestRemoveWorktreeRefusesADirtyOne(t *testing.T) {
	f := removeFake("?? notes.txt\n", mainTree, topicTree)
	err := gitx.New(f).RemoveWorktree(context.Background(), dir, "/srv/wt-topic")
	if !errors.Is(err, gitx.ErrWorktreeDirty) {
		t.Fatalf("err %v", err)
	}
	if ranGit(f, "worktree", "remove") {
		t.Fatalf("removed a dirty worktree: %v", argvs(f))
	}
}

func TestRemoveWorktreeRefusesALockedOneBeforeLookingAtItsFiles(t *testing.T) {
	f := removeFake("", mainTree, loneTree)
	err := gitx.New(f).RemoveWorktree(context.Background(), dir, "/srv/wt-detached")
	if !errors.Is(err, gitx.ErrWorktreeLocked) || !strings.Contains(err.Error(), "on a usb stick") {
		t.Fatalf("err %v", err)
	}
	if ranGit(f, "worktree", "remove") || ranGit(f, "status") {
		t.Fatalf("went on after the lock: %v", argvs(f))
	}
}

func TestRemoveWorktreeRefusesTheMainWorktree(t *testing.T) {
	f := removeFake("", mainTree, topicTree)
	err := gitx.New(f).RemoveWorktree(context.Background(), dir, dir)
	if !errors.Is(err, gitx.ErrWorktreeMain) {
		t.Fatalf("err %v", err)
	}
	if ranGit(f, "worktree", "remove") {
		t.Fatalf("removed the main worktree: %v", argvs(f))
	}
}

func TestRemoveWorktreeRefusesAPathGitDoesNotListNorGuesses(t *testing.T) {
	f := removeFake("", mainTree, topicTree)
	for _, path := range []string{"/srv/other", "", "-f", "wt-topic"} {
		err := gitx.New(f).RemoveWorktree(context.Background(), dir, path)
		if err == nil || !errors.Is(err, gitx.ErrWorktreeUnknown) {
			t.Errorf("path %q: err %v", path, err)
		}
	}
	if ranGit(f, "worktree", "remove") {
		t.Fatalf("removed something: %v", argvs(f))
	}
}

func TestRemoveWorktreeReportsGitsRefusal(t *testing.T) {
	f := probed()
	f.On([]string{"git", "worktree", "list"}, worktreeListing(mainTree, topicTree))
	f.On([]string{"git", "status"}, execx.Result{})
	f.On([]string{"git", "ls-files"}, execx.Result{})
	f.On([]string{"git", "worktree", "remove"}, gitFail("fatal: working trees containing submodules cannot be moved or removed"))
	err := gitx.New(f).RemoveWorktree(context.Background(), dir, "/srv/wt-topic")
	if err == nil || !strings.Contains(err.Error(), "submodules") {
		t.Fatalf("err %v", err)
	}
}
