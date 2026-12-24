package cmdmaintest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/cmdmain"
	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
)

func TestMain(m *testing.M) { os.Exit(Main(m)) }

func TestRefusesClosedStdoutAcceptsAMainThatRefuses(t *testing.T) {
	RefusesClosedStdout(t, func() int {
		if cmdmain.RefuseClosedStdout() {
			return 2
		}
		return 0
	}, 2)
}

// The child's own code and stderr come back, with Main's closing line taken off.
func TestChildReturnsTheRunsCodeAndStderr(t *testing.T) {
	res := Child(t, ">/dev/null", func() int {
		fmt.Fprintln(os.Stderr, "from the child")
		return 5
	})
	if res.Code != 5 || res.Stderr != "from the child\n" {
		t.Fatalf("exit %d stderr %q", res.Code, res.Stderr)
	}
}

// A child that was killed at its deadline or left a process is not the run's own exit, so its
// Code means nothing: the test fails with the child's reason and its stderr.
func TestAChildCutShortFailsTheTest(t *testing.T) {
	for name, c := range map[string]struct {
		res  proc.Result
		want string
	}{
		"deadline": {proc.Result{TimedOut: true, Stderr: "slow\n"}, "the child was killed at its deadline\nstderr: slow\n"},
		"leftover": {proc.Result{Leftover: true, Stderr: "held\n"}, "the child ended and left a process running or holding its output\nstderr: held\n"},
	} {
		err := childVerdict(c.res)
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
	if err := childVerdict(proc.Result{Code: 3, Stderr: "own\n"}); err != nil {
		t.Errorf("a child that ended on its own: err = %v", err)
	}
}

type fakeRunner struct {
	res proc.Result
	err error
}

func (f fakeRunner) Run(context.Context, proc.Cmd) (proc.Result, error) { return f.res, f.err }

// runChild, the path Child takes to its result, refuses a child that exited 0 with a process
// still holding its stderr. The closing line is there, so only the verdict can refuse it: delete
// the verdict from runChild and this fails.
func TestRunChildRefusesAChildThatLeftAProcess(t *testing.T) {
	closed := fakeRunner{res: proc.Result{Leftover: true, Stderr: "held\n" + childMark + "0\n"}}
	_, err := runChild(context.Background(), closed, "self", "TestX", ">/dev/null")
	want := "the child ended and left a process running or holding its output\nstderr: held\n" + childMark + "0\n"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

// A child that ended on its own comes back with Main's closing line taken off; one that never
// wrote the line, or whose run failed, is an error.
func TestRunChildReturnsAChildThatEndedOnItsOwn(t *testing.T) {
	res, err := runChild(context.Background(), fakeRunner{res: proc.Result{Code: 3, Stderr: "own\n" + childMark + "3\n"}}, "self", "TestX", ">/dev/null")
	if err != nil || res.Code != 3 || res.Stderr != "own\n" {
		t.Fatalf("%+v %v", res, err)
	}
	if _, err := runChild(context.Background(), fakeRunner{res: proc.Result{Code: 3, Stderr: "own\n"}}, "self", "TestX", ">/dev/null"); err == nil {
		t.Fatal("a child without Main's closing line was accepted")
	}
	if _, err := runChild(context.Background(), fakeRunner{err: errors.New("no bash")}, "self", "TestX", ">/dev/null"); err == nil {
		t.Fatal("a run that failed was accepted")
	}
}

func TestWritesReportWithModeTellsTheTwoWritersApart(t *testing.T) {
	WritesReportWithMode(t, cmdmain.WriteReport, 0o644)
	WritesReportWithMode(t, cmdmain.WriteReportPrivate, 0o600)
}
