package frame

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// drawn is the bytes a program drew, and a signal at the first of them.
type drawn struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	first chan struct{}
	once  sync.Once
}

func (d *drawn) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.once.Do(func() { close(d.first) })
	return d.buf.Write(p)
}

func (d *drawn) text() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.buf.String()
}

// keysAfterFirstFrame gives its keys only once something has been drawn.
type keysAfterFirstFrame struct {
	out  *drawn
	keys io.Reader
}

func (k keysAfterFirstFrame) Read(p []byte) (int, error) {
	<-k.out.first
	return k.keys.Read(p)
}

// run runs the screen as a Bubble Tea program in a terminal width cells wide, presses q once the
// first frame is drawn, and returns everything the program drew, its escapes removed.
func run(t *testing.T, s Screen, width int) string {
	t.Helper()
	out := &drawn{first: make(chan struct{})}
	in := keysAfterFirstFrame{out: out, keys: strings.NewReader("q")}
	program := tea.NewProgram(s.WithWidth(width), tea.WithInput(in), tea.WithOutput(out), tea.WithWindowSize(width, 40))
	if _, err := program.Run(); err != nil {
		t.Fatalf("the program: %v", err)
	}
	return ansi.Strip(out.text())
}

// The whole screen reaches the terminal, in a window of 80 cells and in one of 24: the words are
// wrapped, never cut. What the program drew is compared without its spaces and line breaks, since
// where a line breaks is the width's to say.
func TestTheProgramDrawsEveryBandAtEightyAndAtTwentyFourCells(t *testing.T) {
	for _, width := range []int{80, 24} {
		s := screen(t, &body{}, ui.Here("Teams", "alpha", "Add member").AtStep(3, 4, "Checkout"), edit)
		flat := strings.Join(strings.Fields(run(t, s, width)), "")
		for _, want := range []string{"Teams›alpha›Addmember", "step3/4Checkout", "thebody", "edittheentry(Ctrl-E)", "?help", "qquit"} {
			if !strings.Contains(flat, want) {
				t.Errorf("width %d: %q is not drawn in\n%s", width, want, flat)
			}
		}
	}
}
