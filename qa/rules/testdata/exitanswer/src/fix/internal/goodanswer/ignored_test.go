package goodanswer

import (
	"errors"
	"testing"

	"fix/internal/execx"
)

// A test reads an exit status as it likes: tests are not judged.
func TestReadsAnyExit(t *testing.T) {
	if _, ok := errors.AsType[*execx.ExitError](errors.New("x")); ok {
		t.Fatal("not an exit")
	}
}
