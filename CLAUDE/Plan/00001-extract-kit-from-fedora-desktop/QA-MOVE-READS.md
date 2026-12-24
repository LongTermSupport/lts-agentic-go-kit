# Reads for the QA move: four items checked against fedora-desktop at d774fb182

The move takes fedora-desktop's QA plumbing (`src-go/qa/internal/proc`, `internal/gittree`,
`internal/cmdmain`, `internal/cmdmaintest` and `src-go/qa/discovery`) onto the kit's `qakit/proc`,
`qakit/gittree`, `qakit/cmdmain`, `qakit/cmdmaintest` and `qakit/discovery` (kit v0.15.0). This is
the read of four items its pre-plan left unverified. The source is the public repository at
commit d774fb182 (the F44 line), read as a snapshot; nothing was run, and the kit side is this
repository at v0.15.0. Each answer says how it was found.

## 1. Kill parity: does fedora-desktop's `reapTree` end the same set as the kit's?

**Yes, by a line-for-line comparison; not proved by a test.** fedora-desktop's `reapTree`
(`src-go/qa/internal/proc/tree.go`) and the kit's `reapTree` (`execx/tree.go`) were compared with
`diff`. The code differs only in names (`signal` against `signalPid`, `killGrace` against
`treeGrace`, both 2 s), one `filepath.Clean` on a `/proc` path, and comments. The algorithm is the
same: SIGSTOP the root, rescan `/proc` for descendants up to ten rounds and SIGSTOP each new one,
then SIGKILL the root's group and every process found, then wait up to the grace for them to end,
reading a zombie with threads left as still running.

What each side wires around it, for a timeout and for a command cut short:

| Point                                     | fedora-desktop `proc.OS.Run`   | kit `qakit/proc.OS.Run` through `execx.OS`                |
| ----------------------------------------- | ------------------------------ | --------------------------------------------------------- |
| Own process group                         | `Setpgid: true` always         | `Setpgid` when `KillTree`, which `qakit/proc` always sets |
| On context end                            | `Cancel` is `reapTree`         | `Cancel` is `reapTree` when `KillTree`                    |
| Pipe drain                                | `WaitDelay` 2 s                | `Grace` 2 s (`killGrace`)                                 |
| Ended on its own, a child holds the pipe  | `Leftover`, group killed       | the same                                                  |
| Exit non-zero, a child still in the group | not handled: the group is left | `Leftover`, group killed (`endGroup`)                     |
| Killed by a signal                        | `Code` -1                      | `Code` -1                                                 |

So the set killed on a timeout or a cancel is the same. The one behaviour difference is the
non-zero exit with a surviving child: the kit ends the group and reports `Leftover`, fedora-desktop
does nothing. The kit's is the stronger of the two; a caller that read `Leftover` as a failure now
sees it in one more case. The error text of a program that is not installed differs (fedora-desktop
wraps `exec.ErrNotFound`, the kit returns its own `NotInstalledError`); `IsNotInstalled` answers
true for both. Not read: the kit's secret check on a command's environment (`execx/secret.go`)
against fedora-desktop's callers, and fedora-desktop's tree tests against the kit package.

**To close it with a proof:** run fedora-desktop's `tree_test.go` scenarios against `qakit/proc` in
the first commit of the move, before any import is rewritten.

## 2. Callers of the `--scripts` flag

The kit's discovery has no `--scripts`. It takes `--root` and its caller passes the table's
location in `Env.TreesFile`. fedora-desktop's `qa-discovery` has `--root DIR` and `--scripts DIR`
(the directory holding `qa-trees.tsv`, whose parent is the root).

Callers that pass `--scripts` to `discovery.Main`, read in full:

- `src-go/qa/bash/discover.go` line 73
- `src-go/qa/python/discover.go` line 35
- `src-go/qa/js/node.go` line 38

Other files that call `discovery.Main` (found by code search, not read): `src-go/qa/docs/run.go`,
`sttrules/scope.go`, `readywait/scan.go`, `ansiblesyntax/discover.go`, `hiddenbindings/run.go`,
`vmtestmanifest/guest.go`, `probeexitrules/scan.go`, `cmd/qa-ansible-pause/main.go`,
`cmd/qa-helper-tests/main.go`, `cmd/qa-plan-tests/main.go` and the command itself,
`cmd/qa-discovery/main.go`. Fifty-eight files in `src-go/qa` hold the string `"--scripts"`; most
are other QA commands with a flag of their own of that name, which the move does not touch.

Open: whether every caller passes the default `<root>/scripts`. If one passes another directory,
the kit's `Env.TreesFile` takes a path relative to the root, so a directory outside the root cannot
be named.

## 3. The trees table

`src-go/extracted-trees.tsv` is read by `src-go/qa/extractedtrees` (`table.go`, `Parse`) and
run through `cmd/qa-extracted-trees`. It is a different table from the one discovery reads:

| Table                        | Row                           | Reader                                                         |
| ---------------------------- | ----------------------------- | -------------------------------------------------------------- |
| `scripts/qa-trees.tsv`       | `<shell or python><TAB><dir>` | fedora-desktop `discovery/trees.go`; the kit's `qakit/qatrees` |
| `src-go/extracted-trees.tsv` | `<tree><TAB><repository>`     | `extractedtrees.Parse` only                                    |

The kit's reader does not accept `extracted-trees.tsv`: its first column would be read as a list
name and refused as unknown. It does not need to. `extractedtrees` is the freeze gate for trees
already moved out, it is fedora-desktop's own and has no counterpart in the kit, and it stays.

`scripts/qa-trees.tsv` against the kit's reader: fedora-desktop's `parseTrees` and the kit's
`qatrees.Parse` are the same rules (two tab fields, list `shell` or `python`, each list non-empty,
comments and blank lines skipped, the same error texts). The file's 30 rows were checked with the
reader's row rules: all have two fields and a known list, 17 shell and 13 python. Not run through
the kit's reader itself.

## 4. Files that import the code being replaced

Counted by `grep -l` over `src-go/qa` (a nested module, so no file outside it can import its
internal packages; a code search over the whole repository for the discovery path found only files
in `src-go/qa`):

| Imported package          | Files | Production | Test |
| ------------------------- | ----- | ---------- | ---- |
| `qa/internal/proc`        | 256   | 114        | 142  |
| `qa/internal/gittree`     | 50    | 28         | 22   |
| `qa/internal/cmdmain`     | 68    | 61         | 7    |
| `qa/internal/cmdmaintest` | 68    | 0          | 68   |
| `qa/discovery`            | 21    | 19         | 2    |

Distinct files across the five: 325. The rewrite is by import path and touches no other line; a
file that imports two of the packages is one file in that count. Test fixtures under `testdata`
carry their own fake module path and import none of these.
