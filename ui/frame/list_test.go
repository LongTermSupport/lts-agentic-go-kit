package frame

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

var (
	downPress  = tea.KeyPressMsg{Code: tea.KeyDown}
	upPress    = tea.KeyPressMsg{Code: tea.KeyUp}
	enterPress = tea.KeyPressMsg{Code: tea.KeyEnter}
	ctrlA      = tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl}
	ctrlN      = tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
)

// answers collects what a list was answered with.
type answers struct{ got []ui.Picked }

func (a *answers) pick(p ui.Picked) tea.Cmd {
	a.got = append(a.got, p)
	return nil
}

// none fails the test when anything was answered.
func (a *answers) none(t *testing.T) {
	t.Helper()
	if len(a.got) != 0 {
		t.Fatalf("answers %v", a.got)
	}
}

// only fails the test unless exactly want was answered.
func (a *answers) only(t *testing.T, want ui.Picked) {
	t.Helper()
	if len(a.got) != 1 || a.got[0] != want {
		t.Fatalf("answers %v, want only %v", a.got, want)
	}
}

func sessionsSpec() ListSpec {
	return ListSpec{
		Heading: ui.Here("Sessions"),
		Rows:    []string{"alpha", "beta", "gamma"},
		Tags:    []string{"a", "b", "g"},
		Menus: []ui.Menu{
			{Title: "alpha", Actions: []ui.Action{{ID: "attach", Label: "Attach", Key: "ctrl-a"}, {ID: "stop", Label: "Stop"}}},
			{},
			{},
		},
		Actions: []ui.Action{{ID: "new", Label: "New session", Key: "ctrl-n"}},
	}
}

// listStack is a stack whose one screen is the list, with its answers.
func listStack(t *testing.T, spec ListSpec) (Stack, *answers) {
	t.Helper()
	got := &answers{}
	l, err := NewList(spec, got.pick)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := NewScreen(spec.Heading, l)
	if err != nil {
		t.Fatal(err)
	}
	return NewStack(sc), got
}

// pressed feeds each message in turn, and the message each command makes, to the stack.
func pressed(t *testing.T, s Stack, msgs ...tea.Msg) Stack {
	t.Helper()
	for _, msg := range msgs {
		var cmd tea.Cmd
		s, cmd = feed(t, s, msg)
		if next := made(cmd); next != nil {
			s = pressed(t, s, next)
		}
	}
	return s
}

func TestTheCursorMovesAndStopsAtTheEnds(t *testing.T) {
	s, got := listStack(t, ListSpec{Heading: ui.Here("Sessions"), Rows: []string{"alpha", "beta"}})
	s = pressed(t, s, upPress)
	if !strings.Contains(stackView(s), "> alpha") {
		t.Fatalf("the cursor left the first row:\n%s", stackView(s))
	}
	s = pressed(t, s, downPress, downPress, downPress)
	if view := stackView(s); !strings.Contains(view, "> beta") || strings.Contains(view, "> alpha") {
		t.Fatalf("the cursor is not on the last row:\n%s", view)
	}
	got.none(t)
}

func TestEnterOnARowWithNoMenuAnswersTheRowAndItsTag(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	pressed(t, s, downPress, enterPress)
	got.only(t, ui.Picked{Row: "beta", Tag: "b"})
}

func TestEnterOnARowWithAMenuOpensItAsAScreenOneCrumbDeeper(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	s = pressed(t, s, enterPress)
	view := stackView(s)
	if s.Depth() != 2 || !strings.Contains(view, "Sessions › alpha") || !strings.Contains(view, "Attach") || !strings.Contains(view, "Back to the list") {
		t.Fatalf("depth %d, view:\n%s", s.Depth(), view)
	}
	got.none(t)
}

func TestAMenuActionAnswersTheRowAndTheActionID(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	pressed(t, s, enterPress, enterPress)
	got.only(t, ui.Picked{Row: "alpha", Tag: "a", Action: "attach"})
}

func TestTheMenuBackRowReturnsToTheList(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	s = pressed(t, s, enterPress, downPress, downPress, enterPress)
	if s.Depth() != 1 {
		t.Fatalf("depth %d", s.Depth())
	}
	got.none(t)
}

func TestTheKeyOfAScreenActionAnswersItWithTheRowUnderTheCursor(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	pressed(t, s, downPress, ctrlN)
	got.only(t, ui.Picked{Row: "beta", Tag: "b", Action: "new"})
}

func TestTheKeyOfARowsMenuActionWorksOnThatRowOnly(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	pressed(t, s, ctrlA, downPress, ctrlA)
	got.only(t, ui.Picked{Row: "alpha", Tag: "a", Action: "attach"})
}

func TestAKeyNoActionHasAnswersNothing(t *testing.T) {
	s, got := listStack(t, sessionsSpec())
	pressed(t, s, tea.KeyPressMsg{Code: 'x', Text: "x"})
	got.none(t)
}

func TestAListWithoutMenusOrTagsAnswersTheRow(t *testing.T) {
	s, got := listStack(t, ListSpec{Heading: ui.Here("Sessions"), Rows: []string{"alpha"}})
	pressed(t, s, enterPress)
	got.only(t, ui.Picked{Row: "alpha"})
}

func TestAListThatCannotBeDrawnOrAnsweredIsRefused(t *testing.T) {
	bad := map[string]ListSpec{
		"no rows":       {Heading: ui.Here("Sessions")},
		"tags":          {Heading: ui.Here("Sessions"), Rows: []string{"a", "b"}, Tags: []string{"a"}},
		"menus":         {Heading: ui.Here("Sessions"), Rows: []string{"a", "b"}, Menus: []ui.Menu{{}}},
		"screen action": {Heading: ui.Here("Sessions"), Rows: []string{"a"}, Actions: []ui.Action{{ID: "x", Label: "X", Key: "?"}}},
		"menu action": {
			Heading: ui.Here("Sessions"), Rows: []string{"a"},
			Menus: []ui.Menu{{Title: "a", Actions: []ui.Action{{ID: "x"}}}},
		},
	}
	for name, spec := range bad {
		if _, err := NewList(spec, (&answers{}).pick); !errors.Is(err, ErrBadList) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

func TestAMenuWhoseHeadingNamesNoPlaceIsRefused(t *testing.T) {
	spec := ListSpec{Rows: []string{"a"}, Menus: []ui.Menu{{Actions: []ui.Action{{ID: "x", Label: "X"}}}}}
	if _, err := NewList(spec, (&answers{}).pick); err == nil {
		t.Fatal("a menu with no crumb to name it was drawn")
	}
}

func TestARowThatIsTooWideIsWrappedUnderItsMark(t *testing.T) {
	s, got := listStack(t, ListSpec{Heading: ui.Here("Sessions"), Intro: "Pick one of these sessions to go on", Rows: []string{"a very long session name indeed"}})
	s = pressed(t, s, tea.WindowSizeMsg{Width: 16, Height: 30})
	for _, line := range strings.Split(stackView(s), "\n") {
		if len([]rune(line)) > 16 {
			t.Errorf("a line is %d cells wide: %q", len([]rune(line)), line)
		}
	}
	if view := stackView(s); !strings.Contains(view, "> a very long") || !strings.Contains(view, "\n  session name") {
		t.Fatalf("view:\n%s", view)
	}
	got.none(t)
}

func TestTheListIsInitialisedWithNothingToStart(t *testing.T) {
	l, err := NewList(ListSpec{Heading: ui.Here("Sessions"), Rows: []string{"a"}}, (&answers{}).pick)
	if err != nil || l.Init() != nil {
		t.Fatalf("err %v", err)
	}
}

var (
	slashPress = tea.KeyPressMsg{Code: '/', Text: "/"}
	backspace  = tea.KeyPressMsg{Code: tea.KeyBackspace}
)

// typed is each rune of text as a key press.
func typed(text string) []tea.Msg {
	var msgs []tea.Msg
	for _, r := range text {
		msgs = append(msgs, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return msgs
}

func filterable() ListSpec {
	spec := sessionsSpec()
	spec.Filter = true
	return spec
}

func TestSlashOpensTheFilterAndTypingNarrowsTheRowsInTheirOrder(t *testing.T) {
	s, got := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("A")...)
	view := stackView(s)
	if strings.Contains(view, "beta") && strings.Index(view, "alpha") > strings.Index(view, "beta") {
		t.Fatalf("rows out of order:\n%s", view)
	}
	if !strings.Contains(view, "Filter: A_") || !strings.Contains(view, "> alpha") || !strings.Contains(view, "gamma") {
		t.Fatalf("view:\n%s", view)
	}
	s = pressed(t, s, typed("mm")...)
	if view := stackView(s); strings.Contains(view, "alpha") || !strings.Contains(view, "> gamma") {
		t.Fatalf("view:\n%s", view)
	}
	got.none(t)
}

func TestEveryWordTypedMustBeInTheRow(t *testing.T) {
	s, _ := listStack(t, ListSpec{Heading: ui.Here("Sessions"), Filter: true, Rows: []string{"web server up", "web cache down", "db server up"}})
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("server web")...)
	if view := stackView(s); !strings.Contains(view, "> web server up") || strings.Contains(view, "cache") || strings.Contains(view, "db server") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestTheFrameKeysAreTextWhileTheFilterIsTyped(t *testing.T) {
	s, got := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s, cmd := feed(t, s, qKey)
	if cmd != nil && isQuit(made(cmd)) {
		t.Fatal("q quit while the filter was typed")
	}
	s = pressed(t, s, tea.KeyPressMsg{Code: '?', Text: "?"})
	if view := stackView(s); !strings.Contains(view, "Filter: q?_") || !strings.Contains(view, "No row holds that") {
		t.Fatalf("view:\n%s", view)
	}
	got.none(t)
}

func TestEscWhileTypingClearsTheFilterAndStaysOnTheScreen(t *testing.T) {
	s, _ := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("be")...)
	s = pressed(t, s, escKey)
	view := stackView(s)
	if s.Depth() != 1 || strings.Contains(view, "Filter") || !strings.Contains(view, "alpha") || !strings.Contains(view, "gamma") {
		t.Fatalf("depth %d, view:\n%s", s.Depth(), view)
	}
	s, cmd := feed(t, s, escKey)
	if !isQuit(made(cmd)) || s.Depth() != 1 {
		t.Fatal("Esc is the Stack's again once the filter is closed")
	}
}

func TestAnEscJoinedToTheNextKeyClearsTheFilterToo(t *testing.T) {
	s, _ := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("be")...)
	s = pressed(t, s, tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModAlt})
	if view := stackView(s); strings.Contains(view, "Filter") || !strings.Contains(view, "alpha") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestEnterKeepsTheFilterAndThenChoosesTheRowThatIsShown(t *testing.T) {
	s, got := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("bet")...)
	s = pressed(t, s, enterPress)
	if view := stackView(s); !strings.Contains(view, "Filter: bet") || strings.Contains(view, "_") {
		t.Fatalf("view:\n%s", view)
	}
	got.none(t)
	pressed(t, s, enterPress)
	got.only(t, ui.Picked{Row: "beta", Tag: "b"})
}

func TestBackspaceTakesALetterOffAndNothingOffAnEmptyFilter(t *testing.T) {
	s, _ := listStack(t, filterable())
	s = pressed(t, s, slashPress, backspace)
	s = pressed(t, s, typed("zz")...)
	s = pressed(t, s, backspace)
	if view := stackView(s); !strings.Contains(view, "Filter: z_") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestAMenuOpensOnTheRowTheFilterLeft(t *testing.T) {
	s, got := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("alp")...)
	s = pressed(t, s, enterPress, enterPress)
	if s.Depth() != 2 || !strings.Contains(stackView(s), "Sessions › alpha") {
		t.Fatalf("depth %d:\n%s", s.Depth(), stackView(s))
	}
	pressed(t, s, enterPress)
	got.only(t, ui.Picked{Row: "alpha", Tag: "a", Action: "attach"})
}

func TestWithNoRowShownEnterAnswersNothingAndAScreenActionAnswersNoRow(t *testing.T) {
	s, got := listStack(t, filterable())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("zzz")...)
	s = pressed(t, s, enterPress)
	got.none(t)
	s = pressed(t, s, downPress, upPress, ctrlA)
	got.none(t)
	pressed(t, s, ctrlN)
	got.only(t, ui.Picked{Action: "new"})
}

func TestAListThatDoesNotFilterTakesNoSlash(t *testing.T) {
	s, _ := listStack(t, sessionsSpec())
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("x")...)
	if view := stackView(s); strings.Contains(view, "Filter") || strings.Contains(view, "filter") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestTheHintNamesTheFilterKeyOnlyWhenThereIsAFilter(t *testing.T) {
	s, _ := listStack(t, filterable())
	if view := stackView(s); !strings.Contains(view, "/ filter") {
		t.Fatalf("view:\n%s", view)
	}
	s = pressed(t, s, slashPress)
	if view := stackView(s); !strings.Contains(view, "Esc clear it") {
		t.Fatalf("view:\n%s", view)
	}
}
