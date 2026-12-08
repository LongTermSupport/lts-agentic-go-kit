package frame

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

var (
	escKey = tea.KeyPressMsg{Code: tea.KeyEscape}
	qKey   = tea.KeyPressMsg{Code: 'q', Text: "q"}
)

// stackOf is a stack whose first screen is the one named.
func stackOf(t *testing.T, b *body, crumbs ...string) Stack {
	t.Helper()
	return NewStack(screen(t, b, ui.Here(crumbs...)))
}

// feed gives the stack a message and returns the stack that results with the command it made.
func feed(t *testing.T, s Stack, msg tea.Msg) (Stack, tea.Cmd) {
	t.Helper()
	next, cmd := s.Update(msg)
	got, isStack := next.(Stack)
	if !isStack {
		t.Fatalf("%T is not a Stack", next)
	}
	return got, cmd
}

// stackSend is feed for a message that makes no command.
func stackSend(t *testing.T, s Stack, msg tea.Msg) Stack {
	t.Helper()
	got, cmd := feed(t, s, msg)
	if cmd != nil {
		t.Fatalf("%T made a command", msg)
	}
	return got
}

// made takes the message a command makes; a nil command makes none.
func made(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	return cmd()
}

// open is the message a body's command Open(sc) makes.
func open(sc Screen) tea.Msg { return made(Open(sc)) }

func stackView(s Stack) string { return ansi.Strip(s.View().Content) }

func isQuit(msg tea.Msg) bool {
	_, quit := msg.(tea.QuitMsg)
	return quit
}

func TestAStackOfOneDrawsItsScreenWithNoBackKey(t *testing.T) {
	got := stackView(stackOf(t, &body{}, "Sessions"))
	if !strings.Contains(got, "Sessions") || strings.Contains(got, "back") {
		t.Fatalf("view:\n%s", got)
	}
}

func TestOpenPutsAScreenOnTopAndDrawsTheBackKey(t *testing.T) {
	s := stackSend(t, stackOf(t, &body{}, "Sessions"), open(screen(t, &body{}, ui.Here("Sessions", "alpha"))))
	view := stackView(s)
	if !strings.Contains(view, "Sessions › alpha") || !strings.Contains(strings.Join(strings.Fields(view), " "), "Esc back") {
		t.Fatalf("view:\n%s", view)
	}
	if s.Depth() != 2 {
		t.Fatalf("depth %d", s.Depth())
	}
}

func TestEscGoesBackOneLevelAndNoBodySawIt(t *testing.T) {
	lower, upper := &body{}, &body{}
	s := stackSend(t, stackOf(t, lower, "Sessions"), open(screen(t, upper, ui.Here("Sessions", "alpha"))))
	s = stackSend(t, s, escKey)
	if s.Depth() != 1 || strings.Contains(stackView(s), "alpha") {
		t.Fatalf("depth %d, view:\n%s", s.Depth(), stackView(s))
	}
	if len(lower.got) != 0 || len(upper.got) != 0 {
		t.Fatalf("a body saw the back key: lower %v, upper %v", lower.got, upper.got)
	}
}

// An Esc typed just before another key reaches the program as that key with Alt.
func TestEscJoinedToTheNextKeyGoesBackToo(t *testing.T) {
	s := stackSend(t, stackOf(t, &body{}, "Sessions"), open(screen(t, &body{}, ui.Here("Sessions", "alpha"))))
	s = stackSend(t, s, tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModAlt})
	if s.Depth() != 1 {
		t.Fatalf("depth %d", s.Depth())
	}
}

func TestEscOnTheLastScreenLeavesTheProgram(t *testing.T) {
	last, cmd := feed(t, stackOf(t, &body{}, "Sessions"), escKey)
	if !isQuit(made(cmd)) || last.Depth() != 1 {
		t.Fatal("Esc on the only screen is tea.Quit")
	}
}

func TestBackFromABodyIsEscAndOnTheLastScreenLeaves(t *testing.T) {
	s := stackSend(t, stackOf(t, &body{}, "Sessions"), open(screen(t, &body{}, ui.Here("Sessions", "alpha"))))
	s = stackSend(t, s, made(Back()))
	if s.Depth() != 1 {
		t.Fatalf("depth %d", s.Depth())
	}
	last, cmd := feed(t, s, made(Back()))
	if !isQuit(made(cmd)) || last.Depth() != 1 {
		t.Fatal("Back on the only screen is tea.Quit")
	}
}

func TestQuitKeyLeavesFromAnyDepth(t *testing.T) {
	s := stackSend(t, stackOf(t, &body{}, "Sessions"), open(screen(t, &body{}, ui.Here("Sessions", "alpha"))))
	deep, cmd := feed(t, s, qKey)
	if !isQuit(made(cmd)) || deep.Depth() != 2 {
		t.Fatal("q leaves the program from the second screen")
	}
}

func TestOnlyTheTopBodyGetsMessages(t *testing.T) {
	lower, upper := &body{}, &body{}
	s := stackSend(t, stackOf(t, lower, "Sessions"), open(screen(t, upper, ui.Here("Sessions", "alpha"))))
	stackSend(t, s, tea.KeyPressMsg{Code: 'x', Text: "x"})
	if len(lower.got) != 0 || len(upper.got) != 1 {
		t.Fatalf("lower %v, upper %v", lower.got, upper.got)
	}
}

// A screen opened after the window is known draws at the window's width, and so does the one
// uncovered by going back.
func TestScreensDrawAtTheWindowWidthWhateverTheirOrder(t *testing.T) {
	s := stackSend(t, stackOf(t, &body{}, "Sessions"), tea.WindowSizeMsg{Width: 24, Height: 40})
	s = stackSend(t, s, open(screen(t, &body{}, ui.Here("Sessions", "alpha", "A long final crumb"))))
	for _, line := range strings.Split(stackView(s), "\n") {
		if w := ansi.StringWidth(line); w > 24 {
			t.Errorf("opened screen: a line is %d cells wide: %q", w, line)
		}
	}
	s = stackSend(t, s, escKey)
	for _, line := range strings.Split(stackView(s), "\n") {
		if w := ansi.StringWidth(line); w > 24 {
			t.Errorf("uncovered screen: a line is %d cells wide: %q", w, line)
		}
	}
}

func TestTheStackInitialisesItsFirstBody(t *testing.T) {
	if cmd := stackOf(t, &body{}, "Sessions").Init(); cmd != nil {
		t.Fatal("this body starts nothing")
	}
}
