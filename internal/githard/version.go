package githard

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrUnpinnableHooks is a git that runs hooks a checkout's config names and has no setting that
// stops them; errors.Is matches every such refusal.
var ErrUnpinnableHooks = errors.New("this git cannot be kept from running a checkout's config hooks")

// unpinnableHooks is the one release line with config hooks (hook.<name>.command) and no
// hook.<event>.enabled: 2.54.
const unpinnableHooks = "2.54."

// versionLine is the start of what git version prints; its group is the version's release line.
var versionLine = regexp.MustCompile(`^git version ([0-9]+\.[0-9]+\.)`)

// CheckVersion is nil when printed, what git version printed, names a git whose config hooks the
// pins stop or that has none.
func CheckVersion(printed string) error {
	line := strings.TrimSpace(printed)
	version := versionLine.FindStringSubmatch(line)
	if version == nil {
		return fmt.Errorf("%w: git version printed %q, which names no version", ErrUnpinnableHooks, line)
	}
	if version[1] == unpinnableHooks {
		return fmt.Errorf("%w: %q runs them and hook.<event>.enabled, which stops them, is from git 2.55; upgrade git to 2.55 or later",
			ErrUnpinnableHooks, line)
	}
	return nil
}
