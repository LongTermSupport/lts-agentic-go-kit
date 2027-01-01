// Package desktopenv is the environment a desktop application is started with when a tool
// starts one for the person at the desktop.
//
// A process that starts an application hands it its own environment, and a user scope
// (systemd-run --user --scope) is forked by systemd-run, so it does too: an application started
// by a deploy or an agent gets the agent's session variables and exported shell functions, and
// none of the desktop session's input-method or XDG_SESSION_* variables. The desktop session
// imports its variables into the user's systemd manager, which starts the session's own services
// with them, so that environment is the one to start an application with, and nothing of the
// caller's.
//
//	D1 Read is the environment the user manager gives a transient service (printenv -0 run by
//	   systemd-run --user --pipe), read byte for byte, without the variables systemd sets for
//	   that one unit (INVOCATION_ID, SYSTEMD_EXEC_PID, MANAGERPID, JOURNAL_STREAM,
//	   MEMORY_PRESSURE_*).
//	D2 It holds nothing of the caller's environment: the caller hands it to a command with
//	   execx.Cmd.CleanEnv set.
//	D3 It is refused (errors.Is ErrRefused), naming why, when the answer is empty, when an entry
//	   is not NAME=value, when the manager holds no graphical session (DBUS_SESSION_BUS_ADDRESS,
//	   XDG_RUNTIME_DIR, and WAYLAND_DISPLAY or DISPLAY), or when it holds an agent's variable
//	   (CLAUDE_CODE_*) or an exported shell function (BASH_FUNC_*), which someone imported into
//	   it; a refusal names variables, never values. A probe that cannot run is not a refusal,
//	   nothing was judged: Read returns the runner's own error.
//
// Read needs the caller to reach the user manager itself (systemd-run --user wants the caller's
// XDG_RUNTIME_DIR and session bus), so it fails from cron or any stripped environment. The slice
// it returns holds every value of the manager, secrets included: callers must not log it.
package desktopenv

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/shellword"
)

// unitOwn are the variables systemd sets for the one transient unit that read the environment.
var unitOwn = []string{"INVOCATION_ID", "SYSTEMD_EXEC_PID", "MANAGERPID", "JOURNAL_STREAM", "MEMORY_PRESSURE_WATCH", "MEMORY_PRESSURE_WRITE"}

// agentPrefixes are the names that must never reach a desktop application: an agent's session
// variables, and exported shell functions (BASH_FUNC_), a hazard in any manager environment.
var agentPrefixes = []string{"CLAUDE_CODE_", "BASH_FUNC_"}

// cameFrom is what a refused name of prefix p is, as the refusal says it: only the agent's
// session variables tell who set them.
func cameFrom(p string) string {
	if p == "BASH_FUNC_" {
		return "an exported shell function, imported into it from a shell"
	}
	return "imported into it from an agent's shell"
}

// ErrRefused is an environment Read will not hand an application.
var ErrRefused = errors.New("the user manager's environment cannot start a desktop application")

// Read is the user manager's environment (D1-D3).
func Read(ctx context.Context, r execx.Runner) ([]string, error) {
	res, err := r.Run(ctx, execx.Cmd{Name: "systemd-run", Args: []string{
		"--user", "--pipe", "--wait", "--quiet", "--collect", "--", "printenv", "-0",
	}})
	if err != nil {
		return nil, fmt.Errorf("reading the user manager's environment (systemd-run --user -- printenv): %w", err)
	}
	if len(res.Stdout) == 0 {
		return nil, fmt.Errorf("%w: its answer is empty", ErrRefused)
	}
	var env []string
	names := map[string]bool{}
	for i, kv := range strings.Split(strings.TrimSuffix(string(res.Stdout), "\x00"), "\x00") {
		name, _, ok := strings.Cut(kv, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("%w: entry %d of its answer is not NAME=value", ErrRefused, i+1)
		}
		for _, p := range agentPrefixes {
			if strings.HasPrefix(name, p) {
				return nil, fmt.Errorf("%w: it holds %s, %s; remove it with: systemctl --user unset-environment %s",
					ErrRefused, name, cameFrom(p), shellword.Quote(name))
			}
		}
		if slices.Contains(unitOwn, name) {
			continue
		}
		names[name] = true
		env = append(env, kv)
	}
	var missing []string
	for _, need := range []string{"DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR"} {
		if !names[need] {
			missing = append(missing, need)
		}
	}
	if !names["WAYLAND_DISPLAY"] && !names["DISPLAY"] {
		missing = append(missing, "WAYLAND_DISPLAY or DISPLAY")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("%w: it holds no graphical session (no %s); log in to the desktop and run again",
			ErrRefused, strings.Join(missing, ", no "))
	}
	return env, nil
}
