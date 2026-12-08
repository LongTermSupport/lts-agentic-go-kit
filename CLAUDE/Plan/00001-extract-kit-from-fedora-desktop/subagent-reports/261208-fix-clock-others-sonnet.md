# Task 6.1 fixes: clock and the other packages

Not committed. gofmt -l prints nothing; go vet and go test -count=1 pass on
./clock/ ./stdinread/ ./reexec/ ./term/ ./sudo/ ./fsx/ ./duration/ ./shellword/ ./ttyecho/ ./ui/... ./testkit/...

## Per package

- clock: package doc and `Clock` interface docs rewritten in plain terms (boot time counting suspended time, monotonic time that stops, wall time in ms). `project_*` mentions dropped from fake.go; clock_test.go comments cleaned.
- testkit/unitsandbox: `ID` and `PIDNamespaceID` are defined as the rule's name; the rule text is in the package doc / PIDNamespaceID doc; no `CLAUDE/QA.md` reference.
- stdinread: `stdinread.System` removed; `withDefaults` uses `clock.System()`. The narrow `stdinread.Clock` interface (Hold only) is kept. No callers of `stdinread.System` exist anywhere in the module (grep over all .go files), so gitx, systemd, hostvars, execx and ghlogin do not use it. Python reader, issue, `internal/` and plan references dropped; `Options.Prog` example is now "mytool say"; test fixture "teamchat say" became "mytool say" (input and expectation together).
- reexec: env var renamed `REEXEC_HELPER_MODE` (const `helperEnv`; the test uses the const); package doc no longer names teamchat or SPEC-n3.
- term: package doc neutral; each exported exit code has its own doc saying what it means for a caller; `AsksHelp` and `PassThrough` docs no longer name consumer tools or rules; `FromChild` doc says "listed above".
- sudo, fsx, duration, ui (ui.go, picker.go, lines.go, actions.go, drain.go, esckey), ttyecho, testkit (testchild, testconn, leakcheck, procend): consumer names, plan and issue numbers, `project_*` rule names, `CLAUDE/*.md` and `internal/<pkg>` references removed from docs, comments and tests.
- Behaviour change, one: ui/picker.go's fzf-missing message was "fzf is not installed; playbooks/imports/play-claude-yolo.yml installs it." and is now "fzf is not installed" (error text named a consumer playbook; ui/picker_test.go expectation updated to match).

## Left on purpose

Test fixture strings an expectation depends on: "ccy"/"CCY sessions"/"teamchat" heading crumbs (ui/lines_test.go, ui/heading_test.go), "ccy --secret-screen" Prog (stdinread/copy_test.go), "agent-bus" stderr text (sudo/sudo_test.go), "/x/ccy" (ttyecho_test.go), "teamchat/%i" (unitsandbox/pidns_test.go), "play-claude-yolo.yml" text being wrapped (ui/heading_test.go). They are inputs only, but you said to leave them; rename them if you want them gone.

I removed every `project_*` rule name rather than keeping those that exist in qa/rules, because rule IDs differ from file names and I did not map them. The scratch file /workspace/untracked/scratch-api.txt from the review is not mine and was left alone.
