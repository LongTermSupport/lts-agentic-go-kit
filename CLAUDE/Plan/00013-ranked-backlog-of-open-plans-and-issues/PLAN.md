# Plan 00013: ranked backlog of open plans and issues

**Status**: Blocked (every open rank waits on something outside this checkout; see Task 1.2)
**Created**: 2026-12-30
**Owner**: dev
**Priority**: Medium

## Overview

One list of what is open in this repository: each open plan and issue, marked `IN PROGRESS`,
`TODO` (ranked) or `CLOSE` (with the reason). Each plan stays the record of its own tasks; this
list holds only the order and what each item waits on.

The repository has no branch but `main`, and no open pull request.

## Goals

- Each open plan and issue has a mark, and each mark that is not obvious has its reason.
- The list is worked from the top, and an item leaves it when its own record closes.

## Non-Goals

- Restating a plan's tasks or an issue's text.

## The list

| Rank | Item                                                                                           | Mark        | What is left, or why it closes                                                                                                                                    |
| ---- | ---------------------------------------------------------------------------------------------- | ----------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1    | [Plan 00012](../00012-workflow-pins-and-the-module-tag-name-the-same-release/PLAN.md)          | IN PROGRESS | Task 2.3: go-qa-ci compares the `qa/go.mod` release with the commit the workflows name; then this repository adopts that release and proves a planted move fails. |
| 2    | [Plan 00001](../00001-extract-kit-from-fedora-desktop/PLAN.md), Task 4.5                       | TODO        | Turn on the bash-limits gate. The task records it as blocked on `CLAUDE/Plan/mkplan.bash`; whether the current file still fails is to be tried first.             |
| 3    | Plan 00001, Task 6.1                                                                           | TODO        | The review's fixes are `fa5cf08`, but its list of findings is not in the repository, so the acceptance line needs a fresh independent review pass.                |
| 4    | [Plan 00009](../00009-leakcheck-poll-gives-up-where-the-world-is-never-idle/PLAN.md), Task 3.2 | TODO        | Measurements of the default poll bound in consumers' runs. Waits on runs outside this repository.                                                                 |
| -    | [Plan 00003](../Completed/00003-publish-qa-plumbing-kit/PLAN.md)                               | CLOSE       | Closed: the packages are published, both consumers import them and neither holds a copy.                                                                          |
| -    | [Issue 6](https://github.com/LongTermSupport/lts-agentic-go-kit/issues/6)                      | CLOSE       | Done: the record holds only the `execx` G204 entry, with the ratchet at one (`b13e7ea`).                                                                          |

Waiting on the repository owner, in Plan 00001: the release key (Task 3.1) and the mutation
threshold (Task 4.4). Its Phase 5 is carried out in the consuming repository.

## Tasks

### Phase 1: work the list

- [x] ✅ **Task 1.1**: Close the two `CLOSE` items: issue 6 with its evidence, and Plan 00003 moved
  to `Completed/`.
  - Acceptance: the issue is closed and the plan index shows Plan 00003 completed.
- [ ] ⬜ **Task 1.2**: Carry ranks 1 to 4 in order, each under its own plan.
  - Acceptance: each is done, or its plan says what it waits on.
  - Blocked: rank 1 waits on a review of the next planted fault and on a hold on runs; rank 2 on
    a slot for a heavy local job; rank 3 on an independent review pass, which needs a helper agent while
    helper agents are on hold; rank 4 on runs outside
    this repository.

## Success Criteria

- [ ] No item marked `TODO` or `IN PROGRESS` here can be worked from inside this repository.

## Delivery & Milestones

<!-- Curated milestones + delivery commit hashes only (git is the SSoT for
     "when" — do not add dates). The blow-by-blow activity log lives in
     JOURNAL/YYYY-MM-DD/<entry>.md — see CLAUDE/PlanJournalling.md. -->
