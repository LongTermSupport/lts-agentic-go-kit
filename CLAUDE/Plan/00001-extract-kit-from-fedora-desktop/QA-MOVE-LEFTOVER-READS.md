# Reads for the QA move: the 19 files that test `Leftover` before the exit code

fedora-desktop's QA runner, read at the public commit f811cdc4bd02 (paths below are under
`src-go/qa/`). The line numbers are at that commit and move with the code: they are not current
after the next fedora-desktop landing. Read only: nothing was run. This note answers one question
for the move onto the kit's `qakit/proc`: what changes for each caller.

## The change

The kit marks `Result.Leftover`, ends the process group and keeps the exit status when a command
exits non-zero with a surviving child (`execx/execx.go`). fedora-desktop's runner leaves `Leftover`
false in that case, so today a failing command with a child reaches the exit-code branch. A file
that tests `Leftover` first therefore changes only for a non-zero exit with a surviving child.
Two kinds of change: **R**, the return, exit or outcome changes; **T**, only the error text changes.

## R: the caller returns or decides something different

1. `cmd/qa-lock/main.go:190`: a wrapped command that exits N and leaves a child returned
   `outcome{runExited, status N}`; it now returns `runNotToAnExit` with the "left a process ...
   killed" line, and N is not passed on.
2. `helpertests/run.go:301`: a pytest exit 1 (a failed test, a fail verdict) with a child now
   returns `ExitCannotRun`, not the fail exit.
3. `plantests/run.go:383`: the same as 2: a code 1 with a child gives `noVerdict`, not a fail.
4. `hookhandlers/run.go:384`: a pytest exit 1 with a child gives `ExitCannotRun`, not the "a
   handler test failed" line; line 350 changes its text only.
5. `godeps/run.go:351`, through `cutShort`: govulncheck exiting with `govulncheckFound`
   (`ExitFailed`, with the vulnerability text) and a child gives the cut-short error and
   `ExitCannotRun`; the `go list` and `go mod vendor` steps at 174 change their text only.
6. `internal/semgrepreport/selftest.go:155`: the error comes before `Decode(res.Stdout)`, so a
   semgrep that exits non-zero with a report on stdout and a child is now an error, not a decoded
   report. Not read: whether a non-zero exit with output is meant there.
7. `vmtestmanifest/validator.go:50`: `Leftover` is tested before the output lines are read, so a
   validator that exits non-zero with its verdict lines and a child now returns an error and no
   verdict. Same reservation as 6.

Two edge cases, also R, only on a failing exit with a surviving child:

- `privatenames/publicrepos.go:125`: `git remote get-url` exiting `noSuchRemote` is tolerated at
  127; with a child it is now an error.
- `branchhygiene/run.go:140`: `git merge-base` exit 1 means "not an ancestor" (read at 209); with
  a child it is now an error.

Each is decided on purpose in the move: keep the old meaning by checking the exit code first, or
accept the error and say so.

## T: the error text only (an error either way)

`bashlimits/gitrun.go:60`, `branchdelete/run.go:200`, `discovery/list.go:93`,
`hiddenbindings/run.go:374`, `internal/gittree/gittree.go:108`, `nestedscratch/nestedscratch.go:156`,
`privatenames/main.go:234` (and 452 and 489, the bus status text for the teamchat busy exit),
`toolchain/versions.go:84` (the reason text) and `untrackedaudit/gitwork.go:51`: the message
becomes "left a process holding its output open" instead of "exited N: <stderr>".

`internal/cmdmaintest/cmdmaintest.go:77` calls `t.Fatalf` instead of parsing the child mark; only
a failing helper child that leaves a child reaches it, and none does. No change for any caller.

## What the existing tests cover

Nine of the 19 have a `Leftover` test today, each with a zero code: `qa-lock`, `helpertests`,
`hookhandlers`, `gittree`, `nestedscratch`, `publicrepos`, `privatenames/teamchat`,
`untrackedaudit` and `vmtestmanifest`. Eleven have none. (`privatenames` is one package with
several files among the 19, and it counts on both sides: `publicrepos_test.go` and
`teamchat_test.go` hold Leftover cases, and I found none for the git call in `main.go:234`.) The
eleven: `gitrun`, `branchdelete`,
`branchhygiene`, `discovery/list`, `godeps`, `hiddenbindings`, `cmdmaintest`, `semgrepreport/selftest`,
`plantests`, `privatenames/main` and `toolchain/versions`. The only fixtures that pair a failing
`Code` with `Leftover` are `changed/run_test.go:715` and `internal/judgedrun/judgedrun_test.go:29`,
and neither file is among the 19.

So each of the 19 needs one fixture of that shape: the fake runner returns
`Result{Code: N, Leftover: true}` and the test asserts the return or the error text above. The
seven R files first, in the same commit as the move.
