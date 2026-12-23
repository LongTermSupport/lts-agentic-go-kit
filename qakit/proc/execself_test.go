package proc

import (
	"strings"
	"testing"
)

func TestExecSelfRefusesAnEmptyArgv(t *testing.T) {
	err := execSelf("/bin/true", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no argv") {
		t.Fatalf("want the empty argv named, got %v", err)
	}
}

// A program that cannot be replaced into is an error the caller can name; this process stays.
func TestExecSelfReturnsTheReasonItCouldNotExec(t *testing.T) {
	if err := execSelf("/nonexistent/qa-program", []string{"qa-program"}, nil); err == nil {
		t.Fatal("exec of a missing program returned no error")
	}
}
