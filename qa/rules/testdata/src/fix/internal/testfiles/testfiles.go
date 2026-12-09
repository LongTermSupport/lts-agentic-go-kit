// Package testfiles stands for a test-support package that hands out the test binary.
package testfiles

import "testing"

// Executable stands for the running test binary, open for reading.
func Executable(tb testing.TB) string {
	tb.Helper()
	return "self"
}
