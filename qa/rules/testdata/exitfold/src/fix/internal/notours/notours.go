// Package notours has the fold shape, but over a package that is not the kit's process packages
// and only has types of the same names: no finding is wanted, so a return to matching a type by
// its name is seen.
package notours

import (
	"fix/other"
)

func say(string) {}

// Probe reads every non-zero exit as "not installed" with a look-alike exit test.
func Probe() {
	_, err := other.Run("x")
	if other.ExitedNonZero(err) {
		say("x not installed, skipping")
		return
	}
}

// Code reads the code of a look-alike result as the negative answer.
func Code() (bool, error) {
	res, err := other.Run("x")
	if err != nil {
		return false, err
	}
	if res.Code != 0 {
		return false, nil
	}
	return true, nil
}
