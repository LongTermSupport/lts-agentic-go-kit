// Package gittree is the one place a QA package builds a git command (rule qakit_git_tree).
//
// git answers for the work tree it finds from the directory it runs in, and that tree is the
// root's own only when the root is its top level. Open asks git for the top level of the root a
// gate was given, compares the two free of symlinks, and refuses a root that is not it: a copy of
// a commit placed inside another checkout, or a directory below a work tree's top. A gate with no
// root opens its working directory the same way. Only a Tree builds a command, so no gate asks git
// about a root nobody checked.
//
// Every git command here runs without GIT_DIR and GIT_WORK_TREE: with either set (git sets
// GIT_DIR itself for a hook in a linked work tree) git calls whatever directory it was given the
// top of a work tree, and reads another repository's files, so the top-level test would pass for
// a copy inside another checkout. GIT_INDEX_FILE, GIT_COMMON_DIR and GIT_OBJECT_DIRECTORY stay:
// they change which data git reads, not which directory it calls the top, and a hook's
// GIT_INDEX_FILE is the index of the commit being made, which a gate run from the hook may want
// to see. A hook in a linked work tree was checked with git 2.47: git sets GIT_DIR there (to the
// work tree's own git directory) and sets neither GIT_WORK_TREE nor GIT_COMMON_DIR, so a
// GIT_COMMON_DIR in the environment is a caller's own choice, not something git passes on.
//
// A gate reads checkouts other parties can write, so every git here runs as githard.ReadOnlyEnv
// says: the module's git configuration, no ssh, no credential helper, no transport, no lazy fetch
// and no optional lock, with what githard.Dropped names removed from the environment. A filter
// driver is not covered: Tree.Cmd is for verbs that read names and refs, while status, diff and
// add read file content and can run a filter the repository names. A hook the config names is
// switched off; Open refuses git 2.54, which runs one and has no switch (ErrUnpinnableHooks).
package gittree

import (
	"context"
	"fmt"
	"strings"

	"github.com/LongTermSupport/lts-agentic-go-kit/internal/githard"
	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/rootpath"
)

// program is the git a gate runs.
const program = "git"

// Tree is a root git confirmed is the top level of its work tree.
type Tree struct {
	top string
}

// ErrUnpinnableHooks is a git that runs hooks a checkout's config names and has no setting that
// stops them; errors.Is matches Open's refusal of one.
var ErrUnpinnableHooks = githard.ErrUnpinnableHooks

// NotTopLevelError is a root that is not the top level of the work tree git finds there.
type NotTopLevelError struct {
	Root, TopLevel string
}

func (e *NotTopLevelError) Error() string {
	return fmt.Sprintf("%s is not the top level of the work tree git finds there (%s): git would answer for that tree, so the gate cannot judge this root; give it the top level of its own work tree", e.Root, e.TopLevel)
}

// Open asks git, in root, for the top level of its work tree and returns the Tree when that is
// root, both resolved free of symlinks by eval.
func Open(ctx context.Context, run proc.Runner, eval rootpath.Eval, root string) (Tree, error) {
	// Tree.Cmd takes any verb, so a git that cannot be kept from running config hooks gets no Tree.
	printed, err := ask(ctx, run, root, "version")
	if err != nil {
		return Tree{}, err
	}
	if err := githard.CheckVersion(printed); err != nil {
		return Tree{}, err
	}
	top, err := topLevel(ctx, run, root)
	if err != nil {
		return Tree{}, err
	}
	realTop, err := eval(top)
	if err != nil {
		return Tree{}, fmt.Errorf("the top level git names for %s, %s: %w", root, top, err)
	}
	realRoot, err := eval(root)
	if err != nil {
		return Tree{}, fmt.Errorf("the root %s: %w", root, err)
	}
	if realTop != realRoot {
		return Tree{}, &NotTopLevelError{Root: root, TopLevel: top}
	}
	return Tree{top: root}, nil
}

// topLevel asks git, in dir, for the top level of its work tree.
func topLevel(ctx context.Context, run proc.Runner, dir string) (string, error) {
	out, err := ask(ctx, run, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	top := strings.TrimSpace(out)
	if top == "" {
		return "", fmt.Errorf("git rev-parse --show-toplevel in %s printed no top level", dir)
	}
	return top, nil
}

// ask is what git printed for args in dir; anything but a clean success is an error.
func ask(ctx context.Context, run proc.Runner, dir string, args ...string) (string, error) {
	verb := "git " + strings.Join(args, " ")
	res, err := run.Run(ctx, gitCmd(dir, args...))
	if err != nil {
		return "", fmt.Errorf("%s in %s: %w", verb, dir, err)
	}
	switch {
	case res.TimedOut:
		return "", fmt.Errorf("%s in %s timed out", verb, dir)
	case res.Leftover:
		return "", fmt.Errorf("%s in %s left a process holding its output", verb, dir)
	case res.Code != 0:
		return "", fmt.Errorf("%s in %s exited %d: %s", verb, dir, res.Code, strings.TrimSpace(res.Stderr))
	}
	return res.Stdout, nil
}

// Top is the root as the gate gave it.
func (t Tree) Top() string { return t.top }

// Cmd is git run with args in the tree's top level. A Tree not returned by Open has no top level,
// and git would run in the process's own directory, which is the defect Open refuses: Cmd panics
// instead, because no caller can act on a Tree nobody checked.
func (t Tree) Cmd(args ...string) proc.Cmd {
	if t.top == "" {
		panic(zeroTreeMessage)
	}
	return gitCmd(t.top, args...)
}

// gitCmd is git run with args in dir, under the module's git configuration and with the variables
// that name another work tree or add to that configuration dropped: the one place this package
// builds a command.
func gitCmd(dir string, args ...string) proc.Cmd {
	return proc.Cmd{
		Argv: append([]string{program}, args...),
		Dir:  dir,
		Env:  githard.ReadOnlyEnv(),
		Drop: func(key string) bool { return redirectsGit(key) || githard.Dropped(key) },
	}
}

// redirectsGit is whether an environment variable names the repository or work tree git answers
// for, instead of the directory it runs in.
func redirectsGit(key string) bool { return key == "GIT_DIR" || key == "GIT_WORK_TREE" }

// zeroTreeMessage is what Cmd panics with on a Tree that Open did not make.
const zeroTreeMessage = "git asked through a Tree that Open did not make"
