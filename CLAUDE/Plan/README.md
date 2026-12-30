# Plans Index

Structured plan-based development tracking. Each plan lives in a numbered
folder (e.g. `00001-feature-name/`) with a `PLAN.md` file.

## Plan Numbering

- Plans use 5-digit zero-padded sequential numbers: `00001-`, `00002-`, etc.
- Use kebab-case for folder names: `00001-add-authentication/`

## Active Plans

- [00001: extract kit from fedora-desktop](00001-extract-kit-from-fedora-desktop/PLAN.md) — In Progress: receive, release and hand over the kit packages
- [00003: publish qa plumbing kit](00003-publish-qa-plumbing-kit/PLAN.md) — In Progress: the QA commands' shared plumbing under `qakit/`
- [00009: leakcheck poll gives up where the world is never idle](00009-leakcheck-poll-gives-up-where-the-world-is-never-idle/PLAN.md) — In Progress: `leakcheck.Poll` ends by a named failure at a bound in a world with a goroutine in the network poller

## Completed Plans

- [00002: tui frame for every tool](Completed/00002-tui-frame-for-every-tool/PLAN.md) — Complete (`70de472`, `v0.4.0`): the shared title band, step bar and footer of actions (issue 11)
- [00004: fake clock keeps its own record](Completed/00004-fake-clock-keeps-its-own-record/PLAN.md) — Complete (`5fe90b4`, `v0.19.0`): `clock.Fake.Trace` returns the order of the fake's arms, cancels, fires and moves
- [00005: cmdmain meets the coverage floor on its own](Completed/00005-cmdmain-meets-the-coverage-floor-on-its-own/PLAN.md) — Complete (`e22e0cf3`): `qakit/cmdmain` tests its closed-stdout checks in-process and each failing step of `ReplaceFile` (issue 63)
- [00006: a test that swaps the std descriptors is refused](Completed/00006-a-test-that-swaps-the-std-descriptors-is-refused/PLAN.md) — Complete (`49942228`): a project analyzer refuses a test that changes the descriptors the test runner also uses
- [00007: qa driver meets the coverage floor on its own](Completed/00007-qa-driver-meets-the-coverage-floor-on-its-own/PLAN.md) — Complete (`7be3d646`): `qa/driver`'s entry point takes its dependencies so the package's own tests reach it (issue 63)
- [00008: per package coverage floor check](Completed/00008-per-package-coverage-floor-check/PLAN.md) — Complete (`e9e00327`): the gate judges each package on its own tests (issue 63), through go-qa-ci's per-package setting
- [00010: fake clock await sees a timer that lived briefly](Completed/00010-fake-clock-await-sees-a-timer-that-lived-briefly/PLAN.md) — Complete (`c59132e`): a test of the fake clock can wait for a timer armed since a mark, even one stopped before the test looked
- [00011: fake clock record names the timer that ended](Completed/00011-fake-clock-record-names-the-timer-that-ended/PLAN.md) — Complete (`09441c76`, `v0.22.0`): the line of a cancel and of a fire in the fake's record names the arming site of the timer that ended, so two timers at one due are told apart
- [00012: workflow pins and the module tag name the same release](Completed/00012-workflow-pins-and-the-module-tag-name-the-same-release/PLAN.md) — Complete (`bbf7ae9c`): a pin move's two tool steps are written down, and go-qa-ci `v0.17.0` refuses workflow places that name different commits

## Statistics

- **Total**: 12
- **Active**: 3
- **Completed**: 9
