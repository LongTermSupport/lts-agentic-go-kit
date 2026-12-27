package gooddescriptor

import (
	"os"
	"testing"
)

type holder struct {
	out    *os.File
	opened *os.File
}

// A std file stored in a field and never closed through it is ordinary.
func TestFieldStoredNotClosed(t *testing.T) {
	h := holder{out: os.Stdout}
	if h.out == nil {
		t.Fatal("no output")
	}
}

// A field that is closed but never holds a std file is the test's own.
func TestFieldClosedOwn(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "own")
	if err != nil {
		t.Fatal(err)
	}
	h := holder{opened: file}
	if err := h.opened.Close(); err != nil {
		t.Fatal(err)
	}
}
