package ptytest_test

import (
	"io"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/LongTermSupport/lts-agentic-go-kit/internal/ptytest"
)

func TestOpenGivesATerminalOfTheSizeAsked(t *testing.T) {
	_, terminal := ptytest.Open(t, 30, 100)
	size, err := unix.IoctlGetWinsize(int(terminal.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		t.Fatal(err)
	}
	if size.Row != 30 || size.Col != 100 {
		t.Fatalf("size %d rows by %d columns", size.Row, size.Col)
	}
}

func TestWhatTheMasterTypesTheTerminalReads(t *testing.T) {
	master, terminal := ptytest.Open(t, 30, 100)
	// A newline ends the line, so the terminal's reader is not left waiting in canonical mode.
	if _, err := io.WriteString(master, "ab\n"); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 3)
	if _, err := io.ReadFull(terminal, got); err != nil {
		t.Fatal(err)
	}
	if string(got) != "ab\n" {
		t.Fatalf("read %q", got)
	}
}

func TestATestMayCloseItsOwnEndsBeforeTheCleanup(t *testing.T) {
	master, terminal := ptytest.Open(t, 30, 100)
	if err := terminal.Close(); err != nil {
		t.Fatal(err)
	}
	if err := master.Close(); err != nil {
		t.Fatal(err)
	}
}
