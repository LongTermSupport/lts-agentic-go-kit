// Package githard is the fixture's one git configuration.
package githard

// Env is a configuration as environment entries.
func Env(pairs [][2]string, protocols string) []string { return nil }

// ReadOnlyEnv is the gates' configuration.
func ReadOnlyEnv() []string { return nil }

// Dropped is whether an inherited variable is removed.
func Dropped(string) bool { return false }
