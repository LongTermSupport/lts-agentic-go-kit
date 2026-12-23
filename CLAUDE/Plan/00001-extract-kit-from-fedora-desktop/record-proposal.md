# Record proposal: narrowing the carried-over gosec exceptions (issue 6) and the qakit G204 entry

Superseded: the record now holds the one `execx` G204 entry (renewed), the `fifotest` entry was
made unnecessary by a code change, and no `qakit/proc` entry was made; see RECORD-REVIEW.md. What
follows is the original proposal, kept as it was written.

Proposal only. A seat never edits `qa/record.toml`; the coordinator reviews this and commits the
record change, signed, for the owner.

## Evidence

gosec (latest, run standalone with `-tests -include=G204,G302,G304,G306` over `execx`, `fsx`,
`gitx`, `hostvars` and `testkit`) finds, on `main`:

| Finding | Where                                                                    | Record entry covering it             |
| ------- | ------------------------------------------------------------------------ | ------------------------------------ |
| G204    | `execx/start.go:43`, `session.go:41`, `foreground.go:49`, `execx.go:181` | `execx/*.go`                         |
| G304    | `testkit/fifotest/fifotest.go:27`, `:47`                                 | `testkit/fifotest/*.go` G304         |
| nothing | `fsx/*_test.go`, `gitx/*_test.go`, `hostvars/hostvars_test.go`           | the G302, G304 and G306 test entries |

The standalone gosec version may differ from the one go-qa pins, so the six test-file entries are
stale by that measure only: the gate in a clean clone, run with them removed, is the proof.

The two findings that remain are inherent, and the entries stay. `execx` starts processes from an
argument vector, which is its purpose. `fifotest` opens a named pipe on purpose; opening it through an
`os.Root`, the form gosec does not flag, is refused by the project's own `project_root_read_blocks`
analyzer, because an open of a FIFO without `O_NONBLOCK` can wait for ever. Both rules are right, and
the helper's job is the case between them.

## The change to commit, in one commit

Remove these six entries from `qa/record.toml`: G302 `hostvars/hostvars_test.go`, G304
`hostvars/hostvars_test.go`, G304 `fsx/*_test.go`, G304 `gitx/*_test.go`, G306 `gitx/*_test.go`,
G306 `hostvars/hostvars_test.go`.

Keep G204 `execx/*.go` and G304 `testkit/fifotest/*.go`.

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

`[ratchet]`: the record then holds three entries (`execx`, `fifotest`, `qakit/proc`), down from
eight. Set `high_water = 3` with the owner's reason, if the ratchet may be lowered; if it may only
rise, leave it at 8 and the budgets below are the only tightening.

Budgets in `qa/go-qa.toml` (also owner-held), to follow the shrink: `max_total = 3`, `max_per_rule`
at 2 (G204 twice), `max_policy` and both trust `max_count` to what remains; the tier of the new entry
follows the committing model, and the carried-over ones are Sonnet-authored.

## Order

The six removals touch no code. If the G204 entry waits for the owner, the removals can go first, as
a tightening the coordinator reviews alone.
