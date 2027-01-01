# Plan 00010: fake clock await sees a timer that lived briefly

**Status**: Complete (`c59132e`)
**Created**: 2026-12-27
**Owner**: repository-owner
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

- [x] ✅ **Task 1.1**: the fake gains declared stubs of `Mark` and `AwaitDueSince`. Their
  bodies have today's behaviour (the live set), so that the package compiles and a test of the
  new call is red by assertion and not by a compile error. Seven cases, each seen red on the
  stubs by the forge run's id where it can be red. A timer armed and stopped after the mark is
  seen, with a context that is already ended: today the context's error comes back and the test
  fails by name saying the arm was not seen. A timer armed before the mark and still armed is not
  seen, which the live-set stub gets wrong. A timer armed after the mark by another function, or
  with another distance, is not seen when the call names a function or a distance: the stub
  already passes these two and the real wait must keep them. More events than the ring holds
  after the mark return the named error, with a bounded wait. Exactly as many events as the ring
  holds after the mark do not return the error, since a rule off by one is the defect that error
  exists to prevent. A wait that has started and is blocked when the timer is armed and stopped
  returns without an error: this is the blocking path, which a context that has ended never
  reaches. The test sees the wait blocked by the world going idle and never by a sleep, and its
  bound is the world going idle again, which fails it by name. The same tests pass once the arm
  is remembered

### Phase 2: the wait

- [x] ✅ **Task 2.1**: `Mark` returns how many events the fake has seen. `AwaitDueSince` returns
  once at least one waiter was armed after the mark with distance `d` from its own arming
  instant, armed in `fn` when `fn` is not empty, whether it is still armed or not. It is answered
  from the event ring, so the event gains the arming function's name. The distance, not the
  present reading, is what is compared, since the arm is in the past. The mark is lost when more
  events than the ring holds have happened since it: then the wait returns `ErrMarkLost` and
  does not wait on. The ring is read before the context is looked at, so a context that has
  ended does not stand in for the answer
- [x] ✅ **Task 2.2**: the doc of `AwaitDue` states its limit in one sentence and points to the
  new wait. The doc of the new wait says it never refuses two arms and that a caller names the
  function, so that a test does not take another's arm for its own. The tests of `AwaitDue`,
  `AwaitDueFrom` and `Armed` stay as they are
- [x] ✅ **Task 2.3**: the whole gate on the head. Done: CI run 52161092527 on the branch of the
  merge that carries the wait passed every step in both architecture jobs (161294009157 and
  161294009382), and Public safety run 52161092519 passed

### Phase 3: release

- [x] ✅ **Task 3.1**: the change is additive (new exported identifiers), so it is released as a
  new minor version, `v0.20.0`, an annotated signed tag on the merge that carries it. The new
  exported identifiers are `Mark`, `AwaitDueSince` and `ErrMarkLost`. It shares the release with
  the bound of `leakcheck.Poll`, both green on the forge. Done: the CI of the push to `main`
  (52161416997) and of the tag (52161716251) passed

## Success Criteria

- [x] The test of Task 1.1 is seen red on today's code and green with the wait: the designed
  tests failed on the stubs in CI run 52155977987 and the wait passed in run 52156481461
- [x] No existing test of the fake changes its meaning: no existing test file of the clock package
  is changed, and the tests of the wait are a new file
- [x] A mark older than the ring fails by name: its test failed on the stubs and passed with the
  wait, in those two runs
- [x] The whole gate passes, every step: run 52161092527

## Delivery & Milestones

- Released in `v0.20.0`; the merge is the one of Plan 00009, which carries both plans
