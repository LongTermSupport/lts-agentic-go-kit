package systemd

import (
	"context"
	"errors"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// A systemctl a signal ended did not answer: that is an error for the caller, never "not active",
// a state word or a printed word taken as the answer.

func killedBySignal() *execx.ExitError {
	return &execx.ExitError{Name: "systemctl", Code: -1, Signal: syscall.SIGKILL}
}

func requireSignalError(t *testing.T, err error) {
	t.Helper()
	exit, ok := errors.AsType[*execx.ExitError](err)
	if !ok || exit.Signal != syscall.SIGKILL {
		t.Fatalf("a systemctl a signal ended must come back as the error it is, got %v", err)
	}
}

func TestUnitActiveEndedByASignalIsAnError(t *testing.T) {
	f := &execx.Fake{}
	f.OnError([]string{"systemctl", "is-active", "--quiet", "vsftpd"}, killedBySignal())
	up, err := (&Systemd{Runner: f}).UnitActive(context.Background(), "vsftpd")
	if up {
		t.Fatal("a killed systemctl said the unit is active")
	}
	requireSignalError(t, err)
}

func TestUnitStateEndedByASignalIsAnError(t *testing.T) {
	f := &execx.Fake{}
	f.OnError([]string{"systemctl", "is-active", "a.service"}, killedBySignal())
	state, err := (&Systemd{Runner: f}).UnitState(context.Background(), "a.service")
	if state != "" {
		t.Fatalf("a killed systemctl gave the state %q", state)
	}
	requireSignalError(t, err)
}

// killedAfterAWord is a runner whose command printed a word and was then ended by a signal, as the
// real runner reports it: the output so far and the exit error. The fake runner drops the output
// of a command that failed, so it cannot say this.
type killedAfterAWord struct{}

func (killedAfterAWord) Run(context.Context, execx.Cmd) (execx.Result, error) {
	return execx.Result{Stdout: []byte("enabled\n"), ExitCode: -1}, killedBySignal()
}

func TestUnitEnabledEndedByASignalAfterAWordIsAnError(t *testing.T) {
	word, err := (&Systemd{Runner: killedAfterAWord{}}).UnitEnabled(context.Background(), "boot.service")
	if word != "" {
		t.Fatalf("a killed systemctl gave the word %q", word)
	}
	requireSignalError(t, err)
}
