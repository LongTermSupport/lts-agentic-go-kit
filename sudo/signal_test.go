package sudo

import (
	"context"
	"errors"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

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
