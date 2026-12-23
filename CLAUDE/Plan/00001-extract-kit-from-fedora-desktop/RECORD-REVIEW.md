# Review of the eight record exceptions (due 2026-12-21)

All eight entries in `qa/record.toml` were due for review on 2026-12-21; the gate refuses to run
past that date (`gqaci.record.expired`). This file records the review and the change that followed it.
Re-signing, narrowing or removing an entry is the owner's decision; the change that followed was
made under the owner's order.

How it was checked: by reading the code each entry covers, for the call gosec flags. It was not
measured by running gosec with an entry removed; the gate run that settles each "remove" below is
the first step after the owner decides. gosec flags package-level calls only
(G302 `os.OpenFile`/`os.Chmod` with a wide mode, G304 `os.Open`/`os.ReadFile`/`os.OpenFile` with a
variable path, G306 `os.WriteFile` with a mode above 0600, G204 `exec.Command` with a variable).
The methods of an `*os.Root` (`root.WriteFile`, `root.ReadFile`, `root.Chmod`) are not that shape.

Summary: one entry is still true and is renewed (`execx` G204); `fifotest` G304 was true and is
fixed in code instead of renewed; the other six cover a call the code no longer makes. Seven
entries are removed, one stays.

## 1. `gosec::G204` in `execx/*.go`

- Recorded: execx starts processes from an argument vector, never through a shell; a variable
  program or argument is its purpose.
- Still true: yes. `exec.Command(c.Name, c.Args...)` and `exec.CommandContext(ctx, c.Name, c.Args...)` at `execx/execx.go:181`, `execx/foreground.go:49`, `execx/session.go:41`,
  `execx/start.go:43`.
- Recommendation: renew with a new review date. Structural: it goes only when the package does.

## 2. `gosec::G302` in `hostvars/hostvars_test.go`

- Recorded: a test opens a file it created in its own temporary directory with a mode it chooses.
- Still true: no. The file has no `os.OpenFile` or `os.Chmod`; the mode work is `root.WriteFile`
  and `root.Chmod` on an `*os.Root` (`hostvars/hostvars_test.go:161`, `:164`).
- Recommendation: remove, after a gate run without it.

## 3. `gosec::G304` in `hostvars/hostvars_test.go`

- Recorded: a test reads back a file whose path it built in its own temporary directory.
- Still true: no. The read is `root.ReadFile("vars.yml")` (`hostvars/hostvars_test.go:174`); no
  `os.ReadFile` or `os.Open` is left.
- Recommendation: remove, after a gate run without it.

## 4. `gosec::G304` in `fsx/*_test.go`

- Recorded: the file-helper tests read back files whose paths they built in temporary directories.
- Still true: no. A search of `fsx/*_test.go` finds no `os.ReadFile`, `os.Open`, `os.OpenFile` or
  `ioutil`; the tests open through `os.OpenRoot` (for example `fsx/fsx_test.go:20`,
  `fsx/openin_test.go:18`).
- Recommendation: remove, after a gate run without it.

## 5. `gosec::G304` in `gitx/*_test.go`

- Recorded: the git-helper tests read back files in repositories they create.
- Still true: no. `gitx/*_test.go` has no `os.ReadFile`, `os.Open`, `os.OpenFile` or `ioutil`.
- Recommendation: remove, after a gate run without it.

## 6. `gosec::G304` in `testkit/fifotest/*.go`

- Recorded: the fifo helper opens named pipes at paths its caller, a test, builds in a temporary
  directory.
- Still true: yes. `os.OpenFile(path, os.O_WRONLY, 0)` at `testkit/fifotest/fifotest.go:27` and
  `os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)` at `:47`; the path is the caller's.
- Recommendation: fix, do not renew (see below): the helper opens through an `*os.Root` and its
  exported signature does not change. The entry is removed.

## 7. `gosec::G306` in `gitx/*_test.go`

- Recorded: tests write fixture files with a mode git needs to read them.
- Still true: no. Every `os.WriteFile` in `gitx/*_test.go` uses `0o600`, which G306 allows; the one
  wider write, `0o700` at `gitx/harden_real_test.go:74`, goes through `root.WriteFile`.
- Recommendation: remove, after a gate run without it.

## 8. `gosec::G306` in `hostvars/hostvars_test.go`

- Recorded: a test writes a fixture file with a mode the test chooses.
- Still true: no. The only write is `root.WriteFile("vars.yml", ..., 0o640)`
  (`hostvars/hostvars_test.go:161`), a method on an `*os.Root`.
- Recommendation: remove, after a gate run without it.

## The two that stay true: can the code be fixed instead of the entry renewed?

The owner's rule is to fix a finding rather than add or renew an exception. Nothing below was
tried by running the gate; it is read from the code.

### `gosec::G304`, `testkit/fifotest/*.go`: fixable, small, not breaking

- The two flagged calls are `os.OpenFile(path, ...)` at `fifotest.go:27` (the writer goroutine)
  and `:47` (the release in the cleanup). `syscall.Mkfifo` at `:19` is not a G304 shape.
- Fix: keep `Plant(tb, path)` as it is, so no exported signature changes. Open
  `os.OpenRoot(filepath.Dir(path))` once at the top, close it in the cleanup, and open the pipe
  with `root.OpenFile(filepath.Base(path), ...)` at both sites. About ten changed lines in one
  file; `fifotest_test.go` already uses `os.OpenRoot` the same way. The pipe is opened through a
  root fixed at the planting directory, which is the hazard G304 names.
- No caller of `Plant` exists in this repository (the other repositories that import it are
  not visible from here), so the signature staying put is what keeps them working.
- Settled by a gate run on the patched tree: gosec's G304 does not flag `os.OpenRoot` with a
  variable directory, so entries 4 and 6 go. The project's own root-read analyzer did refuse a
  blocking `os.Root` open of the pipe, so the writer opens with `O_NONBLOCK` and retries every
  millisecond while no reader has the pipe open; the loop sits in its own function to keep `Plant`
  under the complexity limit.
- Recommendation: fix, do not renew. Done on this branch.

### `gosec::G204`, `execx/*.go`: not fixable without changing what the package is

- The four flagged calls are `exec.Command` and `exec.CommandContext` on `c.Name` and `c.Args...`
  (`execx/execx.go:181`, `execx/foreground.go:49`, `execx/session.go:41`, `execx/start.go:43`).
  `Cmd{Name, Args}` is the package's public input; about 890 lines in this repository's other
  packages refer to `execx`, and the consumer repositories pass their own programs through it.
- A fixed argument list does not fit: the program and arguments are the caller's, by design.
- An allow-listed command table does not fit either: the set of programs is open (git, systemd,
  docker, shells a consumer names), and a table would turn the package into one that runs a
  fixed set, which is a different package and a breaking change for every consumer.
- Validating `Name` (no NUL, not empty, resolved path) does not clear the rule: G204 flags a
  non-constant argument whatever is checked before it, so validation shortens nothing.
- Moving the spawn to `os.StartProcess` or `syscall.ForkExec` would, if the rule does not list
  them, make the finding disappear without removing the hazard, and drop what `exec.Cmd` gives
  (waiting, pipes, context cancel, process groups) that the package re-implements today. That is
  evading the rule, not fixing the class, so it is not offered as a fix.
- What already limits the hazard: an argument vector only, never a shell; `Cmd.check`,
  `checkSecrets` and `refuseFeed` run before every start (`execx/execx.go:85`, `start.go:40`,
  `foreground.go:46`).
- Recommendation: renew, and say why it is the one that cannot be fixed: the exception is the
  package's purpose, scoped to its four files, and it goes only if the package does.

## Follow-on once the seven go

`qa/record.toml` carried `[ratchet] high_water = 8` and `qa/go-qa.toml` the per-rule, policy and
total budgets. With one entry left they drop to 1 (issue 6 tracks the narrowing). The record's
decision for the one that stays is the repository owner's, dated the day of that decision.
