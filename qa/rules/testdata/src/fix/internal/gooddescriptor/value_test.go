package gooddescriptor

import (
	"syscall"
	"testing"
)

// A function value closing a descriptor the test opened is the test's own.
func TestFunctionValueOwn(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	closer := syscall.Close
	if err := closer(fd); err != nil {
		t.Fatal(err)
	}
}

func noClose(int) error { return nil }

// A variable that is assigned again is not followed.
func TestFunctionValueReassigned(t *testing.T) {
	closer := syscall.Close
	closer = noClose
	if err := closer(1); err != nil {
		t.Fatal(err)
	}
}

// A function value that arrives as a parameter is not followed.
func TestFunctionValueParameter(t *testing.T) {
	call := func(closer func(int) error) error { return closer(1) }
	if err := call(noClose); err != nil {
		t.Fatal(err)
	}
}

var packageAssigned = syscall.Close

// A package variable that a function assigns is not followed.
func TestFunctionValuePackageAssigned(t *testing.T) {
	packageAssigned = noClose
	if err := packageAssigned(1); err != nil {
		t.Fatal(err)
	}
}
