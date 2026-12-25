package badanswer

import (
	"errors"

	"fix/internal/execx"
)

// anyExit takes every exit as the answer no: a command a signal ended reads as no too.
func anyExit(err error) (bool, error) {
	if exitErr, ok := errors.AsType[*execx.ExitError](err); !ok || exitErr == nil { // want "reads a command's exit status as an answer"
		return false, err
	}
	return err == nil, nil
}

// viaAs is the same through errors.As and a variable.
func viaAs(err error) bool {
	var exit *execx.ExitError
	return errors.As(err, &exit) // want "reads a command's exit status as an answer"
}

// asserted is the same through a type assertion.
func asserted(err error) bool {
	_, ok := err.(*execx.ExitError) // want "reads a command's exit status as an answer"
	return ok
}

// notZero compares the code with zero only: a signal's -1 is not zero either.
func notZero(err error) bool {
	if exit, ok := errors.AsType[*execx.ExitError](err); ok && exit.Code != 0 { // want "reads a command's exit status as an answer"
		return true
	}
	return false
}

// textOnly decides on what the command printed.
func textOnly(err error) bool {
	if exit, ok := errors.AsType[*execx.ExitError](err); ok { // want "reads a command's exit status as an answer"
		return exit.Stderr == "not a repository"
	}
	return false
}
