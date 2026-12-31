package execx_test

import (
	"context"
	"strings"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// A Fake that accepts a command OS refuses lets a test pass for a command production never
// starts, so every method of the two is asked the same commands and must refuse the same ones.
func TestFakeRefusesWhatOSRefuses(t *testing.T) {
	secret, err := execx.NewSecret("TOKEN", "made-up-value")
	if err != nil {
		t.Fatal(err)
	}
	const name = "/nonexistent/program"
	cases := map[string]execx.Cmd{
		"secret in argv":          {Name: name, Args: []string{"made-up-value"}, Secrets: []execx.Secret{secret}},
		"fed secret in argv":      {Name: name, Args: []string{"made-up-value"}, Feed: &execx.Feed{Secret: secret}},
		"clean env and unset":     {Name: name, CleanEnv: true, Unset: []string{"A"}},
		"keeps groups":            {Name: name, Credential: &syscall.Credential{NoSetGroups: true}},
		"tree kill and session":   {Name: name, KillTree: true, NewSession: true},
		"feed":                    {Name: name, Feed: &execx.Feed{Secret: secret}},
		"feed and stdin":          {Name: name, Feed: &execx.Feed{Secret: secret}, Stdin: strings.NewReader("")},
		"credential":              {Name: name, Credential: &syscall.Credential{}},
		"user namespace":          {Name: name, UserNamespace: true},
		"credential and userns":   {Name: name, Credential: &syscall.Credential{}, UserNamespace: true},
		"tree kill and namespace": {Name: name, KillTree: true, UserNamespace: true},
	}
	fake := func() *execx.Fake {
		f := &execx.Fake{}
		f.On([]string{name}, execx.Result{})
		f.OnStart([]string{name}, func(execx.Cmd) (execx.Started, error) { return nil, execx.ErrUnexpected })
		return f
	}
	methods := map[string]struct{ os, fake func(execx.Cmd) error }{
		"Run": {
			os: func(c execx.Cmd) error { _, err := execx.OS{}.Run(context.Background(), c); return err },
			fake: func(c execx.Cmd) error {
				_, err := fake().Run(context.Background(), c)
				return err
			},
		},
		"Exec": {
			os:   func(c execx.Cmd) error { return execx.OS{}.Exec(c) },
			fake: func(c execx.Cmd) error { return fake().Exec(c) },
		},
		"Foreground": {
			os:   func(c execx.Cmd) error { _, err := execx.OS{}.Foreground(c); return err },
			fake: func(c execx.Cmd) error { _, err := fake().Foreground(c); return err },
		},
		"Start": {
			os:   func(c execx.Cmd) error { _, err := execx.OS{}.Start(c); return err },
			fake: func(c execx.Cmd) error { _, err := fake().Start(c); return err },
		},
	}
	for method, m := range methods {
		for label, c := range cases {
			t.Run(method+"/"+label, func(t *testing.T) {
				osErr := m.os(c)
				if osErr == nil {
					return // this method honours the command
				}
				// The program does not exist: a failure to start it is not a refusal.
				if execx.IsNotInstalled(osErr) || strings.Contains(osErr.Error(), "no such file") ||
					strings.Contains(osErr.Error(), "not permitted") {
					return
				}
				fakeErr := m.fake(c)
				if fakeErr == nil || fakeErr.Error() != osErr.Error() {
					t.Fatalf("OS refuses with %q, the Fake answers %v", osErr, fakeErr)
				}
			})
		}
	}
}
