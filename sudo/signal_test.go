package sudo

import (
	"context"
	"errors"
	"slices"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// sudo's manual gives one exit status, 1, for a refused password and for a configuration,
// permission or syntax error alike, so the status cannot tell them apart: only sudo's own words
// for a refused password do, and they are English only under LC_ALL=C.
func TestCheckPasswordTellsARefusedPasswordFromAnotherRefusal(t *testing.T) {
	pw, err := execx.NewSecret("SUDO_PASSWORD", "right")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		stderr string
		wrong  bool
	}{
		{"retry line", "Sorry, try again.\n", true},
		{"attempts line", "sudo: 1 incorrect password attempt\n", true},
		{"not in the policy", "sudo: user is not in the sudoers file\n", false},
		{"policy error", "sudo: /etc/sudoers: syntax error\n", false},
		{"no words", "", false},
	} {
		f := &execx.Fake{}
		f.On([]string{"sudo", "-k", "-S", "-p", "", "-v"}, execx.Result{ExitCode: 1, Stderr: []byte(tc.stderr)})
		err := newSudo(f, true).CheckPassword(context.Background(), pw)
		if err == nil || errors.Is(err, ErrWrongPassword) != tc.wrong {
			t.Errorf("%s: got %v, want wrong password %v", tc.name, err, tc.wrong)
		}
		if env := f.Calls()[0].Env; !slices.Contains(env, "LC_ALL=C") {
			t.Errorf("%s: env %q, want LC_ALL=C so sudo's words are English", tc.name, env)
		}
	}
}

// A sudo a signal ended did not refuse the password: it did not answer, so the check is an error
// that is not a wrong password.
func TestCheckPasswordEndedByASignalIsNotAWrongPassword(t *testing.T) {
	f := &execx.Fake{}
	killed := &execx.ExitError{Name: "sudo", Code: -1, Signal: syscall.SIGKILL}
	f.OnError([]string{"sudo", "-k", "-S", "-p", "", "-v"}, killed)
	pw, err := execx.NewSecret("SUDO_PASSWORD", "right")
	if err != nil {
		t.Fatal(err)
	}
	err = newSudo(f, true).CheckPassword(context.Background(), pw)
	if err == nil || errors.Is(err, ErrWrongPassword) {
		t.Fatalf("a killed sudo is not a wrong password, got %v", err)
	}
	if exit, ok := errors.AsType[*execx.ExitError](err); !ok || exit.Signal != syscall.SIGKILL {
		t.Fatalf("the error must carry the signal that ended sudo, got %v", err)
	}
}
