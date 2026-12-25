// Package other is not the kit's execx or process package: it has types and a function with the
// same names, which the rule must not take for the kit's.
package other

import "errors"

// ExitError is a command that ran and exited non-zero.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string { return "exited" }

// Result is what a finished command produced.
type Result struct {
	Code int
}

// ExitedNonZero is whether err is an ExitError.
func ExitedNonZero(err error) bool {
	var exit *ExitError
	return errors.As(err, &exit)
}

// Run runs argv.
func Run(argv ...string) (Result, error) { return Result{}, nil }
