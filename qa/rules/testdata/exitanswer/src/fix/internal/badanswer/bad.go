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

// dropped asks the reader and throws the answer away.
func dropped(err error) bool {
	_ = execx.ExitedNonZero(err)
	_, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok
}

// notReaching asks the reader and never uses the answer.
func notReaching(err error) bool {
	asked := execx.ExitedNonZero(err)
	_ = asked
	_, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok
}

// otherError asks the reader of a different error than the one it read.
func otherError(err, other error) bool {
	if !execx.ExitedNonZero(other) {
		return false
	}
	_, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok
}

// printedSignal only prints the signal and answers on any exit.
func printedSignal(err error, log func(...any)) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	if ok {
		log("ended", exit.Signal)
	}
	return ok
}

// zeroEqual compares the code with zero, which a command that ended itself never has.
func zeroEqual(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && exit.Code == 0
}

// zeroSwitch switches on the code with a case of zero.
func zeroSwitch(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	if !ok {
		return false
	}
	switch exit.Code {
	case 0:
		return true
	}
	return false
}

// keptInVariable keeps the signal in a variable that is only printed.
func keptInVariable(err error, log func(...any)) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	sig := exit.Signal
	log(sig)
	return ok
}

// switched reads the status in a type switch case.
func switched(err error) bool {
	switch err.(type) {
	case *execx.ExitError: // want "reads a command's exit status as an answer"
		return true
	}
	return false
}

// lessThan compares the code for being below a constant: a signal's -1 is below every one.
func lessThan(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && exit.Code < 5
}

// atLeastMinusOne compares the code for being at least -1, which a signal's -1 is.
func atLeastMinusOne(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && exit.Code >= -1
}

// aboveMinusTwo compares the code for being above -2, which a signal's -1 is.
func aboveMinusTwo(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && exit.Code > -2
}

// atMostFive compares the code for being at most a constant: a signal's -1 is below it.
func atMostFive(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && exit.Code <= 5
}

// minusOneAtMost is atLeastMinusOne written the other way round.
func minusOneAtMost(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && -1 <= exit.Code
}

// fiveAbove is lessThan written the other way round.
func fiveAbove(err error) bool {
	exit, ok := errors.AsType[*execx.ExitError](err) // want "reads a command's exit status as an answer"
	return ok && 5 > exit.Code
}

// textOnly decides on what the command printed.
func textOnly(err error) bool {
	if exit, ok := errors.AsType[*execx.ExitError](err); ok { // want "reads a command's exit status as an answer"
		return exit.Stderr == "not a repository"
	}
	return false
}
