package gooddescriptor

import (
	"os"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// A descriptor the test opened itself is the test's to close, in the function that opened it
// and in a closure of that function.
func TestOwnDescriptor(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := syscall.Close(fd); err != nil {
			t.Error(err)
		}
	})
}

// A copy is a new descriptor: syscall.Dup does not point any descriptor at another file.
func TestCopy(t *testing.T) {
	saved, err := unix.Dup(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Close(saved); err != nil {
		t.Fatal(err)
	}
}

// Both ends of a pipe the test made, closed by index and by a range variable.
func TestPipe(t *testing.T) {
	var ends [2]int
	if err := syscall.Pipe(ends[:]); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Close(ends[1]); err != nil {
		t.Fatal(err)
	}
	for _, fd := range ends {
		if err := syscall.Close(fd); err != nil {
			t.Fatal(err)
		}
	}
}

// A socket the test opened.
func TestSocket(t *testing.T) {
	fd, err := unix.Socket(1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Close(fd); err != nil {
		t.Fatal(err)
	}
}

// The other calls that open a descriptor, a connection taken and the second kind of pipe, and a
// file made from a descriptor the test opened.
func TestOtherOpeners(t *testing.T) {
	dir, err := unix.Openat(-100, t.TempDir(), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	created, err := unix.Creat(t.TempDir(), 0)
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := unix.Accept(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, closed := range []error{unix.Close(dir), unix.Close(created), unix.Close(conn)} {
		if closed != nil {
			t.Fatal(closed)
		}
	}
}

func TestSecondPipe(t *testing.T) {
	var ends [2]int
	if err := unix.Pipe2(ends[:], 0); err != nil {
		t.Fatal(err)
	}
	if err := unix.Close(ends[0]); err != nil {
		t.Fatal(err)
	}
}

func TestWrappedOwnDescriptor(t *testing.T) {
	fd, err := syscall.Open(t.TempDir(), syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.NewFile(uintptr(fd), "own").Close(); err != nil {
		t.Fatal(err)
	}
}

// Reading the std files, writing to them and asking about them changes none of them.
func TestUseStd(t *testing.T) {
	if _, err := os.Stdout.WriteString(""); err != nil {
		t.Fatal(err)
	}
	if os.Stdin.Fd() > 2 {
		t.Fatal("stdin is not descriptor 0, 1 or 2")
	}
	out := os.Stdout
	if err := out.Sync(); err != nil {
		t.Log(err)
	}
}

// A file the test created is its own to close, and so is a file it assigned to a variable of
// its own.
func TestOwnFile(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	alias := file
	if err := alias.Close(); err != nil {
		t.Fatal(err)
	}
}
