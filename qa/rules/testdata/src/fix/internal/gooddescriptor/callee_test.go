package gooddescriptor

import (
	"os"
	"testing"
)

// A function that closes its parameter is the test's own to call with a file it opened, and a
// function that leaves the file open may be given a std file.
func TestCalleeOwnFile(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "own")
	if err != nil {
		t.Fatal(err)
	}
	if err := shutOwn(file); err != nil {
		t.Fatal(err)
	}
}

func TestCalleeLeavesOpen(t *testing.T) {
	if err := report(os.Stdout); err != nil {
		t.Fatal(err)
	}
}
