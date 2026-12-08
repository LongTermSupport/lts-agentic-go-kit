package gitx

import "github.com/LongTermSupport/lts-agentic-go-kit/execx"

// NewTrusting is New with the trusted-remotes list read from file instead of TrustedRemotesFile.
func NewTrusting(r execx.Runner, file string, own ...string) *Git {
	return &Git{runner: r, trustedFile: file, own: own}
}
