// Package badgit builds git commands where the rule refuses them.
package badgit

const program = "git"

// cmd is a command a runner takes: its argv.
type cmd struct{ Argv []string }

// run takes its program and then its arguments, as exec.Command does.
func run(name string, args ...string) {}

// Listing is the argv of git ls-files built in the package.
func Listing() cmd {
	return cmd{Argv: []string{"git", "ls-files", "-z"}} // want `git command built outside qakit/gittree`
}

// Named spells git through a constant.
func Named() []string {
	return []string{program, "rev-parse", "HEAD"} // want `git command built outside qakit/gittree`
}

// Appended builds the head of an argv and appends the flags.
func Appended(flags ...string) []string {
	return append([]string{"git", "ls-files"}, flags...) // want `git command built outside qakit/gittree`
}

// Started hands git to a runner that takes the program first.
func Started() {
	run("git", "status") // want `git command built outside qakit/gittree`
}
