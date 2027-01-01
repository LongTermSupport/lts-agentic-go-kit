package gitx

import (
	"context"

	"github.com/LongTermSupport/lts-agentic-go-kit/internal/githard"
)

// ErrUnpinnableHooks is a git that runs hooks a checkout's config names and has no setting that
// stops them; errors.Is matches every such refusal.
var ErrUnpinnableHooks = githard.ErrUnpinnableHooks

// presumePinnable spares this package's tests with a scripted runner the version probe; only
// its tests set it.
var presumePinnable bool

// hooksPinnable is nil when githard.CheckVersion allows the git this Git runs. Only that verdict
// is remembered: a refusal is asked again, so an upgrade takes effect.
func (g *Git) hooksPinnable(ctx context.Context) error {
	if g.pinnable.Load() {
		return nil
	}
	res, err := g.runCmd(ctx, command(nowhere, untrusted, "version"))
	if err != nil {
		return err
	}
	if err := githard.CheckVersion(string(res.Stdout)); err != nil {
		return err
	}
	g.pinnable.Store(true)
	return nil
}
