// Package ptytest opens a real pseudo-terminal for a test: the master a person types into and
// reads the screen from, and the terminal the program under test holds. A kernel without
// pseudo-terminals fails the test, since a skipped terminal test would pass for nothing.
package ptytest

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

// Open is a pseudo-terminal rows by cols cells wide, closed when the test ends. Both files are
// opened without becoming the test's controlling terminal.
func Open(tb testing.TB, rows, cols uint16) (master, terminal *os.File) {
	tb.Helper()
	fd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		tb.Fatalf("open a pseudo-terminal: %v", err)
	}
	master = os.NewFile(uintptr(fd), "/dev/ptmx")
	if err = unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		tb.Fatal(err)
	}
	n, err := unix.IoctlGetUint32(fd, unix.TIOCGPTN)
	if err != nil {
		tb.Fatal(err)
	}
	if err = unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
		tb.Fatal(err)
	}
	terminal, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		// A test may close its own end earlier: that is its choice, not a failure.
		for _, f := range []*os.File{terminal, master} {
			if err := f.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
				tb.Error(err)
			}
		}
	})
	return master, terminal
}
