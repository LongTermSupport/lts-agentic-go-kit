# Claude Code Configuration: lts-agentic-go-kit

A Go library module (`github.com/LongTermSupport/lts-agentic-go-kit`): the shared leaves the
other `lts-agentic-*` repositories import. It holds no command and no install-specific code.

## Critical Rules

### Fail Fast — HARD RULE

**This is the first principle of this project. It is non-negotiable.**

- An error stops the operation with a clear message. Never skip and continue, never warn and
  carry on.
- A Go function returns its error; it never discards one (`x, _ := f()` on an error is
  refused by the hooks and by the linters).
- Every bash file opens with `set -euo pipefail`. No `|| true`, no `2>/dev/null` to hide a
  failure.
- Never decouple dependent operations: if B needs A, a failure in A stops B.
- A missing tool is an error, never a skipped check.

### Defence Before Fix — HARD RULE

**A defect is fixed as a class, never as one instance.** Before the fix: name the class and its
hazard, write a detector rule for it, prove the rule red on the defect, sweep the whole repository
and fix every instance it finds, make the rule blocking in QA, and only then fix the original.
Leaving a known instance unfixed, suppressing or narrowing a rule is the owner's decision, never
the agent's.

- **Go:** an analyzer under `qa/rules`, run through the project driver (`qa/driver`) by go-qa-ci,
  proved with `analysistest` against a `testdata` fixture; or an ast-grep rule with its test case.
- **Workflows:** actions-qa-ci, or a go-qa-ci tool. A class no detector can express is said so,
  then fixed conventionally.

### Tooling Is Go

New tooling is Go. Bash is only for very small helpers (a wrapper that runs a Go command), and
never for data parsing or interactive UI.

### Public Repository — Never Commit Anything Install-Specific

This is a public repository. Never commit credentials, personal information or anything that
identifies a particular installation: no host names, user names, container or seat names, team
names, checkout paths or project names of any machine this code runs on. Use placeholders
(`host-A`, `<repo>`, `/path/to/checkout`). The CI enforces this twice: gitleaks over the tree and
the history, and a denylist scan whose terms live in a repository secret, never in the tree.
A leak can only be removed by rewriting history, so get it right the first time.

### QA Before Every Commit

Run the Go gate before committing:

```bash
go -C qa tool go-qa --root .. run --no-fix
```

go-qa (from [go-qa-ci](https://github.com/LongTermSupport/go-qa-ci)) is pinned by the `tool`
directive of `qa/go.mod` and configured by `qa/go-qa.toml`: formatting, golangci-lint, go vet
with the bundled and the project analyzers, dead code, govulncheck, the module files, the build,
`go test -race` and a 90 percent statement coverage floor. Never lower the floor to let a change
in; never add a suppression (`//nolint`, `//nosec`): an exception is a signed entry in the project
record, which is the owner's decision.

### CI Gates `main`

`main` is protected: it moves only by fast-forward to a commit CI passed, signed, never by force.

1. Commit (signed) and push the work to `ci/<topic>`.
2. Wait for CI on that branch (`gh run watch --interval 60`; never poll GitHub more often than
   once a minute).
3. When it is green, `git push origin <sha>:main`.
4. Delete `ci/<topic>`.

Every commit is signed. Never amend, reset, stash or force-push.

### Library Rules

- The public API is what other repositories import. A change to an exported identifier is a
  breaking change and needs a new minor version before `v1`, a new major after.
- No package here imports a package of teamchat, ccy or any consumer: this module is the leaf.
- No package carries a path, unit name or constant of one installation; a consumer passes it in.
- Every package has a package doc comment and tests that meet the coverage floor.

## Core Design Principles

- **YAGNI**: no speculative code. Delete unused code.
- **DRY**: one canonical home for each fact; reference it, never copy it.
- **Self-documenting**: clear names over comments. A comment says why, not what, and describes
  the current state, never its history.

## Planning

Plans live in `CLAUDE/Plan/` (`CLAUDE/PlanWorkflow.md`). Create one with
`CLAUDE/Plan/mkplan.bash "name"`, never by hand; journal with `mkplan.bash --journal`. Plan state
is committed with the work it tracks.

### Hooks Daemon

This project uses [claude-code-hooks-daemon](https://github.com/Edmonds-Commerce-Limited/claude-code-hooks-daemon) for automated safety and workflow enforcement.

After editing `.claude/hooks-daemon.yaml` — restart the daemon using the `hooks-daemon` skill:

- **Restart**: use the `hooks-daemon` skill with args `restart`
- **Health check**: use the `hooks-daemon` skill with args `health`

> **Important**: `/hooks-daemon` is a **skill** (slash command), not a bash command.
> Invoke it using the Skill tool, e.g. `Skill(skill="hooks-daemon", args="restart")`.
> Do NOT attempt to run `/hooks-daemon` as a bash command — it will fail.

**Key files**:

- `.claude/hooks-daemon.yaml` — handler configuration (enable/disable handlers)

**Documentation**: `.claude/hooks-daemon/CLAUDE/LLM-INSTALL.md`
