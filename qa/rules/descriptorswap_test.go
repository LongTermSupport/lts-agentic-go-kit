package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// A test that points descriptor 0, 1 or 2 at another file, closes it, or assigns over os.Stdin,
// os.Stdout or os.Stderr changes what the test runner also uses. The red fixture holds the helper
// that swapped the stdout descriptor in the tests of the command entry point, with its calls
// unchanged; beside it are the other ways to take a descriptor over (a duplication onto it
// through either package, a close of one the test did not open, the std files closed, assigned
// over, or assigned over through a pointer). The green fixture holds what a test may do: close a
// descriptor it opened or a pipe end it made, copy a descriptor, use the std files, and the
// duplication in a file that is not a test.
func TestDescriptorSwap(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), DescriptorSwap,
		"fix/internal/baddescriptor", "fix/internal/gooddescriptor")
}
