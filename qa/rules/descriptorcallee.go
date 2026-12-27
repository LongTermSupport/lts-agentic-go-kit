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

// returnsParamFact says a function with one result returns, as that result, the parameters at
// these indexes or a copy of them: a variable given its result is a copy of the argument.
type returnsParamFact struct{ Params []int }

// AFact marks returnsParamFact as an analysis fact.
func (*returnsParamFact) AFact() {}

func (r *returnsParamFact) String() string {
	names := make([]string, len(r.Params))
	for i, p := range r.Params {
		names[i] = strconv.Itoa(p)
	}
	return "returns parameter " + strings.Join(names, ", ")
}

// exportCloseFacts records, for every function of the package, the parameters it closes and the
// ones it returns. A function that passes its parameter to one that closes it closes it too, and
// a function that closes the result of a call that returns it closes it as well, so the
// recording repeats until nothing is added.
func exportCloseFacts(pass *analysis.Pass) {
	for changed := true; changed; {
		changed = false
		for _, file := range pass.Files {
			for _, decl := range file.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				closed := recordCloses(pass, fd)
				returned := recordReturns(pass, fd)
				changed = changed || closed || returned
			}
		}
	}
}

// recordReturns exports the returnsParamFact of one function and reports whether it grew.
func recordReturns(pass *analysis.Pass, fd *ast.FuncDecl) bool {
	fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 {
		return false
	}
	flow := &descriptorFlow{pass: pass}
	var known returnsParamFact
	pass.ImportObjectFact(fn, &known)
	var returned []int
	for i := range sig.Params().Len() {
		held := flow.copiesOf(fd.Body, sig.Params().At(i))
		if flow.returnsHeld(fd.Body, held) {
			returned = append(returned, i)
		}
	}
	if len(returned) == 0 || slices.Equal(returned, known.Params) {
		return false
	}
	pass.ExportObjectFact(fn, &returnsParamFact{Params: returned})
	return true
}

// returnsHeld is whether a return statement of the body returns one of the held variables.
func (f *descriptorFlow) returnsHeld(body *ast.BlockStmt, held map[*types.Var]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 && held[f.varOf(ret.Results[0])] {
			found = true
		}
		return !found
	})
	return found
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
	held := f.copiesOf(body, param)
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Close" &&
			held[f.varOf(sel.X)] {
			found = true
			return false
		}
		if lit, isLit := call.Fun.(*ast.FuncLit); isLit {
			found = f.literalCloses(lit, call.Args, held)
			return !found
		}
		fn := calledFunc(f.pass, call)
		if fn == nil {
			return true
		}
		if f.isDescriptorFunc(fn, []string{"Close"}) {
			found = len(call.Args) == 1 && held[f.varOf(call.Args[0])]
			return !found
		}
		var fact closesParamFact
		if f.pass.ImportObjectFact(fn, &fact) {
			found = slices.ContainsFunc(fact.Params, func(i int) bool {
				return i < len(call.Args) && held[f.varOf(call.Args[i])]
			})
		}
		return !found
	})
	return found
}

// literalCloses is whether a function literal, called with these arguments, closes the parameter
// it is given a held variable as. A held variable the literal captures is read in the body of the
// function that holds the literal, since the walk of that body goes into the literal too.
func (f *descriptorFlow) literalCloses(
	lit *ast.FuncLit, args []ast.Expr, held map[*types.Var]bool,
) bool {
	i := 0
	for _, field := range lit.Type.Params.List {
		for _, name := range field.Names {
			param := f.varOf(name)
			if i < len(args) && held[f.varOf(args[i])] && param != nil &&
				f.closesParam(lit.Body, param) {
				return true
			}
			i++
		}
	}
	return false
}

// copiesOf is the parameter and every variable of the body that is assigned once, from the
// parameter or from another such copy: closing the copy closes the parameter.
func (f *descriptorFlow) copiesOf(body *ast.BlockStmt, param *types.Var) map[*types.Var]bool {
	scan := &copyScan{flow: f, assigned: map[*types.Var]int{}}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			scan.give(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			if len(n.Names) == len(n.Values) {
				names := make([]ast.Expr, len(n.Names))
				for i, name := range n.Names {
					names[i] = name
				}
				scan.give(names, n.Values)
			}
		}
		return true
	})
	held := map[*types.Var]bool{param: true}
	for changed := true; changed; {
		changed = false
		for _, in := range scan.inits {
			if in.to != nil && scan.assigned[in.to] == 1 && !held[in.to] && held[in.from] {
				held[in.to] = true
				changed = true
			}
		}
	}
	return held
}

// sourcesOf is the variables an expression takes its value from: the variable it names, or the
// arguments of a call to a function that returns the parameter they are given as.
func (f *descriptorFlow) sourcesOf(e ast.Expr) []*types.Var {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return []*types.Var{f.varOf(e)}
	}
	fn := calledFunc(f.pass, call)
	if fn == nil {
		return nil
	}
	var fact returnsParamFact
	if !f.pass.ImportObjectFact(fn, &fact) {
		return nil
	}
	var from []*types.Var
	for _, i := range fact.Params[:0] {
		if i < len(call.Args) {
			from = append(from, f.varOf(call.Args[i]))
		}
	}
	return from
}

// copyScan counts the assignments to each variable of a body and keeps the ones that give a
// variable the value of another.
type copyScan struct {
	flow     *descriptorFlow
	inits    []copyInit
	assigned map[*types.Var]int
}

// give records that each of the targets is assigned, and where the two sides have the same length
// that each is given the value of the expression opposite it.
func (s *copyScan) give(targets, values []ast.Expr) {
	for i, target := range targets {
		s.assigned[s.flow.varOf(target)]++
		if len(targets) != len(values) {
			continue
		}
		for _, from := range s.flow.sourcesOf(values[i]) {
			s.inits = append(s.inits, copyInit{s.flow.varOf(target), from})
		}
	}
}

// copyInit is one variable given the value of another by an assignment or a declaration.
type copyInit struct{ to, from *types.Var }

// judgeCallee reports a call that hands a std file to a function that closes that parameter.
func (f *descriptorFlow) judgeCallee(call *ast.CallExpr, fn *types.Func) bool {
	var fact closesParamFact
	if !f.pass.ImportObjectFact(fn, &fact) {
		return false
	}
	reported := false
	for _, i := range fact.Params {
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
