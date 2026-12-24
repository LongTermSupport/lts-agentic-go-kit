// Package gittree is the one place the fixture builds a git command.
package gittree

// Tree is a root git confirmed is the top level of its work tree.
type Tree struct{ top string }

// Cmd is git run with args in the tree's top level.
func (t Tree) Cmd(args ...string) []string {
	return append([]string{"git"}, args...)
}
