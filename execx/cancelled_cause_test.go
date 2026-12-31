package execx

import (
	"context"
	"errors"
	"testing"
)

// A cancel cause that holds another command's exit (errgroup cancels its siblings with the
// first failure) must not stand in for this child's exit.
func TestCancelledExitIsTheChildsOwnWhenTheCauseHoldsAnExit(t *testing.T) {
	cause := &ExitError{Name: "first", Code: 7}
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(cause)
	f := &Fake{}
	f.OnFunc([]string{"tool"}, func(c Cmd) (Result, error) {
		if _, err := c.Stdout.Write([]byte("its own output")); err != nil {
			return Result{}, err
		}
		return Result{ExitCode: 1}, cancelled(ctx, "tool", &ExitError{Name: "tool", Code: 1})
	})
	_, err := Combined(ctx, f, Cmd{Name: "tool"})
	exit, ok := errors.AsType[*ExitError](err)
	if !ok || exit.Name != "tool" || exit.Code != 1 {
		t.Fatalf("the exit found is not the child's: %v", err)
	}
	if cause.Stderr != "" {
		t.Fatalf("the cause's exit was written to: %q", cause.Stderr)
	}
	if !errors.Is(err, context.Canceled) || !errors.Is(err, cause) {
		t.Fatalf("the context error or the cause is lost: %v", err)
	}
}
