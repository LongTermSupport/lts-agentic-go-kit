# Plan 00006: a test that swaps the std descriptors is refused

**Status**: Not Started
**Created**: 2026-12-27
**Owner**: dev
**Priority**: Medium

## Overview

A test that changes descriptor 0, 1 or 2 of the test process (a `Dup2` or `Dup3` onto it, a close
of it, an assignment to `os.Stdin`, `os.Stdout` or `os.Stderr`) changes what the test runner also
uses: while it holds, the test cannot print its own failure, and the result can depend on how the
runner connected the descriptors and on the order of the tests. Plan 00005 removes the one such test
in this repository by giving the code under test a descriptor parameter. This plan makes a later
test of the same shape refused by the gate.

## Goals

- A project analyzer under `qa/rules`, run by the gate over the repository, reports in a test file a
  `Dup2` or `Dup3` call (of `syscall` or `golang.org/x/sys/unix`), a close of descriptor 0, 1 or 2,
  and an assignment to `os.Stdin`, `os.Stdout` or `os.Stderr`; it is blocking.
- It is proved with `analysistest` against a fixture whose red case is the first form of the
  `qakit/cmdmain` tests (commits `88323520` and `036d1de1`), and the repository is swept with it
  clean.

## Non-Goals

- No exemption mechanism and no suppression.
- Nothing outside test files.

## Tasks

### Phase 1: the detector

- [ ] ⬜ **Task 1.1**: the fixture, with the first form as its red case and the allowed shapes
  (a `Dup` that makes a copy, a close of another descriptor, a `Dup3` in a file that is not a test)
  as its green ones, and the failing analysistest
- [ ] ⬜ **Task 1.2**: the analyzer, registered with the others
- [ ] ⬜ **Task 1.3**: the sweep of the repository, and the rule blocking in the gate

## Success Criteria

- [ ] The analyzer is red on the first form of the `qakit/cmdmain` tests and green on the repository.

## Delivery & Milestones

- Not yet delivered.
