package sudo

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

func TestReadyWithoutSudoSaysItIsNotInstalledAndAsksNothing(t *testing.T) {
	f := &execx.Fake{}
	f.OnError([]string{"sudo"}, &execx.NotInstalledError{Name: "sudo"})
	s := newSudo(f, true)
	err := s.Ready(context.Background(), "Backing up.")
	if !errors.Is(err, ErrNotReady) || !execx.IsNotInstalled(err) {
		t.Fatalf("got %v", err)
	}
	if want := " Backing up. That needs sudo, and sudo is not installed.\n"; !strings.HasSuffix(said(s), want) || strings.Contains(said(s), "password") {
		t.Errorf("said %q", said(s))
	}
	if len(f.Calls()) != 1 {
		t.Errorf("ran %d commands", len(f.Calls()))
	}
	if err := s.Forget(context.Background()); err != nil || strings.Contains(said(s), "password") {
		t.Errorf("Forget after it: %v", err)
	}
}
