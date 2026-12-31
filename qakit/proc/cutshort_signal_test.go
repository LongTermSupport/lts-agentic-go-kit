package proc

import (
	"syscall"
	"testing"
)

// A command a signal ended did not answer, so its Code is not its own exit.
func TestCutShortNamesTheSignalThatEndedTheRun(t *testing.T) {
	for name, c := range map[string]struct {
		res  Result
		want string
	}{
		"signal":   {Result{Code: -1, Signal: syscall.SIGKILL}, "was killed by SIGKILL"},
		"deadline": {Result{Code: -1, Signal: syscall.SIGKILL, TimedOut: true}, "was killed at its deadline"},
	} {
		if err := c.res.CutShort(); err == nil || err.Error() != c.want {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}
