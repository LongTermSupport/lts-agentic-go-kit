package ghlogin_test

import (
	"context"
	"strings"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/ghlogin"
)

// Only a gh that ran and refused holds no token; one that did not run says so.
func TestTokenTellsARefusalFromAGhThatDidNotRun(t *testing.T) {
	refused := &execx.Fake{}
	refused.On([]string{"gh"}, execx.Result{ExitCode: 1})
	for name, c := range map[string]struct {
		r    execx.Runner
		want string
	}{
		"refused": {refused, "gh holds no token for someone"},
		"not run": {&execx.Fake{}, "could not run gh for the token of someone"},
		"killed":  {killed{}, "could not run gh for the token of someone"},
	} {
		_, err := ghlogin.Token(context.Background(), c.r, "someone")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}

// killed is a runner whose program a signal ended.
type killed struct{}

func (killed) Run(context.Context, execx.Cmd) (execx.Result, error) {
	return execx.Result{}, &execx.ExitError{Signal: syscall.SIGKILL}
}
