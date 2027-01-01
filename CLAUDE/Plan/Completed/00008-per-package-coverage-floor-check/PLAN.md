# Plan 00008: per package coverage floor check

**Status**: Complete (e9e00327)
**Created**: 2026-12-27
**Owner**: repository-owner
**Priority**: Medium

## Overview

The gate's coverage stage judges one number: go-qa-ci runs the module's tests with
`-coverpkg=./...` and compares the merged total with `coverage.fail_under_statements`
(`qa/go-qa.toml`, 90). A package whose own tests cover little passes while the other packages' tests
reach it: issue 63 found six packages under the floor on their own, and each had to be found by a
hand measurement. Plans 00005 and 00007 brought the last two (`qakit/cmdmain`, `qa/driver`) over.

Root problem: the floor is judged on a total that other packages' tests lift, so a package can be
unproved by its own tests and the gate stays green. What stops it coming back: the gate fails when
any one package, measured on its own tests, is under the floor.

This plan is read only: what the check needs and what it checks. It writes no code.

## Goals

- The gate fails when a package of the module (the root module and `qa`), measured on its own
  tests alone, covers fewer statements than the floor, and names the package and its percentage.

## Non-Goals

- No lowering of the floor, no exemption list, no suppression: a thin `main` is held to the floor
  like any package (Plans 00005 and 00007 do that with a seam).
- No change to the total check, which stays.

## What it needs

go-qa-ci v0.15.0 has the setting (release notes and `docs/runners.md` at that tag):
`coverage.per_package = true`, off by default, makes the coverage stage run the measured packages
once more, each on its own tests and its own statements, and fail every package below
`fail_under_statements`, naming it with the whole-suite figure beside it. A package with statements
and no test is at 0.0 and fails; a package with no statement is not judged; it applies in full and
`--changed` runs. The kit pins go-qa-ci v0.14.0 (`qa/go.mod`, the `tool` directive), which has no
such setting. So the check needs two things:

- the pin moved to v0.15.0, which is its own unit with its own readers (a change of the pinned
  tool, its `go.sum` lines, and the gate run on it); and
- `per_package = true` in the `[coverage]` table of `qa/go-qa.toml`, at the floor already there (90).
  Turning it on tightens the gate and loosens nothing: it is turned on only once no package is under
  the floor, with no exemption list. The kit's CI does not shard its test run (`.github/workflows`
  holds no shard), so the check is judged there; a sharded run would not be judged, and go-qa-ci
  says so.

A kit command under `qa/` that measures each package itself would run the tests a second time and
would be a second place that holds the floor; the setting is the one place, so it is the plan.

## Tasks

### Phase 1: measure first

- [x] ✅ **Task 1.1**: every package of both modules is measured on its own tests (`go test -cover`
  of each package, no `-coverpkg`, one process, packages one at a time) on `main`, and the plan
  names the list of packages under the floor, so the first run of the check is not a surprise. A
  package found under it is fixed first, on its own branch, plan first, test first. Measured on
  `main` 7be3d646, 39 packages, no race: none is under the floor. The lowest are `fsx` 90.2,
  `reexec` 91.8, `testconn` 92.3, `qa/rules` 92.6, `ttyecho` 92.7 and `proc` 93.0; `qa/driver` is
  94.1, `execx` 94.2, `hostvars` 94.3, `qatrees` 94.3 and `gitx` 94.4; the other 28 are 95.4 to
  100.0 (`cmdmain` 100.0). The first run of the check with the setting on would pass today.

### Phase 2: the pin and the check

- [x] ✅ **Task 2.1** (landed on `main` 54f9c0a7; the forge's gate was green on both
  architectures on the landing merge): the pin moves to go-qa-ci v0.15.0 in `qa/go.mod` and
  `qa/go.sum`; the changelog from v0.14.0 to v0.15.0 is read and anything besides the setting that
  changes a verdict is named. Read between the two tags (a file comparison of the module at v0.14.0
  and v0.15.0, and the changelog): the coverage code changes in three ways: the setting; the
  test-output reader that now also keeps each package's reported coverage; and the stage that
  gathers a module's coverage problems in one place. With the setting off that last change is
  output-only: the whole-suite judgement keeps its text and its pass or fail, and the nested
  module is still only noted. No other verdict changes. The change is one line of `qa/go.mod` and
  two added lines of `qa/go.sum` (the v0.14.0 lines stay), the sums the ones the public checksum
  database holds. The gate passes with the setting still off: shown by the forge's run on the
  landing merge (its own unit and readers).

- [x] ✅ **Task 2.2**: once Task 1.1 lists no package under the floor and Task 2.1 has landed,
  `per_package = true` is turned on in `qa/go-qa.toml`, and shown red on a package whose own tests
  are cut down (a planted fault in a fresh copy, seen failing with that package named), then
  reverted. The first run with the pin and the setting on records the tool's own figures for the
  lowest packages (`fsx`, `reexec`, `testconn`, `qa/rules`) from a fresh copy and from the gate on
  both architectures of the forge (its amd64 and arm jobs), and says whether any differs from the
  list of Task 1.1, which is a hand run: the tool's count settles the closeness, and a package
  under the floor by it is fixed first. Shown in a fresh copy of `main` 54f9c0a7 with
  `per_package = true` under `[coverage]` beside the floor and the coverage step alone (`go-qa`
  with `-t coverage`): untouched, the step passes; with the test files of `duration` deleted it
  fails naming `duration` at 0.0% on its own (whole suite 95.7%); with two of the five test files
  of `stdinread` deleted it fails naming `stdinread` at 80.0% on its own (whole suite 95.4%); each
  the only error, the whole-suite figure above the floor in both, so only the new check caught
  them; each fault was planted in a copy and the copies were removed.
  The tool prints a package's figure only when it is under the floor. The cold run with the
  setting on took 8m43 on the dev machine under load (the slowest package alone, `qa/rules`, 194.7
  s on its own tests). On the forge the go-qa jobs with the setting on took 3m51 on amd64 and 3m54
  on arm, against 4m04 and 2m29 with it off; the coverage stage alone took 34.4 s on amd64 with
  it on and 0 s with it off (read as the stage reusing the test step's run), so the setting
  costs about half a minute there and no job came near a limit. To see the tool's own figures
  for the lowest packages the floor was raised to 93 in a scratch copy of `main` 54f9c0a7 only (a
  measurement trick, never a setting and never committed): the tool named `fsx` 90.2, `reexec`
  91.8, `testconn` 92.3 and `ttyecho` 92.7 on their own tests, the whole suite at 95.8, the same
  figures as the hand list of Task 1.1, so none differs. Landed on `main` 82a6f9b0.

- [x] ✅ **Task 2.3**: the gate on the landing merge passes with the check on, on the forge: the
  go-qa jobs of both architectures were green on the landing merge 82a6f9b0.

- [x] ✅ **Task 2.4** (landed on `main` e932add1): the `go.sum` of `qa` held the sum lines of
  go-qa-ci v0.11.0, v0.13.0 and v0.14.0, which no module in the build needs and `go mod tidy -diff`
  names; the `mod` step never saw them because it runs on the root module only. `go mod tidy` in
  `qa` removed exactly six lines, the two sum lines each of v0.11.0, v0.13.0 and v0.14.0 (nothing
  added; the two lines of v0.15.0 stay; `qa/go.mod` is unchanged), and `go mod tidy -diff` and
  `go mod verify` are then clean in `qa`; the gate was green on both architectures of the forge on
  the landing merge (amd64 4m42, arm 3m45). Until `qa` is a named module (Task 2.5) nothing guards
  `qa/go.sum` against the same drift; the `mod` step is the check that keeps them out from then on.

- [x] ✅ **Task 2.6** (landed on `main` dda16348; its secret field reason test is seen red in
  Task 2.7): the `qa` module is clean under the steps that name it once Task 2.5 names it.
  The scratch gate of Task 2.5 stopped at its detector stage on 15 findings, all in `qa/rules`,
  each fixed in the code and none excused (no suppression, no exemption, no per-path exception):

  - `errcheck`, three unchecked type assertions of a switch clause to a case clause in
    `exitanswer.go` (`markSwitch`, `onlyPositiveCases` and `collect`): the clauses of a switch
    body are taken by one helper that walks the body with `ast.Inspect` and keeps each
    `*ast.CaseClause` it meets, so no branch is written for a clause that cannot occur;
  - `exhaustive`, three switches on a token in `exitanswer.go` (`comparesSignalOut` twice,
    `flipComparison`): the tokens that matter are six comparison operators among some ninety token
    kinds, so each switch becomes a list of the six operators and two maps, the least constant a
    comparison of the `Code` field may name and the mirrored operator. The answer for an operator
    not in them is the function's stated contract (false, and the operator itself for the mirror),
    held by a test over the six comparison tokens and one token that is not a comparison, and shown
    red once by a planted fault (the `>=` row dropped from the floors, the rule's cases failing by
    name), then reverted;
  - `predeclared` and `revive`, the parameter `min` of `isNonNegativeConst` in `exitanswer.go`,
    renamed `least`;
  - `unused` and `deadcode`, `isFromChild` in `childexit.go`: added with the first version of the
    rule and never called, so deleting it changes no verdict. Whether the rule's tracking of a
    child's code should stop at a `term.FromChild` call would loosen the rule and is not decided
    here;
  - `unused`, the `reason` field of the liveness allowance row and of the secret field row: each
    table gets the test that holds every other allowance table to a reason, and the test is shown
    red once for the liveness table (a row with an empty reason planted, the test failing by
    name), then reverted; the same for the secret field table is shown after the answer on the
    guard that refused its planting script. The rule's diagnostics do not quote a row's reason: it
    is the table's record for the person who reads the table, and the test holds it, as for the
    other allowance tables;
  - `unused`, the constants `newFn` and `newEnvFn` in `table.go`: deleted, no reader;
  - `go-deps`, `qa/go-deps.allowlist` is written for the `qa` module: one row for each module its
    `go.mod` requires, indirect modules included as the root allowlist has them, each with the
    reason it is needed, taken from the importing chain `go mod why` names, a fact and not a guess.

  The unit is shown by the scoped `golangci` and `deadcode` steps clean on `qa/rules` and the
  `go-deps` step clean on `qa` (a scratch copy with `qa` named), `TestExitAnswer` green on the new
  fixture cases, and each of the five rows of the comparison tables (the `>=`, `>` and `==` floors,
  the `>` and `<=` mirrors) dropped in turn, each turning a rule case red by name and green again
  restored; the gate on the forge was green on both architectures on the landing merge. The
  secret field reason test is the one proof not yet seen: it is unproven until a tooling answer
  arrives and its plant is shown red then.
  Task 2.5's whole gate with `qa` named passed every step, and its run at floor 93 named
  `qa/rules` by name: the per-package check reaches `qa`.

- [x] ✅ **Task 2.5** (landed on `main` 5ee2a320, the `modules = ["qa"]` line of `qa/go-qa.toml`;
  proofs: the whole gate with `qa` named in a scratch copy, every step passed (f355); the floor at
  93 with and without `qa` named (f360 runs A and B); the whole gate on the line's own head,
  every step passed (f365); and the forge's CI run 52085110925 on the landing merge, green on
  every job): the gate measures the `qa` module's packages and does not judge them: the
  tool reports the coverage of a module that holds the analyzer driver and is not named under
  `modules` as a note ("outside the threshold"). The kit's `qa` module holds the rule library and
  the driver it ships, so that note leaves it unjudged. The `qa` packages stand at `qa/rules` 92.8,
  `qa/driver` 94.1 and `qa/internal/fzfbind` 100.0 on their own tests (`go test -cover` of the
  three, the gate printing no per-package line when `qa` is named at floor 90; Task 1.1 listed
  `qa/rules` at 92.6 and `reexec` at 91.8 before tests were added; `reexec` stands at 91.9 now),
  none under the floor. The tool already judges a module that is named under `modules` (the
  top-level key of `qa/go-qa.toml`, `modules = []` by default, a list of module directories
  relative to the root), so no new setting is built: the kit names `qa` there, one home for the
  rule. That brings every step that loops the modules (`golangci`, `build`, `mod`, the scans, the
  analyzers) to `qa` as well as the coverage step, so the unit shows first, in one scratch copy of
  `main` with `modules = ["qa"]` added and nothing committed, one full gate in one process: which
  steps ran on `qa`; every finding by name, each fixed first; and that `per_package` judges
  `qa/rules`, `qa/driver` and `qa/internal/fzfbind` (shown by the floor raised to 93 in that
  copy: `qa/rules` at 92.8 then fails by name instead of being noted). Only then does the line
  land, as its own unit with its own readers. Until then the floor of that module is kept by
  review. Tasks 2.4 and 2.6 come first: the `mod` step on `qa` failed on the old sum lines, and
  the first scratch gate named findings in `qa` that Task 2.6 fixes.

  What a whole gate with `qa` named has shown so far: in a scratch copy with `modules = ["qa"]`, at
  the code of e3fd0353, which `main` 00ac041a carries, `go -C qa tool go-qa --root .. run --no-fix`
  passed every step it lists: `fmt`, `record`, `suppression`, `summary`, `docs`, `ci`, `golangci`,
  `analyzers`, `deadcode`, `go-deps`, `vuln`, `mod`, `build`, `test` and `coverage`. That shows the
  gate passes with `qa` named; it does not itemize which step ran on `qa`.

  The same whole gate in a scratch copy of `main` 0ead1e7c with `modules = ["qa"]`, one process,
  passed every step it lists (the same fifteen; `ast-grep` skipped, as no `sgconfig.yml` is
  committed), `test` in 4m17 and `coverage` in 1m38. `go test -cover` of the three `qa` packages
  on their own tests gave `qa/rules` 92.8, `qa/driver` 94.1 and `qa/internal/fzfbind` 100.0.

  Two further runs of the whole gate in a copy of that `main` with the floor at 93:

  - With `qa` named, `coverage` failed. Of the `qa` packages it named `qa/rules` (92.8 on its own,
    93.0 for the whole `qa` suite) and not `qa/driver` or `qa/internal/fzfbind`; it named the four
    root packages below as well. So `per_package` judges the `qa` packages by name once `qa` is
    named.
  - With `qa` not named, `coverage` failed on the root module's packages alone and printed
    `qa/rules` as a note, "not judged: outside the threshold". So the `modules` line is what moves
    `qa` into the judged set.

  The prediction made before these runs said the root module's packages would not be touched by
  the floor. That was wrong: the floor is one number for every package, and four root packages
  stand below 93 on their own tests: `fsx` 90.2, `reexec` 91.9, `testkit/testconn` 92.3 and
  `ttyecho` 92.7 (the root suite as a whole 95.8). No clean pass at 93 was shown and none is
  proposed; the floor stays 90. `fsx` stands 0.2 above that floor, so removing a test there may
  fail the gate.

- [x] ✅ **Task 2.7** (plant 4cc39a9c, revert e9e00327): the test that holds a reason on every
  row of the secret field allowance table of `qa/rules` is shown red once, by a planted row with
  an empty reason, as the same test was for the liveness table (Task 2.6). The plant failed
  `TestEverySecretFieldHasAReason` by its message on both architectures and nothing else; the
  revert's tree equals that of `main` and the forge run of it passed on both architectures.

## Success Criteria

- [x] No package of the module is under the floor on its own tests, shown by Task 1.1.
- [x] The gate fails, naming the package, when one is; shown by the planted fault of Task 2.2.

## Delivery & Milestones

- The pin (go-qa-ci v0.15.0) landed on `main` at 54f9c0a7 and the setting `per_package = true`
  at 82a6f9b0; the `qa/go.sum` tidy at e932add1; the lint and allowlist fixes of `qa` at dda16348.
  The `qa` module is named under `modules` at 5ee2a320 (Task 2.5). Task 2.7 is done.
