// Package execx is the fixture's runner package: it owns the exit status and is not judged.
package execx

import "errors"

// ExitError is a command that ran and exited non-zero, or was ended by a signal (Signal set, Code -1).
type ExitError struct {
	Code   int
	Signal int
	Stderr string
}

func (e *ExitError) Error() string { return "exit" }

// ExitedNonZero is true only for a program that ended itself with a non-zero status.
func ExitedNonZero(err error) bool {
	exit, ok := errors.AsType[*ExitError](err)
	return ok && exit.Signal == 0
}

// Combined sets the text of an exit error and answers nothing from it: the owner reads it freely.
func Combined(err error, out string) error {
	if exit, ok := errors.AsType[*ExitError](err); ok {
		exit.Stderr = out
	}
	return err
}
