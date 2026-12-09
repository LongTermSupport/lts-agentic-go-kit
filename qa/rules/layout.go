package rules

// Layout is what the rules take from the repository that runs them: facts about the machine's
// launchers that no rule can know. The driver of the repository supplies it from its own
// configuration, and a rule given none finds nothing of that kind.
type Layout struct {
	// ShellAliases are program names that exist only as shell aliases of installed launchers:
	// a lookup on PATH finds no such program, or another one of that name.
	ShellAliases []string
	// AliasAdvice says what to run in place of an alias, as the finding's last words.
	AliasAdvice string
}
