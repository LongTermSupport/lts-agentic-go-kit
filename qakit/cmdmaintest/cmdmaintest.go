// Package cmdmaintest holds the two checks every QA command's main package owes and shares:
// that it refuses to run with a closed stdout, and which report writer it wires. They are
// helpers for tests, so they may import testing.
//
// The closed-stdout check runs the command in a child of the test binary, and the child's exit
// code must be the command's, so a package that uses Child or RefusesClosedStdout declares
//
//	func TestMain(m *testing.M) { os.Exit(cmdmaintest.Main(m)) }
//
// and the process ends only there.
package cmdmaintest

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
)

const childEnv = "QA_CMDMAINTEST_CHILD"

// childMark starts the stderr line Main ends a child with, naming its exit code, so the parent
// tells a child Main ended from one whose package declares no TestMain.
const childMark = "cmdmaintest: child exit "

// childCode is the code the child's run returned, once Child has run it.
var childCode = -1

// childLost is a child's exit code when the test it was started for never reached its run.
const childLost = 125

// Main is the TestMain body of a package whose tests use Child: an ordinary test binary
// returns m.Run's code; a child returns the code of the run it was started for.
func Main(m *testing.M) int {
	return endRun(m.Run(), os.Getenv(childEnv) != "", os.Stderr)
}

// endRun is the code the binary ends with, given what the tests returned and whether it is a
// child; a child writes its code to stderr for the parent to read.
func endRun(testsCode int, isChild bool, stderr io.Writer) int {
	if !isChild {
		return testsCode
	}
	code, line := childCode, fmt.Sprintf("%s%d\n", childMark, childCode)
	if childCode < 0 {
		code, line = childLost, "cmdmaintest: the child test never reached its run\n"
	}
	if _, err := io.WriteString(stderr, line); err != nil {
		return childLost
	}
	return code
}

// Child runs run in a child of the test binary started by bash with the redirect given (">&-"
// closes stdout, ">/dev/null" sends it to the null device), and returns the child's exit code
// and output, Main's closing line taken off. Call it once per test: the child re-enters the same
// test, runs run, and skips the rest of it. A child killed at its deadline or one that left a
// process behind fails the test, with the child's stderr: its exit code would mean nothing.
func Child(tb testing.TB, redirect string, run func() int) proc.Result {
	tb.Helper()
	if os.Getenv(childEnv) == tb.Name() {
		childCode = run()
		tb.SkipNow()
	}
	self, err := os.Executable()
	if err != nil {
		tb.Fatal(err)
	}
	res, err := runChild(context.Background(), proc.OS{}, self, tb.Name(), redirect)
	if err != nil {
		tb.Fatal(err)
	}
	return res
}

// runChild starts the test binary self as the child of the test name, through runner, and returns
// what the child did, or the reason it cannot be believed.
func runChild(ctx context.Context, runner proc.Runner, self, name, redirect string) (proc.Result, error) {
	res, err := runner.Run(ctx, proc.Cmd{
		Argv: []string{"bash", "-c", `exec "$0" -test.run="^$1\$" ` + redirect, self, name},
		Env:  []string{childEnv + "=" + name},
	})
	if err != nil {
		return proc.Result{}, err
	}
	if err := childVerdict(res); err != nil {
		return proc.Result{}, err
	}
	stderr, found := strings.CutSuffix(res.Stderr, childMark+strconv.Itoa(res.Code)+"\n")
	if !found {
		return proc.Result{}, fmt.Errorf("the child did not end through cmdmaintest.Main (no TestMain?): exit %d\nstderr: %s", res.Code, res.Stderr)
	}
	res.Stderr = stderr
	return res, nil
}

// childVerdict is why the child's run cannot be believed (killed at its deadline, or a process
// left behind), with the stderr it wrote, or nil when the child ended on its own.
func childVerdict(res proc.Result) error {
	if err := res.CutShort(); err != nil {
		return fmt.Errorf("the child %w\nstderr: %s", err, res.Stderr)
	}
	return nil
}

// RefusesClosedStdout runs run in a child whose stdout was closed at start (>&-) and requires
// the cannot-run code and the refusal on stderr. Call it as the whole body of a test.
func RefusesClosedStdout(tb testing.TB, run func() int, wantCode int) {
	tb.Helper()
	res := Child(tb, ">&-", run)
	if res.Code != wantCode || !strings.Contains(res.Stderr, "ERROR: stdout is closed") {
		tb.Fatalf("exit %d, want %d\nstderr: %s", res.Code, wantCode, res.Stderr)
	}
}

// WritesReportWithMode requires that write puts the report down with exactly this permission
// under a umask that hides nothing, so a swap between the world-readable and the private writer
// fails. The umask is the process's, so a test that calls this must not run in parallel.
func WritesReportWithMode(tb testing.TB, write func(path string, data []byte) error, want os.FileMode) {
	tb.Helper()
	old := syscall.Umask(0)
	defer syscall.Umask(old)
	path := filepath.Join(tb.TempDir(), "report.json")
	if err := write(path, []byte("{}")); err != nil {
		tb.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		tb.Fatal(err)
	}
	if info.Mode().Perm() != want {
		tb.Fatalf("report mode %v, want %v", info.Mode().Perm(), want)
	}
}
