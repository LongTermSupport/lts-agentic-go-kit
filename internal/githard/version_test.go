package githard_test

import (
	"errors"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/internal/githard"
)

func TestCheckVersionRefusesTheUnpinnableLineAndNoVersion(t *testing.T) {
	for _, printed := range []string{"git version 2.54.0\n", "git version 2.54.2 (Apple Git-1)", "git version junk", "hub version 2.55.0", ""} {
		if err := githard.CheckVersion(printed); !errors.Is(err, githard.ErrUnpinnableHooks) {
			t.Errorf("%q: %v", printed, err)
		}
	}
	for _, printed := range []string{"git version 2.47.3\n", "git version 2.55.0", "git version 2.56.1.windows.1"} {
		if err := githard.CheckVersion(printed); err != nil {
			t.Errorf("%q: %v", printed, err)
		}
	}
}
