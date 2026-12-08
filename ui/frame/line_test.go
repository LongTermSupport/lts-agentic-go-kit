package frame

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// lines collects what a line was answered with.
type lines struct{ got []string }

func (l *lines) answer(text string) tea.Cmd {
	l.got = append(l.got, text)
	return nil
}

// none fails the test when anything was answered.
func (l *lines) none(t *testing.T) {
	t.Helper()
	if len(l.got) != 0 {
		t.Fatalf("answers %q", l.got)
	}
}

// only fails the test unless exactly want was answered.
func (l *lines) only(t *testing.T, want string) {
	t.Helper()
	if len(l.got) != 1 || l.got[0] != want {
		t.Fatalf("answers %q, want only %q", l.got, want)
	}
}

// lineStack is a stack whose top screen is a line, over a first screen to go back to.
func lineStack(t *testing.T, spec LineSpec) (Stack, *lines) {
	t.Helper()
	got := &lines{}
	l, err := NewLine(spec, got.answer)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := NewScreen(ui.Here("Sessions", "new"), l)
	if err != nil {
		t.Fatal(err)
	}
	return pressed(t, stackOf(t, &body{}, "Sessions"), open(sc)), got
}

func TestTypingAndEnterAnswersTheLine(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "Name the session"})
	s = pressed(t, s, typed("alpha")...)
	if view := stackView(s); !strings.Contains(view, "Name the session") || !strings.Contains(view, "alpha") {
		t.Fatalf("view:\n%s", view)
	}
	pressed(t, s, enterPress)
	got.only(t, "alpha")
}

func TestTheLineStartsWithItsValue(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "Name", Value: "beta"})
	pressed(t, s, enterPress)
	got.only(t, "beta")
}

func TestQAndQuestionMarkAreTextWhileTheLineIsOpen(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "Name"})
	typedOn, cmd := feed(t, s, qKey)
	if cmd != nil && isQuit(made(cmd)) {
		t.Fatal("q quit from a line")
	}
	pressed(t, typedOn, tea.KeyPressMsg{Code: '?', Text: "?"}, enterPress)
	got.only(t, "q?")
}

func TestACheckThatRefusesKeepsTheLineAndSaysWhy(t *testing.T) {
	check := func(text string) error {
		if text == "" {
			return errors.New("a name is needed")
		}
		return nil
	}
	s, got := lineStack(t, LineSpec{Prompt: "Name", Check: check})
	s = pressed(t, s, enterPress)
	if !strings.Contains(stackView(s), "a name is needed") {
		t.Fatalf("view:\n%s", stackView(s))
	}
	got.none(t)
	s = pressed(t, s, typed("a")...)
	if strings.Contains(stackView(s), "a name is needed") {
		t.Fatal("the complaint stayed after the line changed")
	}
	pressed(t, s, enterPress)
	got.only(t, "a")
}

func TestEscAndAnEscJoinedToTheNextKeyGoBack(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{escKey, {Code: tea.KeyDown, Mod: tea.ModAlt}} {
		s, got := lineStack(t, LineSpec{Prompt: "Name"})
		s = pressed(t, s, k)
		if s.Depth() != 1 {
			t.Fatalf("%v: depth %d", k, s.Depth())
		}
		got.none(t)
	}
}

func TestASecretLineIsNotShown(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "Password", Secret: true})
	s = pressed(t, s, typed("hunter2")...)
	if view := stackView(s); strings.Contains(view, "hunter2") {
		t.Fatalf("the secret is on screen:\n%s", view)
	}
	pressed(t, s, enterPress)
	got.only(t, "hunter2")
}

func TestALineFollowsTheWindowWidth(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "A prompt that is longer than the window is wide"})
	s = pressed(t, s, tea.WindowSizeMsg{Width: 20, Height: 20}, tea.WindowSizeMsg{})
	for _, line := range strings.Split(stackView(s), "\n") {
		if len([]rune(line)) > 20 {
			t.Errorf("a line is %d cells wide: %q", len([]rune(line)), line)
		}
	}
	got.none(t)
}

func TestALineNeedsAPrompt(t *testing.T) {
	if _, err := NewLine(LineSpec{Prompt: "  "}, (&lines{}).answer); !errors.Is(err, ErrBadLine) {
		t.Fatalf("err %v", err)
	}
}

func TestTheLineInitialisesNothing(t *testing.T) {
	l, err := NewLine(LineSpec{Prompt: "Name"}, (&lines{}).answer)
	if err != nil || l.Init() != nil {
		t.Fatalf("err %v", err)
	}
}

// stubEditor is another package's line editor: it ends the program on 'x' and keeps the rest.
type stubEditor struct{ typed string }

func (stubEditor) Init() tea.Cmd { return nil }

func (e stubEditor) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, isKey := msg.(tea.KeyPressMsg); isKey {
		if k.Text == "x" {
			return e, tea.Quit
		}
		e.typed += k.Text
	}
	return e, nil
}

func (e stubEditor) View() tea.View { return tea.NewView("edit: " + e.typed) }

func TestTypingMarksAForeignEditorSoTheFrameKeysReachIt(t *testing.T) {
	sc, err := NewScreen(ui.Here("Sessions", "path"), Typing(stubEditor{}))
	if err != nil {
		t.Fatal(err)
	}
	s := pressed(t, NewStack(sc), qKey, tea.KeyPressMsg{Code: '?', Text: "?"})
	if view := stackView(s); !strings.Contains(view, "edit: q?") {
		t.Fatalf("the frame took a key the editor should have had:\n%s", view)
	}
	last, cmd := feed(t, s, tea.KeyPressMsg{Code: 'x', Text: "x"})
	if !isQuit(made(cmd)) || last.Depth() != 1 {
		t.Fatal("the editor's own command was lost")
	}
}

func TestBackspaceWipeAndWordKeysEditTheEndOfTheLine(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "Name", Value: "one two  three"})
	s = pressed(t, s, backspace)
	pressed(t, s, enterPress)
	got.only(t, "one two  thre")

	s, got = lineStack(t, LineSpec{Prompt: "Name", Value: "one two  three"})
	s = pressed(t, s, tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl})
	pressed(t, s, enterPress)
	got.only(t, "one two  ")

	s, got = lineStack(t, LineSpec{Prompt: "Name", Value: "one"})
	s = pressed(t, s, tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl})
	pressed(t, s, enterPress)
	got.only(t, "")

	s, got = lineStack(t, LineSpec{Prompt: "Name", Value: "one two"})
	s = pressed(t, s, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}, backspace)
	pressed(t, s, enterPress)
	got.only(t, "")
}

func TestAPasteIsAddedToTheLine(t *testing.T) {
	s, got := lineStack(t, LineSpec{Prompt: "Name", Value: "a"})
	s = pressed(t, s, tea.PasteMsg{Content: "bc"})
	pressed(t, s, enterPress)
	got.only(t, "abc")
}
