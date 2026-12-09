package ui

import "testing"

func TestWrapTextEdges(t *testing.T) {
	for _, c := range []struct {
		name, text string
		width      int
		want       string
	}{
		{"a line that fills the width is not wrapped", "abcde", 5, "abcde"},
		{"the first line keeps its indent", "  ab cd ef", 5, "  ab\ncd ef"},
		{"a word wider than the width is cut between clusters", "abcdefgh", 3, "abc\ndef\ngh"},
		{"a width of 1 is read as 2", "ab cd", 1, "ab\ncd"},
	} {
		if got := wrapText(c.text, c.width); got != c.want {
			t.Errorf("%s: wrapText(%q, %d) = %q, want %q", c.name, c.text, c.width, got, c.want)
		}
	}
}

func TestWrapCardEdges(t *testing.T) {
	for _, c := range []struct {
		name, card string
		width      int
		want       string
	}{
		{"a line that fills the width is not wrapped", "abcde", 5, "abcde"},
		{"a carried line hangs cardIndent past the indent of its line", "  abcde fghij", 8, "  abcde\n   fghij"},
		{"the hang is at most half the width", "abcdefgh", 3, "ab\n cd\n ef\n gh"},
		{"a width of 0 is read as 2 with no hang", "aaaa bbbb", 0, "aa\naa\nbb\nbb"},
		{"every line of a card is wrapped on its own", "  aaaa bbbb cccc\nxy", 6, "  aaaa\n  bbbb\n  cccc\nxy"},
	} {
		if got := wrapCard(c.card, c.width); got != c.want {
			t.Errorf("%s: wrapCard(%q, %d) = %q, want %q", c.name, c.card, c.width, got, c.want)
		}
	}
}
