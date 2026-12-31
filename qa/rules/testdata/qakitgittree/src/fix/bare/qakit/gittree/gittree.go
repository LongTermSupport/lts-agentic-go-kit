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
		{Argv: argv, Dir: dir, Drop: dropped},                               // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: []string{"A=1"}, Drop: githard.Dropped}, // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: githard.Env(), Drop: dropped},           // want `without the module's git configuration`
		{Argv: argv, Dir: dir, Env: githard.Env(), Drop: func(k string) bool { return dropped(k) || githard.Dropped(k) }},
		{Argv: argv, Dir: dir, Env: githard.Env(), Drop: githard.Dropped},
	}
}
