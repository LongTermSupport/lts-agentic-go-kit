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

// is-active ends with the statuses the manual's table gives: 0 for an active unit, 3 for one that
// is not active and 4 for no such unit. Any other status is not an answer and comes back as the
// error it is. The manual's table was not run against a booted systemd: where systemd is not the
// init system, systemctl says so and ends with status 1 for every unit, active or not, which is
// exactly a status that is not an answer.
func TestUnitActiveDecidesOnTheManualsStatuses(t *testing.T) {
	for _, tc := range []struct {
		code    int
		want    bool
		wantErr bool
	}{{0, true, false}, {3, false, false}, {4, false, false}, {1, false, true}, {2, false, true}, {255, false, true}} {
		f := &execx.Fake{}
		f.On([]string{"systemctl", "is-active", "--quiet", "vsftpd"}, execx.Result{ExitCode: tc.code})
		got, err := (&Systemd{Runner: f}).UnitActive(context.Background(), "vsftpd")
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("status %d: got %v, %v", tc.code, got, err)
		}
	}
}

func TestUnitStateDecidesOnTheManualsStatuses(t *testing.T) {
	for _, tc := range []struct {
		code    int
		stdout  string
		want    string
		wantErr bool
	}{{0, "active\n", StateUp, false}, {3, "failed\n", "down (failed)", false}, {4, "", "down (unknown)", false}, {1, "", "", true}, {255, "failed\n", "", true}} {
		f := &execx.Fake{}
		f.On([]string{"systemctl", "is-active", "a.service"}, execx.Result{ExitCode: tc.code, Stdout: []byte(tc.stdout)})
		got, err := (&Systemd{Runner: f}).UnitState(context.Background(), "a.service")
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("status %d: got %q, %v", tc.code, got, err)
		}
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
