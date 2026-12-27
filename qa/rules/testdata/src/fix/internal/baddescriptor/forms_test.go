package baddescriptor

import (
	"os"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// The other ways to take over a descriptor of the test process, each the same defect.

func TestDup2(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Dup3(int(file.Fd()), syscall.Stdout, 0); err != nil { // want `Dup3 in a test points a descriptor of the whole process at another file`
		t.Fatal(err)
	}
	if err := unix.Dup2(int(file.Fd()), 2); err != nil { // want `Dup2 in a test points a descriptor of the whole process at another file`
		t.Fatal(err)
	}
	if err := unix.Dup3(int(file.Fd()), 0, 0); err != nil { // want `Dup3 in a test points a descriptor of the whole process at another file`
		t.Fatal(err)
	}
}

// A close of a constant, of a parameter and of a package variable is a close of a descriptor
// the test did not open itself.
var stdoutFd = 1

func closeFd(fd int) error { // want closeFd:`closes parameter 0`
	return unix.Close(fd) // want `Close in a test of a descriptor the test did not open itself`
}

func TestCloses(t *testing.T) {
	if err := syscall.Close(1); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
	if err := syscall.Close(stdoutFd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
	if err := closeFd(2); err != nil {
		t.Fatal(err)
	}
}

// A copy of a descriptor the test was handed is the descriptor it was handed.
func TestCopiedName(t *testing.T) {
	taken := stdoutFd
	if err := syscall.Close(taken); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
}

// A descriptor the test opened, then given the process's descriptor, is the process's.
func TestReassigned(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
	fd = stdoutFd
	if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
}

// A descriptor opened by the test and then changed in place is not the one it opened: by an
// increment, a compound assignment, an address, a range assigning to it, or an assigned pipe end.
func TestIncremented(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	fd++
	if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
}

func TestCompound(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	fd += 1
	if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
}

func TestAddressTaken(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	pointer := &fd
	*pointer = stdoutFd
	if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
}

func TestRangeAssigned(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, fd = range []int{stdoutFd} {
		if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
			t.Fatal(err)
		}
	}
}

func TestPipeEndAssigned(t *testing.T) {
	var ends [2]int
	if err := unix.Pipe2(ends[:], 0); err != nil {
		t.Fatal(err)
	}
	ends[0] = stdoutFd
	if err := unix.Close(ends[0]); err != nil { // want `Close in a test of a descriptor the test did not open itself`
		t.Fatal(err)
	}
}

// A file os.NewFile makes closes the descriptor it is given when it is closed.
func TestNewFile(t *testing.T) {
	if err := os.NewFile(1, "stdout").Close(); err != nil { // want `Close in a test of a file os.NewFile made from a descriptor the test did not open`
		t.Fatal(err)
	}
	wrapped := os.NewFile(uintptr(stdoutFd), "out")
	if err := wrapped.Close(); err != nil { // want `Close in a test of a file os.NewFile made from a descriptor the test did not open`
		t.Fatal(err)
	}
}

// A variable that is assigned the process's descriptor on one path and a descriptor the test
// opened on another may hold the process's.
func TestNewFileTwice(t *testing.T) {
	own, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	wrapped := os.NewFile(1, "stdout")
	wrapped = os.NewFile(uintptr(own), "own")
	if err := wrapped.Close(); err != nil { // want `Close in a test of a file os.NewFile made from a descriptor the test did not open`
		t.Fatal(err)
	}
}

// A variable that holds a file the test made and, on another path, os.Stdout, is closed as
// os.Stdout is.
func TestMaybeStd(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	alias := file
	alias = os.Stdout
	if err := alias.Close(); err != nil { // want `Close of os.Stdout in a test`
		t.Fatal(err)
	}
}

// The std files closed through their File.
func TestStdClose(t *testing.T) {
	if err := os.Stdin.Close(); err != nil { // want `Close of os.Stdin in a test`
		t.Fatal(err)
	}
	if err := os.Stdout.Close(); err != nil { // want `Close of os.Stdout in a test`
		t.Fatal(err)
	}
	if err := os.Stderr.Close(); err != nil { // want `Close of os.Stderr in a test`
		t.Fatal(err)
	}
	alias := os.Stdout
	if err := alias.Close(); err != nil { // want `Close of os.Stdout in a test`
		t.Fatal(err)
	}
}

// The std variables assigned over, directly and through a pointer.
var stdoutPointer = &os.Stdout // want `address of os.Stdout taken in a test`

func TestAssign(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = file               // want `assignment to os.Stdout in a test`
	os.Stdin = file                // want `assignment to os.Stdin in a test`
	os.Stderr = file               // want `assignment to os.Stderr in a test`
	os.Stdout = os.NewFile(1, "x") // want `assignment to os.Stdout in a test`
	*stdoutPointer = file          // want `assignment through a pointer to a file variable in a test`
	errPointer := &os.Stderr       // want `address of os.Stderr taken in a test`
	*errPointer = file             // want `assignment through a pointer to a file variable in a test`
}
