package sudo_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/sudo"
	"github.com/LongTermSupport/lts-agentic-go-kit/term"
)

func TestAsRootSaysWhatWantedAPassword(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"sudo", "-n"}, execx.Result{Stderr: []byte("sudo: a password is required\n"), ExitCode: 1})
	_, err := (&sudo.Sudo{Runner: f, Term: &term.Term{Err: io.Discard}}).AsRoot(context.Background(), "lxc-ls")
	var exit *execx.ExitError
	if !errors.Is(err, sudo.ErrNeedsPassword) || !errors.As(err, &exit) || !strings.Contains(err.Error(), "lxc-ls") {
		t.Fatalf("got %v, want ErrNeedsPassword wrapping the exit, naming lxc-ls", err)
	}
}
