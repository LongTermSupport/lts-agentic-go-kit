package rules

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// SharedDue forbids a test naming a due that two of its package's limits share, by which the
// fake clock can answer for the wrong timer.
var SharedDue = &analysis.Analyzer{
	Name: "project_shared_due",
	Doc: `project_shared_due flags, in a _test.go file, a call of a fake clock's AwaitDue or Armed
whose due is a constant equal to the value of two or more package-level time.Duration constants
the package under test declares in its non-test files (for an external test package, the package
it tests). A fake clock is a type whose method set has Advance(time.Duration). The due is judged
by its value, so RequestLimit, 10*time.Second and 20*time.Second/2 are all the same one; a
function literal in the test is part of it, and a helper that names the due is judged on its own.

Two limits with one value arm timers due the same time from the instant each is armed. AwaitDue
is answered by whichever is armed: a test that means the second can be told the first is armed,
advance the clock between the first's stop and the second's arming, and then wait for a timer
armed at the new time, which never fires. The clock refuses only a due two waiters share at the
moment it is asked (clock.ErrAmbiguousDue), so timers armed one after the other are not seen.
The originating forms: a join bounded by the same 30 s as a long-poll (a restore test hung in
CI), and a handshake and a first-request bound, both 10 s (a test failed under a loaded
-race -shuffle run).

Not caught: a due that is not a constant (a variable, a call); a limit that is a variable, or a
constant of another type; a timer armed with a literal duration the package does not name; a call
in a non-test file (a harness helper); a fake whose advance is spelled otherwise.

How to fix: name the timer by the function that arms it, clock.(*Fake).AwaitDueFrom(ctx, d, fn),
which waits for a waiter due d armed in fn.`,
	Run:        perPass(runSharedDue),
	ResultType: noResultType,
}

func runSharedDue(pass *analysis.Pass) {
	limits := sharedLimits(pass)
	if len(limits) == 0 {
		return
	}
	for _, f := range pass.Files {
		if !isTestFile(pass, f) {
			continue
		}
		for _, decl := range f.Decls {
			if fd, isFunc := decl.(*ast.FuncDecl); isFunc && fd.Body != nil {
				judgeSharedDue(pass, fd, limits)
			}
		}
	}
}

// sharedLimits is each value two or more package-level Duration constants of the package under
// test share, with their names: the package's own non-test declarations, or for an external test
// package those of the package it tests.
func sharedLimits(pass *analysis.Pass) map[string][]string {
	pkgs := []*types.Package{pass.Pkg}
	if under, ok := strings.CutSuffix(pass.Pkg.Path(), "_test"); ok {
		for _, imp := range pass.Pkg.Imports() {
			if imp.Path() == under {
				pkgs = append(pkgs, imp)
			}
		}
	}
	byValue := map[string][]string{}
	for _, pkg := range pkgs {
		scope := pkg.Scope()
		for _, name := range scope.Names() {
			c, isConst := scope.Lookup(name).(*types.Const)
			if !isConst || !isDuration(c.Type()) || strings.HasSuffix(pass.Fset.Position(c.Pos()).Filename, "_test.go") {
				continue
			}
			key := constant.ToInt(c.Val()).ExactString()
			byValue[key] = append(byValue[key], name)
		}
	}
	for key, names := range byValue {
		if len(names) < 2 {
			delete(byValue, key)
		}
	}
	return byValue
}

// judgeSharedDue reports each call in fd that names a shared due.
func judgeSharedDue(pass *analysis.Pass, fd *ast.FuncDecl, limits map[string][]string) {
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !isCall {
			return true
		}
		value, ok := namedDue(pass, call)
		if !ok {
			return true
		}
		names, shared := limits[value]
		if !shared {
			return true
		}
		slices.Sort(names)
		pass.Reportf(call.Pos(), "names a due the package's limits %s share (project_shared_due): AwaitDue or Armed can be answered by another limit's timer; name the timer by the function that arms it (AwaitDueFrom)", strings.Join(names, ", "))
		return true
	})
}

// namedDue is the constant due of a fake clock's AwaitDue or Armed call, as an exact integer.
func namedDue(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	sel, isSel := call.Fun.(*ast.SelectorExpr)
	if !isSel {
		return "", false
	}
	fn := fakeClockMethod(pass, sel)
	if fn == nil || (fn.Name() != "AwaitDue" && fn.Name() != "Armed") {
		return "", false
	}
	for _, arg := range call.Args {
		tv := pass.TypesInfo.Types[arg]
		if tv.Value != nil && isDuration(tv.Type) {
			return constant.ToInt(tv.Value).ExactString(), true
		}
	}
	return "", false
}
