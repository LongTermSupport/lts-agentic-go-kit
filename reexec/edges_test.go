package reexec

import (
	"slices"
	"strings"
	"testing"
)

// The helper's arguments are what follows the first "--", including when it is the first word.
func TestArgsOfReadsFromAMarkInFirstPlace(t *testing.T) {
	for _, c := range []struct {
		argv, want []string
	}{
		{[]string{argsMark, "a", "b"}, []string{"a", "b"}},
		{[]string{"prog", argsMark, "a"}, []string{"a"}},
		{[]string{argsMark}, []string{}},
		{[]string{"prog", "a"}, nil},
	} {
		if got := argsOf(c.argv); !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
			t.Errorf("%q: %#v, want %#v", c.argv, got, c.want)
		}
	}
}

// A helper may only signal a child it started: pid 0 and -1 name whole groups, and are refused
// as no process at all.
func TestChildOfRefusesPidsThatNameGroups(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if err := childOf(pid); err == nil || !strings.Contains(err.Error(), "is not a process") {
			t.Errorf("pid %d: %v", pid, err)
		}
	}
}

// The parent is the second field after the last ")", wherever the name's own parentheses are, and
// a status line missing either part is refused.
func TestStatParentReadsTheFieldAfterTheState(t *testing.T) {
	for stat, want := range map[string]int{
		") S 123 4":      123,
		"7 (x) S 5":      5,
		"7 (a)b) S 9 1":  9,
		"7 (x) S 5 6 7 ": 5,
	} {
		if got, err := statParent(stat); err != nil || got != want {
			t.Errorf("%q: %d, %v; want %d", stat, got, err, want)
		}
	}
	for _, stat := range []string{"7 x S 5", "7 (x) S", "7 (x)", ""} {
		if _, err := statParent(stat); err == nil {
			t.Errorf("%q was read", stat)
		}
	}
}
