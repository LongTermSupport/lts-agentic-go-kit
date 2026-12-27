package clock_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LongTermSupport/lts-agentic-go-kit/clock"
)

func noop() {}

// inOrder is every want found in got, each after the one before it, and got no longer than the wants.
func inOrder(t *testing.T, got []string, wants ...string) {
	t.Helper()
	if len(got) != len(wants) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(wants), strings.Join(got, "\n"))
	}
	for i, want := range wants {
		if !strings.Contains(got[i], want) {
			t.Fatalf("line %d is %q, want it to say %q:\n%s", i, got[i], want, strings.Join(got, "\n"))
		}
	}
}

func TestTraceReturnsWhatHappenedInTheOrderItHappened(t *testing.T) {
	f := clock.NewFake(10*time.Second, 1_760_000_000_000)
	f.AfterFunc(5*time.Second, noop)
	stop := f.AfterFunc(8*time.Second, noop)
	if !stop() {
		t.Fatal("the second timer was not armed")
	}
	f.Advance(6 * time.Second)
	f.Suspend(time.Second)
	f.StepWall(250)

	inOrder(t, f.Trace(100),
		"armed due 15s (in 5s)",
		"armed due 18s (in 8s)",
		"cancelled due 18s",
		"advance by 6s from 10s",
		"fired due 15s",
		"suspend by 1s",
		"wall step by 250ms",
	)
}

func TestTraceNamesWhereATimerWasArmed(t *testing.T) {
	f := clock.NewFake(time.Second, 0)
	f.AfterFunc(time.Second, noop)

	got := f.Trace(1)
	if len(got) != 1 || !strings.Contains(got[0], "trace_test.go:") {
		t.Fatalf("the arm does not say where it was armed: %q", got)
	}
}

func TestACancelOfATimerThatAlreadyFiredIsNotARecordedEvent(t *testing.T) {
	f := clock.NewFake(0, 0)
	stop := f.AfterFunc(time.Second, noop)
	f.Advance(time.Second)
	if stop() {
		t.Fatal("a timer that fired was cancelled")
	}
	if got := f.Trace(100); strings.Contains(strings.Join(got, "\n"), "cancelled") {
		t.Fatalf("a cancel that did nothing is in the record: %q", got)
	}
}

func TestTraceReturnsTheLastNOldestFirstAndFewerWhenFewerHappened(t *testing.T) {
	f := clock.NewFake(0, 0)
	for _, d := range []time.Duration{time.Second, 2 * time.Second, 3 * time.Second} {
		f.AfterFunc(d, noop)
	}

	inOrder(t, f.Trace(2), "armed due 2s", "armed due 3s")
	inOrder(t, f.Trace(3), "armed due 1s", "armed due 2s", "armed due 3s")

	if got := f.Trace(50); len(got) != 3 {
		t.Fatalf("fewer events than asked for: %q", got)
	}

	if got := f.Trace(0); len(got) != 0 {
		t.Fatalf("none asked for: %q", got)
	}
}

func TestANewFakeHasNothingToTrace(t *testing.T) {
	if got := clock.NewFake(0, 0).Trace(10); len(got) != 0 {
		t.Fatalf("a fake nothing happened to has a record: %q", got)
	}
}

func TestTheRecordHoldsAFixedNumberOfEventsHoweverManyHappen(t *testing.T) {
	const events = 10_000

	f := clock.NewFake(0, 0)
	for i := 1; i <= events; i++ {
		f.AfterFunc(time.Duration(i)*time.Second, noop)
	}

	got := f.Trace(events)
	if len(got) == 0 || len(got) >= events {
		t.Fatalf("the record holds %d of %d events, want a fixed number between", len(got), events)
	}

	if last := got[len(got)-1]; !strings.Contains(last, "armed due 10000s") {
		t.Fatalf("the newest event is not the last: %q", last)
	}
}

func TestArmsAndATraceAtOnceDoNotRace(t *testing.T) {
	f := clock.NewFake(0, 0)

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			for range 200 {
				stop := f.AfterFunc(time.Second, noop)
				stop()
				f.Trace(20)
			}
		})
	}

	wg.Go(func() {
		for range 50 {
			f.Advance(time.Millisecond)
		}
	})

	wg.Wait()
}
