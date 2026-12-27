package baddescriptor

import (
	"os"
	"testing"

	"fix/internal/closehelp"
)

// A std file handed to a function that closes its parameter is closed by that function.

func TestCalleeClosesStdFile(t *testing.T) {
	if err := shutdown(os.Stdout); err != nil { // want `Close of os.Stdout through shutdown`
		t.Fatal(err)
	}
	out := os.Stderr
	if err := shutdownVia(out); err != nil { // want `Close of os.Stderr through shutdownVia`
		t.Fatal(err)
	}
}

func TestCalleeInAnotherPackage(t *testing.T) {
	if err := closehelp.Shut(os.Stdout); err != nil { // want `Close of os.Stdout through Shut`
		t.Fatal(err)
	}
}
