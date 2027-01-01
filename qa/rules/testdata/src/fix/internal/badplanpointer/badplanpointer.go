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

// Plural names several (Plans 00191 and 00192). // want "project_planpointer"
func Plural() {}

// Hyphened is Plan-00191. // want "project_planpointer"
func Hyphened() {}

// Hashed is Plan #00191. // want "project_planpointer"
func Hashed() {}

// Reviewed came of review 4, item 3. // want "project_planpointer"
func Reviewed() {}

// Numbered is a finding by its id (R62). // want "project_planpointer"
func Numbered() {}

// Bugged is bug B25. // want "project_planpointer"
func Bugged() {}

// Bracketed answers a test's label (T4). // want "project_planpointer"
func Bracketed() {}

// Ranged is (D1-D3). // want "project_planpointer"
func Ranged() {}

// Rechecked was found on a re-check, F1). // want "project_planpointer"
func Rechecked() {}

// Hashmarked came of review #4. // want "project_planpointer"
func Hashmarked() {}
