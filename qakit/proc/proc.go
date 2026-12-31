// Package proc is the one place a QA tool starts a process: every command it runs (git, the
// gates, the checked tools) goes through a Runner, so a test can substitute a fake and see the
// argv. A timeout or an interrupt ends the command's whole tree, nested process groups and
// sessions included. A QA module nested under a repository's own module imports this seam
// rather than the repository's internal command runner. The process is started by execx, whose
// KillTree does the ending; this package keeps the Cmd and Result shapes the QA commands share.
// It is Linux-only: execx finds a command's descendants in /proc and the package lowers a
// background job's I/O priority with Linux's system calls.
package proc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// killGrace is how long a killed command's output pipes get to drain before Run gives up on them.
const killGrace = 2 * time.Second

// Cmd is one command to run.
type Cmd struct {
	Argv []string
	// Dir is the working directory ("" is the caller's).
	Dir string
	// Env is extra KEY=value entries added to the caller's environment.
	Env []string
	// Drop, when set, removes each inherited entry whose key it answers true for, before Env
	// is added.
	Drop func(key string) bool
	// Stdin, when set, is what the command reads on its standard input.
	Stdin io.Reader
	// Merge sends stderr into Stdout, in the order the command wrote them.
	Merge bool
	// StdoutTo and StderrTo, when set, receive that stream as the command writes it instead of
	// the Result capturing it: a long gate's output reaches the terminal live and in order.
	StdoutTo, StderrTo io.Writer
}

// Result is how a command ended.
type Result struct {
	Stdout, Stderr string
	// Code is the exit status; -1 when the command was killed by a signal.
	Code int
	// Signal is the signal that ended the command, or 0 when it ended itself: a command a signal
	// ended did not answer, whatever its Code says.
	Signal syscall.Signal
	// TimedOut is that the context's deadline had passed when the run returned; the command's
	// whole tree was killed. A command that ended on its own just before the deadline reads as
	// timed out too, which a gate treats as the same failure.
	TimedOut bool
	// Leftover is that the command ended on its own but a process it started was still in its
	// group, or kept its output open past the grace period. Stdout and Stderr hold what was
	// written; the leftover process group has been killed. A caller treats it as a failure of
	// the command.
	Leftover bool
}

// CutShort is why this run is not the command's own exit, or nil. A caller takes it before it
// believes Code. A run that was killed at its deadline says so even when a process was also left.
func (r Result) CutShort() error {
	switch {
	case r.TimedOut:
		return errors.New("was killed at its deadline")
	case r.Leftover:
		return errors.New("ended and left a process running or holding its output")
	case r.Signal != 0:
		return fmt.Errorf("was killed by %s", unix.SignalName(r.Signal))
	}
	return nil
}

// Runner starts a command and waits for it. A command that ran and failed is a Result with its
// Code; the error is for a command that could not run to an exit.
type Runner interface {
	Run(ctx context.Context, cmd Cmd) (Result, error)
}

// OS runs commands on this machine, each in its own process group so that ending the context
// ends the command and everything it started.
type OS struct{}

// Run implements Runner.
func (OS) Run(ctx context.Context, c Cmd) (Result, error) {
	if len(c.Argv) == 0 {
		return Result{}, errors.New("proc: empty argv")
	}
	var stdout, stderr bytes.Buffer
	out := streamOr(c.StdoutTo, &stdout)
	errOut := out
	if !c.Merge {
		errOut = streamOr(c.StderrTo, &stderr)
	}
	ran, err := execx.OS{Grace: killGrace}.Run(ctx, execx.Cmd{
		Name:     c.Argv[0],
		Args:     c.Argv[1:],
		Dir:      c.Dir,
		Env:      c.Env,
		Unset:    dropped(c.Drop),
		Stdin:    c.Stdin,
		Stdout:   out,
		Stderr:   errOut,
		KillTree: true,
	})
	res := Result{Stdout: stdout.String(), Stderr: stderr.String(), Code: ran.ExitCode, Leftover: ran.Leftover}
	if exit, ok := errors.AsType[*execx.ExitError](err); ok {
		res.Code, res.Signal, err = exit.Code, exit.Signal, nil
	}
	if err != nil {
		return Result{}, fmt.Errorf("proc %s: %w", c.Argv[0], err)
	}
	res.TimedOut = errors.Is(ctx.Err(), context.DeadlineExceeded)
	return res, nil
}

// IsNotInstalled is whether err from Run says the program is not on PATH; a program that is
// there but cannot start, or a run that ran out of time, is another failure.
func IsNotInstalled(err error) bool {
	return execx.IsNotInstalled(err)
}

// dropped is the names of the caller's environment entries drop asks to remove.
func dropped(drop func(string) bool) []string {
	if drop == nil {
		return nil
	}
	var names []string
	for _, kv := range os.Environ() {
		key, _, found := strings.Cut(kv, "=")
		if found && drop(key) {
			names = append(names, key)
		}
	}
	return names
}

// streamOr is the writer a stream goes to: the caller's when given, else the capture buffer.
func streamOr(to io.Writer, capture *bytes.Buffer) io.Writer {
	if to != nil {
		return to
	}
	return capture
}
