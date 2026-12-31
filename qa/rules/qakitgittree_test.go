package rules

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// A QA package asked git about the root it was given, and git answered for the enclosing
// checkout when the root was a directory inside one. The fixtures are the defect (a literal git
// argv, one spelled through a constant, an append, a program handed to a runner), the one package
// that may build the command, and the clean forms (a Tree's command, a comparison, another
// program, git as an argument, a program held in a variable, a test).
func TestQakitGitTree(t *testing.T) {
	root := filepath.Join(analysistest.TestData(), "qakitgittree")
	analysistest.Run(t, root, QakitGitTree, "fix/qakit/badgit", "fix/qakit/goodgit", "fix/qakit/gittree", "fix/bare/qakit/gittree")
}
