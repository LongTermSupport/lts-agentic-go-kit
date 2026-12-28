package clock_test

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/LongTermSupport/lts-agentic-go-kit/clock"
)

// lineStarting is the one line of got that starts with prefix.
func lineStarting(t *testing.T, got []string, prefix string) string {
	t.Helper()

	var found []string

	for _, line := range got {
		if strings.HasPrefix(line, prefix) {
			found = append(found, line)
		}
	}

	if len(found) != 1 {
		t.Fatalf("want one line starting %q, got %d:\n%s", prefix, len(found), strings.Join(got, "\n"))
	}

	return found[0]
}

func TestACancelAndAFireNameTheTimerThatEndedWhenTwoShareADue(t *testing.T) {
	f := clock.NewFake(0, 0)

	_, file, line, _ := runtime.Caller(0)
	stopFirst := f.AfterFunc(time.Second, noop)
	first := fmt.Sprintf("%s:%d", filepath.Base(file), line+1)

	_, _, line, _ = runtime.Caller(0)
	f.AfterFunc(time.Second, noop)

	second := fmt.Sprintf("%s:%d", filepath.Base(file), line+1)

	if !stopFirst() {
		t.Fatal("the first timer was not armed")
	}

	f.Advance(time.Second)

	got := f.Trace(100)
	cancelled := lineStarting(t, got, "cancelled")
	fired := lineStarting(t, got, "fired")

	if !strings.Contains(cancelled, first) || strings.Contains(cancelled, second) {
		t.Fatalf("the cancel line does not name the timer armed at %s and only it: %q", first, cancelled)
	}

	if !strings.Contains(fired, second) || strings.Contains(fired, first) {
		t.Fatalf("the fire line does not name the timer armed at %s and only it: %q", second, fired)
	}
}
