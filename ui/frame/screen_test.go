package frame

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// body is a screen's own part: it draws a line and keeps every message it is given.
type body struct{ got []tea.Msg }

func (b *body) Init() tea.Cmd { return nil }

func (b *body) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	b.got = append(b.got, msg)
	return b, nil
}

func (b *body) View() tea.View { return tea.NewView("the body") }

var edit = ui.Action{ID: "edit", Label: "edit the entry", Key: "ctrl-e"}

func screen(t *testing.T, b *body, h ui.Heading, actions ...ui.Action) Screen {
	t.Helper()
	s, err := NewScreen(h, b, actions...)
	if err != nil {
		t.Fatalf("NewScreen: %v", err)
	}
	return s
}

// send gives s a message and returns the screen that results; no message here makes a command.
func send(t *testing.T, s Screen, msg tea.Msg) Screen {
	t.Helper()
	next, cmd := s.Update(msg)
	if cmd != nil {
		t.Fatalf("%T made a command", msg)
	}
	got, isScreen := next.(Screen)
	if !isScreen {
		t.Fatalf("%T is not a Screen", next)
	}
	return got
}

// plain is the screen as text, its runs of spaces (the full help pads its columns) made one.
func plain(s Screen) string {
	lines := strings.Split(ansi.Strip(s.View().Content), "\n")
	for i, l := range lines {
		lines[i] = strings.Join(strings.Fields(l), " ")
	}
	return strings.Join(lines, "\n")
}

func TestAScreenWithNoWhereIsRefused(t *testing.T) {
	if _, err := NewScreen(ui.Heading{}, &body{}); !errors.Is(err, ui.ErrNoHeading) {
		t.Fatalf("err = %v, want ui.ErrNoHeading", err)
	}
}

func TestTheBandBodyAndFooterAreDrawnInThatOrder(t *testing.T) {
	view := plain(screen(t, &body{}, ui.Here("Teams", "alpha").AtStep(3, 4, "Checkout"), edit))
	band, text, footer := strings.Index(view, "Teams › alpha"), strings.Index(view, "the body"), strings.Index(view, "edit the entry (Ctrl-E)")
	if band < 0 || text < band || footer < text {
		t.Fatalf("band %d, body %d, footer %d in\n%s", band, text, footer, view)
	}
	if !strings.Contains(view, "step 3/4 Checkout") {
		t.Fatalf("the step is not in the band:\n%s", view)
	}
}

func TestTheContextLineIsInTheBand(t *testing.T) {
	view := plain(screen(t, &body{}, ui.Here("Teams").About("container-a · user agent")))
	if !strings.Contains(view, "container-a · user agent") {
		t.Fatalf("no context line:\n%s", view)
	}
}

// A narrow window wraps the band and the footer; it never cuts a word of either off.
func TestAtTwentyFourCellsNothingOfTheBandOrTheFooterIsLost(t *testing.T) {
	s := send(t, screen(t, &body{}, ui.Here("Teams", "alpha", "Add member"), edit), tea.WindowSizeMsg{Width: 24, Height: 40})
	view := ansi.Strip(s.View().Content)
	for _, line := range strings.Split(view, "\n") {
		if w := ansi.StringWidth(line); w > 24 {
			t.Errorf("a line is %d cells wide: %q", w, line)
		}
	}
	flat := strings.Join(strings.Fields(view), "")
	for _, want := range []string{"Teams", "alpha", "Addmember", "Ctrl-E", "edittheentry", "quit"} {
		if !strings.Contains(flat, want) {
			t.Errorf("%q is lost from\n%s", want, view)
		}
	}
}

func TestMessagesTheFrameDoesNotOwnGoToTheBody(t *testing.T) {
	b := &body{}
	press := tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl}
	send(t, screen(t, b, ui.Here("Teams"), edit), press)
	if len(b.got) != 1 || b.got[0] != tea.Msg(press) {
		t.Fatalf("the body got %v, want the key", b.got)
	}
}

func TestQuitEndsTheProgramAndTheBodyNeverSeesIt(t *testing.T) {
	b := &body{}
	_, cmd := screen(t, b, ui.Here("Teams")).Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("q returns a command")
	}
	if _, isQuit := cmd().(tea.QuitMsg); !isQuit {
		t.Fatal("q returns tea.Quit")
	}
	if len(b.got) != 0 {
		t.Fatalf("the body got %v", b.got)
	}
}

func TestQuestionMarkOpensAndClosesTheFullHelp(t *testing.T) {
	ask := tea.KeyPressMsg{Code: '?', Text: "?"}
	open := send(t, screen(t, &body{}, ui.Here("Teams"), edit), ask)
	if !strings.Contains(plain(open), "? less help") {
		t.Fatalf("the full help is not open:\n%s", plain(open))
	}
	shut := send(t, open, ask)
	if !strings.Contains(plain(shut), "? help") || strings.Contains(plain(shut), "less help") {
		t.Fatalf("the help is not shut:\n%s", plain(shut))
	}
}

func TestAnActionThatTakesAKeyTheFrameOwnsIsRefused(t *testing.T) {
	for _, key := range []string{"?", "q"} {
		_, err := NewScreen(ui.Here("Teams"), &body{}, ui.Action{ID: "x", Label: "x", Key: key})
		if !errors.Is(err, ui.ErrBadAction) {
			t.Errorf("key %q: err = %v, want ui.ErrBadAction", key, err)
		}
	}
}

func TestAnActionWithNoWordsOrNoIDIsRefused(t *testing.T) {
	for _, a := range []ui.Action{{ID: "x", Key: "ctrl-e"}, {Label: "x", Key: "ctrl-e"}} {
		if _, err := NewScreen(ui.Here("Teams"), &body{}, a); !errors.Is(err, ui.ErrBadAction) {
			t.Errorf("%+v: err = %v, want ui.ErrBadAction", a, err)
		}
	}
}

func TestTwoActionsOnOneKeyAreRefused(t *testing.T) {
	other := ui.Action{ID: "other", Label: "other", Key: "ctrl-e"}
	if _, err := NewScreen(ui.Here("Teams"), &body{}, edit, other); !errors.Is(err, ui.ErrBadAction) {
		t.Fatalf("err = %v, want ui.ErrBadAction", err)
	}
}

func TestTheBodyIsInitialisedWithTheScreen(t *testing.T) {
	if cmd := screen(t, &body{}, ui.Here("Teams")).Init(); cmd != nil {
		t.Fatal("this body starts nothing")
	}
}
