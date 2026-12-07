package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// inTree reports whether a package (or its test variant) is the tree or below it, wherever the
// module puts it.
func inTree(pkgPath, tree string) bool {
	path := pkgPath
	if i := strings.IndexByte(path, ' '); i >= 0 {
		path = path[:i]
	}
	path = strings.TrimSuffix(path, "_test")
	return ownedBy(path, tree) || strings.HasPrefix(path, tree+"/") || strings.Contains(path, "/"+tree+"/")
}

// within is whether pos lies inside one of nodes.
func within(pos token.Pos, nodes []ast.Node) bool {
	for _, n := range nodes {
		if n.Pos() <= pos && pos < n.End() {
			return true
		}
	}
	return false
}

// constString is the constant text of e when it is a string constant.
func constString(pass *analysis.Pass, e ast.Expr) (string, bool) {
	tv, ok := pass.TypesInfo.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

// isNamed is whether t is the named type pkg.name.
func isNamed(t types.Type, pkg, name string) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == pkg && named.Obj().Name() == name
}

// fakeClockMethod is the method sel selects when its receiver is a fake clock, else nil.
func fakeClockMethod(pass *analysis.Pass, sel *ast.SelectorExpr) *types.Func {
	s, ok := pass.TypesInfo.Selections[sel]
	if !ok || s.Kind() == types.FieldVal {
		return nil
	}
	fn, ok := s.Obj().(*types.Func)
	if !ok || !hasAdvance(s.Recv()) {
		return nil
	}
	return fn
}

// hasAdvance is whether t, or a pointer to it, has the method Advance(time.Duration).
func hasAdvance(t types.Type) bool {
	for _, recv := range []types.Type{t, types.NewPointer(t)} {
		found := types.NewMethodSet(recv).Lookup(nil, "Advance")
		if found == nil {
			continue
		}
		sig, ok := found.Type().(*types.Signature)
		if ok && sig.Params().Len() == 1 && isDuration(sig.Params().At(0).Type()) {
			return true
		}
	}
	return false
}
