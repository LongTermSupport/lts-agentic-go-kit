package ui

import (
	"errors"
	"strings"
	"testing"
)

// withRowHeader is a screen of one row whose header is n letters long.
func withRowHeader(n int) PickSpec {
	return PickSpec{Rows: []string{"r"}, RowHeaders: []string{strings.Repeat("a", n)}, Header: "h"}
}

// followBytes is the size of the binding that shows a row's header, for a header n letters long.
func followBytes(t *testing.T, n int) int {
	t.Helper()
	args, err := withRowHeader(n).headerArgs(lxcStep, false, 80)
	if err != nil {
		t.Fatalf("a header of %d letters: %v", n, err)
	}
	return len(args[1])
}

// The binding that shows each row's header is at most maxBindingBytes long: at that size it is
// built, one letter past it the screen is refused and the error says the size.
func TestTheHeaderBindingMayBeExactlyTheLimitAndNoLonger(t *testing.T) {
	oneLetter := followBytes(t, 1)
	atLimit := maxBindingBytes - oneLetter + 1
	if got := followBytes(t, atLimit); got != maxBindingBytes {
		t.Fatalf("a header of %d letters gives a binding of %d bytes, want %d", atLimit, got, maxBindingBytes)
	}
	_, err := withRowHeader(atLimit+1).headerArgs(lxcStep, false, 80)
	if !errors.Is(err, errHeadersTooLarge) || !strings.Contains(err.Error(), "100001 bytes") {
		t.Errorf("one byte past the limit: %v", err)
	}
}
