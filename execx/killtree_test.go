package execx

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/LongTermSupport/lts-agentic-go-kit/testkit/procend"
)

// cancelAtLine is a writer that cancels its context when the command has written its first
// line, so no wall-clock timer races the line the test reads.
type cancelAtLine struct {
	cancel context.CancelFunc
	mu     sync.Mutex
	out    bytes.Buffer
}

func (w *cancelAtLine) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.out.Write(p)
	if bytes.IndexByte(w.out.Bytes(), '\n') >= 0 {
		w.cancel()
	}
	return n, err
}

func (w *cancelAtLine) written() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.out.String()
}

// waitEnded fails the test unless pid has ended as a whole within a few seconds.
func waitEnded(t *testing.T, pid int) {
	t.Helper()
	const polls = 500
	for range polls {
		ended, err := procend.Ended(pid)
		if err != nil {
			t.Fatal(err)
		}
		if ended {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("process %d outlived the kill", pid)
}

// A KillTree command that itself starts a command in a group or session of its own is not
// reached by a kill of the first group, and SIGKILL gives the command no chance to pass the kill
// on. The cancel ends the whole tree, nested groups and sessions included, and Run returns only
// once they are gone.
func TestKillTreeEndsACommandStartedInAGroupOrSessionOfItsOwn(t *testing.T) {
	for name, script := range map[string]string{
		// bash's set -m gives a background job a process group of its own. Each nested command
		// prints its own pid, so the cancel, which comes at the first line, cannot come before
		// it is in its group.
		"own group":   `set -m; sh -c 'echo $$; exec sleep 30' & sleep 30`,
		"own session": `setsid sh -c 'echo $$; exec sleep 30' & sleep 30`,
		// The nested command's own nested command, one level further down, in a third group.
		"grandchild in a third group": `set -m; sh -c 'set -m; sh -c "echo \$\$; exec sleep 30" & sleep 30' & sleep 30`,
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			w := &cancelAtLine{cancel: cancel}
			_, err := OS{}.Run(ctx, Cmd{Name: "bash", Args: []string{"-c", script}, Stdout: w, KillTree: true})
			var exit *ExitError
			if !errors.As(err, &exit) || exit.Signal == 0 {
				t.Fatalf("want the command ended by a signal, got %v", err)
			}
			pid, convErr := strconv.Atoi(strings.TrimSpace(w.written()))
			if convErr != nil {
				t.Fatalf("the nested command's pid was not printed: %q", w.written())
			}
			ended, endedErr := procend.Ended(pid)
			if endedErr != nil || !ended {
				t.Fatalf("the nested command %d outlived the cancel, or Run returned before it ended: %v", pid, endedErr)
			}
		})
	}
}

// A KillTree command that exits but leaves a child holding its output pipe is not a clean run:
// what the command did write is kept, the leftover is reported (Leftover) and the child is ended
// rather than left running. The same command without KillTree keeps its error.
func TestKillTreeKeepsTheOutputAndReportsAChildLeftHoldingThePipe(t *testing.T) {
	run := OS{Grace: 300 * time.Millisecond}
	res, err := run.Run(context.Background(), Cmd{Name: "sh", Args: []string{"-c", "echo before; sleep 30 & echo $!; exit 0"}, KillTree: true})
	if err != nil {
		t.Fatalf("a leftover child is a report, not a failure to run: %v", err)
	}
	if !res.Leftover || res.ExitCode != 0 {
		t.Fatalf("want Leftover with the command's own status 0: %+v", res)
	}
	lines := strings.Fields(string(res.Stdout))
	if len(lines) != 2 || lines[0] != "before" {
		t.Fatalf("the output was dropped or mangled: %q", res.Stdout)
	}
	pid, convErr := strconv.Atoi(lines[1])
	if convErr != nil {
		t.Fatalf("the child's pid was not printed: %q", res.Stdout)
	}
	waitEnded(t, pid)

	// The child ends by itself after two seconds, so the plain run leaves nothing behind.
	plain, plainErr := run.Run(context.Background(), Cmd{Name: "sh", Args: []string{"-c", "sleep 2 & exit 0"}})
	if plainErr == nil || plain.Leftover {
		t.Fatalf("without KillTree a leftover child is an error, not a report: %+v, %v", plain, plainErr)
	}
}

func TestKillTreeCleanRunIsNotLeftover(t *testing.T) {
	res, err := OS{}.Run(context.Background(), Cmd{Name: "sh", Args: []string{"-c", "echo ok"}, KillTree: true})
	if err != nil || res.Leftover || strings.TrimSpace(string(res.Stdout)) != "ok" {
		t.Fatalf("%+v, %v", res, err)
	}
}

// A command that exits non-zero with a child still holding its pipe is a leftover too: the
// child is killed, Leftover is set, and the exit status is still the command's error.
func TestKillTreeReportsALeftoverBesideANonZeroExit(t *testing.T) {
	res, err := OS{Grace: 300 * time.Millisecond}.Run(context.Background(),
		Cmd{Name: "sh", Args: []string{"-c", "sleep 30 & echo $!; exit 3"}, KillTree: true})
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != 3 {
		t.Fatalf("want the command's exit status 3, got %v", err)
	}
	if !res.Leftover || res.ExitCode != 3 {
		t.Fatalf("want Leftover with status 3: %+v", res)
	}
	pid, convErr := strconv.Atoi(strings.TrimSpace(string(res.Stdout)))
	if convErr != nil {
		t.Fatalf("the child's pid was not printed: %q", res.Stdout)
	}
	waitEnded(t, pid)
}

func TestKillTreeNonZeroExitWithNothingLeftIsNoLeftover(t *testing.T) {
	res, err := OS{}.Run(context.Background(), Cmd{Name: "sh", Args: []string{"-c", "exit 4"}, KillTree: true})
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != 4 || res.Leftover {
		t.Fatalf("%+v, %v", res, err)
	}
}

func TestKillTreeBesideWhatItCannotServeIsRefused(t *testing.T) {
	for name, c := range map[string]Cmd{
		"a new session":    {Name: "true", KillTree: true, NewSession: true},
		"a credential":     {Name: "true", KillTree: true, Credential: &syscall.Credential{}},
		"a user namespace": {Name: "true", KillTree: true, UserNamespace: true},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := (OS{}).Run(context.Background(), c); !errors.Is(err, ErrBadCmd) {
				t.Fatalf("want ErrBadCmd, got %v", err)
			}
		})
	}
}
