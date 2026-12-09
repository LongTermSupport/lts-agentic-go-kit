// Package badcmd names programs it does not own.
package badcmd

import (
	"os/exec"

	"fix/internal/execx"
)

const tmuxBin = "tmux"

func keyed() execx.Cmd {
	return execx.Cmd{Name: "sudo", Args: []string{"true"}} // want `"sudo" is owned by sudo`
}

func viaConst() execx.Cmd {
	return execx.Cmd{Name: tmuxBin, Args: []string{"has-session", "-t", "=alpha"}}
}

func unkeyed() execx.Cmd {
	return execx.Cmd{"git", nil} // want `"git" is owned by gitx`
}

func assigned() execx.Cmd {
	var c execx.Cmd
	c.Name = "systemctl" // want `"systemctl" is owned by systemd`
	return c
}

func picker() execx.Cmd {
	return execx.Cmd{Name: "fzf"} // want `"fzf" is owned by ui`
}

func prompt() execx.Cmd {
	return execx.Cmd{Name: "gum"} // want `"gum" is owned by ui`
}

// launchers runs launch and cc by name: both are only shell aliases, so a lookup on PATH finds no
// launch and finds the C compiler for cc. The installed launcher's path is the program.
func launchers() []execx.Cmd {
	return []execx.Cmd{
		{Name: "launch", Args: []string{"--flag", "alpha"}}, // want `"launch" is a shell alias`
		{Name: "cc", Args: []string{"--flag", "alpha"}},     // want `"cc" is a shell alias`
		{Name: "env", Args: []string{"A=1", "launch"}},      // want `"launch" is a shell alias`
		{Name: "/var/local/launcher/launch", Args: []string{"--flag", "alpha"}},
		{Name: "/var/local/tools/cc", Args: []string{"--flag", "alpha"}},
	}
}

func other() execx.Cmd {
	return execx.Cmd{Name: "wl-copy"}
}

// presence checks name the tool without running it.
func presence() error {
	_, err := exec.LookPath("gum")
	return err
}

// echoed is text that merely contains the name.
func echoed() string {
	return "sudo is needed"
}
