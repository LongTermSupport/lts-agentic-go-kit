package cmdmain

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// swapFd makes descriptor fd refer to the file at path, opened with flags, until the test ends,
// when the descriptor is put back as it was. fd -1 for path "" closes the descriptor instead.
func swapFd(t *testing.T, fd int, path string, flags int) {
	t.Helper()
	saved, err := syscall.Dup(fd)
	if err != nil {
		t.Fatalf("saving descriptor %d: %v", fd, err)
	}
	t.Cleanup(func() {
		if err := syscall.Dup3(saved, fd, 0); err != nil {
			t.Errorf("restoring descriptor %d: %v", fd, err)
		}
		if err := syscall.Close(saved); err != nil {
			t.Errorf("closing the saved descriptor %d: %v", fd, err)
		}
	})
	if path == "" {
		if err := syscall.Close(fd); err != nil {
			t.Fatalf("closing descriptor %d: %v", fd, err)
		}
		return
	}
	replacement, err := syscall.Open(path, flags, 0)
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	if err := syscall.Dup3(replacement, fd, 0); err != nil {
		t.Fatalf("pointing descriptor %d at %s: %v", fd, path, err)
	}
	if err := syscall.Close(replacement); err != nil {
		t.Fatalf("closing the extra descriptor of %s: %v", path, err)
	}
}

// stdoutCases are the ways fd 1 can stand when a command starts, and whether each is a closed
// stdout: a descriptor that is not open at all, one the runtime would have reopened read-write
// on /dev/null, and the ones that deliver a verdict (a file, another device, /dev/null write-only).
func stdoutCases(t *testing.T) []struct {
	name   string
	closed bool
	swap   func(*testing.T)
} {
	t.Helper()
	file := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return []struct {
		name   string
		closed bool
		swap   func(*testing.T)
	}{
		{"not open", true, func(t *testing.T) { swapFd(t, syscall.Stdout, "", 0) }},
		{"null device read-write", true, func(t *testing.T) { swapFd(t, syscall.Stdout, "/dev/null", syscall.O_RDWR) }},
		{"null device write-only", false, func(t *testing.T) { swapFd(t, syscall.Stdout, "/dev/null", syscall.O_WRONLY) }},
		{"another character device", false, func(t *testing.T) { swapFd(t, syscall.Stdout, "/dev/zero", syscall.O_RDWR) }},
		{"a regular file", false, func(t *testing.T) { swapFd(t, syscall.Stdout, file, syscall.O_WRONLY) }},
	}
}

func TestStdoutWasClosedTellsEachWayStdoutCanStand(t *testing.T) {
	for _, c := range stdoutCases(t) {
		t.Run(c.name, func(t *testing.T) {
			c.swap(t)
			if got := StdoutWasClosed(); got != c.closed {
				t.Fatalf("StdoutWasClosed() = %v, want %v", got, c.closed)
			}
		})
	}
}

func TestRefuseClosedStdoutSaysSoOnStderrOnlyWhenClosed(t *testing.T) {
	for _, c := range stdoutCases(t) {
		t.Run(c.name, func(t *testing.T) {
			errFile := filepath.Join(t.TempDir(), "err")
			if err := os.WriteFile(errFile, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			swapFd(t, syscall.Stderr, errFile, syscall.O_WRONLY)
			c.swap(t)
			if got := RefuseClosedStdout(); got != c.closed {
				t.Fatalf("RefuseClosedStdout() = %v, want %v", got, c.closed)
			}
			want := ""
			if c.closed {
				want = closedStdoutMessage + "\n"
			}
			data, err := os.ReadFile(filepath.Clean(errFile))
			if err != nil || string(data) != want {
				t.Fatalf("stderr %q (%v), want %q", data, err, want)
			}
		})
	}
}
