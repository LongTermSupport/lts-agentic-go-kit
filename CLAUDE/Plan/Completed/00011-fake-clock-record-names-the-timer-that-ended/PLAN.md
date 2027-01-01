# Plan 00011: fake clock record names the timer that ended

**Status**: Complete (`09441c76`, `v0.22.0`)
**Created**: 2026-12-28
**Owner**: repository-owner
**Priority**: Medium

## Overview

`clock.Fake` keeps a ring of what happened to it, and `Trace` prints it for a test that failed
waiting for a timer. An arm's line says where the timer was armed. The line of a cancel and the
line of a fire say only the timer's due time, and two timers armed at one due share it. So when
one of two such timers is stopped, or fires, the record cannot say which one ended, and the reader
of a failed test is left to guess which of the two sites the code under test stopped.

The root problem is a record line that names its subject by a value that is not unique to it. What
stops it coming back is a line that carries the arming site and function of the timer it ended,
taken from the timer itself (the line prints the site; the function is kept in the event for a
reader of the struct), with a test that arms two timers at one due from two lines and checks
that each ending names its own. No analyzer expresses "a record line names its subject", so the
class is fixed here and held by that test and its plant.

## Goals

- The line of a cancel and the line of a fire name the arming site of the timer that ended, so two
  timers at one due are told apart
- The words each line already carries stay, so a reader or a test that looks for them still finds
  them; the site is added after the due time, so a reader that parses the line as the due time
  followed at once by the fake's reading must read the new form too

## Non-Goals

- No change to when a timer arms, fires or is stopped, to the ring, or to any exported identifier
- No record of which line called the stop: the line names the timer that ended

## Tasks

### Phase 1: the test first

- [x] ✅ **Task 1.1**: a test arms two timers at one due from two lines, stops the first, then
  advances the fake so the second fires, and checks that the cancel line names the first line and
  not the second, and the fire line the second and not the first. It is seen red on today's code
  by the forge run's id on both architectures, failing by assertion on the missing site. Done:
  the first form of the test, which stopped at its first report, was red in run 52200639619, and
  its two halves, reported independently, are both red in run 52201013655, on both architectures,
  with the test the only one failing

### Phase 2: the record

- [x] ✅ **Task 2.1**: a cancel and a fire are recorded with the timer's arming site and function,
  and the lines print the site after the due time. The test of Task 1.1 is green by run id, and
  no existing test of the record changes. Done: green in run 52201373757 on both architectures;
  no existing test file is changed
- [x] ✅ **Task 2.2**: a plant makes the cancel carry the site of another timer at the same due,
  and a second plant makes the fire carry the site of the first timer armed at its due. Task 1.1's
  test is red on exactly each, by run id on both architectures, and each revert has the tree of
  the green change. Done: run 52201688044 (the cancel plant) is red on both architectures on the
  report of the cancel half alone, and run 52202246293 (the fire plant) on the report of the fire
  half alone; each revert has the tree of the commit before its plant, and the first revert's run
  52202121040 is green
- [x] ✅ **Task 2.3**: the whole gate passes on the merge, every step. Done: run 52203006824 on
  the merge, both architectures, every step passed (fmt, docs, golangci, analyzers, deadcode,
  vuln, mod, build, test, coverage), and run 52203665575 on main after it

### Phase 3: release

- [x] ✅ **Task 3.1**: the change is released: the tag's text names the change, says no exported
  identifier changes, and says the printed lines of a cancel and of a fire gain the arming site
  after the due time, so a consumer that parses those lines must read the new form, the only one
  printed from this release; the tag name is given in writing before it is cut. Done: `v0.22.0`,
  a signed annotated tag on the merge, its run 52204002241 and the safety run 52204002365 green,
  the release job 161433723891 published the release

## Success Criteria

- [x] The test of Task 1.1 is seen red on today's code and green with the sites
- [x] The line of a cancel and the line of a fire name the timer that ended
- [x] No existing test of the record changes its meaning
- [x] The whole gate passes, every step

## Delivery & Milestones

- Released in `v0.22.0`
