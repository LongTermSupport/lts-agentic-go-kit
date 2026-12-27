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
  listener with an accept pending) and a condition that never holds. The condition counts its
  reads and fails the test by name after a count far above any honest wait, so that on today's
  code the test is red and does not hang. Show it red on today's code, and the sweep of the
  repository's other waits of the same kind (none are expected in the kit) before any fix

### Phase 2: the bound

- [ ] ⬜ **Task 2.1**: `PollWithin(tb, bound, cond)` and `PollSeenWithin(tb, bound, cond, seen)`,
  with `Poll` and `PollSeen` calling them at a named default bound. The bound is real elapsed time
  from the system clock, read only on a read of the condition that did not hold and found the
  world not idle, so an idle world still ends first, as before. The failure names the bound and
  says it ran out while the world was not idle
- [ ] ⬜ **Task 2.2**: the default bound's value and its reason, for both readers: the bound is far
  above any honest wait of a world whose time is a fake clock, since such a wait ends when
  goroutines have run, which takes milliseconds to seconds on a loaded runner under the race
  detector, so a slow honest run is not made red; a run that waits longer than the bound is
  waiting for something no goroutine of the process will give it. The value is two minutes; the
  longest honest Poll in the consumers' suites is not measured yet, and that measurement is owed
  before the value is fixed
- [ ] ⬜ **Task 2.3**: the whole gate on the head, then the readers by sha

### Phase 3: release

- [ ] ⬜ **Task 3.1**: a release only as a new minor version (new exported identifiers: additive),
  with its name read and approved in writing by the reader of the gate's tool, then the tag

## Success Criteria

- [ ] The test of Task 1.1 is seen red on today's code and green with the bound
- [ ] A consumer can pass its own bound, and the default's reason is written in the code's comment
- [ ] No existing test of `Poll` changes its meaning
- [ ] The whole gate passes, every step

## Delivery & Milestones

- Not delivered
