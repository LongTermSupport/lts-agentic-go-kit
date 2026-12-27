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

- [ ] ⬜ **Task 1.1**: `StdoutWasClosed` and `RefuseClosedStdout` are tested in-process without
  touching a descriptor of the test process: they call unexported `stdoutWasClosed(fd int)` and
  `refuseClosedStdout(fd int, w io.Writer)` with fd 1 and `os.Stderr`, and the tests hand those two
  descriptors they own (`/dev/null` read-write, `/dev/null` write-only, `/dev/zero`, a regular
  file, a pipe, each closed in a cleanup; and -1 for "not open": a number opened and closed could be
  taken by another goroutine in between, -1 is always the bad-descriptor error) and a buffer. The
  refusal line is asserted from the buffer and nothing is said for an open stdout. The two exported
  functions are also called as they are in the test process (fd 1 is open there, so they read and
  write nothing), which covers their one-line bodies; the existing child-process tests stay and
  prove the exported functions on the real, closed fd 1. This adds two unexported functions taking
  a descriptor and a writer; nothing exported moves, so no release name. Each case is shown red by
  a planted fault.
- [x] ✅ **Task 1.1a** (superseded): the first form swapped fd 1 and fd 2 of the test process. On the
  forge its two closed-stdout cases failed and could not say why, because a test that closes fd 1
  cannot print its own failure. Not reproduced locally: the first form, in file order, and both
  forms with the forge's shuffle seed, pass here; the cause is not named. Known of the forge: Go
  1.26.12, the amd64 and the arm job both red, the test stage uncached and shuffled with other
  packages' tests running at once. The unexported-fd form above removes the class (a test that
  changes the descriptors the runner also uses), so a failure cannot depend on it; a green forge run
  shows the class gone, not the cause found.
- [x] ✅ **Task 1.2**: `ReplaceFile` fails with the error of the step that failed, names it, and
  leaves the old report as it was with no sibling beside it, for each of create, write, chmod,
  sync, close and rename. Create and rename fail by real faults (a missing directory; a non-empty directory at the path). Write,
  chmod, sync and close cannot be made to fail by a real fault on a regular file, so the steps are
  taken through a small unexported seam: the temp file as an interface that a test fake fails at a
  chosen step. Decided: the seam, not a loop over the steps, because a covered line is not a proved
  step. The seam is the plain `*os.File` behind an interface with no logic of its own, so the real
  path makes the same calls it makes today, and one existing test runs the real path end to end.
  Each fake-step test asserts three things: the error names the step, it is the step's own error,
  and no sibling file is left. For each step one fault (that step's return removed) is planted,
  seen red and reverted.

### Phase 2: measure and land

- [ ] ⬜ **Task 2.1**: the lint of the gate runs on the package before a sha goes to readers:
  `go -C qa tool go-qa --root .. run --no-fix -t golangci -p <absolute package directory>` in a fresh
  copy (11 seconds), on the coordinator's word each time. This is how every later unit gets the
  linters first; the forge is the check, never the first lint.
- [ ] ⬜ **Task 2.2**: the package's own coverage is at least 90 percent (measured on the first form:
  100.0 percent with `-race`; to be measured again); the branch passes the gate (the forge's, on the
  landing merge).

## Success Criteria

- [ ] `go test -cover ./qakit/cmdmain` is at least 90 percent.
- [ ] Each test named in Phase 1 fails when its behaviour is planted wrong. Of the first form: the
  eleven faults were each red by name (a fault that removed the file-type test stayed green, being an
  equal mutant, and was replaced by one that drops the device-number comparison); the five
  `ReplaceFile` step faults and the real-create fault stand as they are, and the closed-stdout faults
  are re-run on the new tests.

## Delivery & Milestones

- Tests first: `88323520`; the seam and the review edits: `12fe2419`, `456de279`. Not yet landed.
