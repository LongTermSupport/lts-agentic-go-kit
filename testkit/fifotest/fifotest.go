// Package fifotest plants a named pipe for a test that proves code skips or refuses one,
// without the test hanging when the code regresses and opens it.
package fifotest

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// pollInterval is how often the writer retries while no reader has the pipe open: a write-end
// open that does not wait (O_NONBLOCK) fails with ENXIO until one has.
const pollInterval = time.Millisecond

// Plant makes a named pipe at path and returns a probe that says whether anything opened it
// for reading during the test. A goroutine opens the write end as soon as a reader has the pipe
// open and closes it again, then waits for the next, so code that opens the pipe, however many
// times, reads end of file at once: a regression fails the test's assertions instead of blocking
// for ever. The cleanup releases the goroutine. The goroutine looks every millisecond, so code
// that opens the pipe without blocking and closes it again inside that interval can go unseen;
// an open that blocks is always seen.
func Plant(tb testing.TB, path string) func() bool {
	tb.Helper()
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		tb.Fatalf("mkfifo %s: %v", path, err)
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		tb.Fatalf("opening the directory of %s: %v", path, err)
	}
	name := filepath.Base(path)
	var hit atomic.Bool
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- serve(root, name, release, &hit) }()
	tb.Cleanup(func() {
		close(release)
		r, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			tb.Errorf("releasing the writer of %s: %v", path, err)
			closeRoot(tb, root, path)
			return
		}
		if err := <-done; err != nil {
			tb.Errorf("writer of %s: %v", path, err)
		}
		if err := r.Close(); err != nil {
			tb.Errorf("closing %s: %v", path, err)
		}
		closeRoot(tb, root, path)
	})
	return hit.Load
}

// serve opens and closes the write end of the pipe each time a reader has it open, noting the
// visit in hit, until release is closed.
func serve(root *os.Root, name string, release <-chan struct{}, hit *atomic.Bool) error {
	for {
		w, err := root.OpenFile(name, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if errors.Is(err, syscall.ENXIO) {
			select {
			case <-release:
				return nil
			case <-time.After(pollInterval):
				continue
			}
		}
		if err != nil {
			return err
		}
		select {
		case <-release:
			return w.Close()
		default:
			hit.Store(true)
		}
		if err := w.Close(); err != nil {
			return err
		}
	}
}

func closeRoot(tb testing.TB, root *os.Root, path string) {
	tb.Helper()
	if err := root.Close(); err != nil {
		tb.Errorf("closing the directory of %s: %v", path, err)
	}
}
