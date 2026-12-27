package baddescriptor

import (
	"os"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// The raw system call spelling of a duplication or a close is the same defect.

func TestRawDuplication(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	fd := file.Fd()
	syscall.Syscall(syscall.SYS_DUP3, fd, 1, 0)        // want `Dup3 in a test points`
	syscall.RawSyscall(syscall.SYS_DUP3, fd, 2, 0)     // want `Dup3 in a test points`
	unix.Syscall6(unix.SYS_DUP2, fd, 0, 0, 0, 0, 0)    // want `Dup2 in a test points`
	unix.RawSyscall6(unix.SYS_DUP3, fd, 1, 0, 0, 0, 0) // want `Dup3 in a test points`
}

func TestRawClose(t *testing.T) {
	syscall.Syscall(syscall.SYS_CLOSE, 1, 0, 0)              // want `Close in a test of a descriptor`
	unix.RawSyscall(unix.SYS_CLOSE, uintptr(stdoutFd), 0, 0) // want `Close in a test of a descriptor`
}

// A number written as a constant of the test's own is the number it equals.
const (
	redirectNumber = unix.SYS_DUP3
	closeNumber    = syscall.SYS_CLOSE
)

func TestRawNumberAlias(t *testing.T) {
	unix.Syscall(redirectNumber, 5, 1, 0) // want `Dup3 in a test points`
	syscall.Syscall(closeNumber, 1, 0, 0) // want `Close in a test of a descriptor`
}
