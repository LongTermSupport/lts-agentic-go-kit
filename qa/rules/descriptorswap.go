package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// DescriptorSwap forbids a test taking over a descriptor of the whole test process.
var DescriptorSwap = &analysis.Analyzer{
	Name: "project_descriptorswap",
	Doc: `project_descriptorswap flags, in a _test.go file, the calls and assignments that take over
descriptor 0, 1 or 2 of the test process: a Dup2 or Dup3 call of syscall or golang.org/x/sys/unix; a
Close of syscall or unix whose argument is not a descriptor the same function opened (a parameter,
a constant, a package variable and a copy of one are the process's); Close of os.Stdin, os.Stdout or
os.Stderr, or of a local variable that may hold one (any assignment of one to it); Close of a file
os.NewFile made from a descriptor the function did not open; an assignment to os.Stdin, os.Stdout
or os.Stderr; the address of one taken with &; and an assignment through a pointer to a file
variable.

A descriptor is opened by the function when it is a local variable only ever assigned from the
descriptor result of syscall or unix Open, Openat, Creat, Dup, Socket, Accept or Accept4, or an
element of an array or slice that the function fills with Pipe or Pipe2, read by index or by a
range variable. A change in place (an increment, a compound assignment, an element assigned, an
address taken) ends it. The function includes its closures. A Dup2 or Dup3 is reported whatever its
arguments, on purpose: a rule cannot tell which descriptors the test owns from the call alone.

A test that changes one of the three descriptors changes what the test runner also uses: while the
change holds the test cannot print its own failure, and the result depends on how the runner
connected the descriptors and on the order of the tests.

A call through a function value is read as the call the value holds when the value is a local
variable assigned once, or a package variable nothing in the package assigns again, and what it
holds is Close, Dup2 or Dup3 of syscall or unix.

A Syscall, Syscall6, RawSyscall or RawSyscall6 of syscall or unix whose number is the package's
own SYS_DUP2, SYS_DUP3 or SYS_CLOSE constant, or a constant of any name that equals one, is read as
the call it spells.

Not seen: a descriptor changed by a call into a function in a file that is not a test, by fcntl, or
by a raw system call whose number is held in a variable (the numbers differ between platforms and
a variable's value cannot be known); a call through a function value that is a parameter, comes
from another function or is assigned more than once; a std file handed to a function value; an
address of a std file taken in a file that is not a test. A duplication in a file that is not a
test is production code and is not judged here.

A std file, or a variable that holds one, handed to a function that closes that parameter,
directly or through another function, in this package or another, is reported at the call. The
function may be a helper of a test file, and a copy of the parameter in a variable assigned once,
by an assignment or a declaration, or a variable given the result of a function that returns the
parameter, is the parameter; a function literal called with it, or capturing it, closes it when its
body does. Not seen: a variable first declared from a call with several results, which is read as a
copy when it is assigned the parameter once afterwards.

A std file stored in a struct field, by a composite literal or an assignment anywhere in the
package, is ordinary and is not reported; a Close called on that field is, since it closes the
std file. A field closed that never holds a std file is not. The field is judged, not the value
in it: a field that holds a std file in one place and the test's own file in another is reported
at a close of either, a known false positive.

How to fix: give the code under test the descriptor as a parameter, so the test hands it a file of
its own and no descriptor of the process is touched.`,
	Run:        perPass(runDescriptorSwap),
	FactTypes:  []analysis.Fact{new(closesParamFact), new(returnsParamFact)},
	ResultType: noResultType,
}

const (
	swapOSPkg  = "os"
	swapRemedy = "give the code under test the descriptor as a parameter, so the test hands it a file of its own"
)

// swapStdFiles are the files of the process the rule protects.
var swapStdFiles = []string{"Stdin", "Stdout", "Stderr"}

// swapDuplications are the calls that point a descriptor at another open file.
var swapDuplications = []string{"Dup2", "Dup3"}

// swapOpeners are the calls whose first result is a descriptor the caller then owns.
var swapOpeners = []string{"Open", "Openat", "Creat", "Dup", "Socket", "Accept", "Accept4"}

// swapPipeFillers are the calls that fill a slice with the two ends of a new pipe.
var swapPipeFillers = []string{"Pipe", "Pipe2"}

// swapDescriptorPkgs are the packages whose descriptor calls the rule reads.
var swapDescriptorPkgs = []string{syscallPkg, unixPkg}

func runDescriptorSwap(pass *analysis.Pass) {
	exportCloseFacts(pass)
	facts := packageFacts{packageFuncValues(pass), stdFieldStores(pass)}
	for _, f := range pass.Files {
		if !isTestFile(pass, f) {
			continue
		}
		for _, decl := range f.Decls {
			flow := traceDescriptors(pass, decl, facts)
			ast.Inspect(decl, func(n ast.Node) bool {
				flow.judge(n)
				return true
			})
		}
	}
}

// descriptorFlow is what one declaration does with its local variables: which hold a descriptor
// the declaration opened, which may hold a std file or a file os.NewFile made, and which arrays or
// slices a Pipe call fills.
type descriptorFlow struct {
	pass        *analysis.Pass
	opened      map[*types.Var]bool
	reassigned  map[*types.Var]bool
	stdAlias    map[*types.Var]string
	newFiles    map[*types.Var][]*ast.CallExpr
	pipes       map[*types.Var]bool
	pipeTouched map[*types.Var]bool
	rangeOf     map[*types.Var]*types.Var

	// funcValues are the local variables assigned a descriptor call, assigns how many times each
	// local variable is assigned or has its address taken, and pkgFuncValues the package variables
	// that only their declaration gives a descriptor call.
	funcValues    map[*types.Var]*types.Func
	assigns       map[*types.Var]int
	pkgFuncValues map[*types.Var]*types.Func
	// stdFields are the struct fields the package stores a std file in, by the name of the file.
	stdFields map[*types.Var]string
}

func traceDescriptors(
	pass *analysis.Pass, decl ast.Decl, facts packageFacts,
) *descriptorFlow {
	flow := &descriptorFlow{
		pass:        pass,
		opened:      map[*types.Var]bool{},
		reassigned:  map[*types.Var]bool{},
		stdAlias:    map[*types.Var]string{},
		newFiles:    map[*types.Var][]*ast.CallExpr{},
		pipes:       map[*types.Var]bool{},
		pipeTouched: map[*types.Var]bool{},
		rangeOf:     map[*types.Var]*types.Var{},

		funcValues:    map[*types.Var]*types.Func{},
		assigns:       map[*types.Var]int{},
		pkgFuncValues: facts.funcValues,
		stdFields:     facts.stdFields,
	}
	ast.Inspect(decl, func(n ast.Node) bool {
		flow.trace(n)
		return true
	})
	return flow
}

func (f *descriptorFlow) trace(n ast.Node) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		f.assign(n.Lhs, n.Rhs)
	case *ast.ValueSpec:
		names := make([]ast.Expr, len(n.Names))
		for i, name := range n.Names {
			names[i] = name
		}
		f.assign(names, n.Values)
	case *ast.RangeStmt:
		f.traceRange(n)
	case *ast.IncDecStmt:
		f.touch(n.X)
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			f.touch(n.X)
		}
	case *ast.CallExpr:
		f.tracePipe(n)
	}
}

// assign records what each assigned variable now holds. A variable assigned from anything but an
// opener or a std file, or changed in place, is not a descriptor the function opened.
func (f *descriptorFlow) assign(lhs, rhs []ast.Expr) {
	if len(rhs) == 0 {
		return
	}
	for i, l := range lhs {
		if root := f.elementRoot(l); root != nil {
			f.pipeTouched[root] = true
			continue
		}
		v := f.varOf(l)
		if v == nil {
			continue
		}
		f.assigns[v]++
		if len(rhs) == len(lhs) {
			if fn := f.heldFunc(rhs[i]); fn != nil {
				f.funcValues[v] = fn
			}
		}
		switch {
		case f.opens(i, len(lhs), rhs):
			f.opened[v] = true
		case f.stdSource(i, len(lhs), rhs) != "":
			f.stdAlias[v] = f.stdSource(i, len(lhs), rhs)
		case f.newFileSource(i, len(lhs), rhs) != nil:
			f.newFiles[v] = append(f.newFiles[v], f.newFileSource(i, len(lhs), rhs))
		default:
			f.reassigned[v] = true
		}
	}
}

// opens is whether assigned value i of n is the descriptor result of an opening call.
func (f *descriptorFlow) opens(i, n int, rhs []ast.Expr) bool {
	if len(rhs) != 1 || n < 2 || i != 0 {
		return false
	}
	call, ok := ast.Unparen(rhs[0]).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := calledFunc(f.pass, call)
	return fn != nil && f.isDescriptorFunc(fn, swapOpeners)
}

// stdSource is the std file assigned value i of n is, or "".
func (f *descriptorFlow) stdSource(i, n int, rhs []ast.Expr) string {
	if len(rhs) != n {
		return ""
	}
	return f.stdName(rhs[i])
}

// newFileSource is the os.NewFile call assigned value i of n is, or nil.
func (f *descriptorFlow) newFileSource(i, n int, rhs []ast.Expr) *ast.CallExpr {
	if len(rhs) != n {
		return nil
	}
	call, ok := ast.Unparen(rhs[i]).(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return nil
	}
	if fn := calledFunc(f.pass, call); fn == nil || !isPkgFunc(fn, swapOSPkg, "NewFile") {
		return nil
	}
	return call
}

func (f *descriptorFlow) traceRange(r *ast.RangeStmt) {
	if r.Tok != token.DEFINE {
		f.touch(r.Key)
		f.touch(r.Value)
		return
	}
	value := f.varOf(r.Value)
	root := f.varOf(unslice(r.X))
	if value != nil && root != nil {
		f.rangeOf[value] = root
	}
}

// tracePipe records the array or slice a Pipe call fills.
func (f *descriptorFlow) tracePipe(call *ast.CallExpr) {
	fn := calledFunc(f.pass, call)
	if fn == nil || len(call.Args) == 0 || !f.isDescriptorFunc(fn, swapPipeFillers) {
		return
	}
	if root := f.varOf(unslice(call.Args[0])); root != nil {
		f.pipes[root] = true
	}
}

// touch records a variable changed in place, or whose address is taken.
func (f *descriptorFlow) touch(e ast.Expr) {
	if e == nil {
		return
	}
	if root := f.elementRoot(e); root != nil {
		f.pipeTouched[root] = true
		return
	}
	if v := f.varOf(e); v != nil {
		f.reassigned[v] = true
		f.pipeTouched[v] = true
		f.assigns[v] += 2
	}
}

// unslice is the operand of a slice expression, or the expression itself.
func unslice(e ast.Expr) ast.Expr {
	if s, ok := ast.Unparen(e).(*ast.SliceExpr); ok {
		return s.X
	}
	return e
}

// varOf is the variable a plain name denotes, or nil.
func (f *descriptorFlow) varOf(e ast.Expr) *types.Var {
	if e == nil {
		return nil
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	if v, isVar := f.pass.TypesInfo.Defs[id].(*types.Var); isVar {
		return v
	}
	if v, isVar := f.pass.TypesInfo.Uses[id].(*types.Var); isVar {
		return v
	}
	return nil
}

// elementRoot is the variable whose element an index expression names, or nil.
func (f *descriptorFlow) elementRoot(e ast.Expr) *types.Var {
	idx, ok := ast.Unparen(e).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	return f.varOf(idx.X)
}

func (f *descriptorFlow) isDescriptorFunc(fn *types.Func, names []string) bool {
	return slices.ContainsFunc(swapDescriptorPkgs, func(pkg string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return isPkgFunc(fn, pkg, name) })
	})
}

// isOpened is whether the descriptor expression is one the declaration opened itself.
func (f *descriptorFlow) isOpened(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v := f.varOf(e)
		if v == nil || v.Kind() != types.LocalVar || f.reassigned[v] {
			return false
		}
		if f.opened[v] {
			return true
		}
		root, ranged := f.rangeOf[v]
		return ranged && f.isPipe(root)
	case *ast.IndexExpr:
		root := f.varOf(e.X)
		return root != nil && f.isPipe(root)
	}
	return false
}

// isPipe is whether the variable is a local array or slice only a Pipe call fills.
func (f *descriptorFlow) isPipe(root *types.Var) bool {
	return root.Kind() == types.LocalVar && f.pipes[root] && !f.pipeTouched[root]
}

// stdName is the name of the std file an expression is (os.Stdin, os.Stdout or os.Stderr), or "".
func (f *descriptorFlow) stdName(e ast.Expr) string {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		id = e.Sel
	case *ast.Ident:
		id = e
	default:
		return ""
	}
	v, ok := f.pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || v.Pkg() == nil || v.IsField() || v.Pkg().Path() != swapOSPkg || !slices.Contains(swapStdFiles, v.Name()) {
		return ""
	}
	return v.Name()
}

// stdOrAlias is the std file an expression is, or a local variable that is assigned one anywhere
// in the declaration: a variable that may hold os.Stdout is closed as os.Stdout is.
func (f *descriptorFlow) stdOrAlias(e ast.Expr) string {
	if name := f.stdName(e); name != "" {
		return name
	}
	if v := f.varOf(e); v != nil {
		return f.stdAlias[v]
	}
	return ""
}

// foreignNewFile is whether an expression is a file os.NewFile made from a descriptor the
// declaration did not open: directly, or through a local variable that is assigned such a file
// anywhere in the declaration (a variable that may hold the process's descriptor).
func (f *descriptorFlow) foreignNewFile(e ast.Expr) bool {
	var calls []*ast.CallExpr
	if call, direct := ast.Unparen(e).(*ast.CallExpr); direct {
		if f.newFileSource(0, 1, []ast.Expr{call}) != nil {
			calls = []*ast.CallExpr{call}
		}
	} else if v := f.varOf(e); v != nil {
		calls = f.newFiles[v]
	}
	return slices.ContainsFunc(calls, func(call *ast.CallExpr) bool {
		return !f.isOpened(f.unconvert(call.Args[0]))
	})
}

// unconvert is the operand of a conversion, or the expression itself: uintptr(fd) is fd.
func (f *descriptorFlow) unconvert(e ast.Expr) ast.Expr {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if ok && len(call.Args) == 1 && f.pass.TypesInfo.Types[call.Fun].IsType() {
		return call.Args[0]
	}
	return e
}

func (f *descriptorFlow) judge(n ast.Node) {
	switch n := n.(type) {
	case *ast.CallExpr:
		f.judgeCall(n)
	case *ast.AssignStmt:
		for _, l := range n.Lhs {
			f.judgeTarget(l)
		}
	case *ast.UnaryExpr:
		if name := f.stdName(n.X); name != "" && n.Op == token.AND {
			f.pass.Reportf(n.Pos(), "address of os.%s taken in a test: a pointer to it replaces a file of the whole process: %s", name, swapRemedy)
		}
	}
}

// swapRawCalls are the calls that make a system call by its number.
var swapRawCalls = []string{"Syscall", "Syscall6", "RawSyscall", "RawSyscall6"}

// swapRawNumbers are the system calls a raw call is read as, by the name of the constant that
// numbers each in the package of the called function.
var swapRawNumbers = []struct{ constant, call string }{
	{"SYS_DUP2", "Dup2"},
	{"SYS_DUP3", "Dup3"},
	{"SYS_CLOSE", "Close"},
}

// rawSpelling is the call a raw system call spells, as the name of the call (Dup2, Dup3 or Close)
// and the expression of the descriptor it closes, or "" when the number is not the value of the
// package's own SYS_DUP2, SYS_DUP3 or SYS_CLOSE. The number is read by value, so a constant of
// the test's own that equals one is read too. A number held in a variable is not read: the
// numbers differ between platforms and the value cannot be known.
func (f *descriptorFlow) rawSpelling(call *ast.CallExpr) (name string, target ast.Expr) {
	fn := calledFunc(f.pass, call)
	if fn == nil || len(call.Args) < 2 || !f.isDescriptorFunc(fn, swapRawCalls) {
		return "", nil
	}
	number := f.pass.TypesInfo.Types[call.Args[0]].Value
	if number == nil || number.Kind() != constant.Int {
		return "", nil
	}
	for _, n := range swapRawNumbers {
		c, ok := fn.Pkg().Scope().Lookup(n.constant).(*types.Const)
		if !ok || c.Val().Kind() != constant.Int || !constant.Compare(number, token.EQL, c.Val()) {
			continue
		}
		if n.call == "Close" {
			return n.call, call.Args[1]
		}
		return n.call, nil
	}
	return "", nil
}

func (f *descriptorFlow) reportDuplication(call *ast.CallExpr, name string) {
	f.pass.Reportf(call.Pos(), "%s in a test points a descriptor of the whole process at another "+
		"file, and the runner that prints a failure uses it too: %s", name, swapRemedy)
}

func (f *descriptorFlow) reportClose(call *ast.CallExpr) {
	f.pass.Reportf(call.Pos(), "Close in a test of a descriptor the test did not open itself "+
		"(a parameter, a constant or a package variable is the process's): %s", swapRemedy)
}

func (f *descriptorFlow) judgeRaw(call *ast.CallExpr) bool {
	name, target := f.rawSpelling(call)
	switch {
	case name == "Dup2" || name == "Dup3":
		f.reportDuplication(call, name)
	case name == "Close" && !f.isOpened(f.unconvert(target)):
		f.reportClose(call)
	default:
		return name != ""
	}
	return true
}

func (f *descriptorFlow) judgeCall(call *ast.CallExpr) {
	if f.judgeRaw(call) {
		return
	}
	fn := calledFunc(f.pass, call)
	if fn == nil {
		fn = f.calledThroughValue(call)
	}
	if fn != nil {
		for _, name := range swapDuplications {
			if f.isDescriptorFunc(fn, []string{name}) {
				f.reportDuplication(call, name)
				return
			}
		}
		if f.isDescriptorFunc(fn, []string{"Close"}) && len(call.Args) == 1 && !f.isOpened(call.Args[0]) {
			f.reportClose(call)
			return
		}
		if f.judgeCallee(call, fn) {
			return
		}
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Close" {
		return
	}
	if name := f.stdOrAlias(sel.X); name != "" {
		f.pass.Reportf(call.Pos(), "Close of os.%s in a test closes a file of the whole process: %s", name, swapRemedy)
		return
	}
	if name := f.stdFields[f.fieldOf(sel.X)]; name != "" {
		f.pass.Reportf(call.Pos(), "Close of a field that holds os.%s in a test closes a file of the "+
			"whole process: %s", name, swapRemedy)
		return
	}
	if f.foreignNewFile(sel.X) {
		f.pass.Reportf(call.Pos(), "Close in a test of a file os.NewFile made from a descriptor the test did not open closes a descriptor of the whole process: %s", swapRemedy)
	}
}

func (f *descriptorFlow) judgeTarget(l ast.Expr) {
	if name := f.stdName(l); name != "" {
		f.pass.Reportf(l.Pos(), "assignment to os.%s in a test replaces a file of the whole process: %s", name, swapRemedy)
		return
	}
	if star, ok := ast.Unparen(l).(*ast.StarExpr); ok && isFilePointerPointer(f.pass.TypesInfo.TypeOf(star.X)) {
		f.pass.Reportf(l.Pos(), "assignment through a pointer to a file variable in a test can replace os.Stdin, os.Stdout or os.Stderr: %s", swapRemedy)
	}
}

// isFilePointerPointer is whether t is **os.File, the type of a pointer to a file variable.
func isFilePointerPointer(t types.Type) bool {
	outer, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	inner, ok := outer.Elem().(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := inner.Elem().(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == swapOSPkg && named.Obj().Name() == "File"
}

// swapHeldCalls are the calls a function value is followed to when it holds one.
var swapHeldCalls = []string{"Close", "Dup2", "Dup3"}

// heldFunc is the descriptor call an expression names without calling it, or nil.
func (f *descriptorFlow) heldFunc(e ast.Expr) *types.Func {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		id = e.Sel
	case *ast.Ident:
		id = e
	default:
		return nil
	}
	fn, ok := f.pass.TypesInfo.Uses[id].(*types.Func)
	if !ok || !f.isDescriptorFunc(fn, swapHeldCalls) {
		return nil
	}
	return fn
}

// calledThroughValue is the call a function value holds when the called expression is a variable
// assigned once, to such a call, and never changed in place: a local one of the declaration, or a
// package variable that nothing in the package assigns again.
func (f *descriptorFlow) calledThroughValue(call *ast.CallExpr) *types.Func {
	v := f.varOf(call.Fun)
	if v == nil {
		return nil
	}
	if fn, ok := f.funcValues[v]; ok && f.assigns[v] == 1 {
		return fn
	}
	return f.pkgFuncValues[v]
}

// packageFuncValues are the package variables whose only assignment is their declaration, with a
// descriptor call as the value.
func packageFuncValues(pass *analysis.Pass) map[*types.Var]*types.Func {
	f := &descriptorFlow{pass: pass}
	held := map[*types.Var]*types.Func{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				if values, isValues := spec.(*ast.ValueSpec); isValues {
					f.holdDeclared(values, held)
				}
			}
		}
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for _, l := range n.Lhs {
					delete(held, f.varOf(l))
				}
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					delete(held, f.varOf(n.X))
				}
			}
			return true
		})
	}
	return held
}

func (f *descriptorFlow) holdDeclared(spec *ast.ValueSpec, held map[*types.Var]*types.Func) {
	if len(spec.Names) != len(spec.Values) {
		return
	}
	for i, name := range spec.Names {
		if fn, v := f.heldFunc(spec.Values[i]), f.varOf(name); fn != nil && v != nil {
			held[v] = fn
		}
	}
}

// packageFacts are what the whole package says about variables and fields, which a declaration
// alone cannot know.
type packageFacts struct {
	funcValues map[*types.Var]*types.Func
	stdFields  map[*types.Var]string
}

// stdFieldStores are the struct fields the package stores a std file in, by a composite literal
// or an assignment, with the name of the file. The store alone is ordinary; the close through the
// field is what the rule reports.
func stdFieldStores(pass *analysis.Pass) map[*types.Var]string {
	f := &descriptorFlow{pass: pass}
	stored := map[*types.Var]string{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.KeyValueExpr:
				f.storeStd(n.Key, n.Value, stored)
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) {
					for i, l := range n.Lhs {
						f.storeStd(l, n.Rhs[i], stored)
					}
				}
			}
			return true
		})
	}
	return stored
}

func (f *descriptorFlow) storeStd(target, value ast.Expr, stored map[*types.Var]string) {
	name := f.stdName(value)
	if name == "" {
		return
	}
	if field := f.fieldOf(target); field != nil {
		stored[field] = name
	}
}

// fieldOf is the struct field a key of a composite literal or a selector names, or nil.
func (f *descriptorFlow) fieldOf(e ast.Expr) *types.Var {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		id = e.Sel
	case *ast.Ident:
		id = e
	default:
		return nil
	}
	if v, ok := f.pass.TypesInfo.Uses[id].(*types.Var); ok && v.IsField() {
		return v
	}
	return nil
}
