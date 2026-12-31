package shellword

import "testing"

// A shell reads a first word NAME=value as an assignment, not as the command.
func TestJoinQuotesACommandWordThatHoldsAnEquals(t *testing.T) {
	if got, want := Join([]string{"A=1", "B=2"}), "'A=1' B=2"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
