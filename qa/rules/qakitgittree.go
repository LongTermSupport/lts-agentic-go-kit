package rules

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// qakitGitTreePkg is the one package of qakit that builds a git command: its Open asks git for
// the top level of the root a gate was given and refuses a root that is not it, and only the Tree
// it returns builds a command.
const qakitGitTreePkg = "qakit/gittree"

// qakitSegment is the path element every package of the QA process packages carries.
const qakitSegment = "qakit"

// gitProgramName is the program a QA package asks about its tree.
const gitProgramName = "git"

// QakitGitTree confines the building of a git command in qakit to qakit/gittree.
var QakitGitTree = &analysis.Analyzer{
	Name: "qakit_git_tree",
	Doc: `git command built outside qakit/gittree in a qakit package.

A QA package asks git about the root it was given: what git would publish, HEAD, a base. git
answers for the work tree it finds from that directory, which is the root's own only when the root
is that work tree's top level. Run in a copy of a commit placed inside another checkout, a gate
named the enclosing checkout's files and judged the wrong list; a root below a work tree's top is
judged by the whole tree's listing.

Flagged in a package under qakit other than qakit/gittree, test files aside: the constant "git" (a
literal or a named constant) as the first element of a string slice literal, the argv of a command;
and the constant "git" handed as the program to a function that takes its arguments after it (a
string parameter followed by ...string, as exec.Command does).

Not flagged: "git" compared with a program, or passed as any other argument; a slice whose first
word is not git. Test files are not judged: they build the argv they expect a fake to see.

Not caught: an argv built element by element, or whose program is a variable that is not a
constant; git run under another name (a path to it, a shell); a Tree written by hand instead of
returned by Open, which Tree.Cmd refuses with a panic when it is used.

How to fix: open the root with gittree.Open, which refuses a root that is not its work tree's top
level, naming both, and build each command with the Tree's Cmd.`,
	Run:        perPass(runQakitGitTree),
	ResultType: noResultType,
}

func runQakitGitTree(pass *analysis.Pass) {
	path := pass.Pkg.Path()
	if !underQakit(path) || ownedBy(path, qakitGitTreePkg) {
		return
	}
	for _, f := range pass.Files {
		if isTestFile(pass, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				judgeGitArgv(pass, n)
			case *ast.CallExpr:
				judgeGitProgramArg(pass, n)
			}
			return true
		})
	}
}

// underQakit is whether the package path has qakit as an element.
func underQakit(pkgPath string) bool {
	path := pkgPath
	if i := strings.IndexByte(path, ' '); i >= 0 {
		path = path[:i]
	}
	for _, element := range strings.Split(path, "/") {
		if element == qakitSegment {
			return true
		}
	}
	return false
}

// judgeGitArgv reports a string slice literal whose first element is the constant git.
func judgeGitArgv(pass *analysis.Pass, lit *ast.CompositeLit) {
	if len(lit.Elts) == 0 || !isStringSliceType(pass.TypesInfo.TypeOf(lit)) {
		return
	}
	if isGitConst(pass, lit.Elts[0]) {
		reportQakitGit(pass, lit.Elts[0])
	}
}

// judgeGitProgramArg reports the constant git handed to the string parameter that a ...string
// parameter follows: the program of a runner that takes its arguments after it.
func judgeGitProgramArg(pass *analysis.Pass, call *ast.CallExpr) {
	sig, ok := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
	if !ok || !sig.Variadic() {
		return
	}
	params := sig.Params()
	program := params.Len() - 2
	if program < 0 || program >= len(call.Args) || !isStringType(params.At(program).Type()) {
		return
	}
	if isGitConst(pass, call.Args[program]) {
		reportQakitGit(pass, call.Args[program])
	}
}

func reportQakitGit(pass *analysis.Pass, at ast.Expr) {
	pass.Reportf(at.Pos(), "git command built outside %s: git answers for the work tree it finds from the directory, which is the root's only when the root is its top level; open the root with gittree.Open and build the command with the Tree's Cmd", qakitGitTreePkg)
}

// isGitConst is whether expr is a constant string equal to git.
func isGitConst(pass *analysis.Pass, expr ast.Expr) bool {
	s, ok := stringConst(pass, expr)
	return ok && s == gitProgramName
}

// isStringSliceType is whether t is a slice of strings.
func isStringSliceType(t types.Type) bool {
	if t == nil {
		return false
	}
	s, ok := t.Underlying().(*types.Slice)
	return ok && isStringType(s.Elem())
}

// isStringType is whether t is a string.
func isStringType(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.String
}
