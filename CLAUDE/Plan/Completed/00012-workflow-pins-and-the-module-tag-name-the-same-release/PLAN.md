# Plan 00012: workflow pins and the module tag name the same release

**Status**: Complete (`360c86f9`, go-qa-ci `v0.23.0`)
**Created**: 2026-12-29
**Owner**: repository-owner
**Priority**: Medium

## Overview

This repository runs go-qa-ci in two ways: as reusable workflows, each `uses:` pinned to one
go-qa-ci commit with the same commit in the `go-qa-ci-ref` input, and as the `go-qa` tool its
`qa/go.mod` requires at a release tag. All of them must name the same release. They drifted: the
workflow pins named an earlier release than `qa/go.mod`, and no check saw it.

The rule is the same for every repository that pins go-qa-ci, and it is stated once, in
go-qa-ci's consumer guide. It is enforced in go-qa-ci's `ci` check, not by a copy in each
repository. This plan carries the repository's part: the rule written where the pin is moved, and
the adoption of the go-qa-ci releases that enforce it. The check compares the workflow places with
each other and with the release `qa/go.mod` requires.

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

- [x] ✅ **Task 1.1**: The steps of a pin move are written in the "QA Before Every Commit"
  section of `CLAUDE.md`: edit the workflow pins and the `go-qa-ci-ref` input, run `go get` for
  the new release, run `go mod tidy`, commit the tool's change as it is.
  - Acceptance: that section names both tool steps and says the checksum file is never edited
    by hand.

### Phase 2: the enforcement is adopted

- [x] ✅ **Task 2.1**: The repository's pins move to the go-qa-ci release in which the `ci`
  check refuses pin sites that name different releases (a pin move of Task 1.1's two steps).
  - Acceptance: the gate is green on both architectures, and each `go-qa` job log carries the
    check's own result line for the pin sites (a log without that line is not a pass); the
    forge's run and both job ids are named in the delivery lines.
- [x] ✅ **Task 2.2**: A planted fault: one pin site moved back one release, refused by the
  check naming the site, on both architectures, then reverted to the identical tree.
  - Acceptance: both runs are named by id in the delivery lines.
- [x] ✅ **Task 2.3**: The release `qa/go.mod` requires and the commit the workflow places name
  are compared by go-qa-ci's `ci` check, and the repository adopts the release that does it. Where
  the release's commit cannot be read without the network, the check says it did not compare.
  The acceptance below governs: a line saying it did not compare does not meet it.
  - Acceptance: a planted move of `qa/go.mod` alone to another release fails the gate on both
    architectures, naming both releases, and its revert passes; both runs are named by id.

## Success Criteria

- [x] The two tool steps of a pin move are written where the pin is moved.
- [x] A workflow place left on another commit fails the gate, naming the place.
- [x] A `qa/go.mod` release that differs from the workflow places' commit fails the gate.

## Delivery & Milestones

- Tasks 1.1 and 2.1: `bbf7ae9c`, go-qa-ci `v0.17.0` at every pin site. Run 52653975199 on
  `0a82498f` passed, with `go-qa` job ids 162945863169 (amd64) and 162945863161 (arm64). Each log
  carries the check's line that the release named in `go.mod` is not compared, then `ci: passed`.
- Task 2.2: the plant `55dc6bbd` failed run 52654938190 in both `go-qa` jobs (162949067954 and
  162949067909), naming `.github/workflows/ci.yml:47` under `gqaci.ci.pin-sites`. The revert
  `faa41ea2` passed run 52655555810, and its tree equals that of `0a82498f`.
- Task 2.3: the comparison is in go-qa-ci from `v0.18.0`, adopted by `3c94a7ab` and moved to
  `v0.23.0` by `d3213b52`. The plant `b482156c` moved `qa/go.mod` alone to `v0.18.0` and failed
  run 52882029293 in both `go-qa` jobs (163713523445 amd64, 163713523442 arm64) under
  `gqaci.ci.pin-sites`. The message names the `qa/go.mod` side by release and commit, and the
  workflow side by the commit of `v0.23.0`. The revert `360c86f9` passed run 52883029845, and its
  tree equals that of the merge `6e81910e`.
