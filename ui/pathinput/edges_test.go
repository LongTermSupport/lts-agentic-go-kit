package pathinput

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

func suggesting(value string, paths ...string) Model {
	s := spec(sample())
	s.Value = value
	for _, p := range paths {
		s.Suggestions = append(s.Suggestions, Suggestion{Path: p})
	}
	return New(context.Background(), s)
}

// update is the model after msg, and the command it asked for.
func update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	got, cmd := m.Update(msg)
	next, isModel := got.(Model)
	if !isModel {
		panic("Update returned something that is not a Model")
	}
	return next, cmd
}

// step is the model after a msg that asks for no command.
func step(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, cmd := update(m, msg)
	if cmd != nil {
		t.Fatalf("%v asked for a command", msg)
	}
	return next
}

// The suggestion in the line at the start is the one whose path is the value, none when no
// suggestion is.
func TestNewPicksTheSuggestionHoldingTheValue(t *testing.T) {
	if m := suggesting("/b", "/a", "/b", "/c"); m.pick != 1 {
		t.Errorf("a value that is the second suggestion: pick %d, want 1", m.pick)
	}
	if m := suggesting("/zzz", "/a", "/b"); m.pick != -1 {
		t.Errorf("a value no suggestion holds: pick %d, want -1", m.pick)
	}
}

// A window size with no width is not a size: the width stays.
func TestAWindowSizeWithoutAWidthKeepsTheWidth(t *testing.T) {
	m := New(context.Background(), spec(sample()))
	if w := step(t, m, tea.WindowSizeMsg{Width: 0, Height: 10}).width; w != defaultWidth {
		t.Errorf("width %d after a size of 0, want %d", w, defaultWidth)
	}
	if w := step(t, m, tea.WindowSizeMsg{Width: 1, Height: 10}).width; w != 1 {
		t.Errorf("width %d after a size of 1, want 1", w)
	}
}

// The suggestions' heading is drawn only when there are suggestions.
func TestTheSuggestionsHeadingNeedsSuggestions(t *testing.T) {
	if v := New(context.Background(), spec(sample())).View().Content; strings.Contains(v, "Suggestions:") {
		t.Errorf("no suggestions, yet:\n%s", v)
	}
	if v := suggesting("", "/a").View().Content; !strings.Contains(v, "Suggestions:") {
		t.Errorf("a suggestion, no heading:\n%s", v)
	}
}

// Keys pressed while a listing is read wait and change nothing; Esc still cancels.
func TestKeysWaitWhileAListingIsRead(t *testing.T) {
	m := New(context.Background(), spec(sample()))
	m.listing = "/var/"
	waiting := step(t, m, typed("x")[0])
	if len(waiting.queue) != 1 || waiting.Line() != "" {
		t.Fatalf("a key during a listing: queue %d, line %q", len(waiting.queue), waiting.Line())
	}
	cancelled, cmd := update(waiting, esc)
	if cmd == nil || !errors.Is(cancelled.err, ui.ErrCancelled) {
		t.Errorf("Esc during a listing: err %v, cmd %v", cancelled.err, cmd)
	}
}

// A key in the queue that starts another listing keeps, in order, everything queued after it.
func TestReplayKeepsWhatFollowsAKeyThatStartsAListing(t *testing.T) {
	m := New(context.Background(), spec(sample()))
	m = step(t, m, typed("/")[0])
	x, y := typed("x")[0], typed("y")[0]
	m.queue = []tea.Msg{tab, x, y}
	got, cmd := m.replay()
	if cmd == nil {
		t.Fatal("Tab in the queue did not start a listing")
	}
	if !slices.Equal(got.queue, []tea.Msg{x, y}) {
		t.Errorf("queue after the Tab: %v, want [x y]", got.queue)
	}
}

// Up and Down walk the suggestions, stop at either end and put each in the line; with none in
// the line either key starts at the first.
func TestUpAndDownWalkTheSuggestionsAndStopAtTheEnds(t *testing.T) {
	m := suggesting("", "/a", "/b", "/c")
	for _, s := range []struct {
		key  tea.KeyPressMsg
		pick int
	}{
		{down, 0}, {down, 1}, {down, 2}, {down, 2}, {up, 1}, {up, 0}, {up, 0},
	} {
		m = step(t, m, s.key)
		if m.pick != s.pick || m.Line() != m.spec.Suggestions[s.pick].Path {
			t.Fatalf("after %v: pick %d, line %q; want pick %d", s.key, m.pick, m.Line(), s.pick)
		}
	}
	if fresh := step(t, suggesting("", "/a", "/b"), up); fresh.pick != 0 {
		t.Errorf("Up with none picked: pick %d, want 0", fresh.pick)
	}
}

// A key that changes the line drops the picked suggestion and the note; one that leaves it as it
// was keeps both.
func TestOnlyAChangedLineDropsThePickAndTheNote(t *testing.T) {
	m := suggesting("", "/a", "/b")
	m.pick, m.note = 1, "said"
	if kept := step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace}); kept.pick != 1 || kept.note != "said" {
		t.Errorf("a Backspace on an empty line: pick %d, note %q", kept.pick, kept.note)
	}
	if dropped := step(t, m, typed("x")[0]); dropped.pick != -1 || dropped.note != "" || dropped.Line() != "x" {
		t.Errorf("a typed key: pick %d, note %q, line %q", dropped.pick, dropped.note, dropped.Line())
	}
}

// A paste drops the picked suggestion and the note as typing does.
func TestAPasteDropsThePickAndTheNote(t *testing.T) {
	m := suggesting("", "/a", "/b")
	m.pick, m.note = 1, "said"
	if m = step(t, m, tea.PasteMsg{Content: "/x"}); m.pick != -1 || m.note != "" || m.Line() != "/x" {
		t.Errorf("a paste: pick %d, note %q, line %q", m.pick, m.note, m.Line())
	}
}

// The suggestion in the line has the marker on its first row and a blank lead on the rest, and
// the others have the blank lead on every row.
func TestTheMarkerIsOnTheFirstRowOfThePickedSuggestionOnly(t *testing.T) {
	m := suggesting(longPath, "/short", longPath, "/other")
	m.width = 20
	var rows []string
	in := false
	for _, line := range strings.Split(m.View().Content, "\n") {
		switch {
		case line == "Suggestions:":
			in = true
		case in && line == "":
			in = false
		case in:
			rows = append(rows, line)
		}
	}
	marked := 0
	for _, r := range rows {
		if strings.HasPrefix(r, "› ") {
			marked++
		} else if !strings.HasPrefix(r, "  ") {
			t.Errorf("row %q has neither the marker nor the blank lead", r)
		}
	}
	if marked != 1 {
		t.Errorf("%d marked rows, want 1:\n%s", marked, strings.Join(rows, "\n"))
	}
	if len(rows) < 4 || !strings.HasPrefix(rows[1], "› ") || strings.HasPrefix(rows[2], "› ") {
		t.Errorf("the long picked suggestion should span rows 1 and on, marked on 1 only:\n%s", strings.Join(rows, "\n"))
	}
}

// wrapAt breaks a row only when the next cluster does not fit, never before a cluster wider than
// the row, and puts a cursor at the end of a full row on a row of its own.
func TestWrapAtFillsARowToItsWidth(t *testing.T) {
	full := wrapAt("", ui.Clusters("abcd"), 4, 4)
	if !slices.Equal(full.rows, []string{"abcd", ""}) || full.row != 1 || full.col != 0 {
		t.Errorf("a line that fills the row: %q at %d,%d", full.rows, full.row, full.col)
	}
	short := wrapAt("", ui.Clusters("abc"), 3, 4)
	if !slices.Equal(short.rows, []string{"abc"}) || short.row != 0 || short.col != 3 {
		t.Errorf("a line that does not: %q at %d,%d", short.rows, short.row, short.col)
	}
	wide := wrapAt("", ui.Clusters("世"), 0, 1)
	if !slices.Equal(wide.rows, []string{"世"}) {
		t.Errorf("a cluster wider than the row: %q", wide.rows)
	}
	mid := wrapAt("", ui.Clusters("abcde"), 2, 3)
	if !slices.Equal(mid.rows, []string{"abc", "de"}) || mid.row != 0 || mid.col != 2 {
		t.Errorf("a cursor in the first row: %q at %d,%d", mid.rows, mid.row, mid.col)
	}
}

// componentStart is where the component before the cursor starts, past any slashes before the
// cursor, and 0 when there is none.
func TestComponentStart(t *testing.T) {
	for _, c := range []struct {
		line   string
		cursor int
		want   int
	}{
		{"/var/www/", 9, 5},
		{"/var/www", 8, 5},
		{"abc", 3, 0},
		{"/", 1, 0},
		{"//a//", 5, 2},
		{"/var/www/", 4, 1},
	} {
		if got := componentStart(ui.Clusters(c.line), c.cursor); got != c.want {
			t.Errorf("%q at %d: %d, want %d", c.line, c.cursor, got, c.want)
		}
	}
}

// A height with no width is no window size: Bubble Tea would take the height as the program's
// own, so Asker hands the program a size only when it has a width to give. The decision is
// tested, not the bytes of two runs: how many frames a run draws depends on scheduling.
func TestAHeightWithoutAWidthIsNoWindowSize(t *testing.T) {
	for _, c := range []struct {
		width, height int
		ok            bool
	}{{0, 0, false}, {0, 1, false}, {0, 24, false}, {80, 0, true}, {80, 24, true}} {
		a := &Asker{Width: c.width, Height: c.height}
		w, h, ok := a.windowSize()
		if ok != c.ok || (ok && (w != c.width || h != c.height)) {
			t.Errorf("width %d height %d: got %d,%d,%v", c.width, c.height, w, h, ok)
		}
	}
}

// With a height and no width the line still reads its keys and draws a result.
func TestAHeightWithoutAWidthStillAsks(t *testing.T) {
	var out bytes.Buffer
	a := &Asker{In: strings.NewReader("/va\twww\r"), Out: &out, Height: 1}
	if path, err := a.Ask(context.Background(), spec(sample())); err != nil || path != "/var/www" {
		t.Fatalf("ask %q %v", path, err)
	}
}
