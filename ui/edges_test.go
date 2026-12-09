package ui

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// wholeTrail is lxcStep drawn at a width where nothing needs wrapping.
func wholeTrail() string { return lxcStep.render(false, 500) }

// trailWidth is the width of the widest line of lxcStep, drawn whole.
func trailWidth(t *testing.T) int {
	t.Helper()
	widest := 0
	for _, l := range strings.Split(wholeTrail(), "\n") {
		if !strings.HasPrefix(l, "─") {
			widest = max(widest, Width(l))
		}
	}
	if widest == 0 {
		t.Fatalf("no trail drawn: %q", wholeTrail())
	}
	return widest
}

// A heading is wrapped only when a line is wider than the window: one that fills it exactly stays
// whole, and one cell less wraps it.
func TestAHeadingThatFillsTheWindowExactlyIsNotWrapped(t *testing.T) {
	widest, whole := trailWidth(t), wholeTrail()
	if got := lxcStep.render(false, widest); got != whole {
		t.Errorf("at its own width the heading changed:\n%s\nwant\n%s", got, whole)
	}
	narrow := lxcStep.render(false, widest-1)
	if narrow == whole || strings.Count(narrow, "\n") <= strings.Count(whole, "\n") {
		t.Errorf("one cell narrower did not wrap it:\n%s", narrow)
	}
}

// Text is carried onto a further line only when a line is wider than the window, at a space when
// there is one, else between characters.
func TestWrapTextFillsALineToTheWidthAndNoFurther(t *testing.T) {
	for _, c := range []struct {
		text  string
		width int
		want  string
	}{
		{"ab cd", 5, "ab cd"},
		{"ab cd", 4, "ab\ncd"},
		{"abcd efgh", 4, "abcd\nefgh"},
		{"abcdefghij", 4, "abcd\nefgh\nij"},
		{"abcd", 4, "abcd"},
	} {
		if got := wrapText(c.text, c.width); got != c.want {
			t.Errorf("wrapText(%q, %d) = %q, want %q", c.text, c.width, got, c.want)
		}
	}
}

// A gum question's heading is wrapped gumMargin columns short of the terminal's, not past it.
func TestGumWrapsItsHeadingShortOfTheTerminalWidth(t *testing.T) {
	widest := trailWidth(t)
	short, past := lxcStep.render(false, widest-gumMargin)+"\n", lxcStep.render(false, widest+gumMargin)+"\n"
	if short == past {
		t.Fatalf("the two widths draw the same heading:\n%s", short)
	}
	f := fakeColumns(strconv.Itoa(widest))
	if _, err := (&Gum{Runner: f, Plain: true}).Confirm(context.Background(), lxcStep, "Add it?", true); err != nil {
		t.Fatal(err)
	}
	if args := callOf(t, f, "gum").Args; !slices.Contains(args, short+"Add it?") {
		t.Errorf("the gum arguments %q do not hold the heading wrapped to %d", args, widest-gumMargin)
	}
}

// A row is too wide for the window only when it is wider than it: one that fills it is not.
func TestARowThatFillsTheWindowIsNotTooWide(t *testing.T) {
	s := PickSpec{Rows: []string{"abcd"}, Actions: []Action{{ID: "a", Label: "go"}}}
	if s.widerThan(len("abcd"), "x") {
		t.Error("a row exactly as wide as the window is too wide")
	}
	if !s.widerThan(len("abcd")-1, "x") {
		t.Error("a row a cell wider than the window is not too wide")
	}
	if !(PickSpec{}).widerThan(3, "abcd") || (PickSpec{}).widerThan(4, "abcd") {
		t.Error("the Exit row is judged by its width the same way")
	}
}

// fzf's answer names a place among the n lines it was given: 0 to n-1, and nothing else.
func TestPlaceOfTakesOnlyAPlaceAmongTheLines(t *testing.T) {
	for _, c := range []struct {
		line string
		ok   bool
		at   int
	}{
		{"t\t0", true, 0},
		{"t\t1", true, 1},
		{"t\t2", false, 0},
		{"t\t-1", false, 0},
		{"t", false, 0},
		{"t\tx", false, 0},
	} {
		text, at, err := placeOf(c.line, 2)
		if (err == nil) != c.ok || (c.ok && (text != "t" || at != c.at)) {
			t.Errorf("%q: %q, %d, %v", c.line, text, at, err)
		}
		if err != nil && !errors.Is(err, errNotInList) {
			t.Errorf("%q: %v", c.line, err)
		}
	}
}

// A row with no tags is answered whole, even when it holds the tag delimiter.
func TestAnUntaggedRowThatHoldsATabIsAnsweredWhole(t *testing.T) {
	f := fakeColumns("80")
	f.On([]string{"fzf"}, execx.Result{Stdout: []byte("one\ttwo\n")})
	got, err := (&Picker{Runner: f, Plain: true}).Pick(context.Background(), lxcStep, PickSpec{Title: "t", Rows: []string{"one\ttwo"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Row != "one\ttwo" || got.Tag != "" {
		t.Errorf("answered %+v", got)
	}
}
