// Package badplanpointer holds comments that point a reader at a planning record.
package badplanpointer

// Refused is refused (Plan 00191). // want "project_planpointer"
func Refused() {}

// Wrapped says why, then points away. // want "project_planpointer"
// The reason is in Plan
// 00266, which a reader of this module cannot open.
func Wrapped() {}

// Planned says what the code does: a plan of 3 steps is no pointer.
func Planned() {}

type rule struct{ Doc, Name string }

var documented = rule{
	Doc:  "refuses the shape (Plan 00265)", // want "project_planpointer"
	Name: "Plan 00265 in a name is data",
}
