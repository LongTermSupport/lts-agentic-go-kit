package fsx

import (
	"errors"
	"strings"
	"testing"
)

// A bound of zero is a bound: an empty input is read and any byte is too much. Only a negative
// bound is refused.
func TestReadUpToAZeroBound(t *testing.T) {
	got, err := ReadUpTo(strings.NewReader(""), "empty", 0)
	if err != nil || len(got) != 0 {
		t.Errorf("empty input: %q, %v", got, err)
	}
	if _, err := ReadUpTo(strings.NewReader("a"), "one", 0); !errors.Is(err, ErrTooLarge) {
		t.Errorf("one byte under a zero bound: %v, want ErrTooLarge", err)
	}
	if _, err := ReadUpTo(strings.NewReader(""), "neg", -1); err == nil || errors.Is(err, ErrTooLarge) {
		t.Errorf("a negative bound: %v", err)
	}
}
