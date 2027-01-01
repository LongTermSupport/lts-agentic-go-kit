package rootpath_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/rootpath"
)

// A path filepath.Rel cannot relate to the root carries why.
func TestUnderKeepsWhyAPathIsOutside(t *testing.T) {
	eval := func(string) (string, error) { return "relative", nil }
	_, err := rootpath.Under(eval, "/root", "/given")
	if err == nil || errors.Unwrap(err) == nil || !strings.Contains(err.Error(), "outside the repository root") {
		t.Fatalf("got %v, want the refusal wrapping filepath.Rel's error", err)
	}
}
