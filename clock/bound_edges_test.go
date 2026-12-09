package clock_test

import (
	"context"
	"testing"
	"time"

	"github.com/LongTermSupport/lts-agentic-go-kit/clock"
)

// A bound already carried that is earlier, or the same, is kept as it is (the very context); a
// later one is replaced by the earlier.
func TestWithBoundKeepsAnEarlierOrEqualBound(t *testing.T) {
	five := clock.WithBound(context.Background(), 5*time.Second)
	if same := clock.WithBound(five, 5*time.Second); same != five {
		t.Error("an equal bound made a new context")
	}
	for at, want := range map[time.Duration]time.Duration{
		9 * time.Second: 5 * time.Second,
		3 * time.Second: 3 * time.Second,
	} {
		got, ok := clock.Bound(clock.WithBound(five, at))
		if !ok || got != want {
			t.Errorf("bound %s under 5s: %s, %v; want %s", at, got, ok, want)
		}
	}
}
