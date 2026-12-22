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
// for reading during the test. A goroutine waits in the open of the write end and closes it as
// soon as a reader arrives, then waits for the next, so code that opens the pipe, however many
// times, reads end of file at once: a regression fails the test's assertions instead of blocking
// for ever. The cleanup releases the goroutine.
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
	go func() {
		for {
			w, err := root.OpenFile(name, os.O_WRONLY|syscall.O_NONBLOCK, 0)
			if errors.Is(err, syscall.ENXIO) {
				select {
				case <-release:
					done <- nil
					return
				case <-time.After(pollInterval):
					continue
				}
			}
			if err != nil {
				done <- err
				return
			}
			select {
			case <-release:
				done <- w.Close()
				return
			default:
				hit.Store(true)
			}
			if err := w.Close(); err != nil {
				done <- err
				return
			}
		}
	}()
	tb.Cleanup(func() {
		close(release)
		r, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			tb.Errorf("releasing the writer of %s: %v", path, err)
			if err := root.Close(); err != nil {
				tb.Errorf("closing the directory of %s: %v", path, err)
			}
			return
		}
		if err := <-done; err != nil {
			tb.Errorf("writer of %s: %v", path, err)
		}
		if err := r.Close(); err != nil {
			tb.Errorf("closing %s: %v", path, err)
		}
		if err := root.Close(); err != nil {
			tb.Errorf("closing the directory of %s: %v", path, err)
		}
	})
	return hit.Load
}
