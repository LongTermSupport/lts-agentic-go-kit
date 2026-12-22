# Review of the eight record exceptions (due 2026-12-21)

All eight entries in `qa/record.toml` were due for review on 2026-12-21; the gate refuses to run
past that date (`gqaci.record.expired`). This file is evidence for the owner's decision. It edits
nothing: re-signing, narrowing or removing an entry is the owner's.

How it was checked: by reading the code each entry covers, for the call gosec flags. It was not
measured by running gosec with an entry removed; the gate run that settles each "remove" below is
the first step after the owner decides. gosec flags package-level calls only
(G302 `os.OpenFile`/`os.Chmod` with a wide mode, G304 `os.Open`/`os.ReadFile`/`os.OpenFile` with a
variable path, G306 `os.WriteFile` with a mode above 0600, G204 `exec.Command` with a variable).
The methods of an `*os.Root` (`root.WriteFile`, `root.ReadFile`, `root.Chmod`) are not that shape.

Summary: two entries are still true and need renewing (`execx` G204, `fifotest` G304); six cover a
call the code no longer makes and can be removed once a gate run confirms it.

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
- Recommendation: renew with a new review date. To remove it, the helper would take an `*os.Root`
  and open through it; that is a change to an exported test helper, so a breaking change.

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

## Follow-on if the six go

`qa/record.toml` carries `[ratchet] high_water = 8` and `qa/go-qa.toml` carries the per-rule,
policy and total budgets. With two entries left those could drop (issue 6 tracks the narrowing).
Both files are the owner's; this is a note, not a request.
