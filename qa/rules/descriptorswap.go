package rules

import (
	"go/ast"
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
os.Stderr, or of a local variable that holds one; an assignment to os.Stdin, os.Stdout or os.Stderr;
the address of one taken with &; and an assignment through a pointer to a file variable.

A descriptor is opened by the function when it is a local variable only ever assigned from the
descriptor result of syscall or unix Open, Dup or Socket, or an element of an array or slice that
the function fills with Pipe, read by index or by a range variable. The function includes its
closures.

A test that changes one of the three descriptors changes what the test runner also uses: while the
change holds the test cannot print its own failure, and the result depends on how the runner
connected the descriptors and on the order of the tests.

Not seen: a descriptor changed by a call into a helper in another package, by fcntl, or by the raw
system call spelling of a duplication; an address of a std file taken in a file that is not a test.
A duplication in a file that is not a test is production code and is not judged here.

How to fix: give the code under test the descriptor as a parameter, so the test hands it a file of
its own and no descriptor of the process is touched.`,
	Run:        perPass(runDescriptorSwap),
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
var swapOpeners = []string{"Open", "Dup", "Socket"}

// swapDescriptorPkgs are the packages whose descriptor calls the rule reads.
var swapDescriptorPkgs = []string{syscallPkg, unixPkg}

func runDescriptorSwap(pass *analysis.Pass) {
	for _, f := range pass.Files {
		if !isTestFile(pass, f) {
			continue
		}
		for _, decl := range f.Decls {
			flow := traceDescriptors(pass, decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				flow.judge(n)
				return true
			})
		}
	}
}

// descriptorFlow is what one declaration does with its local variables: which hold a descriptor
// the declaration opened, which hold a std file, and which arrays or slices a Pipe call fills.
type descriptorFlow struct {
	pass        *analysis.Pass
	opened      map[*types.Var]bool
	reassigned  map[*types.Var]bool
	stdAlias    map[*types.Var]string
	pipes       map[*types.Var]bool
	pipeTouched map[*types.Var]bool
	rangeOf     map[*types.Var]*types.Var
}

func traceDescriptors(pass *analysis.Pass, decl ast.Decl) *descriptorFlow {
	flow := &descriptorFlow{
		pass:        pass,
		opened:      map[*types.Var]bool{},
		reassigned:  map[*types.Var]bool{},
		stdAlias:    map[*types.Var]string{},
		pipes:       map[*types.Var]bool{},
		pipeTouched: map[*types.Var]bool{},
		rangeOf:     map[*types.Var]*types.Var{},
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
		f.assign(n.Lhs, n.Rhs, n.Tok != token.ASSIGN && n.Tok != token.DEFINE)
	case *ast.ValueSpec:
		names := make([]ast.Expr, len(n.Names))
		for i, name := range n.Names {
			names[i] = name
		}
		f.assign(names, n.Values, false)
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
func (f *descriptorFlow) assign(lhs, rhs []ast.Expr, compound bool) {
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
		switch {
		case compound:
			f.reassigned[v] = true
		case f.opens(i, len(lhs), rhs):
			f.opened[v] = true
		case f.stdSource(i, len(lhs), rhs) != "":
			f.stdAlias[v] = f.stdSource(i, len(lhs), rhs)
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
	if fn == nil || len(call.Args) != 1 || !f.isDescriptorFunc(fn, []string{"Pipe"}) {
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

// stdOrAlias is the std file an expression is, or a local variable only ever assigned from.
func (f *descriptorFlow) stdOrAlias(e ast.Expr) string {
	if name := f.stdName(e); name != "" {
		return name
	}
	v := f.varOf(e)
	if v == nil || f.reassigned[v] {
		return ""
	}
	return f.stdAlias[v]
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

func (f *descriptorFlow) judgeCall(call *ast.CallExpr) {
	if fn := calledFunc(f.pass, call); fn != nil {
		for _, name := range swapDuplications {
			if f.isDescriptorFunc(fn, []string{name}) {
				f.pass.Reportf(call.Pos(), "%s in a test points a descriptor of the whole process at another file, and the runner that prints a failure uses it too: %s", name, swapRemedy)
				return
			}
		}
		if f.isDescriptorFunc(fn, []string{"Close"}) && len(call.Args) == 1 && !f.isOpened(call.Args[0]) {
			f.pass.Reportf(call.Pos(), "Close in a test of a descriptor the test did not open itself (a parameter, a constant or a package variable is the process's): %s", swapRemedy)
			return
		}
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Close" {
		return
	}
	if name := f.stdOrAlias(sel.X); name != "" {
		f.pass.Reportf(call.Pos(), "Close of os.%s in a test closes a file of the whole process: %s", name, swapRemedy)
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
