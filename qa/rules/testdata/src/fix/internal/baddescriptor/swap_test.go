package baddescriptor

import (
	"syscall"
	"testing"
)

// swapFd makes descriptor fd refer to the file at path, opened with flags, until the test ends,
// when the descriptor is put back as it was. fd -1 for path "" closes the descriptor instead.
func swapFd(t *testing.T, fd int, path string, flags int) { // want swapFd:`closes parameter 1`
	t.Helper()
	saved, err := syscall.Dup(fd)
	if err != nil {
		t.Fatalf("saving descriptor %d: %v", fd, err)
	}
	t.Cleanup(func() {
		if err := syscall.Dup3(saved, fd, 0); err != nil { // want `Dup3 in a test points a descriptor of the whole process at another file`
			t.Errorf("restoring descriptor %d: %v", fd, err)
		}
		if err := syscall.Close(saved); err != nil {
			t.Errorf("closing the saved descriptor %d: %v", fd, err)
		}
	})
	if path == "" {
		if err := syscall.Close(fd); err != nil { // want `Close in a test of a descriptor the test did not open itself`
			t.Fatalf("closing descriptor %d: %v", fd, err)
		}
		return
	}
	replacement, err := syscall.Open(path, flags, 0)
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	if err := syscall.Dup3(replacement, fd, 0); err != nil { // want `Dup3 in a test points a descriptor of the whole process at another file`
		t.Fatalf("pointing descriptor %d at %s: %v", fd, path, err)
	}
	if err := syscall.Close(replacement); err != nil {
		t.Fatalf("closing the extra descriptor of %s: %v", path, err)
	}
}

func TestStdoutClosed(t *testing.T) {
	swapFd(t, syscall.Stdout, "", 0)
}
