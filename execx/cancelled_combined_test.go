package execx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// Combined attaches the output to the exit after Run has returned; the error's text must show
// it for a cancelled run too.
func TestCombinedShowsTheOutputOfACancelledRunInItsError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := &Fake{}
	f.OnFunc([]string{"tool"}, func(c Cmd) (Result, error) {
		if _, err := c.Stdout.Write([]byte("why it failed")); err != nil {
			return Result{}, err
		}
		return Result{ExitCode: 1}, cancelled(ctx, "tool", &ExitError{Name: "tool", Code: 1})
	})
	_, err := Combined(ctx, f, Cmd{Name: "tool"})
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "why it failed") {
		t.Fatalf("got %v", err)
	}
}
