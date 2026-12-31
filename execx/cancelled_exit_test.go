package execx

import (
	"context"
	"errors"
	"testing"
)

// A child that the cancel ended did not answer, however it left: by a status of its own from a
// trap, or by the signal. The exit stays findable for a caller that reads its status.
func TestOSRunCancelledChildIsNotAProbesAnswer(t *testing.T) {
	for name, script := range map[string]string{
		"traps and exits 1":  `trap 'exit 1' TERM; echo ready; while :; do sleep 0.05; done`,
		"dies by the signal": `echo ready; while :; do sleep 0.05; done`,
	} {
		t.Run(name, func(t *testing.T) {
			got := runThenCancel(t, OS{}, script)
			if !errors.Is(got.err, context.Canceled) {
				t.Fatalf("want context.Canceled, got %v", got.err)
			}
			if ExitedNonZero(got.err) {
				t.Fatalf("a cancelled run reads as the command's own answer: %v", got.err)
			}
			if exit, ok := errors.AsType[*ExitError](got.err); !ok || exit == nil {
				t.Fatalf("the exit is not findable: %v", got.err)
			}
		})
	}
}
