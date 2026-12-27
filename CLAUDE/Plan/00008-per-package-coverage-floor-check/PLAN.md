# Plan 00008: per package coverage floor check

**Status**: Not Started
**Created**: 2026-12-27
**Owner**: dev
**Priority**: Medium

## Overview

The gate's coverage stage judges one number: go-qa-ci runs the module's tests with
`-coverpkg=./...` and compares the merged total with `coverage.fail_under_statements`
(`qa/go-qa.toml`, 90). A package whose own tests cover little passes while the other packages' tests
reach it: issue 63 found six packages under the floor on their own, and each had to be found by a
hand measurement. Plans 00005 and 00007 brought the last two (`qakit/cmdmain`, `qa/driver`) over.

Root problem: the floor is judged on a total that other packages' tests lift, so a package can be
unproved by its own tests and the gate stays green. What stops it coming back: the gate fails when
any one package, measured on its own tests, is under the floor.

This plan is read only: what the check needs and what it checks. It writes no code.

## Goals

- The gate fails when a package of the module (the root module and `qa`), measured on its own
  tests alone, covers fewer statements than the floor, and names the package and its percentage.

## Non-Goals

- No lowering of the floor, no exemption list, no suppression: a thin `main` is held to the floor
  like any package (Plans 00005 and 00007 do that with a seam).
- No change to the total check, which stays.

## What it needs

go-qa-ci v0.15.0 has the setting (release notes and `docs/runners.md` at that tag):
`coverage.per_package = true`, off by default, makes the coverage stage run the measured packages
once more, each on its own tests and its own statements, and fail every package below
`fail_under_statements`, naming it with the whole-suite figure beside it. A package with statements
and no test is at 0.0 and fails; a package with no statement is not judged; it applies in full and
`--changed` runs. The kit pins go-qa-ci v0.14.0 (`qa/go.mod`, the `tool` directive), which has no
such setting. So the check needs two things:

- the pin moved to v0.15.0, which is its own unit with its own readers (a change of the pinned
  tool, its `go.sum` lines, and the gate run on it); and
- `per_package = true` in the `[coverage]` table of `qa/go-qa.toml`, at the floor already there (90).
  The setting is the owner's to turn on, and any further change to it needs go-qa-ci's reader's
  agreement on the exact setting.

A kit command under `qa/` that measures each package itself would run the tests a second time and
would be a second place that holds the floor; the setting is the one place, so it is the plan.

## Tasks

### Phase 1: measure first

- [ ] ⬜ **Task 1.1**: every package of both modules is measured on its own tests (`go test -cover`
  of each package, no `-coverpkg`, one process, packages one at a time) on `main`, and the plan
  lists the packages under the floor, so the first run of the check is not a surprise. A package
  under it is fixed first, one package per branch, plan first, test first.

### Phase 2: the pin and the check

- [ ] ⬜ **Task 2.1**: the pin moves to go-qa-ci v0.15.0 in `qa/go.mod` and `qa/go.sum`, the gate
  passes unchanged with the setting still off (its own unit and readers).
- [ ] ⬜ **Task 2.2**: `per_package = true` is turned on in `qa/go-qa.toml`, and shown red on a
  package whose own tests are cut down (a planted fault in a fresh copy, seen failing with that
  package named), then reverted.
- [ ] ⬜ **Task 2.3**: the gate on the landing merge passes with the check on, on the forge.

## Success Criteria

- [ ] No package of the module is under the floor on its own tests, shown by Task 1.1.
- [ ] The gate fails, naming the package, when one is; shown by the planted fault of Task 2.1.

## Delivery & Milestones

- Not yet delivered.
