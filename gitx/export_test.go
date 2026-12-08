package gitx

import "github.com/LongTermSupport/lts-agentic-go-kit/execx"

// NewTrusting is New with the trusted-remotes list read from file and the given own repositories.
func NewTrusting(r execx.Runner, file string, own ...string) *Git {
	return New(r, TrustedRemotes(file), OwnRepositories(own...))
}
