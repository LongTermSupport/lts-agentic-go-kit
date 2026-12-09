// Package nolimits declares no limits that share a value: the rule has nothing to judge, so a
// call naming a due is not flagged.
package nolimits

import (
	"testing"
	"time"

	"fix/internal/fakeclock"
)

func TestNamesAThirtySecondDue(t *testing.T) {
	clk := &fakeclock.Fake{}
	_ = clk.AwaitDue(t.Context(), 30*time.Second)
}
