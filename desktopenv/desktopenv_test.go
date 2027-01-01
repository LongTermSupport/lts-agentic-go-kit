package desktopenv

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// probeLine is how Read asks: env in a transient service of the user manager, its output piped back.
const probeLine = "systemd-run --user --pipe --wait --quiet --collect -- printenv -0"

// sessionEnv is what a GNOME session's user manager hands a unit, with the variables systemd
// sets for the one unit.
var sessionEnv = []string{
	"HOME=/home/u", "XDG_RUNTIME_DIR=/run/user/1000", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus",
	"WAYLAND_DISPLAY=wayland-0", "DISPLAY=:0", "QT_IM_MODULE=ibus", "QT_IM_MODULES=wayland;ibus", "XMODIFIERS=@im=ibus",
	"XDG_SESSION_TYPE=wayland", "XDG_SESSION_DESKTOP=gnome", "DESKTOP_SESSION=gnome", "GDMSESSION=gnome",
	"A_VALUE=has\nnewline and = sign",
	"INVOCATION_ID=abc", "SYSTEMD_EXEC_PID=42", "MANAGERPID=7", "JOURNAL_STREAM=8:1", "MEMORY_PRESSURE_WATCH=/sys/x", "MEMORY_PRESSURE_WRITE=AAA",
}

func answer(env []string) execx.Result {
	return execx.Result{Stdout: []byte(strings.Join(env, "\x00") + "\x00")}
}

// D1 Read is the environment the user manager starts a unit with: the desktop session's input
// method and session variables in, the one unit's own variables out, values kept byte for byte.
func TestD1ReadIsTheUserManagersEnvironment(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"systemd-run"}, answer(sessionEnv))
	got, err := Read(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	if calls := f.Calls(); len(calls) != 1 || calls[0].Line() != probeLine {
		t.Fatalf("calls %v, want one %q", calls, probeLine)
	}
	wants := []string{
		"QT_IM_MODULE=ibus", "QT_IM_MODULES=wayland;ibus", "XMODIFIERS=@im=ibus", "XDG_SESSION_TYPE=wayland",
		"DESKTOP_SESSION=gnome", "GDMSESSION=gnome", "A_VALUE=has\nnewline and = sign",
	}
	for _, want := range wants {
		if !slices.Contains(got, want) {
			t.Errorf("%q lacks %q", got, want)
		}
	}
	for _, kv := range got {
		for _, unitOwn := range []string{"INVOCATION_ID=", "SYSTEMD_EXEC_PID=", "MANAGERPID=", "JOURNAL_STREAM=", "MEMORY_PRESSURE_"} {
			if strings.HasPrefix(kv, unitOwn) {
				t.Errorf("the probe unit's own %q was kept", kv)
			}
		}
	}
}

// D2 Read never answers with this process's environment: what it returns is only the probe's.
func TestD2ReadHoldsNothingOfTheCaller(t *testing.T) {
	t.Setenv("CLAUDE_CODE_MESSAGING_TOKEN", "secret-of-the-caller")
	f := &execx.Fake{}
	f.On([]string{"systemd-run"}, answer(sessionEnv))
	got, err := Read(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range got {
		if strings.Contains(kv, "secret-of-the-caller") {
			t.Fatalf("the caller's variable reached the answer: %q", kv)
		}
	}
}

// D3 A user manager with no graphical session, or one an agent's variables were imported into,
// is refused by name; so is an answer that is not an environment, and a probe that failed.
func TestD3ARefusedEnvironmentNamesWhy(t *testing.T) {
	without := func(name string) []string {
		return slices.DeleteFunc(slices.Clone(sessionEnv), func(kv string) bool { return strings.HasPrefix(kv, name+"=") })
	}
	for name, c := range map[string]struct {
		res  execx.Result
		want string
	}{
		"no bus":     {answer(without("DBUS_SESSION_BUS_ADDRESS")), "DBUS_SESSION_BUS_ADDRESS"},
		"no runtime": {answer(without("XDG_RUNTIME_DIR")), "XDG_RUNTIME_DIR"},
		"no display": {answer(slices.DeleteFunc(without("WAYLAND_DISPLAY"), func(kv string) bool {
			return strings.HasPrefix(kv, "DISPLAY=")
		})), "WAYLAND_DISPLAY or DISPLAY"},
		"agent token":    {answer(append(slices.Clone(sessionEnv), "CLAUDE_CODE_SESSION_ID=x")), "CLAUDE_CODE_SESSION_ID"},
		"bash function":  {answer(append(slices.Clone(sessionEnv), "BASH_FUNC_tok%%=() { :; }")), "BASH_FUNC_tok%%, an exported shell function"},
		"not a variable": {answer(append(slices.Clone(sessionEnv), "garbage")), "not NAME=value"},
		"probe failed":   {execx.Result{ExitCode: 1, Stderr: []byte("Failed to connect to bus")}, "Failed to connect to bus"},
	} {
		t.Run(name, func(t *testing.T) {
			f := &execx.Fake{}
			f.On([]string{"systemd-run"}, c.res)
			got, err := Read(context.Background(), f)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %q, %v; want an error naming %q", got, err, c.want)
			}
		})
	}
}

// A refusal names variables and never their values, and says how to remove an agent's variable.
func TestAnAgentVariablesValueIsNeverInTheRefusal(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"systemd-run"}, answer(append(slices.Clone(sessionEnv), "CLAUDE_CODE_TOKEN=the-value")))
	_, err := Read(context.Background(), f)
	if err == nil || !strings.Contains(err.Error(), "CLAUDE_CODE_TOKEN") || strings.Contains(err.Error(), "the-value") {
		t.Fatalf("got %v, want a refusal naming CLAUDE_CODE_TOKEN and not its value", err)
	}
	if want := "systemctl --user unset-environment CLAUDE_CODE_TOKEN"; !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want the remedy %q", err, want)
	}
}

// The remedy is a command to paste, so a name that is not shell-safe is quoted in it.
func TestTheRemedyQuotesTheVariableName(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"systemd-run"}, answer(append(slices.Clone(sessionEnv), "BASH_FUNC_x;y=() { :; }")))
	_, err := Read(context.Background(), f)
	if want := "unset-environment 'BASH_FUNC_x;y'"; err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want the remedy %q", err, want)
	}
}

// An entry that is not NAME=value is refused by its place in the answer, never by its text, which
// may be a secret; an empty answer and an empty name are refused too, each with its own cause.
func TestAMalformedAnswerIsRefusedWithoutEchoingIt(t *testing.T) {
	for name, c := range map[string]struct {
		res  execx.Result
		want string
	}{
		"no equals sign": {answer(append(slices.Clone(sessionEnv), "tokenvalue123")), "not NAME=value"},
		"empty name":     {answer(append(slices.Clone(sessionEnv), "=tokenvalue123")), "not NAME=value"},
		"empty answer":   {execx.Result{}, "is empty"},
	} {
		t.Run(name, func(t *testing.T) {
			f := &execx.Fake{}
			f.On([]string{"systemd-run"}, c.res)
			_, err := Read(context.Background(), f)
			if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "tokenvalue123") {
				t.Fatalf("got %v, want a refusal saying %q and not echoing the entry", err, c.want)
			}
		})
	}
}

// A probe that cannot run judged nothing: it is the runner's error, not a refusal.
func TestAProbeThatCannotRunIsNotARefusal(t *testing.T) {
	f := &execx.Fake{}
	f.On([]string{"systemd-run"}, execx.Result{ExitCode: 1, Stderr: []byte("Failed to connect to bus")})
	_, err := Read(context.Background(), f)
	if err == nil || errors.Is(err, ErrRefused) {
		t.Fatalf("got %v, want an error that is not ErrRefused", err)
	}
}
