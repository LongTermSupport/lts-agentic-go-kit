package cmdmain

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// ownedFd opens path with flags and returns its descriptor, closed when the test ends. The tests
// below hand such descriptors, and never one of the test process's own, to the functions they test.
func ownedFd(t *testing.T, path string, flags int) int {
	t.Helper()
	fd, err := syscall.Open(path, flags, 0)
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	t.Cleanup(func() {
		if err := syscall.Close(fd); err != nil {
			t.Errorf("closing %s: %v", path, err)
		}
	})
	return fd
}

// stdoutCase is one way a descriptor can stand, and whether that is a closed stdout.
type stdoutCase struct {
	name   string
	fd     int
	closed bool
}

// stdoutCases are the ways stdout can stand when a command starts: not open at all, opened
// read-write on /dev/null (what the Go runtime does for a closed standard descriptor), and the ones
// that deliver a verdict (/dev/null write-only, another device, a file, a pipe). "Not open" is -1,
// which is always the bad-descriptor error: a number opened and closed here could be taken by
// another goroutine before it is looked at.
func stdoutCases(t *testing.T) []stdoutCase {
	t.Helper()
	file := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var pipe [2]int
	if err := syscall.Pipe(pipe[:]); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, fd := range pipe {
			if err := syscall.Close(fd); err != nil {
				t.Errorf("closing a pipe end: %v", err)
			}
		}
	})
	return []stdoutCase{
		{"not open", -1, true},
		{"null device read-write", ownedFd(t, "/dev/null", syscall.O_RDWR), true},
		{"null device write-only", ownedFd(t, "/dev/null", syscall.O_WRONLY), false},
		{"another character device", ownedFd(t, "/dev/zero", syscall.O_RDWR), false},
		{"a regular file", ownedFd(t, file, syscall.O_WRONLY), false},
		{"a pipe", pipe[1], false},
	}
}

func TestStdoutWasClosedTellsEachWayStdoutCanStand(t *testing.T) {
	for _, c := range stdoutCases(t) {
		t.Run(c.name, func(t *testing.T) {
			if got := stdoutWasClosed(c.fd); got != c.closed {
				t.Fatalf("stdoutWasClosed = %v, want %v", got, c.closed)
			}
		})
	}
}

func TestRefuseClosedStdoutSaysSoOnlyWhenClosed(t *testing.T) {
	for _, c := range stdoutCases(t) {
		t.Run(c.name, func(t *testing.T) {
			var said bytes.Buffer
			got, err := refuseClosedStdout(c.fd, &said)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.closed {
				t.Fatalf("refuseClosedStdout = %v, want %v", got, c.closed)
			}
			want := ""
			if c.closed {
				want = closedStdoutMessage + "\n"
			}
			if said.String() != want {
				t.Fatalf("said %q, want %q", said.String(), want)
			}
		})
	}
}

type brokenWriter struct{ err error }

func (b brokenWriter) Write([]byte) (int, error) { return 0, b.err }

// A refusal that cannot be said is returned, not dropped.
func TestRefuseClosedStdoutReturnsTheErrorOfSayingIt(t *testing.T) {
	broken := errors.New("broken writer")
	closed, err := refuseClosedStdout(-1, brokenWriter{broken})
	if !closed || !errors.Is(err, broken) {
		t.Fatalf("refuseClosedStdout = %v, %v, want true and the writer's error", closed, err)
	}
}

// The exported functions look at fd 1. Their answers are held to the unexported ones for fd 1
// whatever way the test process was started, so this test does not depend on it; the child-process
// tests prove them on a really closed fd 1. (If the runner had closed stdout, the refusal line goes
// to the real stderr, which is what the function is for.)
func TestTheExportedFunctionsLookAtDescriptorOne(t *testing.T) {
	want := stdoutWasClosed(syscall.Stdout)
	if got := StdoutWasClosed(); got != want {
		t.Fatalf("StdoutWasClosed = %v, want %v", got, want)
	}
	if got := RefuseClosedStdout(); got != want {
		t.Fatalf("RefuseClosedStdout = %v, want %v", got, want)
	}
}
