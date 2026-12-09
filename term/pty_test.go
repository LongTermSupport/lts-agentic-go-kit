package term

import (
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/internal/ptytest"
)

// A terminal that says its size is that many columns wide; the same file as a pipe says nothing.
func TestFileColumnsOfARealTerminalIsItsWidth(t *testing.T) {
	_, terminal := ptytest.Open(t, 30, 100)
	if got := FileColumns(terminal); got != 100 {
		t.Fatalf("columns %d, want 100", got)
	}
}
