# Plan 00009: leakcheck poll gives up where the world is never idle

**Status**: Blocked (Task 3.2 waits on runs outside this repository)
**Created**: 2026-12-27
**Owner**: repository-owner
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

- [x] ✅ **Task 1.1**: a test of `Poll` on a world with a goroutine in the network poller (a
  listener with an accept pending) and a condition that never holds. The test first asserts that
  `Idle` is false in that world, and only then waits: on an idle world `Poll` already fails today,
  so without the assertion a result would say nothing about the defect. The condition counts its
  reads and fails the test by name after a count far above any honest wait, so that on today's
  code the test is red and does not hang. It is the same wait before and after the fix: today
  `Poll`, red by the counting condition; after the fix `pollWithin` with a stepping clock (Task
  2.1), green at the bound, the counting guard staying so that a broken bound still cannot hang.
  Show it red on today's code, and the sweep of the repository's other waits of the same kind
  (none are expected in the kit) before any fix. Done: the test was red in a forge run
  (52152294902) on exactly that test, and the sweep found no other wait of the kind: the loops that
  yield are the package's own, two bounded loops of its tests, and the text of a rule's message

### Phase 2: the bound

- [x] ✅ **Task 2.1**: `PollWithin(tb, bound, cond)` and `PollSeenWithin(tb, bound, cond, seen)`,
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
  arms no real timer; the gate runs both. Done: the test of the bound was green in a forge run
  (52153138762); a plant that passes the bound so that it never fires was red in a forge run
  (52153614279) on exactly that test, and the revert's tree equals the tree it was planted on
- [x] ✅ **Task 2.2**: the default bound's value and its reason, written in the code's comment: the
  bound is far above any honest wait of a world whose time is a fake clock, since such a wait ends
  when goroutines have run, which takes milliseconds to seconds on a loaded runner under the race
  detector, so a slow honest run is not made red; a run that waits longer than the bound is
  waiting for something no goroutine of the process will give it. The value is a
  working figure of two minutes, set against the longest honest `Poll` read in every consumer
  that uses it: the kit's own tests and each repository that takes the kit, found by a search of
  each. A consumer with an honest wait above the default goes red on upgrade, so that reach is
  part of the value. The kit is public, so a consumer outside the
  organisation cannot be searched: its reach is unknown, the default's reason must stand on its
  own, and a consumer with a longer honest wait passes its bound through `PollWithin`. The bound
  counts from the call of one `Poll`, and a `Poll` lasts no longer than the test it sits in, so
  the longest whole test among a consumer's tests is an upper bound on every `Poll` in them. The
  reason for two minutes is that it is above the longest whole test that holds a `Poll` in the
  passing forge job logs of the one consumer that uses it (92.33 s, over 33 logs on both
  architectures; no passing test in them reached 120 s), so no `Poll` of those tests can reach
  it. The margin of that whole test is about 1.3 times, the worst case, since the `Poll` is only
  a part of its test. A bound is judged only while the world is not idle, so a bound reached is a
  named failure and never the package's watchdog. The longest test that calls `Poll` directly
  took 3.55 s and the slowest other test in the files that call a helper holding a `Poll` took
  12.05 s, so the real margin is likely far wider, but the time of that long test's setup is
  unmeasured, and this argument needs no measurement of it. The reach
  is the logs held, passing runs only; a loaded host is unmeasured, and a consumer outside the
  organisation is unknown. The value stays a working figure, and a longer test found in any
  later read moves it. Done: the value and its reason are written in the comment of `PollBound`,
  which says the value is a working figure
- [x] ✅ **Task 2.3**: the whole gate on the head. Done: CI run 52161092527 on the branch of the
  merge that carries the bound passed every step in both architecture jobs (161294009157 and
  161294009382), and Public safety run 52161092519 passed

### Phase 3: release

- [x] ✅ **Task 3.1**: the change is additive (new exported identifiers), so it is released as a
  new minor version, `v0.20.0`, an annotated signed tag on the merge that carries it. The new
  exported identifiers are `PollWithin`, `PollSeenWithin` and `PollBound`. Done: the CI of the
  push to `main` (52161416997) and of the tag (52161716251) passed

- [ ] ⬜ **Task 3.2**: after the release, close the gap the default leaves: measure the time the
  setup `Poll`s of the longest test take by their own, and the longest `Poll` on a host more
  loaded than the forge's, in the consumer's runs on both architectures. If a `Poll` is found
  within reach of the default, the default moves in an additive release. Measured on the three
  consumers the search of the organisation's code found on this date (35 files, 1 file, 1 file).
  In the first, four passing main runs, each with its two job ids:
  52148163995 (161252674500, 161252674565), 52147234278 (161249701667, 161249701687),
  52143910774 (161239046277, 161239046313) and 52117383703 (161154116876, 161154116886).
  The longest whole test of them is
  89.22s (a queued-mail test of its wiring package, job 161249701687), against the default of
  120s: a margin on those runners, not a proof. In the second, run 52189891779 (161386914371,
  161386914330), the longest test is 0.10s. The third has no caller of `Poll`: its hits are a
  table of import paths and the rule's tests. Not measured: each setup `Poll` by itself, a
  loaded host, any private repository

  - Blocked: the two measurements need instrumented runs in a consumer's repository and a run on
    a loaded host, and neither is made from this repository. The default stays the stated working
    figure.

## Success Criteria

- [x] The test of Task 1.1 is seen red on today's code and green with the bound: runs 52152294902
  and 52153138762
- [x] A consumer can pass its own bound, and the default's reason is written in the code's comment
- [ ] The default bound is above the longest whole test read in every consumer of `Poll`
- [x] No existing test of `Poll` changes its meaning: the diff of the package's test file from the
  first commit of this plan to the release removes no line
- [x] The whole gate passes, every step: run 52161092527

## Delivery & Milestones

- Released in `v0.20.0`, with the merge that carries Plan 00010. Task 3.2 and the check of the
  default against every consumer's longest test stay open
