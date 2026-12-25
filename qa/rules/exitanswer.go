package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// The names of the exit status the rule reads: its type, the one function that answers whether a
// program ended itself, and the field that says a signal ended it.
const (
	exitErrorType   = "ExitError"
	exitedNonZeroFn = "ExitedNonZero"
	signalField     = "Signal"
	codeFieldName   = "Code"
)

// ExitAnswer flags a function that reads a command's exit status without ruling out a signal.
var ExitAnswer = &analysis.Analyzer{
	Name: "project_exit_answer",
	Doc: `project_exit_answer flags, outside test files and outside the package that owns the exit
status (execx), a function that reads the *execx.ExitError of a command (errors.AsType, errors.As,
a type assertion or a type switch case) and never rules out that a signal ended the command: it
does not call execx.ExitedNonZero, does not read the Signal field, and does not compare the Code
field for equality with a constant that is not negative.

A command a signal ended did not answer. Its status is Code -1 with Signal set, so a reader that
takes any exit error as the answer reports "no" where the truth is "could not say": a probe of a
unit's state killed on the way read as a stopped unit, a password check killed on the way read as
a wrong password. A code compared with zero, or the text the command printed, does not tell the
two apart either.

Not caught: a status read in a function literal assigned at package level, a status handed to
another function as the error and read there (that function is judged by the same rule), and a
signal ruled out in a different function from the one that reads the status.

How to fix: ask execx.ExitedNonZero(err) before taking the exit as the answer (it is true only for
a program that ended itself with a non-zero status), or compare Code for equality with a status
the program documents, and return anything else as the error it is.`,
	Run:        perPass(runExitAnswer),
	ResultType: noResultType,
}

func runExitAnswer(pass *analysis.Pass) {
	if ownedBy(pass.Pkg.Path(), execxPkg) {
		return
	}
	for _, f := range pass.Files {
		if isTestFile(pass, f) {
			continue
		}
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				checkExitAnswer(pass, fd.Body)
			}
		}
	}
}

// checkExitAnswer reports the first read of an exit status in body when body shows no sign that a
// signal was ruled out.
func checkExitAnswer(pass *analysis.Pass, body *ast.BlockStmt) {
	var first ast.Node
	ruledOut := false
	note := func(n ast.Node) {
		if first == nil {
			first = n
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if readsExitError(pass, n) {
				note(n)
			}
			if isExitedNonZero(pass, n) {
				ruledOut = true
			}
		case *ast.TypeAssertExpr:
			if n.Type != nil && isExitError(pass.TypesInfo.TypeOf(n.Type)) {
				note(n)
			}
		case *ast.CaseClause:
			for _, e := range n.List {
				if isExitError(pass.TypesInfo.TypeOf(e)) {
					note(e)
				}
			}
		case *ast.SelectorExpr:
			if isExitErrorField(pass, n, signalField) {
				ruledOut = true
			}
		case *ast.BinaryExpr:
			if n.Op == token.EQL && (codeAgainstConstant(pass, n.X, n.Y) || codeAgainstConstant(pass, n.Y, n.X)) {
				ruledOut = true
			}
		}
		return true
	})
	if first != nil && !ruledOut {
		pass.Reportf(first.Pos(), "this reads a command's exit status as an answer without ruling out a signal (project_exit_answer): a command a signal ended has no answer; ask execx.ExitedNonZero first, or compare the code for equality with a status the program documents, and return anything else as the error it is")
	}
}

// readsExitError is whether call takes an *ExitError out of an error: errors.AsType[*ExitError] or
// errors.As with a pointer to an *ExitError.
func readsExitError(pass *analysis.Pass, call *ast.CallExpr) bool {
	fun := call.Fun
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	f, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok {
		return false
	}
	if isPkgFunc(f, "errors", "AsType") {
		args := pass.TypesInfo.Instances[sel.Sel].TypeArgs
		return args != nil && args.Len() == 1 && isExitError(args.At(0))
	}
	if isPkgFunc(f, "errors", "As") && len(call.Args) == 2 {
		ptr, ok := pass.TypesInfo.TypeOf(call.Args[1]).(*types.Pointer)
		return ok && isExitError(ptr.Elem())
	}
	return false
}

// isExitError is whether t, or what it points to, is the exit status type of the execx package.
func isExitError(t types.Type) bool {
	if t == nil {
		return false
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Name() == exitErrorType && ownedBy(named.Obj().Pkg().Path(), execxPkg)
}

// isExitedNonZero is whether call is execx's ExitedNonZero.
func isExitedNonZero(pass *analysis.Pass, call *ast.CallExpr) bool {
	f := calledFunc(pass, call)
	return f != nil && f.Name() == exitedNonZeroFn && f.Pkg() != nil && ownedBy(f.Pkg().Path(), execxPkg)
}

// isExitErrorField is whether sel reads the named field of an exit status.
func isExitErrorField(pass *analysis.Pass, sel *ast.SelectorExpr, name string) bool {
	if sel.Sel.Name != name {
		return false
	}
	s, ok := pass.TypesInfo.Selections[sel]
	return ok && s.Kind() == types.FieldVal && isExitError(s.Recv())
}

// codeAgainstConstant is whether code reads the Code field of an exit status and other is a
// constant that is not negative: an exit of -1 (a signal) never equals it.
func codeAgainstConstant(pass *analysis.Pass, code, other ast.Expr) bool {
	sel, ok := code.(*ast.SelectorExpr)
	if !ok || !isExitErrorField(pass, sel, codeFieldName) {
		return false
	}
	tv, ok := pass.TypesInfo.Types[other]
	return ok && tv.Value != nil && tv.Value.Kind() == constant.Int && constant.Sign(tv.Value) >= 0
}
