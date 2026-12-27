# Plan 00007: qa driver meets the coverage floor on its own

**Status**: Not Started
**Created**: 2026-12-27
**Owner**: dev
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

- [ ] ⬜ **Task 1.1**: the uncovered statements are re-measured on `main` and named, with the
  behaviour each must be tested for; the plan is corrected if they differ from the five above.
- [ ] ⬜ **Task 1.2**: the tests of the entry point come first and are red because the seam is not
  there: `run(layout []byte, stderr io.Writer, drive func(...*analysis.Analyzer)) int` is what
  `main` becomes (`os.Exit(run(layoutJSON, os.Stderr, driver.Main))`). The tests assert, by name:
  a layout the loader refuses returns 1, writes the `driver:` line with the loader's error to the
  writer and does not call the driver; a good layout calls the driver once with the full rule set
  (the names and the count the registration test already holds) and returns 0; the layout the
  driver carries (`layout.json`) is the one `run` is given by `main`'s call, held by a test of the
  embedded bytes. Each is shown red by a planted fault (the refusal returning 0, the driver called
  on a refused layout, the driver given the rules without the layout's aliases, the line written
  to the wrong writer).

### Phase 2: the seam and the landing

- [ ] ⬜ **Task 2.1**: `run` and the one-line `main`; nothing else in the package moves. A covered
  line is not a proved step: the seam is the plain call with the dependencies passed in, so the real
  `main` makes the same calls it makes today, and the one thing the package's tests do not run is
  that single line.
- [ ] ⬜ **Task 2.2**: the lint of the gate runs on the package before a sha goes to readers:
  `go -C qa tool go-qa --root .. run --no-fix -t golangci -p <absolute package directory>` in a
  fresh copy; the package's own coverage is at least 90 percent; the branch passes the gate on the
  landing merge.

## Success Criteria

- [ ] `go test -cover ./qa/driver` is at least 90 percent.
- [ ] Each test named in Phase 1 fails when its behaviour is planted wrong, each red by name.

## Delivery & Milestones

- Not yet delivered.
