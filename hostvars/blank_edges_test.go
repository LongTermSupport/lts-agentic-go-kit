package hostvars

import (
	"slices"
	"testing"
)

// Whether the last line of a block is blank is read from that line, not from the one after the
// block: a body line followed by a next key and a blank line stays in the block it ends.
func TestReplaceBlockReadsTheLastLineOfTheBlockNotTheOneAfter(t *testing.T) {
	lines := []string{"a:\n", "  x: 1\n", "b: 2\n", "\n", "c: 3\n"}
	got := ReplaceBlock(lines, "a", []string{"a: 9\n"})
	want := []string{"a: 9\n", "b: 2\n", "\n", "c: 3\n"}
	if !slices.Equal(got, want) {
		t.Errorf("replaced: %q, want %q", got, want)
	}
}
