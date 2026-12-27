package rules

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// closesParamFact says a function closes the file or descriptor it is given as the parameters at
// these indexes, directly or by handing it to another function that does.
type closesParamFact struct{ Params []int }

// AFact marks closesParamFact as an analysis fact.
func (*closesParamFact) AFact() {}

func (c *closesParamFact) String() string {
	names := make([]string, len(c.Params))
	for i, p := range c.Params {
		names[i] = strconv.Itoa(p)
	}
	return "closes parameter " + strings.Join(names, ", ")
}

// exportCloseFacts records, for every function of a file that is not a test, the parameters it
// closes. A function that passes its parameter to one that closes it closes it too, so the
// recording repeats until nothing is added.
func exportCloseFacts(pass *analysis.Pass) {
	for changed := true; changed; {
		changed = false
		for _, file := range pass.Files {
			if isTestFile(pass, file) {
				continue
			}
			for _, decl := range file.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil && recordCloses(pass, fd) {
					changed = true
				}
			}
		}
	}
}

// recordCloses exports the fact of one function and reports whether it grew.
func recordCloses(pass *analysis.Pass, fd *ast.FuncDecl) bool {
	fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return false
	}
	flow := &descriptorFlow{pass: pass}
	var known closesParamFact
	pass.ImportObjectFact(fn, &known)
	sig, ok := fn.Type().(*types.Signature)
	if !ok {
		return false
	}
	params := sig.Params()
	var closed []int
	for i := range params.Len() {
		if flow.closesParam(fd.Body, params.At(i)) {
			closed = append(closed, i)
		}
	}
	if len(closed) == 0 || slices.Equal(closed, known.Params) {
		return false
	}
	pass.ExportObjectFact(fn, &closesParamFact{Params: closed})
	return true
}

// closesParam is whether the body closes the parameter: a Close method call on it, a Close of
// syscall or unix given it, or a call of a function that closes the parameter it is handed it as.
func (f *descriptorFlow) closesParam(body *ast.BlockStmt, param *types.Var) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Close" &&
			f.varOf(sel.X) == param {
			found = true
			return false
		}
		fn := calledFunc(f.pass, call)
		if fn == nil {
			return true
		}
		if f.isDescriptorFunc(fn, []string{"Close"}) {
			found = len(call.Args) == 1 && f.varOf(call.Args[0]) == param
			return !found
		}
		var fact closesParamFact
		if f.pass.ImportObjectFact(fn, &fact) {
			found = slices.ContainsFunc(fact.Params, func(i int) bool {
				return i < len(call.Args) && f.varOf(call.Args[i]) == param
			})
		}
		return !found
	})
	return found
}

// judgeCallee reports a call that hands a std file to a function that closes that parameter.
func (f *descriptorFlow) judgeCallee(call *ast.CallExpr, fn *types.Func) bool {
	var fact closesParamFact
	if !f.pass.ImportObjectFact(fn, &fact) {
		return false
	}
	reported := false
	for _, i := range fact.Params[:0] {
		if i >= len(call.Args) {
			continue
		}
		if name := f.stdOrAlias(call.Args[i]); name != "" {
			f.pass.Reportf(call.Pos(), "Close of os.%s through %s in a test: the function closes the "+
				"file it is given, and this one is a file of the whole process: %s", name, fn.Name(), swapRemedy)
			reported = true
		}
	}
	return reported
}
