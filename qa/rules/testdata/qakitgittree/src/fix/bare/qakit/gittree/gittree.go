// Package gittree is the fixture of a git built with no configuration of its own.
package gittree

import (
	"fix/internal/githard"
	"fix/qakit/proc"
)

func dropped(key string) bool { return key == "GIT_DIR" }

func commands(dir string) []proc.Cmd {
	argv := []string{"git", "ls-files"}
	return []proc.Cmd{
		{Argv: argv, Dir: dir, Drop: dropped},                                    // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: []string{"A=1"}, Drop: githard.Dropped},      // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: githard.Env(nil, ""), Drop: githard.Dropped}, // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: githard.ReadOnlyEnv(), Drop: dropped},        // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: githard.ReadOnlyEnv(), Drop: githard.Dropped},
		{Argv: argv, Dir: dir, Env: githard.ReadOnlyEnv(), Drop: func(k string) bool { return dropped(k) || githard.Dropped(k) }},
	}
}

func changed(dir string) *proc.Cmd {
	c := proc.Cmd{Dir: dir, Env: githard.ReadOnlyEnv(), Drop: githard.Dropped}
	c.Env = nil  // want `without the module's git configuration`
	c.Drop = nil // want `without the module's git configuration`
	c.Dir = dir
	return new(proc.Cmd) // want `without the module's git configuration`
}
