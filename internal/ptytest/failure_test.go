package ptytest

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"testing"
)

// recordingTB stops the goroutine on Fatalf as a real test does, and keeps what it was told.
type recordingTB struct {
	testing.TB
	fatal  string
	errors []string
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.fatal = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func (r *recordingTB) Error(args ...any) {
	r.errors = append(r.errors, fmt.Sprint(args...))
}

// runStopped runs fn on its own goroutine, so a Fatalf that ends it does not end the test.
func runStopped(fn func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	<-done
}

func TestFailOnLetsNoErrorPass(t *testing.T) {
	rec := &recordingTB{}
	runStopped(func() { failOn(rec, "open it", nil) })
	if rec.fatal != "" {
		t.Fatalf("failed with %q", rec.fatal)
	}
}

func TestFailOnStopsTheTestNamingWhatFailed(t *testing.T) {
	rec := &recordingTB{}
	reached := false
	runStopped(func() {
		failOn(rec, "open it", errors.New("no such device"))
		reached = true
	})
	if rec.fatal != "open it: no such device" {
		t.Fatalf("failed with %q", rec.fatal)
	}
	if reached {
		t.Fatal("the test went on after the failure")
	}
}

func TestCloseEndsReportsACloseThatFailed(t *testing.T) {
	rec := &recordingTB{}
	// A descriptor no process holds: closing it fails with something other than "already closed".
	gone := os.NewFile(uintptr(1<<20), "gone")
	closeEnds(rec, gone)
	if len(rec.errors) != 1 {
		t.Fatalf("reported %q", rec.errors)
	}
}

func TestCloseEndsLeavesAnEndTheTestClosedAlone(t *testing.T) {
	rec := &recordingTB{}
	f, err := os.CreateTemp(t.TempDir(), "end")
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	closeEnds(rec, f)
	if len(rec.errors) != 0 {
		t.Fatalf("reported %q", rec.errors)
	}
}
