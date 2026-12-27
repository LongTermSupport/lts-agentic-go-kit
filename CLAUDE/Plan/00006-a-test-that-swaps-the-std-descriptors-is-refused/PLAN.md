# Plan 00006: a test that swaps the std descriptors is refused

**Status**: In Progress
**Created**: 2026-12-27
**Owner**: dev
**Priority**: Medium

## Overview

A test that changes descriptor 0, 1 or 2 of the test process (a `Dup2` or `Dup3` onto it, a close
of it, an assignment to `os.Stdin`, `os.Stdout` or `os.Stderr`) changes what the test runner also
uses: while it holds, the test cannot print its own failure, and the result can depend on how the
runner connected the descriptors and on the order of the tests. Plan 00005 removes the one such test
in this repository by giving the code under test a descriptor parameter. This plan makes a later
test of the same shape refused by the gate.

The root problem is a test taking over a resource of the whole process, which it did not create and
cannot give back atomically. What stops it coming back is the blocking rule, with the design that
makes it unnecessary: the code under test is given the descriptor, never the process's own.

## Goals

- A project analyzer under `qa/rules`, run by the gate over the repository, reports in a test file:
  a `Dup2` or `Dup3` call (of `syscall` or `golang.org/x/sys/unix`); a `Close` of `syscall` or
  `unix` whose argument is not a descriptor the function itself opened (a constant, a parameter, a
  package variable: the helper of the first form closes the descriptor it is given, which is a
  variable at the call site and 0, 1 or 2 only there); `os.Stdin.Close()`, `os.Stdout.Close()` and
  `os.Stderr.Close()`; an assignment to `os.Stdin`, `os.Stdout` or `os.Stderr`, including through
  a pointer taken with `&os.Stdout` or kept in a package-level alias, and an `os.NewFile` of
  descriptor 0, 1 or 2 assigned over one; it is blocking.
- It is proved with `analysistest` against a fixture whose red case is the helper of the first form
  of the `qakit/cmdmain` tests verbatim, with the call that passes the stdout descriptor
  (commits `88323520` and `036d1de1`), and whose green cases are closing a file the test opened
  itself, `syscall.Dup` (a copy, not onto a descriptor), a `Dup3` in a file that is not a test, and
  the in-process tests of Plan 00005, so the two plans cannot disagree.
- "A descriptor the function itself opened" is decided by data flow inside one function and its
  closures: the argument is a local variable only ever assigned from the descriptor result of
  `Open`, `Openat`, `Creat`, `Dup`, `Socket`, `Accept` or `Accept4` of `syscall` or `unix`, or an
  element of an array or slice that the same function fills with `Pipe` or `Pipe2`, whether read by
  index or by a range variable; an increment, a compound assignment, an assigned element or an
  address taken ends it. The helpers of Plan 00005's tests (a descriptor closed in a cleanup after
  `syscall.Open`, the two ends of a pipe closed in a range loop) are that shape and stay green.
  A `Dup2` or `Dup3` is reported whatever its arguments, on purpose: the call alone does not say
  which descriptors the test owns. A `Close` of a file `os.NewFile` made from a descriptor the
  function did not open is reported, and so is a `Close` of a variable that is assigned
  `os.Stdout`, `os.Stdin` or `os.Stderr` anywhere in the function.
- What it sees is exactly the shapes above, including a variable descriptor in a close or a
  duplication; a descriptor changed by a route not named (Task 1.4) is not seen, and the fixture
  and the sweep claim no more than that.
- The repository is swept once with it on the final tests of Plan 00005 and found clean: there is
  no assignment to `os.Stdout` or the other two, and no `Dup2`, `Dup3` or std close, left in any
  test file; the files swept are named.

## Non-Goals

- No exemption mechanism and no suppression.
- Nothing outside test files.

## Tasks

### Phase 1: the detector

- [x] ✅ **Task 1.1** (landed on `main` 00ac041a): the fixture, with the first form as its red case
  and the allowed shapes (a `Dup` that makes a copy, a close of a descriptor the function opened,
  a `Dup3` in a file that is not a test) as its green ones, and the analysistest, shown red before
  any rule exists: it runs against an analyzer that reports nothing, and fails by the diagnostic the
  red case wants and does not get
- [x] ✅ **Task 1.2** (landed on `main` 00ac041a): the analyzer, registered with the others, the
  analysistest green
- [x] ✅ **Task 1.3** (landed on `main` 00ac041a: the gate refuses a finding in the root module's
  tests, and in the `qa` module's once Plan 00008 Task 2.5 names `qa`): the sweep of the repository,
  and the rule blocking in the gate. The full analyzer run over the whole repository and the tests
  of the whole `qa` module (which count the registered rules), the steps the forge makes, are part
  of the proof of any new analyzer, beside its own test and scoped lint: the proof of a new
  analyzer is the whole gate, `go -C qa tool go-qa --root .. run --no-fix`, every step it lists
  passed, run once `qa` is named under `modules`
- [ ] ⬜ **Task 1.4**: the routes the rule does not see (a descriptor changed by a call into a
  function in a file that is not a test, in this package or another; a `fcntl`; the raw system call
  spelling of a duplication: `syscall.Syscall` or `RawSyscall` and the `unix` equivalents with the
  duplication number; a call through a function value, as `closeFd := syscall.Close`; a std file
  kept in a struct field or handed to a function that closes it; an address of a std file taken in
  a file that is not a test; an `os.NewFile` file kept in a struct field and closed there) are a
  named gap, and the task decides each: a second rule that closes it, or a statement that it stays
  open, which is the owner's decision and not the agent's. The known example is the `reexec`
  package: the close of the file a helper process is given sits in `Helper.Given`, a file that is
  not a test, where this rule does not look; `Given` refuses a negative index and does not know
  how many files it was given, so an index past them is also named here

## The sweep

At `main` 00ac041a the 176 `_test.go` files that `git ls-files '*_test.go'` lists outside
`testdata` are analyzed with the rule on, and it reports nothing. Two numbers, two proofs: 148 are
in the root module, and the forge's analyzer step over `main` passed; 28 are in the `qa` module
(`qa/driver` 3, `qa/internal/fzfbind` 3, `qa/rules` 22), which `main`'s gate does not yet name, and
they were analyzed by the whole gate in a copy in which `qa` is named, which passed. By directory:
`clock` 3, `desktopenv` 1, `duration` 2, `execx` 14, `fsx` 4, `ghlogin` 2, `gitx` 26, `hostvars` 4,
`internal` 2, `qa` 28, `qakit` 21, `reexec` 4, `release` 5, `shellword` 2, `stdinread` 4, `sudo` 4,
`systemd` 3, `term` 3, `testkit` 12, `ttyecho` 1, `ui` 31. The 46 test files under `testdata` are
fixtures, not packages of the repository, and are read by the analysistest only. No test file has
an exemption.

## Success Criteria

- [x] The analyzer is red on the first form of the `qakit/cmdmain` tests and green on the
  repository.

## Delivery & Milestones

- Tasks 1.1 to 1.3 are on `main` 00ac041a; Task 1.4 is open.
