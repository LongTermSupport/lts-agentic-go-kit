# Plan 00001: extract kit from fedora-desktop

**Status**: In Progress (Phases 0 to 3, 4.1 to 4.3 done; `v0.25.1` is the newest tag. Open: 3.1's release signature (needs the owner's release key), 4.4 (the owner's mutants threshold), 4.5 (blocked on go-qa-ci issue 63), Phase 5 in fedora-desktop)
**Created**: 2026-12-04
**Owner**: repository-owner
**Priority**: High

## Overview

This repository becomes the home of the shared Go leaves of the LongTermSupport agentic tooling:
running processes, the terminal, prompts, files, git, shell words, durations, the clock seam and
the test helpers. Today they live in fedora-desktop under `src-go/internal/`, where fedora-desktop's
Plan 00270 ("go repo split") groups them as **kit**. That plan extracts three repositories, leaves
first: this one, then lts-agentic-teamchat (which requires this module), then lts-agentic-ccy
(which requires both). This plan is fedora-desktop Plan 00270's Phase 2, written from this
repository's side: what must be true here for the code to arrive, be released, and be consumed.

The code arrives as one clean initial commit of the tree as it stands at one named fedora-desktop
commit (no history carried; the owner's decision Q2 in Plan 00270). [HANDOVER.md](HANDOVER.md)
records that commit, where each source path landed, and how to read the earlier history in a
fedora-desktop clone. The repository carries only generic, install-independent code: no v1 bus
code, no path, unit name or constant of one installation.

## Goals

- Every kit package of fedora-desktop Plan 00270's INVENTORY.md lives here under
  `github.com/LongTermSupport/lts-agentic-go-kit`, with its tests, at or above the 90 percent
  coverage floor, green on go-qa for amd64 and arm64.
- A signed `v0.1.0` release that fedora-desktop, lts-agentic-teamchat and lts-agentic-ccy require
  at that pinned version.
- fedora-desktop builds every command it builds today from this module, then deletes its own copy
  in one plain commit; its history is never rewritten.
- The CI moves onto go-qa-ci's reusable workflows once they land, losing no gate.

## Non-Goals

- Any command or binary: this is a library module.
- Porting bash to Go, or redesigning an API during the move ("extract, then refactor": a change
  of API is its own later plan).
- Removing the v1 agent bus from fedora-desktop (its Plan 00282). No v1 code comes here.
- Anything teamchat-, ccy- or desktop-specific: such code stays with its owner and receives its
  values from the caller.

## Context & Background

- The package list, every cross-boundary edge and the order of cuts are in fedora-desktop's
  `CLAUDE/Plan/00270-go-repo-split/INVENTORY.md`; the CI each repository gets is in its `CI.md`.
- The kit group (INVENTORY.md): `clock` (the clock seam, `internal/clock`), `duration`, `execx`,
  `fsx`, `ghlogin`, `gitx`, `hostvars`, `reexec`, `shellword`, `stdinread`, `term`, `ttyecho`, `ui`,
  the generic halves of `sudo` and `systemd`, and the test helpers `fifotest`, `leakcheck`,
  `procend`, `testchild`, `testconn`, `unitsandbox`.
- External modules the kit packages use: `golang.org/x/...`, `charm.land/bubbles`,
  `charm.land/bubbletea`, `charm.land/lipgloss`, `github.com/charmbracelet/...`.
- Every repository installs and uses [go-qa-ci](https://github.com/LongTermSupport/go-qa-ci) for its
  QA and CI (the owner, Plan 00270 Q1). This repository calls its reusable workflows
  (`.github/workflows/ci.yml` and `public-safety.yml`), each pinned by full sha, and pins its tool
  in `qa/go.mod`; those files hold the current pin.

## Tasks

### Phase 0: repository setup

- [x] ✅ **Task 0.1**: Base files: README, MIT licence, `.gitignore`, `CLAUDE.md` with the project
  rules (Fail Fast, Defence Before Fix, Go tooling, public repository, QA before commits, CI gates
  main).
  - Acceptance: the files are on `main`.
- [x] ✅ **Task 0.2**: Hooks daemon at fedora-desktop's pinned version, full strict, with the
  planning workflow (`CLAUDE/Plan/`, `mkplan.bash`, plan QA with a blocking commit gate,
  journalling) and documentation QA.
  - Acceptance: `.claude/hooks-daemon/bin/hooks-daemon health` reports no error; the destructive
    git and sed probes are denied.
- [x] ✅ **Task 0.3**: Go module, placeholder package `kitinfo`, go-qa-ci pinned by `qa/go.mod`'s
  tool directive, `qa/go-qa.toml` with the 90 percent floor, an empty signed record.
  - Acceptance: `go -C qa tool go-qa --root .. run --no-fix` passes.
- [x] ✅ **Task 0.4**: CI (`.github/workflows/`): go-qa on amd64 and `ubuntu-24.04-arm`, the static
  cross build, gitleaks over the tree and history, the `PRIVATE_TERMS` denylist scan (failing
  without the secret), actions-qa-ci; on push to `main` and `ci/**` and on pull requests; actions
  pinned by sha.
  - Acceptance: a green run on `main`.
- [x] ✅ **Task 0.5**: Branch protection on `main`: the CI jobs required, signed commits, no force
  push, no deletion.
  - Acceptance: `gh api repos/LongTermSupport/lts-agentic-go-kit/branches/main/protection` shows
    each setting.

### Phase 1: prerequisites in fedora-desktop (owned there by Plan 00270 Phase 1)

These are on fedora-desktop's protected line; the import (Phase 2) has landed from them.

- [x] ✅ **Task 1.1**: fedora-desktop's boundary rule (`project_repo_boundary`, its Task 1.1) blocks
  with an empty ratchet: no kit package imports teamchat, ccy, a desktop or a v1 package.
  - Evidence: fedora-desktop's ratchet holds no kit row.
- [x] ✅ **Task 1.2**: The kit edges are cut there (its Task 1.2): the clock seam moved out of
  `teamchat` into the kit group, `stdinread` and `leakcheck` importing it; `sudo` split into the
  generic wrapper (kit) and the root path constants (their owners, the v1 ones staying with v1);
  `systemd` split into the generic `systemctl`/`systemd-run` wrapper (kit), the homeserver units
  (teamchat) and the Element scope (the desktop tools).
  - Acceptance: fedora-desktop's `go list -deps` of every kit package names only kit packages,
    the standard library and the external modules listed above.
- [x] ✅ **Task 1.3**: fedora-desktop's project rules are sorted by scope (its Task 1.4). The rules
  that guard kit code (for example the exec seam, the test clock, the wait delay, goroutine end,
  poll purity) are either upstreamed into go-qa-ci (Plan 00270 Q3) or listed for Task 2.5 here.

### Phase 2: receive the code

- [x] ✅ **Task 2.1**: The freeze gate row in fedora-desktop (its Task 2.1) is in place before the
  copy, so no commit lands in a kit tree there while it moves. The rows landed after the copy:
  one test file changed there in between (`ttyecho_test.go`), carried here with Task 2.8.
- [x] ✅ **Task 2.2**: The initial commit (`7e8e2e0` on `main`, naming fedora-desktop commit
  `a588f2e9e3df5291ad8ced8582810d22b4c08515`; gitleaks and the denylist scan passed in CI). fedora-desktop's plan-folder script `extract.bash kit`
  copies the kit paths, as they stand at one named fedora-desktop commit, into a clean clone of
  this repository on `ci/extract`. Before any commit it runs gitleaks and the private-names scan
  over the copied tree and fails if either finds something. The commit message names the source
  sha. No `git filter-repo`, no `git subtree`.
  - Acceptance: the commit is signed, gitleaks and the denylist scan pass in CI over the tree and
    the history, and the tree holds no v1 package or name.
- [x] ✅ **Task 2.3** (the packages are public at the module root; `kitinfo` is deleted): The layout and the module path. `internal/` cannot be imported from another
  module, so each kit package becomes a public package at the module root
  (`src-go/internal/execx` becomes `github.com/LongTermSupport/lts-agentic-go-kit/execx`; the clock
  seam becomes `.../clock`; the test helpers go under `.../testkit/<name>`). The full source to
  destination table is written into HANDOVER.md. `kitinfo` is deleted once real packages exist.
  - Acceptance: `go build ./...` and `go vet ./...` pass; HANDOVER.md lists every moved path.
- [x] ✅ **Task 2.4** (rewrite applied in `8a1918f`): The import rewrite, by a Go tool over `go/ast` and `go/printer`, never a text
  substitution. It lives in fedora-desktop (`src-go/qa`, beside `extract.bash`), because it runs
  on both sides: over the copied tree here (old fedora-desktop paths to this module's paths) and
  over fedora-desktop itself at the switch (its Task 2.5). It reads one mapping table, refuses an
  import it does not map that starts with the old module path, and leaves the files gofumpt-clean.
  - Acceptance: its tests in fedora-desktop cover a mapped import, an unmapped one refused, an
    aliased import and a dot import; over the copied tree, no file here imports
    `github.com/LongTermSupport/fedora-desktop/...`.
- [x] ✅ **Task 2.5** (the gate is green over the imported code on `main`, `ee63ff3`): The project rules that guard kit code (Task 1.3) run here: either from
  go-qa-ci at a pinned version, or from this repository's own `qa/rules` through a `qa/driver`
  named in `qa/go-qa.toml` (`[analyzers] module` and `driver`), each with its red proof against a
  `testdata` fixture.
  - Acceptance: `go-qa rules` lists every rule; deleting one rule's guarded construction from a
    fixture turns its test red.
  - Built: the 39 `generic` rows of fedora-desktop Plan 00270's `rule-scopes.tsv` (read at
    `origin/F44`) are in `qa/rules`, each with the `analysistest` fixture it was proven red and
    green on there, registered by `qa/driver`; `go-qa rules` lists all 39. The five rows whose
    tables name packages of every group (`SeamCommands`, `RealTimeBound`, `LivenessWord`,
    `SecretScrollback`, `StdinSeam`) keep only the kit's rows, an owner being a package path suffix
    (`execx`, `term`, `ui`), and `SecretScrollback`'s fixture is the kit's own source (a hidden
    prompt's answer). The rules judge no package yet: the task closes when the import has landed
    and the gate is green over it.
- [x] ✅ **Task 2.6** (`go mod tidy` and `vuln` pass in the CI gate on both architectures; the allowlist row waits on Task 4.3): The dependencies. Every external module is pinned in `go.mod` and checked by
  `go.sum`; `govulncheck` is clean. The go-deps allowlist (a reason per module, Plan 00270 CI.md)
  is added once go-qa-ci provides the gate (Task 4.3).
  - Acceptance: `go mod tidy -diff` is empty and go-qa's `vuln` passes.
- [x] ✅ **Task 2.7** (go-qa's `coverage` step is green on both architectures on every commit of `main`): Coverage. The moved packages meet the 90 percent statement floor as they
  did in fedora-desktop; the floor is never lowered to let the move in.
  - Acceptance: go-qa's `coverage` passes on both architectures.
- [x] ✅ **Task 2.8**: [HANDOVER.md](HANDOVER.md) is completed: the source sha, the path table and
  the history commands, checked by running each command in a fedora-desktop clone.
  - Acceptance: every command in HANDOVER.md prints the history of the path it names.
- [x] ✅ **Task 2.9**: The import is green and `main` fast-forwarded to it (`ee63ff3`; `main`
  refuses merge commits, so the branch was linear).

### Phase 3: release v0.1.0

- [ ] ⬜ **Task 3.1**: A release workflow on a `v*` tag, its actions pinned by sha: it checks that
  the tagged commit is on `main` and that CI passed on it for both architectures, then publishes
  a GitHub release with the source archive and `sha256sums.txt`, signed with the release key (as
  fedora-desktop's `release.yml` and `.github/actions/release-key` do). A library has no binary;
  "both architectures" is the CI verdict on amd64 and arm64 for the tagged commit, plus the cross
  build. A release tag is not human-gated; the repository's seat tags its own releases, signed, on
  a CI-green `main` commit an independent review approved. The owner's word (a verified human
  answer in the team's questions room): "Release tags must not be human gated. This is all highly
  AI driven stuff - human gating on this stuff is not useful or desirable. we need to be abel to
  rapidly get this stuff updated this is the goal of the extraction".
  - Acceptance: a dry run on a test tag in a fork publishes the archive, its checksum and its
    signature, and the signature verifies against the published key.
  - Built: the `release` job of `.github/workflows/ci.yml` (needs `go-qa` and `cross-build`, so
    both architectures' verdicts on the tagged commit; checks the commit is on `main` and the tag
    is annotated; publishes the source archive and `sha256sums.txt` with the tag's message as the
    notes). Open: the release key. Until the owner provisions one as a repository secret the
    signed annotated tag is the release's authenticity, and the signature asset waits.
  - Proven: the `v0.2.2` tag ran the job on a real tag and the release holds
    `lts-agentic-go-kit-v0.2.2.tar.gz` and `sha256sums.txt`.
- [x] ✅ **Task 3.2**: `v0.1.0` is tagged (signed) on a CI-green `main` commit (`ee63ff3`) and
  resolves through the module proxy; the GitHub release waits on Task 3.1.
  - Acceptance: `go list -m github.com/LongTermSupport/lts-agentic-go-kit@v0.1.0` resolves through
    the module proxy, and the checksum database records it.

### Phase 4: go-qa-ci's reusable workflows and the remaining gates

- [x] ✅ **Task 4.1**: Switch `.github/workflows/ci.yml` and `public-safety.yml` to go-qa-ci's
  reusable workflows, pinned by full sha (the pin when built was `62e7338`, go-qa-ci's pull
  request 31; `ci.yml` and `qa/go.mod` hold the current one). No gate is lost: the go-qa jobs on both architectures, the cross build, the
  public-safety scans and actions-qa-ci stay required. The required check names change (a called
  job reports as `<caller job> / <inner job>`), so `main` moves only once the owner has set branch
  protection to the names in `.github/actions-qa-ci.yml`'s `requiredChecks`.
  - Built on `ci/go-qa-ci-reusable`; waiting on the owner's protection change before `main` moves.
  - Acceptance: the required checks on `main` are the reusable workflow's job names, and a run on
    `ci/<topic>` reports each of them.
  - Evidence: the `ci/go-qa-ci-reusable` tip is an ancestor of `main` (`1c0ac1c`), and its CI and
    Public safety runs passed. Branch protection on `main` requires exactly the eight names
    `.github/actions-qa-ci.yml` lists (`actions-qa-ci`, `go-qa / Scope`,
    `go-qa / go-qa (ubuntu-24.04)`, `go-qa / go-qa (ubuntu-24.04-arm)`, `cross-build / Scope`,
    `cross-build / Cross build`, `public-safety / Secret scan (gitleaks)`,
    `public-safety / Denylist scan (tree and history)`), with signed commits required and force
    pushes and deletions refused, read from the branch protection API. (Those names carried no
    runner suffix; since go-qa-ci v0.3.0 the cross build and the scans do. The 2026-12-08 journal
    has the before and after.)
- [x] ✅ **Task 4.2**: Pin a go-qa-ci with linux/arm64 tool pins (its pull request 24) in
  `qa/go.mod`, and delete the arm64 tool-seeding step of `ci.yml`. Done with Task 4.1: `qa/go.mod`
  pinned `62e7338` then (`qa/go.mod` holds the go-qa-ci version it requires now) and the reusable go-qa job has no
  seeding step.
  - Acceptance: `go-qa (arm64)` passes with no seeding step.
  - Evidence: `go-qa / go-qa (ubuntu-24.04-arm)` is a required check on `main` and passed on the
    run of `1c0ac1c`.
- [x] ✅ **Task 4.3**: The go-deps allowlist gate, from go-qa-ci v0.2.0 (Plan 00270 Q3): `go_deps = true`
  in `qa/go-qa.toml` and `go-deps.allowlist` at the root, a reason per required module.
  - Acceptance: a module missing from the allowlist fails CI.
- [ ] ⬜ **Task 4.4**: Mutation testing on (`[tools] mutants`), held to a threshold the owner sets.
  The runner exists upstream and is off here; the threshold is the owner's, so it waits.
  - Acceptance: go-qa's `mutants` passes in CI.
- [ ] ⬜ **Task 4.5**: The bash-limits gate (go-qa-ci's, shipped in v0.2.0): this repository holds
  no bash beyond the daemon's own, and a bash file that appears is measured. go-qa-ci v0.7.0
  fixed the adoption route (https://github.com/LongTermSupport/go-qa-ci/issues/63): `--seed`
  then commit the allowlist with `bash_limits = true`. The seed works here (11 daemon-deployed
  files); the gate still fails on a `gqaci.bashlimits.masked` defect in the daemon's own
  `CLAUDE/Plan/mkplan.bash` (line 119), which no upgrade commit of this history names as
  daemon-owned. It waits on the hooks daemon fixing that file, or on the owner exempting it.
  - Acceptance: a bash file over the limits fails CI.

### Phase 5: fedora-desktop consumes the release (owned there by Plan 00270 Tasks 2.5, 2.6)

The steps, the pin, the order of the cuts and the gates are in
[PHASE5-RUNBOOK.md](PHASE5-RUNBOOK.md).

- [ ] ⬜ **Task 5.1**: fedora-desktop `require`s a released tag (`v0.4.0` was the pin of
  PHASE5-RUNBOOK.md, not the first release; the newest tag is `v0.22.0`), vendors it, adds its go-deps allowlist
  row, and rewrites its imports with the Task 2.4 tool while its old tree sits unused beside it.
  This repository's part: answer each defect it finds with a fix here and a patch release, never
  a change to the tag.
  - Acceptance: fedora-desktop's `go list -deps ./...` names this module at the pinned tag, and
    its `qa-all.bash` is green on its protected lines (amd64 and arm64).
- [ ] ⬜ **Task 5.2**: fedora-desktop deletes its kit tree in one plain commit, and its freeze gate
  refuses a commit to the deleted paths.
  - Acceptance: the deletion commit is on fedora-desktop's protected line, with no history
    rewritten.
- [ ] ⬜ **Task 5.3**: lts-agentic-teamchat and lts-agentic-ccy require a released tag (their own
  plans; `v0.4.0` was the first pin). A change they need here is a pull request here and a new release.
  - Acceptance: both repositories' `go.mod` require this module at a released tag.

### Phase 6: close

- [x] ✅ **Task 6.1**: An independent review over this repository's first release: the public
  API, the docs, and a public-safety pass by eye beside the scans.
  - Acceptance: every finding is fixed or recorded as an owner decision.
  - Done: the findings are in
    [261231-review-6-1-sonnet.md](subagent-reports/261231-review-6-1-sonnet.md), numbered 1 to 34,
    read from the code and not reproduced. Tasks 6.2 to 6.5 carried them.
- [x] ✅ **Task 6.2**: Behaviour findings 2 to 16.
  - Acceptance: each finding is fixed with its class held by the gate, or is shown wrong by a test.
- [x] ✅ **Task 6.3**: Comment and naming findings in Go files: 17 to 19, 22, 24 to 34.
  - Acceptance: each comment says what the code does; a rename, which breaks the API, is a
    decision recorded here.
  - Done: finding 31's names are kept, since a rename would break the exported API.
    `project_planpointer` refuses a comment or `Doc` that points at a numbered plan or review.
- [x] ✅ **Task 6.4**: Findings outside Go: 20 (the README package list) and 23 (a stale comment in
  `.github/workflows/ci.yml`).
  - Acceptance: both are fixed.
- [x] ✅ **Task 6.5**: Findings 1 (the plans' `Owner` field) and 21 (the README names the origin
  repository and the consumers).
  - Acceptance: the decision on each is recorded here.
  - Done: 1, the `Owner` field names a role, and the plan template says so. 21, the README stays:
    a public README may name public repositories, and every one it names is public.

## Dependencies

- **fedora-desktop Plan 00270**: Phase 1 (boundary rule, edge cuts, rule sort) gates Phase 2 here;
  its Tasks 2.1, 2.2, 2.5 and 2.6 are the fedora-desktop halves of Tasks 2.1, 2.2, 5.1 and 5.2.
- **fedora-desktop Plan 00282** (v1 agent bus removal, in progress): not a blocker. No v1 code
  comes here (Plan 00270 Q4). One kit package carries a v1 value today (`sudo`'s `AgentBus` root
  path) and the v1 packages use `execx`, `gitx`, `sudo` and `stdinread`: Task 1.2 leaves the v1
  constants with v1 in fedora-desktop. If 00282 removes v1 first, those constants go with it and
  the split is smaller; if not, fedora-desktop's v1 packages import this module at the pinned tag
  like any other consumer.
- **lts-agentic-teamchat** and **lts-agentic-ccy** depend on this repository: their extraction
  waits for `v0.1.0` (Task 3.2). This repository depends on neither.
- **go-qa-ci**: Tasks 4.1 to 4.5 follow its releases (the reusable workflows of its issue 23,
  the arm64 pins of its pull request 24, the upstreamed generic rules and gates).

## Technical Decisions

- **Public packages at the module root**, not `internal/`: other modules must import them.

- **Strict golangci baseline**: no `.golangci.yml` is committed, so go-qa-ci's bundled baseline
  applies unchanged; an exception is a signed record entry.

- **CI proves the change, and tests nothing the change did not touch**: `main`'s required checks
  must exist on every commit it moves to, so `ci.yml` has no path filter. Its first job,
  `changes`, measures the change from a commit CI already passed and picks a mode: docs only
  (every other job skipped, which counts as passed), scoped (go-qa's diff mode: the changed
  packages and their importers), or full. The full suite runs on a changed file under `.github/`
  or `qa/`, a root `go.mod`, `go.sum`, `go.work` or `go.work.sum`, or a `.golangci.*` file at
  any depth; on a tag push (`v*`); on a push to a `release/**` branch or a pull request from a
  `release/*` branch; and whenever there is no passed commit to measure from (a manual run, a
  `before` of all zeros, or a commit missing from the clone). A file the record's
  `docsOnly.paths` names counts as docs (none is named today).

- **The leak scan runs on every push**: `public-safety.yml` (gitleaks and the denylist scan, over
  the tree and the whole history) runs in full on every push of any branch or tag and on every
  pull request, with no path filter and no mode gate: a leak in documentation is still a leak.
  Neither a scan nor a CI run of a push is ever cancelled or replaced by a newer push (in both
  workflows each push run has its own concurrency group; only runs of one pull request
  collapse), so every commit `main` holds keeps its verdicts
  ([issue #3](https://github.com/LongTermSupport/lts-agentic-go-kit/issues/3)).

- **Docs-only pushes pass at once; CI tests only what changed**: the owner ruled on 4 Dec 2026
  that a docs-only push must pass at once and that CI tests only what changed, with the full
  suite at release points
  ([issue #2](https://github.com/LongTermSupport/lts-agentic-go-kit/issues/2)). Both workflows
  therefore keep their `actionsqaci.docsOnlyPush` exception in `.github/actions-qa-ci.yml`, each
  pointing at that issue.

- **Who may change the project record**: a seat never edits `qa/record.toml`; it asks the
  coordinator, who reviews the request and commits it. The daemon no longer write-protects the
  file: the owner's order of 2026-12-23 took it off the protected list for good, and the seat's one
  edit since then was made under that order. What still guards the file is the gate's record stage
  (the signed ratchet, which can only go down, and the model trust tiers) and the signed-commit
  check. The owner's
  words, a verified human answer to team question Q68: "can we have it so that you as coordinator
  can edit the file but never the seat itself. Just removing the exception is not clever but you
  shoudl be albe ot review a request and then handle it and jsut let me know when its
  happenign".

## Open Questions

- [ ] `standing_authorisations` ships with no authorisation enabled here (fedora-desktop enables
  `subagent-delegation`): enable it if the owner wants the same.

## Success Criteria

- [ ] Every kit package is here, green on go-qa for amd64 and arm64, at or above the floor.
- [ ] `v0.1.0` is released, signed, with its checksums.
- [ ] fedora-desktop, lts-agentic-teamchat and lts-agentic-ccy build from the pinned release.
- [ ] fedora-desktop holds the plain deletion commit of its kit tree, with no history rewritten.
- [ ] The CI runs on go-qa-ci's reusable workflows with no gate lost.
- [ ] Release-bound consequences: `v0.1.0` is this plan's release; nothing else is pending release.

## Delivery & Milestones

<!-- Curated milestones + delivery commit hashes only (git is the SSoT for
     "when" — do not add dates). The blow-by-blow activity log lives in
     JOURNAL/YYYY-MM-DD/<entry>.md — see CLAUDE/PlanJournalling.md. -->

- Phase 0 setup: `4ad25d6` base files, `9df646c` hooks daemon, `fb2add7` Go module and go-qa,
  `a6bed5d` CI, `ca96a75` this plan; first CI run green on `main` at `ca96a75`; branch protection
  on `main` applied after it (required checks, signed commits, linear history, no force push, no
  deletion, admins included)
