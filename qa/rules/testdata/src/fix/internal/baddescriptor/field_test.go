package baddescriptor

import (
	"os"
	"testing"
)

// A std file kept in a field and then closed through the field is the close of the std file.

type sink struct {
	out *os.File
	err *os.File
}

func TestFieldClosedByLiteral(t *testing.T) {
	s := sink{out: os.Stdout}
	if err := s.out.Close(); err != nil { // want `Close of a field that holds os.Stdout`
		t.Fatal(err)
	}
}

func TestFieldClosedByAssignment(t *testing.T) {
	var s sink
	s.err = os.Stderr
	if err := s.err.Close(); err != nil { // want `Close of a field that holds os.Stderr`
		t.Fatal(err)
	}
}

// A field is judged by the field, not by the value: the same field that holds a std file in one
// place and the test's own file in another is reported at a close of either. A known false
// positive, pinned here.
func TestFieldHoldingBothIsReported(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "own")
	if err != nil {
		t.Fatal(err)
	}
	own := sink{out: file}
	if err := own.out.Close(); err != nil { // want `Close of a field that holds os.Stdout`
		t.Fatal(err)
	}
}
