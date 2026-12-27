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
