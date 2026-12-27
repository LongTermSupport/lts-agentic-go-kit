package goodanswer

import (
	"errors"

	"fix/internal/execx"
)

// detached is a status the program documents.
const detached = 1

// helper asks the one reader, which says yes only for a program that ended itself.
func helper(err error) bool {
	return execx.ExitedNonZero(err)
}

// helperAndText reads the status for its text and rules a signal out with the helper.
func helperAndText(err error) string {
	if exit, ok := errors.AsType[*execx.ExitError](err); ok && execx.ExitedNonZero(err) {
		return exit.Stderr
	}
	return ""
}

// signalRead rules a signal out by reading the field.
func signalRead(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && exit.Signal == 0
}

// codeIs compares the code for equality with a status the program documents.
func codeIs(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && exit.Code == 1
}

// codeIsNamed does the same with a named constant, written the other way round.
func codeIsNamed(err error) bool {
	var exit *execx.ExitError
	return errors.As(err, &exit) && detached == exit.Code
}

// aboveZero compares the code for being above zero: a signal's -1 is not.
func aboveZero(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && exit.Code > 0
}

// atLeastZero compares the code for being at least zero: a signal's -1 is not.
func atLeastZero(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && exit.Code >= 0
}

// aboveMinusOne compares the code for being above -1: a signal's -1 is not.
func aboveMinusOne(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && exit.Code > -1
}

// zeroAtMost is atLeastZero written the other way round.
func zeroAtMost(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && 0 <= exit.Code
}

// zeroBelow is aboveZero written the other way round.
func zeroBelow(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	return ok && 0 < exit.Code
}

// switchedOnCode switches on the code with documented statuses only and no default.
func switchedOnCode(err error) string {
	exit, ok := errors.AsType[*execx.ExitError](err)
	if !ok {
		return ""
	}
	switch exit.Code {
	case 1:
		return "refused"
	case 2:
		return "usage"
	}
	return ""
}

// switchedOnSignal switches on the signal field.
func switchedOnSignal(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	if !ok {
		return false
	}
	switch exit.Signal {
	case 0:
		return true
	}
	return false
}

// returnedSignal hands the signal on as the value it returns.
func returnedSignal(err error) (int, bool) {
	exit, ok := errors.AsType[*execx.ExitError](err)
	if !ok {
		return 0, false
	}
	return exit.Signal, true
}

// keptThenCompared copies the signal into a variable and decides on it.
func keptThenCompared(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err)
	sig := exit.Signal
	return ok && sig == 0
}

// result is a command's outcome that carries the signal as data.
type result struct{ Signal int }

// storedSignal stores the signal into a field of the result it returns.
func storedSignal(err error) (result, bool) {
	var res result
	exit, ok := errors.AsType[*execx.ExitError](err)
	if !ok {
		return res, false
	}
	res.Signal = exit.Signal
	return res, true
}

// negated asks the reader in a negated condition and returns the error otherwise.
func negated(err error) error {
	if _, ok := errors.AsType[*execx.ExitError](err); ok && !execx.ExitedNonZero(err) {
		return err
	}
	return nil
}

// noRead never reads the status: an error is passed on.
func noRead(err error) error {
	if err != nil {
		return errors.Join(errors.New("it failed"), err)
	}
	return nil
}
