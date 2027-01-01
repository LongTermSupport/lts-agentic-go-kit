# Plan 00003: publish qa plumbing kit

**Status**: Complete (`v0.8.0`, `v0.9.0`)
**Created**: 2026-12-16
**Owner**: repository-owner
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
  published first (`v0.8.0`); `proc`, `cmdmain`, `cmdmaintest` and `discovery` followed on Task 1.2b
  (`v0.9.0`).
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
- [x] ✅ **Task 1.2b**: `proc`, `cmdmain`, `cmdmaintest` and `discovery`: merged as PR 37; the gate refused
  gosec G204 at the held `proc`'s own `exec.CommandContext`, and the project record takes no
  second G204 entry. `execx` now carries the whole-tree kill and the leftover report
  (`Cmd.KillTree`, `Result.Leftover`), so `proc` is a thin runner on it with no `os/exec` of its
  own, and the four packages land with their tests. The runner names a program its caller
  chooses, which `project_seam_commands` cannot judge as a constant, so two rows of its
  `dynamicNames` table excuse exactly `proc`'s `OS.Run` and `execSelf`, each with its reason.
  Root problem: a QA runner is by nature a seam that runs a program it is handed, and the rule
  had no way to say so for one function. What stops it coming back: the rows name one function
  each, every other non-constant `Name` is still refused, and the rules package's own test requires
  each row to carry its package, its function and a reason.
- [x] ✅ **Task 1.3**: tag the release and name it on the tracking issue: `v0.8.0` carries the
  first four packages and `v0.9.0` the other four; the tracking issue is closed as delivered
- [x] ✅ **Task 1.4**: the consumers adopt the published packages, in the order and with the
  differences listed in [ADOPTION.md](ADOPTION.md). Read on the default branches of both: each
  imports packages under `qakit/`; neither holds a copy of `emit`, `rootargs`, `rootpath`, `proc`,
  `cmdmaintest` or `discovery` in its QA module's `internal/`; what remains under `qatrees` binds
  the published reader to the repository's own table, and the one `cmdmain` directory holds only
  that repository's `--version` answer, which its release build links by path.

## Success Criteria

- [x] the tags resolve through the module proxy, and a consumer builds against `v0.8.0`
- [x] each consumer has adopted the published packages and deleted its copy (Task 1.4)

## Delivery & Milestones

- first commit on `ci/qa-plumbing`: the eight packages; the merge published four of them and held
  four, which Task 1.2b publishes
