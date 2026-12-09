# Mutation findings over the kit

A coverage pass over the kit's packages: which behaviour could break with no test failing. Statement
coverage cannot say (a line can run under a test that asserts nothing about it), so the pass ran
gremlins v0.6.0 (`gremlins unleash ./<package>`, pinned by go-qa-ci) over each package that holds
logic, and took each surviving mutant as a missing assertion. A mutant is a one-token change to the
code (a condition negated, a boundary moved); `KILLED` means a test failed, `LIVED` means none did,
`NOT COVERED` means gremlins' own coverage run did not reach the line.

## Result by package

| Package                                           | Killed | Lived | Not covered | Efficacy | State                                                                                                                             |
| ------------------------------------------------- | -----: | ----: | ----------: | -------: | --------------------------------------------------------------------------------------------------------------------------------- |
| `sudo`                                            |     15 |     1 |           1 |   93.75% | the survivor is fixed (`38e8d9e`)                                                                                                 |
| `gitx`                                            |    172 |     0 |          30 |     100% | the first pass counted timeouts as kills; see the note on gitx                                                                    |
| `fsx`                                             |      1 |     0 |           0 |     100% | few mutable sites; the refusal text was untested and is now (`b2ba7d0`)                                                           |
| `hostvars`                                        |      7 |     0 |           0 |     100% | no survivor                                                                                                                       |
| `term`                                            |      2 |     0 |           1 |     100% | `FileColumns` on a real terminal is not reached                                                                                   |
| `execx`                                           |     91 |     8 |           2 |   91.92% | one survivor fixed (`f67908e`), seven open                                                                                        |
| `stdinread`                                       |      0 |     0 |           2 |      n/a | one boundary of the reader is not reached                                                                                         |
| `systemd`                                         |      0 |     0 |           0 |      n/a | no mutable site gremlins can reach                                                                                                |
| `reexec`                                          |      1 |     0 |           2 |     100% | two sites of the helper-mode check are not reached                                                                                |
| `clock`                                           |     11 |     4 |           1 |   73.33% | four survivors in `Fake.next` (due order, same-instant order, exact edge) are killed by three new tests: re-run 4 killed, 0 lived |
| `ui` with `ui/frame` and `ui/pathinput` (one run) |    422 |    21 |          56 |   95.26% | from 385 killed, 52 lived; see the section on the ui packages                                                                     |
| `ui/pathinput` (own run)                          |     97 |     1 |           3 |   98.98% | from 77 killed, 19 lived; the one survivor is `Asker.Width`                                                                       |

## Fixed, red first

Each fix has a test that fails against the mutant by hand-applying it, and passes on the real code.

- `sudo.AsRoot`: a command failure whose stderr cannot be copied to the terminal returns both
  errors, not only the command's. The copy that failed was invisible to every test (`38e8d9e`).
- `execx.OS.Run`: a Grace of zero means `DefaultGrace`. With `>= 0` in place of `> 0` a command
  that leaves a child holding its output pipe held `Run` for as long as the child lived
  (`f67908e`). This is the survivor with the largest consumer harm: a hang, not a wrong answer.
- `fsx`: the refusal of a name that is not a plain file said "special file (S---------)" for a
  socket. It now names the file, what it was (link, FIFO, directory, socket, device) and what
  was wanted, and a test holds that text (`b2ba7d0`).

## Open, ranked by harm to a consumer

The seven `execx` survivors are listed as gremlins named them (file:line:column, in the tree as it
stood when the run began; the line numbers have not moved since in `execx`). None is analysed
beyond the first, which is why they are ranked by the code around them, not by a proof of harm.

1. Fixed: `execx/session.go:84:13`, a boundary mutant of `OS.grace()` (`Grace > 0` to `>= 0`): the
   same shape as the fixed `Run` survivor, for the session path. A session with no Grace set would
   take a zero grace and abandon its output copy at once, so output a holder still writes is cut.
   `TestSessionWithNoGraceKeepsReadingForTheDefaultGrace` fails red against the mutant (the late
   output is lost) and passes on the real code.
2. Fixed: `execx/session.go:230:43` and `:263:48`, negations in `closeUnstarted` and `abandon`
   (`TestCloseUnstartedReportsAStdinThatWillNotClose`, `TestAbandonReportsAPipeThatTakesNoDeadline`,
   on a real pipe closed before the call). Killed by construction, not by a hand-applied mutant.
3. Fixed: `execx/exec.go:89:74`, the negation in the checks `OS.Exec` makes before it replaces the
   process (`TestOSExecRefusesABadCmdBeforeTheLookup`, a Cmd no PATH program name can resolve, so
   a mutant that lets it through fails with another error and never replaces the test process).
   Killed by construction.
4. Fixed: `execx/session.go:79:71` (two mutants), the exit code of a cancelled run
   (`TestACancelledRunHasExitCodeMinusOne`), and `:92:54`, a gone process group is not an error
   (`TestKillGroupOfAGoneGroupIsNotAnError`). Both tests fail red against the hand-applied mutant.
   Two timed-out sites, `execx.go:226:11` and `foreground.go:73:11`, are not analysed.
5. Not covered by gremlins' own run: `execx/execx.go:155:24`, `:205:11`, and `term.go:188:9`
   (`FileColumns` on a real terminal); `sudo.openDevTTY` (`/dev/tty`) is reachable only from a
   pty. The seams (`OpenTTY`, `IsTerminal`) are tested; the real calls are not.

## `gitx`: timeouts hide survivors

Gremlins counts a mutant whose test run outlives its time limit as `TIMED OUT`, neither killed nor
lived, and `gitx`'s real-git tests are slow enough that the count moves with the machine's load:
three runs over unchanged code gave 40, 57 and 158 timeouts, and a mutant that timed out in one run
lived in the next. The first pass's "no survivor" was therefore not a finding. Re-reading the
second run, whose timeouts were few, found the real gaps below. They are now killed: the third run
reports `KILLED` for the `trusted.go` and `repo.go` sites, and the three sites that run still timed
out on (`remote.go:35`, `local.go:78`, `promptgit.go:101`) were shown red by hand-applying each
mutant:

- `trusted.go` `parseSSHURL` (a URL with no user and no port: the last-colon test), `canonicalSSH`
  (the user split and the 443 pairing, both halves) and `sshOverrides` (a flag with no value as the
  last word): `TestParseSSHURLShapes`, `TestCanonicalSSH`,
  `TestSSHOverridesReadsFlagsWithAndWithoutValues`.
- `repo.go` `readSmall` (the size limit at its edge, a NUL byte first and last): `TestReadSmallLimits`.
- `remote.go` `remoteTransportAllowed` (`https:///o/r`, an empty authority):
  `TestRemoteTransportShapes`.
- `local.go` `noGitlinks` (the submodule path as the message names it): `TestCommitAllRefusesASubmodule`.
- `promptgit.go` `promptRepositoryPath` (the git directory against the common directory, which
  differ only in a linked worktree): `TestPromptGitNamesTheWorktreesOwnDirectoryAndTheCommonOne`.

Equivalent mutants, shown so by hand-applying each and running the tests (they still pass): the
`colon <= 0` boundaries in `remote.go` and `trusted.go` (a leading colon is refused downstream with
the same error) and `len(e.value) > len(best)` in `rewriteURL` (an empty prefix leaves `best`
empty, which returns the URL unchanged either way).

Fixed, red first: `repo.go:148` (`entries++`, the bound of 500,000 entries in a git directory) and
`repo.go:216` (the fallback when a `GIT_CEILING_DIRECTORIES` entry cannot be resolved). The walk now
takes its bound as a parameter (`linkFreeGitDirUpTo`; `linkFreeGitDir` passes the constant), so
`TestLinkFreeGitDirRefusesTheEntryPastTheBound` holds the bound at 4 entries instead of writing half
a million files, and `TestCeilingDirsResolveLinksAndKeepWhatTheyCannotResolve` holds the fallback.
Both fail against the hand-applied mutant (`entries--`; `err != nil`, which returned an empty path).

## The not-covered mutants of `gitx`

Gremlins reports 30 sites in `gitx` as not covered (the trusted-remote path forms in
`trusted.go`, the prompt parsing in `promptgit.go`, the repository walk in `repo.go`), yet
`go test -cover` shows the functions holding them at 100 percent or close. The two disagree and the
cause is not established. The likely one is that gremlins gathers its coverage in a single run of
its own, which does not reach the tests that need a real `git` (`*_real_test.go`). Treat the list
as unconfirmed in both directions: a gap in the real-git tests, or a limit of the tool. Running
those tests inside gremlins' coverage run would settle it.

Settled by hand: each of the 26 sites on the three saved runs that still names a line of the
current source was applied on a scratch clone and run against `go test ./gitx/`; every one is
killed. It was a limit of the tool, not a gap in the tests. Six more name lines of `repo.go` that
moved when `linkFreeGitDir` changed; the `repo.go` sites are settled above.

## Re-run with one worker and a longer timeout

The packages marked clean above were run again with `gremlins unleash --workers 1 --timeout-coefficient 10`, at low priority on a machine that was not loaded. That showed survivors
the first pass had not: `hostvars` 14, `reexec` 6, `clock` 3 and `fsx` 1 (`sudo` and `term` had none).
Each gap has a test, and the re-run after the tests reports `fsx` 21 killed, 0 lived, `hostvars` 5
lived, `reexec` 2 lived and `clock` 2 lived. The `hostvars.go:129` mutant was also applied by hand
and the test fails on it; the others are shown killed by the re-run only.

- `hostvars`: `ReplaceBlock` at the edges of the text (a key on the first line, a block to the
  end, blank lines that trail a block, a removal at either end), `isKeyLine`, `TopValue`'s value,
  and an odd-length mapping node (`TestReplaceBlockEdges`, `TestIsKeyLine`,
  `TestTopValueIsTheValueBesideTheKey`, `TestOddMappingIsNotReadPastItsEnd`).
- `reexec`: `argsOf` with the mark in first place, `childOf` refusing pids 0 and -1, `statParent`'s
  field edges (`edges_test.go`).
- `fsx`: `ReadUpTo` with a zero bound (`TestReadUpToAZeroBound`).
- `clock`: `WithBound` keeping an equal bound as the same context
  (`TestWithBoundKeepsAnEarlierOrEqualBound`).

Equivalent by reading the code, not yet shown by a hand-applied mutant: `reexec.go:103` (both
branches return `unknownHelper`) and `hostvars.go:48` (the loop reads `Content[i]` only, so a
trailing odd node is harmless either way). Settled: `hostvars.go:116`, the trim of blank lines at
the end of a block. `end--` to `end++`, `>` to `<` and `>` to `<=` were already red against
`TestReplaceBlockEdges`; `blank(lines[end-1])` to `blank(lines[end+1])` lived and is now red against
`TestReplaceBlockReadsTheLastLineOfTheBlockNotTheOneAfter`. The boundary `>` to `>=` and `end-1` to
`end+1` in the condition are equivalent: the key line at `start` is never blank, so the loop stops
there whatever the bound says. Settled: `clock/fake.go:247:66` and `:88`, the `seq` tie-break.
Waiters are only appended and deleted in place, so the list is always in arming order and a later
waiter never has a smaller `seq` than the one already held; `==` to `!=` and `<` to `<=` change
nothing. The one mutant that matters, `<` to `>`, fires equal-due timers in reverse and is red
against `TestTimersDueTogetherFireInTheOrderTheyWereArmed`.

Fixed, red first: `reexec.go:435`, the error from `sigkill`. It needed no seam: a helper whose
release line is already closed makes the close inside `sigkill` fail.
`TestKillReportsAReleaseLineThatCannotBeClosed` fails against the hand-applied negation, which
returned nil for a kill that had failed.

Open: the two `reexec`
timeouts (`:78`, `:249`) are mutants that make a helper never report ready, which a hang detects;
the ten `clock/fake.go` timeouts are loops that no longer end. A hang is a detected failure here,
but a timeout is not the same as a failing assertion.

## `ui`, `ui/frame` and `ui/pathinput`

One run, `gremlins unleash --workers 1 --timeout-coefficient 10 ./ui` (it takes the two
sub-packages with it), gave 385 killed, 52 lived and 58 not covered. `ui/pathinput` alone had
77 killed and 19 lived. After the tests below the same run gives 422 killed, 21 lived and 56 not
covered (95.26 percent), and `ui/pathinput` alone 97 killed, 1 lived and 3 not covered (98.98
percent).

A defect, found by a survivor at `heading.go:169`: `fill` cut a word that fits a whole line when
the line before was exactly full, so `wrapText("abcd efgh", 4)` gave `abcd`, `efg`, `h` where
`abcd`, `efgh` fits. The space at the cut opened the next line and took a cell. The break now
consumes that space (`heading.go`, in `fill`). No detector can express the class (it is the
wrapping algorithm); the exact-fit tests are the detector, and `TestWrapTextFillsALineToTheWidthAndNoFurther`
failed on the unfixed code.

Tests added: `ui/pathinput` (the initial pick, a zero window width, the suggestions heading, keys
queued while a listing is read, the replay of the keys queued after a Tab, Up and Down at both
ends, what a changed line drops, a paste, the marker on the first row of the picked suggestion,
`wrapAt` at exact fit, `componentStart`); `ui/frame` (the cursor start bounds, the counts in a
refusal, a menu named by its row number, the cursor clamped by the filter, a zero window width, a
row cut to the room beside its mark); `ui` (a heading and `wrapText` at exact fit, the gum width
margin, `widerThan` at exact fit, `placeOf` bounds, an untagged row that holds a tab).

Equivalent by reading the code, not by a hand-applied mutant: the capacity hints of `make`
(`frame/frame.go:151`, `frame/list.go:139` and `:140`, `heading.go:203` and `:245`); `heading.go:169`
and `:170` (`w.width-w.n`: `fill` runs with cells already on the line only when the whole text
fits, so the loop does not run then); `ui.go:151` (an error whose exit code is 0 does not occur);
`drain.go:61` (`*BackError` also satisfies `errors.Is(err, ErrBack)`).

Settled, `wrapText` and `wrapCard` (`heading.go:267`, `:273`, `:291`, `:297`), by hand-applying
each mutant: `TestWrapTextEdges` and `TestWrapCardEdges` are red against `i > 0` to `i >= 0` (the
first line would lose its indent), `Width(l) <= width` to `<` in `wrapCard`, `width-1` to `width+1`,
`own+cardIndent` to `own-cardIndent` (which panics on a negative repeat) and `min` to `max` in the
hang. `Width(l) <= width` to `<` in `wrapText` is equivalent: a line that exactly fills the width
wraps to itself.

Settled, `place` and `fill` (`heading.go:155` and `:174`): `TestPlaceBreaksAtTheEdgeOfTheWindow`
holds all three comparisons of `place` at the exact width (`>` to `>=`, and `<=` to `<` on the piece
and on the mark) and `TestFillBreaksAtASpaceWhereTheCutFalls` holds the guard `len(head) > lead`
(`>` to `<=`); each is red against its hand-applied mutant. `len(head) > lead` to `>=` is
equivalent: `head` can equal the bare mark only in a window of one cell, and `wrapText` and `render`
both raise the width to 2.

Fixed, red first: `pathinput.go:579`, `Asker.Width > 0`. A height with no width is not a window
size: the width-0 mutant (`>=`) hands Bubble Tea that height as its own, which changes what is
drawn. `TestAHeightWithoutAWidthChangesNothingOnTheScreen` compares the output of an `Asker` with a
height of 1 against one with none, and fails against the mutant.

Settled, hand-applied: the ten timeouts in `lines.go` (`:213`, `:216`, `:220` twice, `:224`,
`:245`, `:272`, `:285`, `:339`, `:346`). Each mutant, run with `go test -timeout 30s ./ui/`, ends in
`panic: test timed out`: it breaks the reader goroutine's request and reply protocol, so a question
waits for a line that never comes. The test binary's own timeout fails the run, so none survives.
A failing assertion would need a deadline in every test of `Lines`, which the binary's timeout
already supplies.

Gremlins' coverage run did not reach 59 distinct `ui` sites across its two runs (arithmetic in
constants, the `checkList` checks, the `list.go` cursor and filter conditions, `picker.go`,
`ui.go`). Each was hand-applied on a scratch clone and run against `go test ./ui/...`: 55 are killed
by the existing tests (the code they sit in is reached by tests, only gremlins' own coverage run
missed it), and one, `heading.go:313:27`, names a line that has since moved (the same `RowChrome + 2`
is `:315:27`, killed). The other three:

- `ui/frame/confirm.go:15`, `armDelay`: `300 * time.Millisecond` as `300 / time.Millisecond` is
  zero, which arms a destructive confirmation at once and lets keys typed ahead through. Fixed, red
  first: `Confirm` now takes its timer through a field (`tick`, `tea.Tick` by default), and
  `TestTheArmingTickIsAskedForARealWait` requires that the delay it is asked for is at least
  100 ms; it fails against the mutant. The project's analyzers refuse a wall clock in a test, so
  the delay is read at the seam, not timed.
- `ui.go:80`, `code > 0` as `code >= 0`: equivalent. `exitCode` returns a code only from an
  `execx.ExitError`, which is built only from a failed exit, so a code of 0 never reaches the case.
- `ui/frame/list.go:155`, the row number in `menuScreen`'s error: equivalent. The inner list always
  has the back row, matching tags, no menus and no actions, so `checkList` cannot refuse it and the
  error is a guard that cannot fire. A menu with no crumb fails in `NewScreen`, one line later.

Settled by hand, outside `ui` and `gitx`: `reexec.go:381` and `:383`, the branches of `describe`
(`end.err` and `end.signal`), are killed by the existing tests; `clock.go:54:34` is the `+` of a
string in a panic message, which no other operator can replace and still compile. `execx.go:155`
and `:205` are killed by the existing tests.

Fixed, red first, under a real pseudo-terminal (`internal/ptytest`, one helper for every test that
needs one; a kernel without pseudo-terminals fails the test, never skips it): `term.go:188`, the
error of the window-size ioctl, by `TestFileColumnsOfARealTerminalIsItsWidth`; and `sudo.go:72`, the
error of opening the terminal, by `TestTTYFromHandsOverARealTerminal`: `openDevTTY` is now
`ttyFrom(os.Open("/dev/tty"))`, so a test hands `ttyFrom` the pseudo-terminal that opened (no test
process has a controlling terminal to open, and a variable path would be a G304 exception). Each
fails against its hand-applied negation. The pseudo-terminal code that `ttyecho` and `ui` each carried
is the helper now.

Fixed, red first: `picker.go:381`, the binding limit of 100,000 bytes.
`TestTheHeaderBindingMayBeExactlyTheLimitAndNoLonger` builds a row header whose binding is exactly
the limit, which must be accepted, and one letter more, which must be refused with its size; it
fails against the hand-applied `>=`.

## Threshold

A threshold for `[tools] mutants` (Plan 00001 Task 4.4) is the owner's: the measured efficacies
above are the baseline (execx 91.92 percent is the lowest of the packages with sites). A fixed
number above the baseline fails every commit and one far below it proves nothing, so the
suggestion is the baseline rounded down, ratcheted up as the open items close, aiming at 80 percent
or better for each package with logic.
