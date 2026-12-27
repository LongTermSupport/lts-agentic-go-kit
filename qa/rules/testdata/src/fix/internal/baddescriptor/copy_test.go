package baddescriptor

import (
	"os"
	"testing"
)

// A helper in a test file that closes its parameter closes the std file it is handed.
func shutInTest(f *os.File) error { // want shutInTest:`closes parameter 0`
	return f.Close()
}

func TestHelperInTestFile(t *testing.T) {
	if err := shutInTest(os.Stdout); err != nil { // want `Close of os.Stdout through shutInTest`
		t.Fatal(err)
	}
}

// A function that closes a copy of its parameter closes the parameter.
func TestCalleeClosesACopy(t *testing.T) {
	if err := shutCopy(os.Stderr); err != nil { // want `Close of os.Stderr through shutCopy`
		t.Fatal(err)
	}
}
