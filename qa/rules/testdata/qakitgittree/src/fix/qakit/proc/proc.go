// Package proc is the fixture's process seam.
package proc

// Cmd is one command.
type Cmd struct {
	Argv []string
	Dir  string
	Env  []string
	Drop func(key string) bool
}
