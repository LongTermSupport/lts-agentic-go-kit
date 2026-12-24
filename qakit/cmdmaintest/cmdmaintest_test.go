package cmdmaintest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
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

// recorder stands in for the *testing.T a helper is given: a failure or a skip is recorded and
// stops the helper, as the real one would, without failing the test that drives it.
type recorder struct {
	testing.TB
	name, dir, failed string
	skipped           bool
}

type stopped struct{}

func (r *recorder) Helper()         {}
func (r *recorder) Name() string    { return r.name }
func (r *recorder) TempDir() string { return r.dir }
func (r *recorder) SkipNow()        { r.skipped = true; panic(stopped{}) }
func (r *recorder) Fatal(args ...any) {
	r.failed = fmt.Sprint(args...)
	panic(stopped{})
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.failed = fmt.Sprintf(format, args...)
	panic(stopped{})
}

// drive runs f and absorbs the stop a recorder raises; any other panic goes on.
func (r *recorder) drive(f func()) {
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(stopped); !ok {
				panic(v)
			}
		}
	}()
	f()
}

func withChildCode(t *testing.T, code int) {
	t.Helper()
	old := childCode
	childCode = code
	t.Cleanup(func() { childCode = old })
}

// The child's end: an ordinary binary returns the tests' code and writes nothing; a child
// names its code on stderr, or says its test never reached the run.
func TestEndRun(t *testing.T) {
	var out strings.Builder
	if got := endRun(4, false, &out); got != 4 || out.Len() != 0 {
		t.Fatalf("an ordinary binary: %d %q", got, out.String())
	}
	withChildCode(t, 6)
	if got := endRun(0, true, &out); got != 6 || out.String() != childMark+"6\n" {
		t.Fatalf("a child: %d %q", got, out.String())
	}
	out.Reset()
	childCode = -1
	if got := endRun(0, true, &out); got != childLost || out.String() != "cmdmaintest: the child test never reached its run\n" {
		t.Fatalf("a child that never ran: %d %q", got, out.String())
	}
	if got := endRun(0, true, failingWriter{}); got != childLost {
		t.Fatalf("a child that could not write its code ended with %d, want %d", got, childLost)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

// Started as the child of its own test, Child runs the run, keeps its code and skips the rest.
func TestChildInTheChildRunsTheRunAndSkips(t *testing.T) {
	withChildCode(t, -1)
	t.Setenv(childEnv, "Named")
	r := &recorder{name: "Named"}
	r.drive(func() { Child(r, ">/dev/null", func() int { return 7 }) })
	if !r.skipped || childCode != 7 {
		t.Fatalf("skipped %v, code %d", r.skipped, childCode)
	}
}

// A real child started under a name no test has runs nothing and ends with the lost code and no
// closing line: Child fails the test with the reason runChild gave.
func TestChildFailsTheTestWhenItsChildNeverRan(t *testing.T) {
	r := &recorder{name: "TestNoTestHasThisName"}
	r.drive(func() { Child(r, ">/dev/null", func() int { return 0 }) })
	if !strings.HasPrefix(r.failed, "the child did not end through cmdmaintest.Main (no TestMain?): exit 125\n") {
		t.Fatalf("failed with %q", r.failed)
	}
}

// A child that answers with another code than the one wanted fails the test, with both.
func TestRefusesClosedStdoutFailsOnAnotherCode(t *testing.T) {
	r := &recorder{name: "TestRefusesClosedStdoutAcceptsAMainThatRefuses"}
	r.drive(func() { RefusesClosedStdout(r, func() int { return 2 }, 9) })
	if !strings.HasPrefix(r.failed, "exit 2, want 9\n") {
		t.Fatalf("failed with %q", r.failed)
	}
}

// Each way a report can be written wrong fails the test with its own reason.
func TestWritesReportWithModeFailsOnEachWrongWriter(t *testing.T) {
	for name, c := range map[string]struct {
		write func(string, []byte) error
		want  string
	}{
		"the write fails":   {func(string, []byte) error { return errors.New("disk full") }, "disk full"},
		"no file appears":   {func(string, []byte) error { return nil }, "no such file"},
		"the mode is wrong": {func(path string, data []byte) error { return os.WriteFile(path, data, 0o600) }, "report mode -rw-------, want -rw-r--r--"},
	} {
		r := &recorder{dir: t.TempDir()}
		r.drive(func() { WritesReportWithMode(r, c.write, 0o644) })
		if !strings.Contains(r.failed, c.want) {
			t.Errorf("%s: failed with %q, want %q", name, r.failed, c.want)
		}
	}
}

func TestWritesReportWithModeTellsTheTwoWritersApart(t *testing.T) {
	WritesReportWithMode(t, cmdmain.WriteReport, 0o644)
	WritesReportWithMode(t, cmdmain.WriteReportPrivate, 0o600)
}
