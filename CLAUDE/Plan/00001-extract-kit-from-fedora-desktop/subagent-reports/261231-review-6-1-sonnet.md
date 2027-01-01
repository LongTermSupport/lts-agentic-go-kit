# Task 6.1 independent review (Sonnet)

Scope: branch `main`. Method: reading and read-only git/grep. No go command, test or gate was run,
so every behaviour finding is from the code text (and, where said, from knowledge of git or the Go
standard library) and is not reproduced.

## Public safety

1. `CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/PLAN.md:5`
   - An account user name in the Owner field.
   - Severity: nit. Go edit: no.

## Public API

02. `gitx/gitx.go:157-172` `FileAtRef` is wrong from a subdirectory
    - `ls-tree -- path` resolves `path` against the current directory. `show ref:path` resolves it
      against the top of the tree.
    - From a subdirectory the call fails, or returns the top-level file of the same name.
    - Verified: `within(dir)` keeps `dir` as the run directory with the work tree at the top
      (`repo.go:182-207`). `gitx_test.go:167-192` uses a fake runner. Git path rules from knowledge.
    - Severity: defect. Go edit: yes.
03. `ui/frame/path.go:44-58` `Path` answers again after it has answered
    - `pathinput.Model` never clears its path, and `Update` calls `answer` whenever `Result()`
      succeeds.
    - `Stack.resize` updates every screen, so a window resize under a later screen re-runs `answer`.
      So does any message after going back to the path screen.
    - Verified in `path.go`, `pathinput.go:141-149,302-311` and `stack.go` `resize`.
    - Severity: defect. Go edit: yes.
04. `ui/frame/list.go:110-129,269` `List` accepts a key that means two things
    - Menu keys are not checked against the screen's action keys, and `/` is not reserved when
      `Filter` is set. The first match wins silently.
    - `ui.PickSpec.checkActions` refuses the first case.
    - Severity: defect. Go edit: yes.
05. `execx/exec.go:88`, `execx/foreground.go:45-58`, `execx/start.go:39-53` contradicting `Cmd`
    fields are ignored silently
    - `Exec` ignores `Stdin`, `Stdout`, `Stderr`, `ExtraFiles`, `NewSession` and `KillTree`.
    - `Foreground` ignores `NewSession` and `Interrupt`. With `KillTree` it sets `Setpgid`, against
      its own doc "stays in its process group".
    - `Start` ignores `Interrupt` and does no tree kill for `KillTree`.
    - Severity: defect. Go edit: yes.
06. `execx/exec.go:127-132` `Fake.Exec` runs none of `check`, `checkSecrets`, `refuseFeed`
    - `OS.Exec` and the other fake methods refuse such commands, so a test passes for a command that
      production refuses, a secret in argv included.
    - Severity: defect. Go edit: yes.
07. `execx/execx.go:227-247` `OS.Run` drops the context error when a cancelled child exits non-zero
    or dies by the signal
    - `ExitedNonZero` (line 167) then reads a child that trapped TERM and exited 1 as a probe's
      answer. The `NewSession` path (`session.go:80`) does return the cause.
    - Verified by reading; `exec.Cmd.Wait` preferring `ExitError` is from knowledge.
    - Severity: defect. Go edit: yes.
08. `qakit/proc/proc.go:66-76` `CutShort` ignores `Signal`
    - Its doc says "why this run is not the command's own exit". A signal-killed run returns nil,
      while the `Signal` field doc says such a command did not answer.
    - Severity: defect. Go edit: yes.
09. `gitx/release.go:19,37,69` option-like arguments reach git
    - `pattern` and `rev` are passed with no leading-dash refusal or `--end-of-options`; `git log`
      takes `--output=<file>`. `BranchesMergedInto` (`worktree.go:121`) refuses this.
    - The same class: `systemd` unit and pattern arguments (only `StartUserUnit` refuses), and
      `ui.Gum` options and text (`ui/ui.go`, `ui/gumx.go`).
    - Verified by reading; git option parsing from knowledge.
    - Severity: defect. Go edit: yes.
10. `fsx/openin.go:101` `ReadUpTo` with `limit == math.MaxInt64`
    - `limit+1` wraps negative, `LimitReader` reports EOF, and the result is empty with no error.
      The same expression is at `release/source.go:217`.
    - Severity: defect. Go edit: yes.
11. `qakit/discovery/run.go:261` one repository's assumption baked in
    - An empty `python`, `js`, `yaml` or `shell` list fails with "this repository always has some".
      A consumer with no JavaScript cannot list it.
    - Severity: defect. Go edit: yes.
12. `qakit/discovery/shebang.go:49-52` against `qakit/qatrees/qatrees.go:154-174`
    - The doc says "the one Python predicate"; `qatrees` has another and they disagree. For
      `env -u HOME python3`, discovery reads `HOME` and qatrees reads `python3`.
    - Severity: defect. Go edit: yes.
13. `gitx/trusted.go:168,170,463` messages say "only this repository's own remote is trusted"
    - The code trusts only the `OwnRepositories` option, which may be empty or name several.
    - Severity: defect (wrong message). Go edit: yes.
14. `shellword/shellword.go:9,22` `Join` leaves `argv[0]` such as `A=1` unquoted
    - A shell reads it as an assignment, not as the command.
    - Severity: defect (edge). Go edit: yes.
15. `ui/lines.go:130-145,266` `Secret` trims leading and trailing space from a password
    - The doc does not say so.
    - Severity: defect. Go edit: yes, or document it.
16. `sudo/sudo.go:123-147` `Ready` with `sudo` not installed
    - Both probes fail, then it asks and prints "three wrong tries, or cancelled".
    - Severity: defect (message). Go edit: yes.

## Docs and comments

17. `gitx/gitx.go:3-4` two false claims in the package doc
    - "the one package that runs git": `qakit/gittree` builds git commands, without this hardening.
    - "no checkout's own config starts a program": `harden.go:28-38` names a filter residual.
    - Severity: docs. Go edit: yes (comment).
18. `ui/frame/frame.go:5` "vendored Charm libraries"
    - No `vendor/` is tracked; they are module requirements.
    - Severity: docs. Go edit: yes.
19. `ui/frame/frame.go:32` dead pointer "InteractiveScripts.md rule 14"
    - No such file in `git ls-files`.
    - Severity: docs. Go edit: yes.
20. `README.md:21-24` the `qakit/...` package list omits `gittree`
    - Severity: docs. Go edit: no.
21. `README.md:11-14,24-34` library README refers to the origin repository, a plan and the consumers
    - Flagged because the brief asks for it; these statements were not found false.
    - Severity: docs. Go edit: no.
22. `hostvars/hostvars.go:1-4` and `:218`
    - The package doc says the edit is "read back and compared before it is written". No function
      does that; the caller must combine the pieces.
    - The line 218 comment says the umask narrowed the mode. `fsx.WriteAtomic` uses `f.Chmod`, so it
      does not, and the second `Chmod` is redundant.
    - Severity: docs. Go edit: yes.
23. `.github/workflows/ci.yml:43` "The root module has no dependency yet, so no go.sum"
    - `go.mod` has requirements and `go.sum` is tracked.
    - Severity: docs. Go edit: no.
24. Consumer references in library doc comments
    - `ui/choose.go:12` (freeze tools), `ui/picker.go:72` (the bash library), `ui/drain.go:14` (team,
      session), `ui/frame/frame.go:1` (the kit's consumers), `ui/lines.go:35` (a launcher).
    - `ttyecho/ttyecho.go:147` (the host agent), `systemd/systemd.go:94` (team),
      `gitx/upstream.go:98` (a consumer's branch name), `gitx/promptgit.go:14` and
      `gitx/promptfetch.go:68` (the shell prompt).
    - `testkit/leakcheck/leakcheck.go:164` (consumers read), `testkit/testchild/testchild.go:7`
      (`qa-changed`), `qakit/cmdmain/cmdmain.go:2,75` (`qa-all`), `qakit/emit/emit.go:3` (history).
    - `execx/cleanup.go:16`, `execx/foreground.go:22-24`, `execx/execx.go:34` (launch, tmux, engine).
    - Severity: docs. Go edit: yes.
25. `qa/rules/childexit.go:20-22`, `qa/rules/waitdelay.go:22` pointers to plans, a spec file and a
    bug number that are not in this repository
    - Severity: docs. Go edit: yes.
26. `execx` comments that say more than the code does
    - `execx.go:22-24` "nil means captured" is not so for `Start` (/dev/null) or `Foreground`
      (inherits).
    - `execx.go:191` says `Grace` bounds the drain after a normal exit; `NewSession` does not
      (`session.go:66`).
    - `tree.go:22-23` says the error is the group kill's; it joins every signal and scan error.
    - Severity: docs. Go edit: yes.
27. `stdinread/stdinread.go:92-107,183-187` after a refusal the reader goroutine stays on stdin
    - In `Copy` it can still write to `dst` after `Copy` returned. The exported docs do not say so.
    - Severity: docs. Go edit: yes.
28. Partial package docs: `testkit/unitsandbox/unitsandbox.go:1-9` covers one of the two rules and
    not the renderer guard; `qakit/discovery/run.go:1-6` omits the yaml, js and markdown lists.
    - Severity: docs. Go edit: yes.
29. `gitx/gitx.go:33-35` `OwnRepositories` does not say the ssh user must be `git`
    (`trusted.go:113-114`).
    - Severity: docs. Go edit: yes.

## Nits

30. `desktopenv/desktopenv.go:69-73` blames "an agent's shell" for any `BASH_FUNC_` entry. Go: yes.
31. Names: `gitx.ProjectHere` (inside a work tree), `rootargs.Strict` (there is no other). Renames
    are breaking. Go: yes.
32. Error wrapping is uneven. Go: yes.
    - `sudo/sudo.go:197-198` returns a bare `ErrNeedsPassword`; `Capture` wraps the exit error.
    - `systemd` `UnitActive`, `UnitState`, `ListServices` return unnamed errors; others use `named`.
    - `qakit/rootpath/rootpath.go:63-64` drops the `filepath.Rel` error.
    - `ghlogin/ghlogin.go:85` says "gh holds no token" when `gh` is not installed.
33. `gitx/promptfetch.go:30,39` accepts an empty `sshCommand`, which `SSHCommand` returns when none
    is set. Go: yes.
34. `ui/frame` has no Ctrl+C binding, while pickers and `pathinput` leave on it. By grep; the
    Bubble Tea v2 default is from knowledge. Go: yes.

No finding: every package with Go code has a package doc comment (git grep). CLAUDE.md's gate
command, coverage floor and module layout claims matched `qa/go-qa.toml` and `qa/go.mod` where
checked.

## Not read

- All `_test.go` files, except single lines found by grep.
- `qa/` apart from `go-qa.toml`, `go.mod` and grep hits, and all `testdata/`.
- `qa/record.toml`, `qa/driver/layout.json`.
- `.claude/` apart from `ccy/ccy.env` and grep hits.
- `CLAUDE/*.md` and `CLAUDE/core/` (workflow docs): grep only; their claims were not checked.
- `CLAUDE/Plan/`: grep sweeps, plus `ADOPTION.md` and `README.md`. The plan files and journals
  were not all read in full, so part 3 is not a by-eye pass over all of them.
- Git history (commit messages, authors, old blobs) was not audited.

Note: two temporary grep output files were written under `untracked/` and removed again.
