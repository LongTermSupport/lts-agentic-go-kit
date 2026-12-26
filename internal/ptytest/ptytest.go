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
	failOn(tb, "open a pseudo-terminal", err)
	master = os.NewFile(uintptr(fd), "/dev/ptmx")
	failOn(tb, "unlock the pseudo-terminal", unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0))
	n, err := unix.IoctlGetUint32(fd, unix.TIOCGPTN)
	failOn(tb, "number the pseudo-terminal", err)
	failOn(tb, "size the pseudo-terminal", unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}))
	terminal, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	failOn(tb, "open the terminal end", err)
	tb.Cleanup(func() { closeEnds(tb, terminal, master) })
	return master, terminal
}

// failOn ends the test, naming what failed, when err is not nil.
func failOn(tb testing.TB, what string, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatalf("%s: %v", what, err)
	}
}

// closeEnds closes each file and reports a close that failed. A test may close its own end
// earlier: that is its choice, not a failure.
func closeEnds(tb testing.TB, files ...*os.File) {
	tb.Helper()
	for _, f := range files {
		if err := f.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			tb.Error(err)
		}
	}
}
