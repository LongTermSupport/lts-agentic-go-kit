package gitx_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/gitx"
)

func TestSSHCommandIsTheConfiguredValue(t *testing.T) {
	f := &execx.Fake{}
	f.On(configList, listing([3]string{"global", "core.sshcommand", "ssh -i k -F /dev/null"}))
	got, set, err := gitx.New(f).SSHCommand(context.Background(), dir)
	if err != nil || !set || got != "ssh -i k -F /dev/null" {
		t.Fatalf("got %q, %v, %v", got, set, err)
	}
	if f.Calls()[0].Dir != dir {
		t.Fatalf("dir %q", f.Calls()[0].Dir)
	}
}

func TestFetchUnattendedHasNoWayToAsk(t *testing.T) {
	f := probed()
	argv := []string{"git", "-c", "core.askPass=", "fetch", "--quiet"}
	f.On(argv, execx.Result{})
	if err := gitx.New(f).FetchUnattended(context.Background(), dir, "ssh -o BatchMode=yes"); err != nil {
		t.Fatal(err)
	}
	c := last(f)
	if c.Dir != dir || c.Stdin != nil {
		t.Fatalf("dir %q stdin %v", c.Dir, c.Stdin)
	}
	if ssh := hardenedPairs(t, c)["core.sshCommand"]; !strings.HasSuffix(ssh, "exec ssh -o BatchMode=yes") {
		t.Errorf("core.sshCommand %q does not end in the caller's ssh", ssh)
	}
	for _, kv := range []string{"GIT_TERMINAL_PROMPT=0", "SSH_ASKPASS_REQUIRE=never"} {
		if !slices.Contains(c.Env, kv) {
			t.Errorf("env %q lacks %s", c.Env, kv)
		}
	}
	for _, name := range []string{"GIT_ASKPASS", "SSH_ASKPASS"} {
		if !slices.Contains(c.Unset, name) {
			t.Errorf("%s not unset: %v", name, c.Unset)
		}
	}
	f = probed()
	f.On(argv, gitFail("Permission denied (publickey)."))
	if err := gitx.New(f).FetchUnattended(context.Background(), dir, "ssh"); err == nil {
		t.Fatal("a failed fetch was not an error")
	}
}

// An empty command leaves the gate ending in a bare exec, which would run git's own arguments.
func TestFetchUnattendedRefusesAnEmptySSHCommand(t *testing.T) {
	f := probed()
	err := gitx.New(f).FetchUnattended(context.Background(), dir, "")
	if err == nil || !strings.Contains(err.Error(), "no ssh command") {
		t.Fatalf("got %v, want a refusal of the empty ssh command", err)
	}
	if calls := f.Calls(); len(calls) != 0 {
		t.Fatalf("commands ran before the refusal: %v", calls)
	}
}
