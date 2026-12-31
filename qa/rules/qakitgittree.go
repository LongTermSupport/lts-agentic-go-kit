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

Inside qakit/gittree it flags a proc.Cmd literal whose Env is not the call githard.ReadOnlyEnv()
or whose Drop never names githard.Dropped, a new(proc.Cmd), and an assignment to a proc.Cmd's Env
or Drop: a git built without the module's git configuration obeys a checkout's own config, which
names programs.

How to fix: open the root with gittree.Open, which refuses a root that is not its work tree's top
level, naming both, and build each command with the Tree's Cmd.`,
	Run:        perPass(runQakitGitTree),
	ResultType: noResultType,
}

func runQakitGitTree(pass *analysis.Pass) {
	path := pass.Pkg.Path()
	if !underQakit(path) {
		return
	}
	if ownedBy(path, qakitGitTreePkg) {
		judgeGitTreeCommands(pass)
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

// gitConfigPkg is the package holding the module's git configuration.
const gitConfigPkg = "internal/githard"

// judgeGitTreeCommands reports every proc.Cmd of the one git-building package that is not built
// on the module's git configuration, or is changed after it was built.
func judgeGitTreeCommands(pass *analysis.Pass) {
	for _, f := range pass.Files {
		if isTestFile(pass, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if isProcCmd(pass.TypesInfo.TypeOf(n)) && !underGitConfig(pass, n) {
					reportUnconfiguredGit(pass, n)
				}
			case *ast.CallExpr:
				if isNewProcCmd(pass, n) {
					reportUnconfiguredGit(pass, n)
				}
			case *ast.AssignStmt:
				for _, left := range n.Lhs {
					if setsGitConfig(pass, left) {
						reportUnconfiguredGit(pass, left)
					}
				}
			}
			return true
		})
	}
}

func reportUnconfiguredGit(pass *analysis.Pass, at ast.Node) {
	pass.Reportf(at.Pos(), "git command built without the module's git configuration: a checkout's own config names programs git starts; build it as one literal with Env: githard.ReadOnlyEnv() and a Drop that names githard.Dropped")
}

// isProcCmd is whether t is the process seam's Cmd, or a pointer to it.
func isProcCmd(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && named.Obj().Name() == "Cmd" && named.Obj().Pkg() != nil && ownedBy(named.Obj().Pkg().Path(), procPkg)
}

// isNewProcCmd is whether call is new of the process seam's Cmd.
func isNewProcCmd(pass *analysis.Pass, call *ast.CallExpr) bool {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || len(call.Args) != 1 {
		return false
	}
	builtin, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && builtin.Name() == "new" && isProcCmd(pass.TypesInfo.TypeOf(call.Args[0]))
}

// setsGitConfig is whether left is the Env or Drop of a proc.Cmd.
func setsGitConfig(pass *analysis.Pass, left ast.Expr) bool {
	selector, ok := left.(*ast.SelectorExpr)
	return ok && (selector.Sel.Name == "Env" || selector.Sel.Name == "Drop") && isProcCmd(pass.TypesInfo.TypeOf(selector.X))
}

// underGitConfig is whether the literal's Env is the call githard.ReadOnlyEnv() and its Drop
// names githard.Dropped.
func underGitConfig(pass *analysis.Pass, lit *ast.CompositeLit) bool {
	env, drop := false, false
	for _, element := range lit.Elts {
		kv, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		switch key.Name {
		case "Env":
			call, isCall := kv.Value.(*ast.CallExpr)
			env = isCall && usesGitConfig(pass, call.Fun, "ReadOnlyEnv")
		case "Drop":
			drop = usesGitConfig(pass, kv.Value, "Dropped")
		}
	}
	return env && drop
}

// usesGitConfig is whether expr names the function of githard called name anywhere in it.
func usesGitConfig(pass *analysis.Pass, expr ast.Expr, name string) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			fn, isFunc := pass.TypesInfo.Uses[id].(*types.Func)
			found = found || isFunc && fn.Name() == name && fn.Pkg() != nil && ownedBy(fn.Pkg().Path(), gitConfigPkg)
		}
		return !found
	})
	return found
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
