# Plan 00010: fake clock await sees a timer that lived briefly

**Status**: Not Started
**Created**: 2026-12-27
**Owner**: dev
**Priority**: Medium

## Overview

`clock.Fake.AwaitDue` and `AwaitDueFrom` answer one question: is a waiter due `d` from the present
reading armed now. They look at the set of waiters that are live when the waiter goroutine takes
the lock. A timer that is armed and stopped between two such looks is never seen, so a test that
waits on it passes or fails by whether its goroutine ran inside that window. The fake's doc says
the wait is for "the timer it means before it advances", which holds for a timer that lives until
the test acts and is documented nowhere as a limit.

The fake already writes each arm, cancel and fire to a ring of its last events, but only `Trace`
reads it, for printing. The root problem is a wait whose only input is a transient state. What
stops it coming back is a wait with a durable input: a test takes a mark before the code under test
runs and asks whether a waiter was armed since the mark, whether or not it is still armed. The
existing wait keeps its meaning, a stopped timer is still not due.

## Goals

- A test can wait for a timer that the code under test armed after a point the test chose, even if
  the timer was stopped before the test looked
- A wait that cannot answer, because the fake no longer remembers the arm, fails by name and never
  waits on
- `AwaitDue`, `AwaitDueFrom` and `Armed` keep their meaning

## Non-Goals

- No change to when a timer fires, to `Advance`, or to what `Trace` prints
- No claim about why any caller's timer is stopped when it is

## Tasks

### Phase 1: the test first

- [ ] ⬜ **Task 1.1**: the fake gains declared stubs, `Mark()` and `AwaitDueSince(ctx, mark, d, fn)`, whose bodies have today's behaviour (the live set), so that the package compiles and a
  test of the new call is red by assertion and not by a compile error. The test arms a timer and
  stops it before any wait, takes the mark first, then waits for that timer with a context that is
  already ended: today it returns the context's error, and the test fails by name saying the arm
  was not seen. The same test passes once the arm is remembered

### Phase 2: the wait

- [ ] ⬜ **Task 2.1**: `Mark()` returns how many arms the fake has seen; `AwaitDueSince(ctx, mark, d, fn)` returns once at least one waiter was armed after the mark with distance `d` from its own
  arming instant, armed in `fn` when `fn` is not empty, whether it is still armed or not. It is
  answered from the event ring, so the event gains the arming function's name. The distance, not
  the present reading, is what is compared, since the arm is in the past. A wait whose mark is
  older than the ring remembers returns an error by name (`ErrMarkLost`) and does not wait on
- [ ] ⬜ **Task 2.2**: the doc of `AwaitDue` states its limit in one sentence and points to the
  new wait; the tests of `AwaitDue`, `AwaitDueFrom` and `Armed` stay as they are
- [ ] ⬜ **Task 2.3**: the whole gate on the head

### Phase 3: release

- [ ] ⬜ **Task 3.1**: the change is additive (new exported identifiers), so it is released as a
  new minor version, with the name written here once it is known. It may share a release with
  another additive change only when both are green on the forge

## Success Criteria

- [ ] The test of Task 1.1 is seen red on today's code and green with the wait
- [ ] No existing test of the fake changes its meaning
- [ ] A mark older than the ring fails by name
- [ ] The whole gate passes, every step

## Delivery & Milestones

- Not delivered
