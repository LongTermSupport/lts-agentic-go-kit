package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// The names of the exit status the rule reads: its type, the one function that answers whether a
// program ended itself, and the fields that say a signal ended it.
const (
	exitErrorType   = "ExitError"
	exitedNonZeroFn = "ExitedNonZero"
	signalField     = "Signal"
	codeFieldName   = "Code"
)

// ExitAnswer flags a function that reads a command's exit status without deciding on a signal.
var ExitAnswer = &analysis.Analyzer{
	Name: "project_exit_answer",
	Doc: `project_exit_answer flags, outside test files and outside the package that owns the exit
status (execx), a function or function literal that reads the *execx.ExitError of a command
(errors.AsType, errors.As, a type assertion or a type switch case) and does not decide on a
signal. A function decides on it where the value reaches a branch or a result: the result of
execx.ExitedNonZero, asked of the same error that was read, in an if, for or switch condition (a
boolean operand of one, or a tagless switch case) or returned; the Signal field compared, used as
a switch tag, returned, or stored into a field or an element; a plain variable the signal was
copied into counts the same way once it is compared, switched on or returned; or the Code field
compared for equality with a constant above zero (a command that ended itself with a status of
zero gives no exit error, so a comparison with zero settles nothing), for greater than a constant
that is not below -1, for at least a constant that is not negative, or switched on with only
constants above zero and no default. A call whose result is
dropped, a signal only printed, or ExitedNonZero asked of another error does not decide.

A command a signal ended did not answer: its status is Code -1 with Signal set, so a reader that
takes any exit error as the answer reports "no" where the truth is "could not say": a probe killed
on the way read as a negative answer. A code compared with zero, or the text the command printed,
does not tell the two apart either. os/exec's own exit error and Result.ExitCode are read only
inside execx, which another rule confines; this rule judges the status execx hands on.

Not caught: a status read in a function literal assigned at package level; a status handed to
another function as the error and read there (that function is judged by the same rule); a field
comparison on a status other than the one read in the same function; a decision kept in a variable
other than a plain copy of the signal, and used later; a status carried by a positional struct literal.

How to fix: ask execx.ExitedNonZero(err) of the error you read before taking the exit as the answer
(it is true only for a program that ended itself with a non-zero status), or compare Code for
equality with a status the program documents, and return anything else as the error it is.`,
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
		ast.Inspect(f, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				if fn.Body != nil {
					judgeExitAnswer(pass, fn.Body)
				}
			case *ast.FuncLit:
				judgeExitAnswer(pass, fn.Body)
			}
			return true
		})
	}
}

// exitRead is one place a function takes an exit status out of an error: where, and the error
// it came from, as written.
type exitRead struct {
	at  ast.Node
	err string
}

// exitFacts is what one function body shows: the reads, the expressions whose value reaches a
// branch or a result, and whether a field of the status decides.
type exitFacts struct {
	reads     []exitRead
	deciding  map[ast.Expr]bool
	fieldRule bool
	// signalLocals are the plain variables the Signal field was copied into.
	signalLocals map[types.Object]bool
}

// noteSignalLocals records a plain variable that takes the Signal field, so a decision on the
// variable is a decision on the signal.
func (f *exitFacts) noteSignalLocals(pass *analysis.Pass, n ast.Node) {
	s, ok := n.(*ast.AssignStmt)
	if !ok || len(s.Lhs) != len(s.Rhs) {
		return
	}
	for i, r := range s.Rhs {
		id, local := s.Lhs[i].(*ast.Ident)
		if !local || id.Name == "_" || !isExitErrorFieldExpr(pass, r, signalField) {
			continue
		}
		if obj := pass.TypesInfo.ObjectOf(id); obj != nil {
			f.signalLocals[obj] = true
		}
	}
}

// isSignal is whether e is the Signal field or a plain variable it was copied into.
func (f *exitFacts) isSignal(pass *analysis.Pass, e ast.Expr) bool {
	if isExitErrorFieldExpr(pass, e, signalField) {
		return true
	}
	id, ok := e.(*ast.Ident)
	return ok && f.signalLocals[pass.TypesInfo.ObjectOf(id)]
}

// judgeExitAnswer reports the first read of an exit status in body that the body does not decide
// on. A function literal inside body is judged on its own.
func judgeExitAnswer(pass *analysis.Pass, body *ast.BlockStmt) {
	facts := exitFacts{deciding: map[ast.Expr]bool{}, signalLocals: map[types.Object]bool{}}
	ownStatements(body, func(n ast.Node) { facts.noteSignalLocals(pass, n) })
	ownStatements(body, func(n ast.Node) { facts.markDeciding(pass, n) })
	ownStatements(body, func(n ast.Node) { facts.collect(pass, n) })
	asked := facts.askedErrors(pass, body)
	if facts.fieldRule {
		return
	}
	for _, r := range facts.reads {
		if !asked[r.err] {
			pass.Reportf(r.at.Pos(), "this reads a command's exit status as an answer without deciding on a signal (project_exit_answer): a command a signal ended has no answer; ask execx.ExitedNonZero of this error where it decides, or compare the code for equality with a status the program documents, and return anything else as the error it is")
			return
		}
	}
}

// ownStatements calls visit for every node of body but those inside a function literal.
func ownStatements(body *ast.BlockStmt, visit func(ast.Node)) {
	ast.Inspect(body, func(n ast.Node) bool {
		if _, lit := n.(*ast.FuncLit); lit {
			return false
		}
		if n != nil {
			visit(n)
		}
		return true
	})
}

// markDeciding records the expressions whose value reaches a branch or a result, and the
// statements that decide on a signal by what they do with it.
func (f *exitFacts) markDeciding(pass *analysis.Pass, n ast.Node) {
	switch s := n.(type) {
	case *ast.IfStmt:
		f.mark(s.Cond)
	case *ast.ForStmt:
		if s.Cond != nil {
			f.mark(s.Cond)
		}
	case *ast.ReturnStmt:
		for _, r := range s.Results {
			f.mark(r)
			f.fieldRule = f.fieldRule || f.isSignal(pass, r)
		}
	case *ast.AssignStmt:
		if len(s.Lhs) == len(s.Rhs) {
			for i, r := range s.Rhs {
				if _, local := s.Lhs[i].(*ast.Ident); !local {
					f.fieldRule = f.fieldRule || isExitErrorFieldExpr(pass, r, signalField)
				}
			}
		}
	case *ast.KeyValueExpr:
		f.fieldRule = f.fieldRule || isExitErrorFieldExpr(pass, s.Value, signalField)
	case *ast.SwitchStmt:
		f.markSwitch(pass, s)
	}
}

// markSwitch records what a switch decides: a tagless switch decides on its case expressions, a
// switch on a call on the call, a switch on the Signal field on the signal, and a switch on the
// Code field on it when every case is a constant above zero and there is no default.
func (f *exitFacts) markSwitch(pass *analysis.Pass, s *ast.SwitchStmt) {
	if s.Tag == nil {
		for _, clause := range caseClauses(s.Body) {
			for _, e := range clause.List {
				f.mark(e)
			}
		}
		return
	}
	f.mark(s.Tag)
	switch {
	case f.isSignal(pass, s.Tag):
		f.fieldRule = true
	case isExitErrorFieldExpr(pass, s.Tag, codeFieldName):
		f.fieldRule = f.fieldRule || onlyPositiveCases(pass, s)
	}
}

// onlyPositiveCases is whether every case of s is a constant above zero, with no default: a
// status of -1 reaches none of them.
func onlyPositiveCases(pass *analysis.Pass, s *ast.SwitchStmt) bool {
	clauses := caseClauses(s.Body)
	for _, clause := range clauses {
		if clause.List == nil {
			return false
		}
		for _, e := range clause.List {
			if !isNonNegativeConst(pass, e, 1) {
				return false
			}
		}
	}
	return len(clauses) > 0
}

// caseClauses is the clauses of a switch body, in order. The walk stops at each clause, so a
// switch inside one is not read as part of this body.
func caseClauses(body *ast.BlockStmt) []*ast.CaseClause {
	var clauses []*ast.CaseClause
	ast.Inspect(body, func(n ast.Node) bool {
		clause, isClause := n.(*ast.CaseClause)
		if isClause {
			clauses = append(clauses, clause)
		}
		return !isClause
	})
	return clauses
}

// mark records e, and the operands that decide it when it is a negation, a group or && and ||.
func (f *exitFacts) mark(e ast.Expr) {
	f.deciding[e] = true
	switch x := e.(type) {
	case *ast.ParenExpr:
		f.mark(x.X)
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			f.mark(x.X)
		}
	case *ast.BinaryExpr:
		if x.Op == token.LAND || x.Op == token.LOR {
			f.mark(x.X)
			f.mark(x.Y)
		}
	}
}

// collect gathers the reads of an exit status, and the comparisons that decide on a field.
func (f *exitFacts) collect(pass *analysis.Pass, n ast.Node) {
	switch x := n.(type) {
	case *ast.CallExpr:
		if err, ok := readsExitError(pass, x); ok {
			f.reads = append(f.reads, exitRead{at: x, err: err})
		}
	case *ast.TypeAssertExpr:
		if x.Type != nil && isExitError(pass.TypesInfo.TypeOf(x.Type)) {
			f.reads = append(f.reads, exitRead{at: x, err: types.ExprString(x.X)})
		}
	case *ast.TypeSwitchStmt:
		operand := typeSwitchOperand(x)
		for _, clause := range caseClauses(x.Body) {
			for _, e := range clause.List {
				if isExitError(pass.TypesInfo.TypeOf(e)) {
					f.reads = append(f.reads, exitRead{at: e, err: operand})
				}
			}
		}
	case *ast.BinaryExpr:
		if f.deciding[x] && f.comparesSignalOut(pass, x) {
			f.fieldRule = true
		}
	}
}

// typeSwitchOperand is the expression a type switch switches on, as written.
func typeSwitchOperand(s *ast.TypeSwitchStmt) string {
	var assert ast.Expr
	switch a := s.Assign.(type) {
	case *ast.ExprStmt:
		assert = a.X
	case *ast.AssignStmt:
		if len(a.Rhs) == 1 {
			assert = a.Rhs[0]
		}
	}
	if ta, ok := assert.(*ast.TypeAssertExpr); ok {
		return types.ExprString(ta.X)
	}
	return ""
}

// askedErrors is the errors, as written, that body asks execx.ExitedNonZero of where the answer
// decides.
func (f *exitFacts) askedErrors(pass *analysis.Pass, body *ast.BlockStmt) map[string]bool {
	asked := map[string]bool{}
	ownStatements(body, func(n ast.Node) {
		if call, ok := n.(*ast.CallExpr); ok && f.deciding[call] && isExitedNonZero(pass, call) && len(call.Args) == 1 {
			asked[types.ExprString(call.Args[0])] = true
		}
	})
	return asked
}

// comparesSignalOut is whether a comparison that decides tests the Signal field, or tests the
// Code field in a way a status of -1 cannot pass: equality with a constant above zero,
// greater than a constant not below -1, or at least a constant that is not negative.
func (f *exitFacts) comparesSignalOut(pass *analysis.Pass, b *ast.BinaryExpr) bool {
	if !slices.Contains(comparisons, b.Op) {
		return false
	}
	if f.isSignal(pass, b.X) || f.isSignal(pass, b.Y) {
		return true
	}
	code, other, op := b.X, b.Y, b.Op
	if !isExitErrorFieldExpr(pass, code, codeFieldName) {
		code, other, op = b.Y, b.X, flipComparison(b.Op)
	}
	if !isExitErrorFieldExpr(pass, code, codeFieldName) {
		return false
	}
	least, passes := codeComparisonFloors[op]
	return passes && isNonNegativeConst(pass, other, least)
}

// comparisons are the operators that compare two values, by equality or by order.
var comparisons = []token.Token{token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ}

// codeComparisonFloors maps the operator of a comparison of the Code field to the least constant
// it may name for a status of -1 to fail it; an operator absent from the map passes -1.
var codeComparisonFloors = map[token.Token]int64{token.EQL: 1, token.GTR: -1, token.GEQ: 0}

// mirrored maps an ordering operator to the one that reads the same comparison from the other
// operand: a < b is b > a.
var mirrored = map[token.Token]token.Token{
	token.LSS: token.GTR,
	token.GTR: token.LSS,
	token.LEQ: token.GEQ,
	token.GEQ: token.LEQ,
}

// flipComparison is op as seen from the other operand.
func flipComparison(op token.Token) token.Token {
	if flipped, found := mirrored[op]; found {
		return flipped
	}
	return op
}

// isNonNegativeConst is whether e is an integer constant of at least least.
func isNonNegativeConst(pass *analysis.Pass, e ast.Expr, least int64) bool {
	tv, ok := pass.TypesInfo.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int {
		return false
	}
	v, exact := constant.Int64Val(tv.Value)
	return exact && v >= least
}

// readsExitError is whether call takes an *ExitError out of an error (errors.AsType[*ExitError] or
// errors.As with a pointer to an *ExitError), and the error it takes it from, as written.
func readsExitError(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	fun := call.Fun
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return "", false
	}
	f, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok {
		return "", false
	}
	if isPkgFunc(f, "errors", "AsType") {
		args := pass.TypesInfo.Instances[sel.Sel].TypeArgs
		if args != nil && args.Len() == 1 && isExitError(args.At(0)) {
			return types.ExprString(call.Args[0]), true
		}
	}
	if isPkgFunc(f, "errors", "As") && len(call.Args) == 2 {
		if ptr, isPtr := pass.TypesInfo.TypeOf(call.Args[1]).(*types.Pointer); isPtr && isExitError(ptr.Elem()) {
			return types.ExprString(call.Args[0]), true
		}
	}
	return "", false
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

// isExitErrorFieldExpr is whether e, ignoring parentheses, reads the named field of an exit status.
func isExitErrorFieldExpr(pass *analysis.Pass, e ast.Expr, name string) bool {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	s, ok := pass.TypesInfo.Selections[sel]
	return ok && s.Kind() == types.FieldVal && isExitError(s.Recv())
}
