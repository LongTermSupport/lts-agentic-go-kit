package gitx

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrUnpinnableHooks is a git that runs hooks a checkout's config names and has no setting that
// stops them; errors.Is matches every such refusal.
var ErrUnpinnableHooks = errors.New("this git cannot be kept from running a checkout's config hooks")

// unpinnableHooks is the one release line with config hooks (hook.<name>.command) and no
// hook.<event>.enabled: 2.54.
const unpinnableHooks = "2.54."

// versionPrefix starts the line git version prints.
const versionPrefix = "git version "

// presumePinnable spares this package's tests with a scripted runner the version probe; only
// its tests set it.
var presumePinnable bool

// hooksPinnable is nil when the git this Git runs is not of the unpinnableHooks line. Only that
// verdict is remembered: a refusal is asked again, so an upgrade takes effect.
func (g *Git) hooksPinnable(ctx context.Context) error {
	if g.pinnable.Load() {
		return nil
	}
	res, err := g.runCmd(ctx, command(nowhere, untrusted, "version"))
	if err != nil {
		return err
	}
	line := strings.TrimSpace(string(res.Stdout))
	version, ok := strings.CutPrefix(line, versionPrefix)
	if !ok {
		return fmt.Errorf("%w: git version printed %q, which names no version", ErrUnpinnableHooks, line)
	}
	if strings.HasPrefix(version, unpinnableHooks) {
		return fmt.Errorf("%w: git %s runs them and hook.<event>.enabled, which stops them, is from git 2.55; upgrade git to 2.55 or later",
			ErrUnpinnableHooks, version)
	}
	g.pinnable.Store(true)
	return nil
}
