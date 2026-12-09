package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// A board called every member that was not parked "active", which read as running: the word came
// from a park state, not from the member's status.
func TestLivenessWord(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), LivenessWord,
		"fix/internal/badlive", "fix/internal/systemd", "fix/qa/rules")
}
