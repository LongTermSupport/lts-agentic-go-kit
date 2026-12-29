# Plan 00012: workflow pins and the module tag name the same release

**Status**: Not Started
**Created**: 2026-12-29
**Owner**: dev
**Priority**: Medium

## Overview

This repository runs go-qa-ci in two ways: as reusable workflows, each `uses:` pinned to one
go-qa-ci commit with the same commit in the `go-qa-ci-ref` input, and as the `go-qa` tool its
`qa/go.mod` requires at a release tag. All of them must name the same release. They drifted: the
workflow pins named an earlier release than `qa/go.mod`, and no check saw it.

The rule is the same for every repository that pins go-qa-ci, and it is stated once, in
go-qa-ci's consumer guide, and enforced nowhere. It is enforced once, in go-qa-ci's `ci` check,
not by a copy in each repository. This plan carries the repository's part: the rule written where
the pin is moved, and the adoption of the go-qa-ci release that enforces it.

A pin move is two tool steps: `go get` adds the lines of the new release to `qa/go.mod` and
`qa/go.sum`, and `go mod tidy` removes the lines of the old release. The gate's `mod` step already
refuses a move that stops after the first step, so no second detector is built for that half.

## Goals

- The two tool steps of a pin move are written where the pin is moved.
- The repository adopts the go-qa-ci release whose `ci` check refuses pin sites that name
  different releases, and passes it.

## Non-Goals

- Editing `qa/go.sum` by hand: the checksum file is only ever written by the Go tool.
- A detector in this repository: the check lives in go-qa-ci.
- A second detector for an untidy `qa/go.sum`: the `mod` step owns it.

## Tasks

### Phase 1: the rule is written down

- [ ] ⬜ **Task 1.1**: The steps of a pin move are written in the "QA Before Every Commit"
  section of `CLAUDE.md`: edit the workflow pins and the `go-qa-ci-ref` input, run `go get` for
  the new release, run `go mod tidy`, commit the tool's change as it is.
  - Acceptance: that section names both tool steps and says the checksum file is never edited
    by hand.

### Phase 2: the enforcement is adopted

- [ ] ⬜ **Task 2.1**: The repository's pins move to the go-qa-ci release in which the `ci`
  check refuses pin sites that name different releases (a pin move of Task 1.1's two steps).
  - Acceptance: the gate is green on both architectures, and each `go-qa` job log carries the
    check's own result line for the pin sites (a log without that line is not a pass); the
    forge's run and both job ids are named in the delivery lines.
- [ ] ⬜ **Task 2.2**: A planted fault: one pin site moved back one release, refused by the
  check naming the site, on both architectures, then reverted to the identical tree.
  - Acceptance: both runs are named by id in the delivery lines.

## Success Criteria

- [ ] The two tool steps of a pin move are written where the pin is moved.
- [ ] A pin site left on another release fails the gate, naming the site.

## Delivery & Milestones

- <!-- delivery commits and run ids go here as the tasks land -->
