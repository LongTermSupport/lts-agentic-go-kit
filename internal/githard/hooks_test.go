package githard_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/internal/githard"
)

// events is every hook githooks(5) names.
var events = strings.Fields(`applypatch-msg pre-applypatch post-applypatch pre-commit pre-merge-commit
	prepare-commit-msg commit-msg post-commit pre-rebase post-checkout post-merge pre-push pre-receive
	update proc-receive post-receive post-update reference-transaction receive-report push-to-checkout
	pre-auto-gc post-rewrite sendemail-validate fsmonitor-watchman p4-changelist p4-prepare-changelist
	p4-post-changelist p4-pre-submit post-index-change`)

func TestEveryHookEventIsSwitchedOff(t *testing.T) {
	pairs := githard.Pairs()
	for _, event := range events {
		if !slices.Contains(pairs, [2]string{"hook." + event + ".enabled", "false"}) {
			t.Errorf("%s is not switched off", event)
		}
	}
}

// The switch is a command-scope value, which a checkout's own cannot outrank.
func TestACheckoutCannotSwitchAnEventOn(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	git := func(env []string, args ...string) string {
		res, err := (execx.OS{}).Run(context.Background(), execx.Cmd{Name: "git", Args: args, Dir: dir, Env: env})
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(res.Stdout))
	}
	git(nil, "init", "-q")
	git(nil, "config", "hook.pre-commit.enabled", "true")
	if got := git(githard.Env(githard.Pairs(), ""), "config", "--get", "hook.pre-commit.enabled"); got != "false" {
		t.Fatalf("hook.pre-commit.enabled = %q", got)
	}
}
