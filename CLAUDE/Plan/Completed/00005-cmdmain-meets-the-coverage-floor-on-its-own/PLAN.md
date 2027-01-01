# Plan 00005: cmdmain meets the coverage floor on its own

**Status**: Complete (e22e0cf3)
**Created**: 2026-12-27
**Owner**: repository-owner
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

- [x] ✅ **Task 1.1**: `StdoutWasClosed` and `RefuseClosedStdout` are tested in-process without
  touching a descriptor of the test process: they call unexported `stdoutWasClosed(fd int)` and
  `refuseClosedStdout(fd int, w io.Writer)` with fd 1 and `os.Stderr`, and the tests hand those two
  descriptors they own (`/dev/null` read-write, `/dev/null` write-only, `/dev/zero`, a regular
  file, a pipe, each closed in a cleanup; and -1 for "not open": a number opened and closed could be
  taken by another goroutine in between, -1 is always the bad-descriptor error) and a buffer.
  `stdoutWasClosed` answers closed for -1 and for `/dev/null` opened read-write, and not closed for
  `/dev/null` opened write-only, `/dev/zero`, a regular file and a pipe. `refuseClosedStdout` writes
  the refusal line to the buffer and reports true only for a closed one; for any other it writes
  nothing. The two exported functions are also called as they are in the test process, and each
  answer is held equal to the unexported function's answer for fd 1, so the test does not depend on
  how the process was started; the existing child-process tests stay and prove the exported
  functions on a really closed fd 1. This adds two unexported functions taking a descriptor and a
  writer; nothing exported moves, so no release name. A refusal that cannot be said (stdout closed
  and stderr unwritable) still answers true: the branch is in the unexported function and a
  failing-writer test proves it; the exported call with an unwritable stderr is not proved end to
  end, because the shared child-process harness reports its exit code on stderr, so that claim
  rests on the unexported function and the one-line exported call. Each case is shown red by a
  planted fault; for that branch the fault makes it return false, since deleting it changes
  nothing.
- [x] ✅ **Task 1.1a** (superseded): the first form changed fd 1 and fd 2 of the test process, and
  its two closed-stdout cases failed on one runner without being able to say why: a test that
  closes fd 1 cannot print its own failure. It was not reproduced here and the cause is not named.
  The fd-parameter form above removes the class (a test that changes the descriptors the runner
  also uses), so a failure cannot depend on it; a green run shows the class gone, not the cause
  found.
- [x] ✅ **Task 1.2**: `ReplaceFile` fails with the error of the step that failed, names it, and
  leaves the old report as it was with no sibling beside it, for each of create, write, chmod,
  sync, close and rename. Create and rename fail by real faults (a missing directory; a non-empty
  directory at the path). Write, chmod, sync and close cannot be made to fail by a real fault on a
  regular file, so the steps are taken through a small unexported seam: the temp file as an
  interface that a test fake fails at a chosen step. Decided: the seam, not a loop over the steps,
  because a covered line is not a proved step. The seam is the plain `*os.File` behind an interface
  with no logic of its own, so the real path makes the same calls it makes today, and one existing
  test runs the real path end to end.
  Each fake-step test asserts three things: the error names the step, it is the step's own error,
  and no sibling file is left. For each step one fault (that step's return removed) is planted,
  seen red and reverted.

### Phase 2: measure and land

- [x] ✅ **Task 2.1**: the lint of the gate runs on the package before a sha goes to readers:
  `go -C qa tool go-qa --root .. run --no-fix -t golangci -p <absolute package directory>` in a
  fresh copy. This is how every later unit gets the linters first; the forge is the check, never
  the first lint.
- [x] ✅ **Task 2.2** (landed on `main` e22e0cf3, forge CI green on it): the package's own coverage
  is at least 90 percent (measured on the first form: 100.0 percent with `-race`; on the new form
  100.0 percent with `-race` and shuffled order; 100.0 on `main` 7be3d646, Plan 00008 Task 1.1); the
  branch passes the gate (the forge's, on the landing merge).

### Phase 3: the class

- [x] ✅ **Task 3.1** (landed on `main` 00ac041a, Plan 00006 Tasks 1.1 to 1.3; the routes it does
  not see are Plan 00006 Task 1.4, open there): a detector for the class, a test that changes the
  descriptors the test runner also uses (a `Dup2` or `Dup3` call, a close of descriptor 0 to 2, an
  assignment to `os.Stdin`, `os.Stdout` or `os.Stderr`, in a test file), was Plan 00006, the next
  unit after this one. Its red case is the first form of this package's tests (`88323520` and
  `036d1de1`). It landed at 00ac041a; the routes it does not see are the one named gap, Plan 00006
  Task 1.4. Until it landed, nothing but review stopped the class coming back. Fixing this instance
  before the detector existed departed from the repository's rule of the detector first; that order
  was the coordinator's direction for this unit only, and it is recorded here.

## Success Criteria

- [x] `go test -cover ./qakit/cmdmain` is at least 90 percent: 100.0 on `main` 7be3d646 (Plan 00008
  Task 1.1), the gate runs per package on the forge (CI run 52085110925 on `main` 5ee2a320 green),
  and the per-package check named root and `qa` packages by name at floor 93 (Plan 00008, f360
  runs A and B), which shows the check bites.
- [x] Each test named in Phase 1 fails when its behaviour is planted wrong. The five `ReplaceFile`
  step faults and the real-create fault were each red by name. The closed-stdout faults were re-run
  on the new tests, one test run each, each red by name: the refusal that cannot be said returns
  false; a bad descriptor is not closed; the device number is not compared; a write-only null
  device is told as closed; read-write and write-only swapped; the refusal says it for an open
  descriptor; the refusal line empty; the exported `StdoutWasClosed` looking at descriptor 2; the
  exported refusal writing to stdout; the exported refusal looking at descriptor 2. A fault that
  removed the file-type test stayed green, being an equal mutant, and was replaced by the
  device-number one.

## Delivery & Milestones

- Tests first: `88323520`; the seam and the review edits: `12fe2419`, `456de279`; the new form of
  the closed-stdout tests and the unexported functions: `b0f2c105`, `e63eb74d`, `8ed28997`. Landed
  on `main` at e22e0cf3.
