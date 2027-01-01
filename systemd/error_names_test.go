package systemd_test

import (
	"context"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/systemd"
)

func TestAFailedQueryNamesItsCommand(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"systemctl"}, execx.Result{ExitCode: 1, Stderr: []byte("Failed to connect to bus")})
	s := &systemd.Systemd{Runner: f}
	ctx := context.Background()
	_, active := s.UnitActive(ctx, "a.service")
	_, state := s.UnitState(ctx, "b.service")
	_, list := s.ListServices(ctx, "c*")
	for want, err := range map[string]error{
		"systemctl is-active a.service": active,
		"systemctl is-active b.service": state,
		"systemctl list-units c*":       list,
	} {
		if err == nil || !strings.HasPrefix(err.Error(), want+": ") {
			t.Errorf("got %v, want an error starting %q", err, want)
		}
	}
}
