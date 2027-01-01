package rules

import (
	"go/ast"
	"go/token"
	"regexp"
	"strconv"

	"golang.org/x/tools/go/analysis"
)

// planNumber is a record this module does not hold, named by its number or label as a comment
// writes it, over a line break too: a plan, a numbered review or bug, or a finding or
// requirement label (a B, D, F, R, S or T and digits) closing a bracket.
var planNumber = regexp.MustCompile(`(?i:\bplans?[\s#/-]+\d{4,5}\b|\breview(?:\s+of\s+round)?[\s#-]+\d+\b|\bbug\s+[a-z]?\d+)|[(,]\s*[BDFRST]\d{1,2}(?:-[BDFRST]?\d+)?\)`)

// PlanPointer forbids a comment, or a Doc text, that sends its reader to a numbered record.
var PlanPointer = &analysis.Analyzer{
	Name: "project_planpointer",
	Doc: `project_planpointer flags a comment, or a string literal keyed Doc, that names a numbered plan or
review or bug, or a bracketed finding label. A Doc built from parts, and a diagnostic's words, are not read.

A library is read by people who have only its source: a comment that gives its reason as such a
number gives them no reason, and the number may belong to a record this repository never held.

How to fix: say the reason in the comment, and drop the number.`,
	Run:        perPass(runPlanPointer),
	ResultType: noResultType,
}

func runPlanPointer(pass *analysis.Pass) {
	for _, f := range pass.Files {
		for _, pos := range planPointers(f) {
			pass.Reportf(pos, "a comment or Doc names a numbered record (project_planpointer): say the reason itself")
		}
	}
}

// planPointers is where f names a numbered plan: in a comment, or in a string literal given as
// a Doc field, which is what a tool prints to whoever it stops.
func planPointers(f *ast.File) []token.Pos {
	var at []token.Pos
	for _, group := range f.Comments {
		if planNumber.MatchString(group.Text()) {
			at = append(at, group.Pos())
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, isName := kv.Key.(*ast.Ident)
		lit, isLit := kv.Value.(*ast.BasicLit)
		if !isName || key.Name != "Doc" || !isLit || lit.Kind != token.STRING {
			return true
		}
		if text, err := strconv.Unquote(lit.Value); err == nil && planNumber.MatchString(text) {
			at = append(at, lit.Pos())
		}
		return true
	})
	return at
}
