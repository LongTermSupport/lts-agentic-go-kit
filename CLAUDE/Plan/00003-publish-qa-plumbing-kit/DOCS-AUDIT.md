# Stale statements after PRs 25 to 32

A read-only audit of this module's own documentation on `main` (2026-12-23). A list: nothing here
is edited. Each row says where the statement is, what it says, why it no longer holds, and the
fix. Line numbers are those of `main` at the time of reading.

## Stale

| Where                                                                              | It says                                                                                                                                    | Why it no longer holds                                                                                                                                                                                                | Fix                                                                                                                                                                                              |
| ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `README.md:22-25`                                                                  | the packages that start processes (`proc`, `cmdmain`, `cmdmaintest`, `discovery`) "wait on a decision about how the process seam is built" | the seam is decided: `proc` is to be a runner on `execx.Cmd.KillTree`, which landed. What the four wait on is a project-rule decision on two exemption rows, not the seam                                             | say they are not here yet and why, in those words, until the branch lands; then list them with the other `qakit` packages                                                                        |
| `CLAUDE/Plan/00003-publish-qa-plumbing-kit/PLAN.md:37`                             | Task 1.2 (`emit`, `rootargs`, `rootpath`, `qatrees`) unchecked: "gate green, review, merge to main"                                        | merged, with a green gate and a review                                                                                                                                                                                | tick it and cite the merge                                                                                                                                                                       |
| same, `:39-45`                                                                     | Task 1.2b: `execx` "has no whole-tree kill ... and it has no leftover report, so building on it grows `execx` first"                       | `execx` now has both (`Cmd.KillTree`, `Result.Leftover`); the growth is done                                                                                                                                          | state the remaining wait: the four packages are built and held on a branch behind two rows the project analyzer `project_seam_commands` wants in the `dynamicNames` table of `qa/rules/table.go` |
| `execx/execx.go:26-29`                                                             | "Four fields serve one seam each ... set by that seam's package or a test ... The others are the stable surface"                           | `KillTree` is a fifth, set by the QA process seam; the sentence names four                                                                                                                                            | add `KillTree` (the QA runner: a command whose whole tree must end with it, refused beside `NewSession`, a credential or a user namespace) to the list, and say five                             |
| `CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/PLAN.md:3`                      | status line: "`v0.4.0` is the newest tag"                                                                                                  | `v0.7.0` is                                                                                                                                                                                                           | update the headline, or drop the tag from it                                                                                                                                                     |
| same, Tasks 5.1 and 5.3 (`:230`, `:241`)                                           | the consumers `require` `v0.4.0`                                                                                                           | fedora-desktop's main module requires `v0.5.0` (its QA module `v0.4.3`) and lts-agentic-ccy's main module `v0.6.2` (its QA module does not require the kit); the tasks stay unchecked against a pin no consumer holds | restate the acceptance as "at a released tag" without the number, as Task 5.3's own acceptance line already does                                                                                 |
| `CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/record-proposal.md` (all of it) | proposes keeping the `fifotest` G304 entry and adding a `qakit/proc` G204 entry, "proposal only"                                           | the record now holds one entry (the `execx` G204 renewal); `fifotest` no longer needs one and the `qakit/proc` entry was never made                                                                                   | mark the file superseded by `RECORD-REVIEW.md` at its top, or delete it (history keeps it)                                                                                                       |

## Checked and still true

- `CLAUDE.md`: the gate command, the 90 percent floor, "a changed exported identifier is a breaking
  change", the signed-merge procedure. Its record rule ("an exception is a signed entry in the
  project record, which is the owner's decision") holds.
- `.claude/hooks-daemon.yaml`: `expected_version` 3.80.17 matches the installed daemon and
  `.claude/HOOKS-DAEMON.md`; the `branches.reject.refuse_after` comment and its review date; the
  note that the record is not on the write-protected list.
- `qa/go-qa.toml`'s record comment and caps (one entry, one per rule, one policy): they match
  `qa/record.toml`.
- `CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/RECORD-REVIEW.md` (seven removed, one renewed).
- `ADOPTION.md` in this folder.
- `PLAN.md`'s Goals (`:21-23`): it already says the four packages without a process start are
  published first and the other four follow on Task 1.2b.

## Not read

`PHASE5-RUNBOOK.md`, `MIGRATION-v040.md`, `MUTATION-FINDINGS.md`, `SCRATCH-INVENTORY.md`,
`HANDOVER.md` and the package doc comments of every package other than `execx` and `qakit/*` were
not read; the first four are dated documents of Plan 00001 and are the likeliest to name a
version, a count or a scratch path that has moved.
