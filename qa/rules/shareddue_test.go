package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// A package that declares no limits sharing a value has no shared due to name.
func TestSharedDue(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), SharedDue, "fix/internal/nolimits")
}

// Any package's limits that share a value are a shared due: a test naming that due by AwaitDue or
// Armed is flagged, in the package's own and its external tests, however the value is spelt; a
// due one limit alone has, a test's own constant and a timer named by its arming function are not.
func TestSharedDueAcrossLimits(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), SharedDue, "fix/internal/sharedlimits")
}
