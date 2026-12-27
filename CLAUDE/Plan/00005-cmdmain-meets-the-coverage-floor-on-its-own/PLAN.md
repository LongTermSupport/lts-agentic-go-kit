# Plan 00005: cmdmain meets the coverage floor on its own

**Status**: In Progress
**Created**: 2026-12-27
**Owner**: dev
**Priority**: Medium

## Overview

`qakit/cmdmain` covers 42.9 percent of its statements when measured on its own (issue 63). The
module gate passes because other packages' tests cover it, so the floor never reports it. Its
closed-stdout checks run only in child processes, which the cover profile of the test binary does
not see, and the error returns of `ReplaceFile` are never reached.

Root problem: a package whose behaviour is exercised only from outside it, or only on the happy
path, is not proved by its own tests. What stops it coming back: the package's own tests fail when
the behaviour is wrong (each error step of the replace, each case of the closed-stdout test), and
the per-package floor check that issue 63 asks for guards the class (a separate unit).

## Goals

- `go test -cover ./qakit/cmdmain` reports at least 90 percent, by tests that fail when the
  behaviour they name is wrong.

## Non-Goals

- No change to the exported API or to any behaviour or error text.
- No lowering of the floor, no suppression.
- The per-package floor check (a separate unit of issue 63).

## Tasks

### Phase 1: tests first

- [x] ✅ **Task 1.1**: `StdoutWasClosed` and `RefuseClosedStdout` are tested in-process: fd 1 swapped
  (and restored) for a closed descriptor, a regular file, a character device that is not the null
  device, `/dev/null` write-only and `/dev/null` read-write; `RefuseClosedStdout` shows its stderr line
  (fd 2 swapped to a file) and says nothing when stdout is open. Each case is shown red by a planted
  fault. The tests swap descriptors for the whole process, so none runs in parallel and each puts
  its descriptor back in a cleanup, even on failure; one test is shown red with the restore dropped
  (a later test then sees the wrong stdout).
- [x] ✅ **Task 1.2**: `ReplaceFile` fails with the error of the step that failed, names it, and
  leaves the old report as it was with no sibling beside it, for each of create, write, chmod, sync, close and rename. Create
  and rename fail by real faults (a missing directory; a non-empty directory at the path). Write,
  chmod, sync and close cannot be made to fail by a real fault on a regular file, so the steps are
  taken through a small unexported seam: the temp file as an interface that a test fake fails at a
  chosen step. Decided: the seam, not a loop over the steps, because a covered line is not a proved
  step. The seam is the plain `*os.File` behind an interface with no logic of its own, so the real
  path makes the same calls it makes today, and one existing test runs the real path end to end.
  Each fake-step test asserts three things: the error names the step, it is the step's own error,
  and no sibling file is left. For each step one fault (that step's return removed) is planted,
  seen red and reverted.

### Phase 2: measure and land

- [ ] 🔄 **Task 2.1**: the package's own coverage is at least 90 percent (measured: 100.0 percent
  with `-race`); the branch passes the gate (the forge's, on the landing merge).

## Success Criteria

- [x] `go test -cover ./qakit/cmdmain` is at least 90 percent (100.0).
- [x] Each test named in Phase 1 fails when its behaviour is planted wrong: eleven faults, each red
  by name and reverted (a fault that removed the file-type test stayed green, being an equal mutant,
  and was replaced by one that drops the device-number comparison); the fd 1 restore dropped turns
  the whole package run red, with no per-test line, since the report itself is lost.

## Delivery & Milestones

- Tests first: `88323520`; the seam and the review edits: `12fe2419`, `456de279`. Not yet landed.
