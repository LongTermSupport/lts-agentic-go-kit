package baddescriptor

import (
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// A function value that holds a descriptor call is read as the call it holds.

var packageClose = syscall.Close

func TestFunctionValueClose(t *testing.T) {
	closer := syscall.Close
	if err := closer(1); err != nil { // want `Close in a test of a descriptor`
		t.Fatal(err)
	}
	var viaUnix = unix.Close
	if err := viaUnix(stdoutFd); err != nil { // want `Close in a test of a descriptor`
		t.Fatal(err)
	}
	if err := packageClose(2); err != nil { // want `Close in a test of a descriptor`
		t.Fatal(err)
	}
}

func TestFunctionValueDuplication(t *testing.T) {
	redirect := unix.Dup2
	if err := redirect(3, 1); err != nil { // want `Dup2 in a test points`
		t.Fatal(err)
	}
	redirect3 := syscall.Dup3
	if err := redirect3(3, 2, 0); err != nil { // want `Dup3 in a test points`
		t.Fatal(err)
	}
}
