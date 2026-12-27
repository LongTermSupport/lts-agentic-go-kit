package clock_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LongTermSupport/lts-agentic-go-kit/clock"
	"github.com/LongTermSupport/lts-agentic-go-kit/testkit/leakcheck"
)

// ring is how many events the fake remembers.
const ring = 256

// ended is a context that has ended, so that a wait that cannot answer returns at once.
func ended(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

// armAndStop arms a timer d away and stops it at once, as code that cancels a timer in the step
// that arms it does.
func armAndStop(f *clock.Fake, d time.Duration) {
	f.AfterFunc(d, noop)()
}

// armedByTheCodeUnderTest arms a timer d away and leaves it armed.
func armedByTheCodeUnderTest(f *clock.Fake, d time.Duration) {
	f.AfterFunc(d, noop)
}

// A timer armed and stopped after the mark is seen, though no waiter is live when the wait looks.
func TestAwaitDueSinceSeesATimerArmedAndStoppedAfterTheMark(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	mark := f.Mark()
	armAndStop(f, 5*time.Second)
	if err := f.AwaitDueSince(ended(t), mark, 5*time.Second, ""); err != nil {
		t.Fatalf("a timer armed and stopped after the mark was not seen: %v", err)
	}
}

// A timer armed before the mark is not an arm since it, even while it is still armed.
func TestAwaitDueSinceDoesNotSeeATimerArmedBeforeTheMark(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	armedByTheCodeUnderTest(f, 5*time.Second)
	mark := f.Mark()
	if err := f.AwaitDueSince(ended(t), mark, 5*time.Second, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("a timer armed before the mark answered: %v", err)
	}
}

// A wait that is already blocked when the timer is armed and stopped is answered by that arm: the
// wake of a blocked wait reads what was armed, not only what is armed now. The test sees the wait
// blocked by the world going idle, and a wait that stays blocked fails it by name when the world
// goes idle again.
func TestAwaitDueSinceBlockedIsAnsweredByATimerArmedAndStoppedAfterItStarted(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	mark := f.Mark()
	answered := make(chan error, 1)
	go func() { answered <- f.AwaitDueSince(t.Context(), mark, 5*time.Second, "") }()
	leakcheck.Poll(t, leakcheck.Idle)
	armAndStop(f, 5*time.Second)
	var err error
	leakcheck.Poll(t, func() bool {
		select {
		case err = <-answered:
			return true
		default:
			return false
		}
	})
	if err != nil {
		t.Fatalf("a blocked wait was not answered by the arm: %v", err)
	}
}

// A timer armed after the mark by another function does not answer a wait that names one.
func TestAwaitDueSinceDoesNotSeeATimerArmedByAnotherFunction(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	mark := f.Mark()
	armAndStop(f, 5*time.Second)
	err := f.AwaitDueSince(ended(t), mark, 5*time.Second, "armedByTheCodeUnderTest")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("a timer armed by another function answered: %v", err)
	}
}

// A timer armed after the mark with another distance does not answer.
func TestAwaitDueSinceDoesNotSeeATimerArmedWithAnotherDistance(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	mark := f.Mark()
	armAndStop(f, 7*time.Second)
	if err := f.AwaitDueSince(ended(t), mark, 5*time.Second, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("a timer armed with another distance answered: %v", err)
	}
}

// A mark older than the events the fake remembers is refused by name, not answered either way.
func TestAwaitDueSinceRefusesAMarkOlderThanTheRing(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	mark := f.Mark()
	for range ring/2 + 1 {
		armAndStop(f, 5*time.Second)
	}
	if err := f.AwaitDueSince(ended(t), mark, 5*time.Second, ""); !errors.Is(err, clock.ErrMarkLost) {
		t.Fatalf("a mark older than the ring was not refused: %v", err)
	}
}

// As many events after the mark as the fake remembers are all still held: the mark is not lost.
func TestAwaitDueSinceAnswersWhenExactlyTheRingHasHappenedSinceTheMark(t *testing.T) {
	f := clock.NewFake(time.Minute, 0)
	mark := f.Mark()
	for range ring / 2 {
		armAndStop(f, 5*time.Second)
	}
	if err := f.AwaitDueSince(ended(t), mark, 5*time.Second, ""); err != nil {
		t.Fatalf("a mark the ring still holds was not answered: %v", err)
	}
}
