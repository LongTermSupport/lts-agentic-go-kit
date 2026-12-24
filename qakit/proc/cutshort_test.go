package proc

import "testing"

// A caller takes CutShort before it believes Code. The texts are pinned whole: a consumer's
// tests match on them.
func TestCutShortSaysWhyARunIsNotTheCommandsOwnExit(t *testing.T) {
	for name, c := range map[string]struct {
		res  Result
		want string
	}{
		"its own exit":       {Result{Code: 3}, ""},
		"killed at deadline": {Result{TimedOut: true}, "was killed at its deadline"},
		"left a process":     {Result{Leftover: true}, "ended and left a process running or holding its output"},
		"both: deadline":     {Result{TimedOut: true, Leftover: true}, "was killed at its deadline"},
	} {
		err := c.res.CutShort()
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: err = %v, want nil", name, err)
		case c.want != "" && (err == nil || err.Error() != c.want):
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}
