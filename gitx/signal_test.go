package gitx_test

import (
	"context"
	"errors"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
)

// A git a signal ended did not refuse and did not answer: it is the error it is, never "no
// origin" and never "not a repository".
func killedGit() *execx.ExitError {
	return &execx.ExitError{Name: "git", Code: -1, Signal: syscall.SIGKILL, Stderr: "fatal: not a git repository"}
}

func TestRemoteURLEndedByASignalIsAnError(t *testing.T) {
	f := &execx.Fake{}
	f.OnError([]string{"git", "remote", "get-url", "origin"}, killedGit())
	got, err := gitx.New(f).RemoteURL(context.Background(), dir)
	if got != "" {
		t.Fatalf("got %q", got)
	}
	if exit, ok := errors.AsType[*execx.ExitError](err); !ok || exit.Signal != syscall.SIGKILL {
		t.Fatalf("a killed git must come back as the error it is, got %v", err)
	}
}

func TestProjectHereEndedByASignalIsAnErrorWhateverItPrinted(t *testing.T) {
	f := &execx.Fake{}
	f.OnError([]string{"git", "rev-parse", "--is-inside-work-tree"}, killedGit())
	got, err := gitx.New(f).ProjectHere(context.Background(), dir)
	if got {
		t.Fatal("a killed git said the directory is a project")
	}
	if exit, ok := errors.AsType[*execx.ExitError](err); !ok || exit.Signal != syscall.SIGKILL {
		t.Fatalf("a killed git must come back as the error it is, got %v", err)
	}
}
