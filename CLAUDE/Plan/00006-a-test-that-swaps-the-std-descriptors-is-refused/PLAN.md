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
  duplication; a descriptor changed by a route not named (Tasks 1.4 to 1.8) is not seen, and the
  fixture and the sweep claim no more than that.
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
- [x] ✅ **Task 1.4** (the test of the count was seen red before the fix; the test that the
  child keeps its inherited environment was seen red with a planted fault, reverted): the file a
  helper process is given. `Helper.Given` in `reexec` returns a
  file made from descriptor 3 plus an index, and the helper closes it. It refuses a negative index
  and does not know how many files it was given, so an index past them names a descriptor that
  belongs to something else in the helper, and closing it is the hazard this plan exists for. The
  rule cannot see it: the call is in a file that is not a test and the count is known only when
  the helper runs. No detector can express it, so it is fixed conventionally and the class is
  said so: the parent tells the helper how many files it gave, `Given` refuses an index outside
  them, and the test that calls it with an index past them is red first, by the refusal it wants
  and does not get. The count is passed by the parent and read by the helper, so a new helper
  built on the same type has the check by construction and nothing is added per helper. A
  caller that passes a constant index is not judged, since the count is not known to the rule.
  What no rule can see stays open, and that is the owner's decision: a file
  made from a descriptor number that another function computes and a test then closes, because
  the number's owner is known only at run time. The instance is fixed, which is not an exemption
- [x] ✅ **Task 1.5** (the number is read by value, so a constant of the test's own that equals
  one of the package's is read too; `RawSyscall6` is read as the others; each read was seen red
  with its fixtures first and with a planted fault): the raw system call spelling. A `Syscall`,
  `Syscall6` or `RawSyscall` of `syscall` or `unix` whose number is one of the package's own constants `SYS_CLOSE`, `SYS_DUP`,
  `SYS_DUP2` or `SYS_DUP3` is read as the call it spells, by the same rule: a duplication onto a
  descriptor is reported whatever its arguments, and a close whose descriptor is not one the
  function opened is reported. A number that is not one of those constants (a variable or a
  computed value) is not read, since the numbers differ between platforms and a value held in a
  variable cannot be known: that part stays open, which is the owner's decision. A fixture red
  case for each spelled constant on the platform the gate runs, and a green case (a raw close of
  a descriptor the function opened), come first
- [x] ✅ **Task 1.6** (seen red with its fixtures first and with a planted fault; a local variable
  is followed when it is assigned once, anywhere in the function): the call through a function
  value. A local variable assigned once, at its
  declaration, `syscall.Close`, `unix.Close`, `syscall.Dup2`, `syscall.Dup3` or the `unix`
  equivalents, and never reassigned or had its address taken in the function, is read as the
  function it holds when it is called; so is a package-level variable that is only ever given
  such a function. A closure that itself calls the close is already judged by the existing rule.
  A function value that arrives as a parameter or from another function, and a variable that is
  reassigned, is not followed: that part stays open, which is the owner's decision
- [ ] ⬜ **Task 1.7**: a std file kept in a struct field or handed on. The hazard is the close or
  replacement of the descriptor through the field, not the store: a command's output field set to
  a std file is ordinary and a rule that reports every store would turn the tree red for a
  pattern that is not the defect. The first step is a count, by file and line, of the stores of a
  std file into a field across every test file of the module, read by search and written into
  this task. The rule is then decided by that count: report a store only when the same field is
  the receiver or the argument of a close or a duplication in the test files of the package, or
  say that it stays open, which is the owner's decision. A rule that reports every store is a
  widening with a false-positive rate that is measured before it lands. A std file handed to a
  function in another file that closes it is decided in the task too: a rule on the callee that
  records, for each function of the module, that it closes its parameter, or a statement that it
  stays open
- [ ] ⬜ **Task 1.8**: the routes decided without a rule: `fcntl` and an address of a std file
  taken in a file that is not a test. Each is read against the system's behaviour and the code:
  `fcntl` does not move a descriptor onto 0, 1 or 2 except after a close, which the rule already
  reports, and a file that is not a test is production code that this plan does not judge. What
  is found is written here, and a route that cannot be closed soundly goes to the owner as a
  statement that it stays open, with the reason; no allowance and no exemption stands in for it.
  Each task above that ends with a part left open says so in the words "stays open", which is
  the owner's decision. Every task from 1.4 to 1.8 is seen red before its rule or fix exists: the
  fixture or the test fails by its own message in a forge run, read by its id, and then a plant
  that removes the rule or the fix is seen red again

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

- Tasks 1.1 to 1.3 are on `main` 00ac041a; Tasks 1.4 to 1.8 are open.
