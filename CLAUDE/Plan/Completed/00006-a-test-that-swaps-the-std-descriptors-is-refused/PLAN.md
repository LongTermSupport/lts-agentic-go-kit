# Plan 00006: a test that swaps the std descriptors is refused

**Status**: Complete (`49942228`)
**Created**: 2026-12-27
**Owner**: repository-owner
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
  `Syscall6` or `RawSyscall` of `syscall` or `unix` whose number is the value of the package's
  own constant `SYS_CLOSE`, `SYS_DUP2` or `SYS_DUP3` is read as the call it spells, by the same
  rule: a duplication onto a descriptor is reported whatever its arguments, and a close whose
  descriptor is not one the function opened is reported. A number held in a variable is not
  read, since the numbers differ between platforms and a value held in a
  variable cannot be known: that part stays open, which is the owner's decision. A fixture red
  case for each spelled constant on the platform the gate runs, and a green case (a raw close of
  a descriptor the function opened), come first
- [x] ✅ **Task 1.6** (seen red with its fixtures first and with a planted fault; a local variable
  is followed when it is assigned once, anywhere in the function): the call through a function
  value. A local variable assigned once
  `syscall.Close`, `unix.Close`, `syscall.Dup2`, `syscall.Dup3` or the `unix`
  equivalents, and never reassigned or had its address taken in the function, is read as the
  function it holds when it is called; so is a package-level variable that is only ever given
  such a function. A closure that itself calls the close is already judged by the existing rule.
  A function value that arrives as a parameter or from another function, and a variable that is
  reassigned, is not followed: that part stays open, which is the owner's decision
- [x] ✅ **Task 1.7** (seen red with its fixtures first and with a planted fault): a std file
  kept in a struct field or handed on. The hazard is the close or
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
  stays open. The count: no test file of the module stores a std file into a field (none by
  search of every `_test.go` outside `testdata`; the one place a test names the std files beside
  a field, `sudo/sudo_test.go`, compares and does not store). The decision: a store alone is not
  reported; a `Close` called on a struct field that the package stores a std file in, by a
  composite literal or an assignment, is reported, and a field that is closed but never holds one
  is not. A std file handed to a function in another file that closes it is decided in Task 1.9:
  the rule on the callee reports it
- [x] ✅ **Task 1.8** (decided without a rule, as written below): the routes decided without a
  rule: `fcntl` and an address of a std file
  taken in a file that is not a test. Each is read against the system's behaviour and the code:
  `fcntl` does not move a descriptor onto 0, 1 or 2 except after a close, which the rule already
  reports, and a file that is not a test is production code that this plan does not judge. What
  is found is written here, and a route that cannot be closed soundly goes to the owner as a
  statement that it stays open, with the reason; no allowance and no exemption stands in for it.
  Found: on the platforms the gate builds and runs (Linux, both architectures) `fcntl` takes the
  lowest unused descriptor from a number on (`F_DUPFD`, `F_DUPFD_CLOEXEC`) and never replaces an
  open one, so it cannot point 0, 1 or 2 at another file; the one `fcntl` in the module is
  `F_DUPFD_CLOEXEC` from 0 in `reexec`, in a file that is not a test. `F_DUP2FD`, which does
  replace, exists only on the BSD family, AIX and illumos: it stays open there, which is the
  owner's decision, since the module's tests do not run on those systems. No file of the module
  that is not a test takes the address of a std file; one that did would be production code,
  which this plan does not judge.
  Each task above that ends with a part left open says so in the words "stays open", which is
  the owner's decision. Every task from 1.4 to 1.8 is seen red before its rule or fix exists: the
  fixture or the test fails by its own message in a forge run, read by its id, and then a plant
  that removes the rule or the fix is seen red again
- [x] ✅ **Task 1.9**: a std file handed to a function that closes it. A function of the module
  that closes its file parameter, called from a test with a std file, is the close of a std file
  through a callee. The first step is a fixture: a function in a file that is not a test closes
  its parameter and a test passes it a std file, red by its own message in a forge run read by its
  id. The rule then records, for each function of the module, that it closes its parameter, and
  reports the call from a test that passes a std file to such a function; then a plant that
  removes the rule is seen red again. Done: the fixtures were red in a forge run on both
  architectures (three callee diagnostics and three facts missing); the rule records the
  parameters a function closes as an analysis fact, directly or through another function, in this
  package or another; a plant that makes the report loop over no parameter was red on exactly the
  three callee diagnostics on both architectures; the revert's tree equals the green rule's
- [x] ✅ **Task 1.10**: the callee rule reads two more spellings of the same close. The callee
  records a close only of the parameter named directly, so a function that copies its parameter
  into a variable and closes the copy is not recorded, and a helper in a test file that closes its
  parameter is not recorded either, since only files that are not tests are read. The first step
  is two fixtures, each red by its own message in a forge run read by its id: a function that
  assigns its parameter to a variable and closes that variable, called from a test with a std
  file; and a helper in a test file that closes its parameter, called with a std file. The rule
  then follows a variable assigned once from the parameter and reads the helpers of test files
  too; then a plant that removes each is seen red again. Done: the two fixtures were red in a
  forge run on both architectures (four lines missing); the rule records the functions of test
  files and follows a variable assigned once from the parameter; a plant of each was red on
  exactly its own lines on both architectures (the copy form: the callee diagnostic and its fact;
  the test-file form: the diagnostic and three facts); the revert's tree equals the green rule's;
  the two helpers of the earlier fixtures that close their parameter carry the fact they export.
  The declaration form, a variable declared with the parameter as its initial value, was closed
  in the same task: its fixture was red in a forge run on both architectures, the rule reads it,
  and a plant that leaves it out was red on exactly its two lines with the fixture of a copy made
  by one assignment of two values, read already and pinned green, untouched. A variable declared
  without a value and given the parameter later is a copy as well: a first change counted every
  declared name as an assignment and lost it, its fixture was red in a forge run on both
  architectures, the fix counts a declaration only when it gives values, and a plant that counts
  every name again was red on exactly its two lines
- [x] ✅ **Task 1.11**: the callee rule reads a copy made by the result of a call and a function
  literal called with the parameter. Of five forms tried, three were read already and are pinned
  green: a closure that captures the parameter, a copy made inside a closure and a closure held in
  a variable. Two were not: a function that closes a variable which a call returned the parameter
  into, and a function that hands the parameter to a literal that closes its own parameter. Their
  fixtures were red in a forge run on both architectures, by exactly the facts and diagnostics of
  the two forms. The rule records the functions that return a parameter and follows a variable
  given such a call's result, and reads a literal called with a held variable. A plant of each was
  red on exactly its own lines on both architectures, and the revert's tree equals the green
  rule's
- [x] ✅ **Task 1.12**: a variable declared from a call with several results is not a copy of a
  parameter it is given later. The declaration was skipped by the count of assignments, so a
  later assignment of the parameter was the variable's first and the function that closed the
  variable was read as closing the parameter, though it closed the file the call opened. Its
  fixture, a function that closes the file it opened and then holds the parameter in the same
  variable, was red in a forge run on both architectures by exactly the fact and the diagnostic
  of that function. The count now includes every name of a declaration that gives values, and a
  name declared without a value is still not an assignment, which the earlier fixture pins. A
  plant of the old condition was red on exactly the same two lines on both architectures, and the
  revert's tree equals the green rule's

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

- Tasks 1.1 to 1.3 are on `main` 00ac041a; Tasks 1.4 to 1.8 are on `main` f88665b4; Task 1.9 is
  on `main` 3af5a271; Task 1.10 is on `main` 99b62964; Tasks 1.11 and 1.12 are delivered by the
  merge that carries them to `main`.
