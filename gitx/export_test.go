package gitx

import (
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// A scripted runner answers no version probe, so a Git made in these tests presumes the answer;
// a test of the probe itself calls ProbeVersion first.
func init() { presumePinnable = true }

// ProbeVersion makes every Git t goes on to make ask git its version.
func ProbeVersion(t *testing.T) {
	t.Helper()
	presumePinnable = false
	t.Cleanup(func() { presumePinnable = true })
}

// NewTrusting is New with the trusted-remotes list read from file and the given own repositories.
func NewTrusting(r execx.Runner, file string, own ...string) *Git {
	return New(r, TrustedRemotes(file), OwnRepositories(own...))
}
