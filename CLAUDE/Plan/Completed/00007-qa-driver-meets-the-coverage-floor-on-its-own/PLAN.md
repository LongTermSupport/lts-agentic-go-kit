# Plan 00007: qa driver meets the coverage floor on its own

**Status**: Complete (7be3d646)
**Created**: 2026-12-27
**Owner**: repository-owner
**Priority**: Medium

## Overview

`qa/driver` covers 64.3 percent of its statements when measured on its own (issue 63). The
module gate passes because the rest of the module's tests lift the total, so the floor never
reports it. The statements no test reaches are the five of `main`: the layout loaded and its error
refused with exit code 1, and the hand-over to the driver. A `main` that calls `os.Exit` cannot be
run by its package's own tests, and a child process does not show in the cover profile of the test
binary.

Root problem: a package whose entry point cannot be called by its own tests is not proved by them.
What stops it coming back: the entry point's two outcomes (a bad layout refused, a good one handed
to the driver with every rule) are tested in the package, and the per-package floor check that issue
63 asks for guards the class (a separate unit).

## Goals

- `go test -cover ./qa/driver` reports at least 90 percent, by tests that fail when the behaviour
  they name is wrong.

## Non-Goals

- No change to which rules the driver registers, to the layout format or to any error text.
- No lowering of the floor, no suppression.
- The per-package floor check, and the detector of Plan 00006 (separate units).

## Tasks

### Phase 1: measure and test first

- [x] ✅ **Task 1.1**: the uncovered statements are re-measured on `main` (e22e0cf3: 64.3 percent)
  and named: the three blocks of `main`, lines 53 to 58 (the layout loaded, the refusal on stderr
  with exit 1, the hand-over to the driver), five statements, as above. Behaviour to test: the
  refusal and the hand-over.
- [x] ✅ **Task 1.2**: the tests of the entry point come first and are red because the seam is not
  there: `run(layout []byte, stderr io.Writer, drive func(...*analysis.Analyzer)) int` is what
  `main` becomes (`os.Exit(run(layoutJSON, os.Stderr, driver.Main))`). The tests assert, by name:
  a layout the loader refuses returns 1, writes the `driver:` line with the loader's error to the
  writer and does not call the driver; a good layout calls the driver once with the full rule set
  (the names and the count the registration test already holds) and returns 0; the layout the
  driver carries (`layout.json`) loads, held by the existing test of the embedded bytes. The layout
  reaches one rule only: the shell-alias findings of `project_seam_commands` (the program names
  that exist only as aliases of installed launchers, and the advice that ends the finding); that
  the content reaches the rule is proved by that rule's own tests in `qa/rules`, so no fault is
  planted on it here. Each test is shown red by a planted fault (the refusal returning 0, the
  driver called on a refused layout, the driver not called on a good one, the driver given fewer
  rules, the line written to the wrong writer). The real `driver.Main` does not return: it ends
  the process itself, so `run` returns 0 only when the drive function handed to it returns, as the
  test's fake does, and the process exit after a real run is the driver's.

### Phase 2: the seam and the landing

- [x] ✅ **Task 2.1**: `run` and the one-line `main`; nothing else in the package moves. A covered
  line is not a proved step: the seam is the plain call with the dependencies passed in, so the real
  `main` makes the same calls it makes today, and the one thing the package's tests do not run is
  that single line.
- [x] ✅ **Task 2.2** (landed on `main` 7be3d646, forge CI green on it; 94.1 percent measured on
  its own tests by Plan 00008 Task 2.5, `go test -cover`): the lint of the gate runs on the package before a sha goes to readers:
  `go -C qa tool go-qa --root .. run --no-fix -t golangci -p <absolute package directory>` in a
  fresh copy; the package's own coverage is at least 90 percent; the branch passes the gate on the
  landing merge.

### Phase 3: the class

- [x] ✅ **Task 3.1** (done by Plan 00008: the check landed on `main` at 54f9c0a7 (the pin) and
  82a6f9b0 (the setting on), and the `qa` module is judged by it since `main` 5ee2a320): the
  per-package floor check that issue 63 asks for, which fails when one package is under the floor
  on its own, was not done by this plan or by Plan 00005: it was the last unit of issue 63,
  planned on its own as Plan 00008, and it waited for the per-package setting of the QA
  configuration, which was the owner's to turn on. Until it landed, only a reader's check stopped
  another package falling under the floor unseen. Fixing this instance before that check existed
  departed from the repository's rule of the guard first; that order was the coordinator's
  direction for this unit only, and it is recorded here.

## Success Criteria

- [x] `go test -cover ./qa/driver` is at least 90 percent: 94.1 on its own tests (the whole gate
  with `qa` named and `go test -cover` of the three `qa` packages, Plan 00008 Task 2.5), and the
  gate runs per package on the forge (CI run 52085110925 on `main` 5ee2a320 green), and the
  per-package check named root and `qa` packages by name at floor 93 (Plan 00008, f360 runs A and
  B), which shows the check bites.
- [x] Each test named in Phase 1 fails when its behaviour is planted wrong, each red by name: a
  refused layout going on to the driver, the driver not called on a good layout, the driver given
  fewer rules, the refusal line on the wrong writer, a good layout returning 1, and a refusal that
  cannot be written returning 0 were each planted, one test run each, and each was red.

## Delivery & Milestones

- Tests first: `108c7b3c` (red: `run` undefined); the seam: `b07ae681`. Scoped lint
  passed; the package measures 94.1 percent with `-race` and shuffled order. Landed on `main` at
  7be3d646.
