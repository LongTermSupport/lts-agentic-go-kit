# Plan 00004: fake clock keeps its own record

**Status**: Complete (`5fe90b4`, `v0.19.0`)
**Created**: 2026-12-27
**Owner**: repository-owner
**Priority**: Medium

## Overview

A test that waits on the fake clock for a timer and then moves the clock fails, when it fails, with
the state at the end of its wait: how many timers are armed and whether one is due. That cannot say
in what order the code under test armed, cancelled and fired its timers and the test moved the
clock, which is what a race between the two needs to be read from. A consumer that wants the order
samples the fake from outside; a sampler sees only changes that last longer than its period, takes
the locks of the code it reads, and so misses the interleaving of a few microseconds and changes
the schedule it is meant to observe.

The class is a diagnostic that perturbs, or cannot see, what it reads. No detector can express it:
what counts as a diagnostic is not in the code. The fix is that the fake, which already serialises
every arm, cancel, fire and move under its own lock, keeps the record itself, in order, and hands
it to whoever prints a failure: exact, with no sampler and no lock of the code under test.

## Goals

- `(*Fake).Trace(n)` returns the last n events the fake saw, oldest first, each a line: an arm
  (its due time, its distance from the fake's reading and where it was armed), a cancel, a fire, an
  advance (by how much, from which reading), a suspend, a wall step.
- The record holds the last 256 events, so a long test holds a fixed amount, and costs one store
  per event under the lock the event already holds; nothing is formatted until `Trace` is called.
- No behaviour of the fake, and no error text of `AwaitDue` or `Armed`, changes.

## Non-Goals

- Printing the record on a failed wait: the consumer's failure builds that text from `Trace`; the
  error of `AwaitDue` stays the context's, so a caller that compares it is not broken.
- An unbounded record, or one a test must switch on.
- Wall-clock times: the order and the fake's own reading are the record.

## Places

| Place           | Change                                                  |
| --------------- | ------------------------------------------------------- |
| `clock/fake.go` | the bounded record, filled where the fake already locks |
| `clock/fake.go` | `Trace`                                                 |

## Tasks

### Phase 1: tests first

- [x] ✅ **Task 1.1**: the order of an arm, a cancel, a fire and an advance comes back as it happened,
  with due times and the fake's reading
- [x] ✅ **Task 1.2**: `Trace(n)` returns the last n of a longer record, and fewer when fewer exist
- [x] ✅ **Task 1.3**: after 10,000 events `Trace` returns exactly the last 256, consecutive and oldest
  first, and `Trace(10)` the last ten
- [x] ✅ **Task 1.4**: concurrent arms and a concurrent `Trace` are race-free (`go test -race`)

### Phase 2: fix

- [x] ✅ **Task 2.1**: the record and `Trace`, red then green by the Phase 1 tests
- [x] ✅ **Task 2.2**: the tests above pass, and the change is released as a new minor version

## Success Criteria

- [x] The tests of phase 1 fail before the fix and pass after it.
- [x] A consumer can print the order of a failed wait from `Trace` alone: it returns arms with due
  times, cancels, fires and moves, in order.

## Delivery & Milestones

- Delivered in the merge `5fe90b4` (the record and its tests: `b2879b4`, `424c827`, `a3e01f5`),
  released as `v0.19.0`.
