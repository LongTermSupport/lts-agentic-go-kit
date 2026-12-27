# Plan 00009: leakcheck poll gives up where the world is never idle

**Status**: Not Started
**Created**: 2026-12-27
**Owner**: dev
**Priority**: Medium

## Overview

`leakcheck.Poll` and `PollSeen` wait for a condition and give up only when the world is idle: every
other goroutine is blocked on a channel, a select, a lock or a wait group. A world with a goroutine
in the network poller (a listener, a connection) is never idle, so there the wait has no way to
end: the package's own comment says it "waits as a bare yield loop does". A condition that never
holds ends such a test only at the package's timeout, with a dump that names no assertion.

The root problem is a wait helper whose one way of giving up cannot fire in a whole kind of world.
What stops it coming back is a test of the helper itself, on a world with a goroutine in the
network poller and a condition that never holds: red until the helper gives up by a second way.
That second way is a bound, so the failure is named at the bound and not at the package's timeout.

A bound names a hang and does not explain it: why the event did not come stays the caller's to
find. No hang counts as fixed because it became a named failure.

## Goals

- `Poll` and `PollSeen` end by a named failure in a world that is never idle, at a bound the
  caller can pass and a default that is stated with its reason
- The failure text says it is the bound that ran out, so it is not read as an idle world
- A test of the helper holds this, red before the bound exists

## Non-Goals

- No change to when `Poll` gives up on an idle world, to `Drive`, or to what a condition may do
- No claim about why any caller's event does not come
- No relation to any consumer's own watchdog held here: the kit cannot read a consumer's value, so
  a consumer passes its bound and holds that relation in its own test

## Tasks

### Phase 1: the test first

- [ ] ⬜ **Task 1.1**: a test of `Poll` on a world with a goroutine in the network poller (a
  listener with an accept pending) and a condition that never holds. The test first asserts that
  `Idle` is false in that world, and only then waits: on an idle world `Poll` already fails today,
  so without the assertion a result would say nothing about the defect. The condition counts its
  reads and fails the test by name after a count far above any honest wait, so that on today's
  code the test is red and does not hang. It is the same wait before and after the fix: today
  `Poll`, red by the counting condition; after the fix `pollWithin` with a stepping clock (Task
  2.1), green at the bound, the counting guard staying so that a broken bound still cannot hang.
  Show it red on today's code, and the sweep of the repository's other waits of the same kind
  (none are expected in the kit) before any fix

### Phase 2: the bound

- [ ] ⬜ **Task 2.1**: `PollWithin(tb, bound, cond)` and `PollSeenWithin(tb, bound, cond, seen)`,
  with `Poll` and `PollSeen` calling them at a named default bound. The bound is real elapsed
  time, counted from the call of `PollWithin`, and judged only on a read of the condition that did
  not hold in a world found not idle, so an idle world still ends first, as before. The failure
  names the bound, says it ran out while the world was not idle, and carries what `seen` last read,
  as the idle give-up does. The clock is read through the clock seam the package already holds
  (`clock.Clock`, the system clock in `Poll`), so the code adds no `time.Now` and no `time.Since`
  and the test of the bound injects a stepping clock and waits for no real time. The exported
  functions call an unexported `pollWithin(tb, clk, bound, cond, seen)`, which takes the clock;
  the test calls that. Its clock steps once at each read of the condition, so the bound fires at
  a fixed read count that is far below the test's guard of reads, by construction and not by the
  speed of the host; the green half of Task 1.1 is that wait, and a short real bound is never
  used in it. No rule of the kit bars a real-time read in this non-test code: the clock seam is
  the design. The bound uses no timer and no context deadline, only a comparison of two clock
  readings, so `project_realtime_bound` has nothing to flag in it. `project_testclock` and the
  test half of `project_realtime_bound` apply to the bound's test, which reads no wall clock and
  arms no real timer; the gate runs both
- [ ] ⬜ **Task 2.2**: the default bound's value and its reason, written in the code's comment: the
  bound is far above any honest wait of a world whose time is a fake clock, since such a wait ends
  when goroutines have run, which takes milliseconds to seconds on a loaded runner under the race
  detector, so a slow honest run is not made red; a run that waits longer than the bound is
  waiting for something no goroutine of the process will give it. The value is not chosen yet.
  Two minutes is the working figure, and it is fixed only after the longest honest `Poll` is
  measured across every consumer that uses it: the kit's own tests and each repository that takes
  the kit, found by a search of each. A consumer with an honest wait above the default goes red
  on upgrade, so that reach is part of the value. The kit is public, so a consumer outside the
  organisation cannot be searched: its reach is unknown, the default's reason must stand on its
  own, and a consumer with a longer honest wait passes its bound through `PollWithin`. The
  duration of a test bounds the waits inside it from above, which is the safe direction, so the
  longest test duration among a consumer's tests that use `Poll` is a floor for the default and
  is written as a floor, not a measurement. Read so far from a consumer's passing test logs: the
  longest test that calls `Poll` directly took 3.55 s, while the longest of any of its tests took
  92.33 s. That test's own body holds no `Poll` and calls no helper that holds one, but the
  helpers its setup reaches are unread, so it may still hold one, and two minutes is only 30
  percent above it. Among the tests in the files that call a helper holding a `Poll`, the slowest
  other test took 12.05 s, and the two next slowest tests overall (88.9 s) hold no `Poll` as
  read. The default stays unfixed until the setup of the 92.33 s test is read. These figures are
  from the logs held, passing runs only; a loaded host is unmeasured
- [ ] ⬜ **Task 2.3**: the whole gate on the head

### Phase 3: release

- [ ] ⬜ **Task 3.1**: the change is additive (new exported identifiers), so it is released as a
  new minor version, `v0.20.0` unless another change lands first, with the name written here once
  it is known. The new exported identifiers are `PollWithin`, `PollSeenWithin` and `PollBound`

## Success Criteria

- [ ] The test of Task 1.1 is seen red on today's code and green with the bound
- [ ] A consumer can pass its own bound, and the default's reason is written in the code's comment
- [ ] The default bound is not fixed until it is measured across every consumer of `Poll`
- [ ] No existing test of `Poll` changes its meaning
- [ ] The whole gate passes, every step

## Delivery & Milestones

- Not delivered
