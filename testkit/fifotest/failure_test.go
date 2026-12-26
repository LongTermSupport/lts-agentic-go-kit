package fifotest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
)

// recordingTB stops the goroutine on Fatalf as a real test does, keeps what it was told and holds
// the cleanups until the test runs them.
type recordingTB struct {
	testing.TB
	fatal    string
	errors   []string
	cleanups []func()
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.fatal = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func (r *recordingTB) Cleanup(fn func()) { r.cleanups = append(r.cleanups, fn) }

func (r *recordingTB) runCleanups() {
	for i := len(r.cleanups) - 1; i >= 0; i-- {
		r.cleanups[i]()
	}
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

func TestPlantStopsTheTestWhenThePipeCannotBeMade(t *testing.T) {
	rec := &recordingTB{}
	runStopped(func() { Plant(rec, filepath.Join(t.TempDir(), "missing", "pipe")) })
	if !strings.HasPrefix(rec.fatal, "mkfifo ") {
		t.Fatalf("failed with %q", rec.fatal)
	}
}

func TestPlantReportsAReleaseThatFindsNoPipe(t *testing.T) {
	rec := &recordingTB{}
	path := filepath.Join(t.TempDir(), "pipe")
	Plant(rec, path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	rec.runCleanups()
	if len(rec.errors) != 1 || !strings.HasPrefix(rec.errors[0], "releasing the writer of ") {
		t.Fatalf("reported %q", rec.errors)
	}
}

func TestPlantReportsNothingWhenEverythingClosesCleanly(t *testing.T) {
	rec := &recordingTB{}
	Plant(rec, filepath.Join(t.TempDir(), "pipe"))
	rec.runCleanups()
	if len(rec.errors) != 0 {
		t.Fatalf("reported %q", rec.errors)
	}
}

func openRootOf(t *testing.T, dir string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	return root
}

func TestServeStopsWithTheErrorOfAnOpenThatFailsForAnotherReason(t *testing.T) {
	root := openRootOf(t, t.TempDir())
	err := serve(root, "missing", make(chan struct{}), &atomic.Bool{})
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("serve returned %v", err)
	}
}

func TestServeStopsWhenReleasedWhileNoReaderHasThePipe(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	close(release)
	hit := &atomic.Bool{}
	if err := serve(openRootOf(t, dir), "pipe", release, hit); err != nil {
		t.Fatal(err)
	}
	if hit.Load() {
		t.Fatal("a pipe nothing opened was seen as opened")
	}
}

func TestServeStopsWhenReleasedWithAReaderOpenWithoutCountingIt(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := openRootOf(t, dir)
	reader, err := root.OpenFile("pipe", os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
	})
	release := make(chan struct{})
	close(release)
	hit := &atomic.Bool{}
	if err := serve(root, "pipe", release, hit); err != nil {
		t.Fatal(err)
	}
	if hit.Load() {
		t.Fatal("a visit after the release was counted")
	}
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
	runStopped(func() { failOn(rec, "open it", errors.New("no such device")) })
	if rec.fatal != "open it: no such device" {
		t.Fatalf("failed with %q", rec.fatal)
	}
}

func TestReportOnlyTellsOfAnError(t *testing.T) {
	rec := &recordingTB{}
	report(rec, "close it", nil)
	if len(rec.errors) != 0 {
		t.Fatalf("reported %q", rec.errors)
	}
	report(rec, "close it", errors.New("busy"))
	if len(rec.errors) != 1 || rec.errors[0] != "close it: busy" {
		t.Fatalf("reported %q", rec.errors)
	}
}
