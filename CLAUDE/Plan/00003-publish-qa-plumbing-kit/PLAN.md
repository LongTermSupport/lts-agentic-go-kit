# Plan 00003: publish qa plumbing kit

**Status**: In Progress
**Created**: 2026-12-16
**Owner**: dev
**Priority**: Medium

## Overview

Two repositories each carry a frozen copy of the plumbing their QA commands share: the process
seam, the writers and flag grammar, the root resolver, the command `main` helpers, the table of
trees no gate opens, and the discovery of which files git would publish. This plan publishes one
copy in this module under `qakit/`, so both repositories can delete theirs and import it.

Where the two copies differ, the newer one wins, package by package; the choice is recorded in
`subagent-reports/copy-chosen.md`. A list that belongs to one repository (its own tracked lists)
is not published: the caller adds it through `discovery.Env.Extra`.

## Goals

- Public packages `qakit/{proc,emit,rootargs,rootpath,cmdmain,cmdmaintest,qatrees,discovery}`
  with their tests, CI and Public safety green: `emit`, `rootargs`, `rootpath` and `qatrees` are
  published first; `proc`, `cmdmain`, `cmdmaintest` and `discovery` follow on Task 1.2b.
- Reviewed by go-qa-ci's reviewer, then released as the next minor version.

## Non-Goals

- Packages that name one repository's own trees (the no-kill gate, the lxc-attach gate): they
  stay with their repository, or follow later once their inputs are parameters.
- Deleting the frozen copies: each repository does that after the tag.

## Tasks

### Phase 1: publish

- [x] ✅ **Task 1.1**: compare the copies and port the newer one (see the report)
- [x] ✅ **Task 1.2**: gate green, review, merge to main (the four packages with no process start:
  `emit`, `rootargs`, `rootpath`, `qatrees`); merged as PR 30
- [ ] ⬜ **Task 1.2b**: `proc`, `cmdmain`, `cmdmaintest` and `discovery`: the gate refuses
  `qakit/proc/proc.go:74` (gosec G204, the `exec.CommandContext` of the process seam) and the
  project record may not take a second G204 entry without the owner. Land them once that seam is
  recorded or built on `execx`, which carries the one entry; `execx` has no whole-tree kill, its
  `Combined` returns one merged text with no record of which stream each line came from, and it
  has no leftover report, so building on it grows `execx` first. The code is
  at `b467490` on this plan's merge history.
- [ ] ⬜ **Task 1.3**: tag the release and name it on the tracking issue
- [ ] ⬜ **Task 1.4**: the consumers adopt the published packages, in the order and with the
  differences listed in [ADOPTION.md](ADOPTION.md)

## Success Criteria

- [ ] the tag resolves through the module proxy and a consumer builds against it

## Delivery & Milestones

- first commit on `ci/qa-plumbing`: the eight packages; the merge publishes four of them and holds
  four (Task 1.2b)
