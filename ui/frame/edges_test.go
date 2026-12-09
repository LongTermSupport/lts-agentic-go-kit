package frame

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// refusal is why NewList refuses spec, nil when it takes it.
func refusal(spec ListSpec) error {
	if _, err := NewList(spec, (&answers{}).pick); err != nil {
		return err
	}
	return nil
}

// The cursor starts on a row the list has: 0 to the last, and no other.
func TestAListWhoseCursorStartsOutsideItsRowsIsRefused(t *testing.T) {
	rows := []string{"a", "b", "c"}
	for start, ok := range map[int]bool{-1: false, 0: true, 2: true, 3: false} {
		err := refusal(ListSpec{Heading: ui.Here("Sessions"), Rows: rows, Start: start})
		if (err == nil) != ok {
			t.Errorf("start %d of %d rows: err %v, want accepted %v", start, len(rows), err, ok)
		}
		if err != nil && (!errors.Is(err, ErrBadList) || !strings.Contains(err.Error(), "row")) {
			t.Errorf("start %d: %v", start, err)
		}
	}
}

// The refusal of tags or menus that do not match the rows says how many of each.
func TestTheRefusalNamesTheCountsThatDoNotMatch(t *testing.T) {
	err := refusal(ListSpec{Heading: ui.Here("S"), Rows: []string{"a", "b"}, Tags: []string{"a"}})
	if err == nil || !strings.Contains(err.Error(), "1 tags for 2 rows") {
		t.Errorf("tags: %v", err)
	}
	err = refusal(ListSpec{Heading: ui.Here("S"), Rows: []string{"a", "b"}, Menus: []ui.Menu{{}}})
	if err == nil || !strings.Contains(err.Error(), "1 menus for 2 rows") {
		t.Errorf("menus: %v", err)
	}
}

// A menu that cannot be offered is named by its row's number, counted from 1.
func TestAMenuThatCannotBeOfferedIsNamedByItsRowNumber(t *testing.T) {
	err := refusal(ListSpec{
		Heading: ui.Here("Sessions"), Rows: []string{"a", "b"},
		Menus: []ui.Menu{{}, {Title: "b", Actions: []ui.Action{{ID: "x"}}}},
	})
	if err == nil || !strings.Contains(err.Error(), "the menu of row 2") {
		t.Errorf("the second row's bad menu: %v", err)
	}
}

// The cursor stays on a row that is shown when the filter leaves fewer rows than it was on.
func TestTheCursorIsClampedToTheRowsTheFilterLeaves(t *testing.T) {
	spec := ListSpec{
		Heading: ui.Here("Sessions"), Rows: []string{"alpha", "beta", "gamma"},
		Tags: []string{"a", "b", "g"}, Filter: true, Start: 2,
	}
	s, got := listStack(t, spec)
	s = pressed(t, s, slashPress)
	s = pressed(t, s, typed("alp")...)
	pressed(t, s, enterPress, enterPress)
	got.only(t, ui.Picked{Row: "alpha", Tag: "a"})
}

// A window size with no width is not a size, for the list and for the stack.
func TestAWindowSizeWithoutAWidthKeepsTheWidth(t *testing.T) {
	l, err := NewList(ListSpec{Heading: ui.Here("S"), Rows: []string{"a"}}, (&answers{}).pick)
	if err != nil {
		t.Fatal(err)
	}
	for width, want := range map[int]int{0: defaultWidth, 1: 1, 40: 40} {
		next, cmd := l.Update(tea.WindowSizeMsg{Width: width, Height: 10})
		got, isList := next.(List)
		if !isList || cmd != nil || got.width != want {
			t.Errorf("list at width %d: %T, width %d, cmd %v; want width %d", width, next, got.width, cmd, want)
		}
	}
	s, got := listStack(t, ListSpec{Heading: ui.Here("S"), Rows: []string{"a"}})
	s = stackSend(t, s, tea.WindowSizeMsg{Width: 20, Height: 10})
	if s = stackSend(t, s, tea.WindowSizeMsg{Width: 0, Height: 10}); s.width != 20 {
		t.Errorf("stack width %d after a size of 0, want 20", s.width)
	}
	got.none(t)
}

// A row with no break in it is cut to the room beside the mark, not to the window.
func TestARowWithNoBreakIsCutToTheRoomBesideItsMark(t *testing.T) {
	s, got := listStack(t, ListSpec{Heading: ui.Here("Sessions"), Rows: []string{"abcdefghijklmnopqrstuvwxyz"}})
	s = pressed(t, s, tea.WindowSizeMsg{Width: 16, Height: 30})
	if view := stackView(s); !strings.Contains(view, "> abcdefghijklmn\n  opqrstuvwxyz") {
		t.Errorf("view:\n%s", view)
	}
	got.none(t)
}
