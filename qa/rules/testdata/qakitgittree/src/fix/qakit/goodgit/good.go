// Package goodgit holds what the rule allows.
package goodgit

// run takes its program and then its arguments, as exec.Command does.
func run(name string, args ...string) {}

// tree stands for the Tree of qakit/gittree, whose Cmd builds the command.
type tree interface{ Cmd(args ...string) []string }

// Listing builds its command through a Tree.
func Listing(t tree) []string {
	return t.Cmd("ls-files", "-z")
}

// Compared reads the program, it does not build one.
func Compared(program string) bool {
	return program == "git"
}

// Other builds the argv of another program.
func Other() []string {
	return []string{"gofmt", "-l", "git"}
}

// Second hands git as an argument, not as the program.
func Second() {
	run("echo", "git")
}

// Variable's program is no constant, which the rule does not see.
func Variable(program string) []string {
	return []string{program, "status"}
}
