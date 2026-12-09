package execx

import (
	"context"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

// OS.Exec refuses a bad Cmd before it looks the program up; the name is one no PATH holds, so a
// check that let the Cmd through would fail with another error, never replace this process.
func TestOSExecRefusesABadCmdBeforeTheLookup(t *testing.T) {
	err := (OS{}).Exec(Cmd{Name: "execx-no-such-program-anywhere", CleanEnv: true, Unset: []string{"X"}})
	if !errors.Is(err, ErrBadCmd) {
		t.Fatalf("a CleanEnv Cmd with Unset: %v, want ErrBadCmd", err)
	}
}

// A run its context ended reports no exit status: -1, with the output so far.
func TestACancelledRunHasExitCodeMinusOne(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	res, err := (OS{Grace: time.Second}).Run(ctx, Cmd{Name: "sleep", Args: []string{"30"}, NewSession: true})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("a run past its deadline: %v", err)
	}
	if res.ExitCode != -1 {
		t.Errorf("exit code %d, want -1", res.ExitCode)
	}
}

// A process group that is already gone is not an error to kill.
func TestKillGroupOfAGoneGroupIsNotAnError(t *testing.T) {
	if err := killGroup(math.MaxInt32); err != nil {
		t.Errorf("a group that does not exist: %v", err)
	}
}

// closeUnstarted closes the stdin write end once and says so; a write end already closed is the
// one error it reports.
func TestCloseUnstartedReportsAStdinThatWillNotClose(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	open := &sessionPipes{stdin: w}
	if err := open.closeUnstarted(); err != nil || !open.stdinClosed {
		t.Fatalf("an open stdin: %v, closed %v", err, open.stdinClosed)
	}
	again := &sessionPipes{stdin: w}
	if err := again.closeUnstarted(); err == nil || !strings.Contains(err.Error(), "close the stdin pipe") {
		t.Errorf("a stdin closed already: %v", err)
	}
}

// abandon sets a deadline on each output pipe and reports the one it cannot set.
func TestAbandonReportsAPipeThatTakesNoDeadline(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := (&sessionPipes{readers: []*os.File{r}}).abandon(); err != nil {
		t.Fatalf("an open pipe: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := (&sessionPipes{readers: []*os.File{r}}).abandon(); err == nil || !strings.Contains(err.Error(), "stop reading an output pipe") {
		t.Errorf("a closed pipe: %v", err)
	}
}
