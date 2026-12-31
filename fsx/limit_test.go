package fsx

import (
	"math"
	"strings"
	"testing"
)

// The largest bound bounds nothing, and must not wrap into reading nothing.
func TestReadUpToWithTheLargestBoundReadsEverything(t *testing.T) {
	data, err := ReadUpTo(strings.NewReader("abc"), "name", math.MaxInt64)
	if err != nil || string(data) != "abc" {
		t.Fatalf("got %q, %v", data, err)
	}
}
