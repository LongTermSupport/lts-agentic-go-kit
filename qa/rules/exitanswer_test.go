package rules

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// A command a signal ended did not answer: its exit status is -1 with the signal set, and a reader
// that takes any exit error as the answer says "no" for "could not say" (a killed systemctl read as
// not active, a killed sudo read as a wrong password). The fixtures are the defect in each way a
// function can read the status (errors.AsType, errors.As, a type assertion, the code only compared
// with zero, the text only), the forms that rule a signal out (execx.ExitedNonZero, the Signal field,
// the code compared for equality with a constant), a test file, and the package that owns the
// status, which is not judged.
func TestExitAnswer(t *testing.T) {
	root := filepath.Join(analysistest.TestData(), "exitanswer")
	analysistest.Run(t, root, ExitAnswer, "fix/internal/badanswer", "fix/internal/goodanswer", "fix/internal/execx")
}
