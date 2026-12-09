package ui

import (
	"strings"
	"testing"
)

// laid is the lines wrap draws the pieces on, in plain text.
func laid(width int, pieces ...piece) string {
	var out []string
	for _, l := range wrap(pieces, width) {
		out = append(out, l.plain())
	}
	return strings.Join(out, "\n")
}

func TestPlaceBreaksAtTheEdgeOfTheWindow(t *testing.T) {
	arrow := " › "
	for _, c := range []struct {
		name  string
		width int
		first string
		next  string
		want  string
	}{
		{"mark and piece fill the window exactly: the mark leads the next line", 8, "aaa", "bbbbbb", "aaa\n› bbbbbb"},
		{"a piece that fills a whole line goes below the mark that ends the line before", 8, "aaa", "bbbbbbbb", "aaa ›\nbbbbbbbb"},
		{"the mark ends the line when it fills it exactly", 8, "aaaaaa", "bbbbbbb", "aaaaaa ›\nbbbbbbb"},
	} {
		got := laid(c.width, piece{text: c.first, crumb: true}, piece{sep: arrow, text: c.next, crumb: true})
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A cut that falls on a space breaks the line at that space: the space does not start the next line.
func TestFillBreaksAtASpaceWhereTheCutFalls(t *testing.T) {
	if got, want := laid(5, piece{text: "abcde fghij"}), "abcde\nfghij"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}
