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

// git remote get-url ends with status 2 for a remote that does not exist; any other status is git
// refusing for another reason (a repository it will not read, a bad argument) and is not the
// answer "no origin".
func TestRemoteURLDecidesOnGitsStatusForAMissingRemote(t *testing.T) {
	for _, tc := range []struct {
		name    string
		res     execx.Result
		want    string
		wantErr bool
	}{
		{"missing remote", execx.Result{Stderr: []byte("error: No such remote 'origin'"), ExitCode: 2}, "", false},
		{"unreadable repository", gitFail("fatal: detected dubious ownership in repository at '/srv/proj'"), "", true},
		{"usage error", execx.Result{Stderr: []byte("usage: git remote get-url"), ExitCode: 129}, "", true},
		{"another status 1", execx.Result{Stderr: []byte("error: something else"), ExitCode: 1}, "", true},
	} {
		f := &execx.Fake{}
		f.On([]string{"git", "remote", "get-url", "origin"}, tc.res)
		got, err := gitx.New(f).RemoteURL(context.Background(), dir)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("%s: got %q, %v", tc.name, got, err)
		}
	}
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
