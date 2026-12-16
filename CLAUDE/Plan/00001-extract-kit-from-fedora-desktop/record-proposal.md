# Record proposal: narrowing the carried-over gosec exceptions (issue 6) and the qakit G204 entry

Proposal only. A seat never edits `qa/record.toml`; the coordinator reviews this and commits the
record change, signed, for the owner.

## Evidence

gosec (latest, run standalone with `-tests -include=G204,G302,G304,G306` over `execx`, `fsx`,
`gitx`, `hostvars` and `testkit`) finds, on `main` plus this branch:

| Finding                        | Where                                                                    | Record entry covering it             |
| ------------------------------ | ------------------------------------------------------------------------ | ------------------------------------ |
| G204                           | `execx/start.go:43`, `session.go:41`, `foreground.go:49`, `execx.go:181` | `execx/*.go`                         |
| nothing                        | `fsx/*_test.go`, `gitx/*_test.go`, `hostvars/hostvars_test.go`           | the G302, G304 and G306 test entries |
| nothing (fixed on this branch) | `testkit/fifotest/fifotest.go:27,47`                                     | `testkit/fifotest/*.go` G304         |

The `fifotest` helper now opens the pipe through an `os.Root` of its directory, which gosec does
not flag. The standalone gosec version may differ from the one go-qa pins: the gate in a clean clone
is the proof once the entries are gone.

## The change to commit, in one commit

Remove these seven entries from `qa/record.toml`: G302 `hostvars/hostvars_test.go`, G304
`hostvars/hostvars_test.go`, G304 `fsx/*_test.go`, G304 `gitx/*_test.go`, G304
`testkit/fifotest/*.go`, G306 `gitx/*_test.go`, G306 `hostvars/hostvars_test.go`.

Keep G204 `execx/*.go`: starting a process from an argument vector is the package's purpose.

Add, once the owner has said yes (their word, quoted in the commit):

```toml
[[exception]]
rule = "gosec::G204"
path = "qakit/proc/proc.go"
justification = "qakit/proc exists to start a QA command from an argument vector, never through a shell, and to reap its whole process tree; a variable program or argument is its purpose, so the rule flags the package's one start call. Accepted in this file only; the project_seam_exec analyzer keeps every other process start out of the module."
decided_by = "repository-owner"
added_by_model = "<the committing model>"
decided_on = <day of the owner's yes>
review_by = <14 days on for a Sonnet entry, 30 for an Opus entry>
covers = "findings"
```

`[ratchet]`: the record then holds two entries (`execx`, `qakit/proc`), down from eight. Set
`high_water = 2` with the owner's reason, if the ratchet may be lowered; if it may only rise, leave
it at 8 and the budget below is the only tightening.

Budgets in `qa/go-qa.toml` (also owner-held), to follow the shrink: `max_total = 2`,
`max_per_rule = 2`, `max_policy` and both trust `max_count` to what remains (the `execx` entry is
policy and Sonnet-authored; the new entry's tier follows the committing model).

## Order

Removing the entries before this branch lands makes the gate fail on `fifotest`. Land this branch
first, then commit the record change. If the G204 entry waits for the owner, the seven removals
need no one else's word beyond the coordinator's review.
