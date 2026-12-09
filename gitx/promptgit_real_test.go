package gitx

import (
	"context"
	"path/filepath"
	"testing"
)

// In a linked worktree the git directory and the common directory differ, and the prompt's two
// rev-parse questions are answered with each its own, as real git names them: a swap of the two
// is invisible in a plain checkout, where they are one directory.
func TestPromptGitNamesTheWorktreesOwnDirectoryAndTheCommonOne(t *testing.T) {
	g, p, checkout, elsewhere := redirectScene(t)
	wt := filepath.Join(elsewhere, "wt")
	p.git(t, checkout, "worktree", "add", "--quiet", "-b", "side", wt)
	for query, real := range map[string][]string{
		"--git-dir":        {"rev-parse", "--absolute-git-dir"},
		"--git-common-dir": {"rev-parse", "--path-format=absolute", "--git-common-dir"},
	} {
		res, err := g.PromptGit(context.Background(), wt, "", []string{"rev-parse", query})
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		if want := string(gitOut(t, wt, real...)); string(res.Stdout) != want {
			t.Errorf("%s: %q, real git %q", query, res.Stdout, want)
		}
	}
}
