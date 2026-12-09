package sudo

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/internal/ptytest"
)

// A terminal that opened is handed over to be read; a failure to open it is an error naming
// /dev/tty and keeping its cause.
func TestTTYFromHandsOverARealTerminal(t *testing.T) {
	_, terminal := ptytest.Open(t, 30, 100)
	tty, err := ttyFrom(terminal, nil)
	if err != nil {
		t.Fatalf("a terminal that opened: %v", err)
	}
	if tty != terminal {
		t.Fatalf("handed over %v, not the terminal that opened", tty)
	}
}

func TestTTYFromNamesATerminalThatDidNotOpen(t *testing.T) {
	tty, err := ttyFrom(nil, fs.ErrNotExist)
	if tty != nil || !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "open /dev/tty") {
		t.Fatalf("got %v, %v", tty, err)
	}
}
