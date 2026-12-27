package gooddescriptor

import (
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// A raw close of a descriptor the test opened is the test's own, and a raw Dup is a copy.
func TestRawOwn(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	syscall.Syscall(syscall.SYS_CLOSE, uintptr(fd), 0, 0)
	unix.Syscall(unix.SYS_DUP, 1, 0, 0)
}

// A number held in a variable cannot be known, so the call is not read.
func TestRawNumberInAVariable(t *testing.T) {
	number := uintptr(syscall.SYS_CLOSE)
	syscall.Syscall(number, 1, 0, 0)
}

// A constant of the test's own that is not the number of a duplication onto a descriptor or of
// a close is not read.
const (
	copyNumber  = unix.SYS_DUP
	otherNumber = 4
)

func TestRawNumberOtherAlias(t *testing.T) {
	unix.Syscall(copyNumber, 1, 0, 0)
	unix.Syscall(otherNumber, 1, 0, 0)
}
