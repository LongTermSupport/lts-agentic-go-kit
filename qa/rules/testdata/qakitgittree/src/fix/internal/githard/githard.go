// Package githard is the fixture's one git configuration.
package githard

// Env is the configuration as environment entries.
func Env() []string { return nil }

// Dropped is whether an inherited variable is removed.
func Dropped(string) bool { return false }
