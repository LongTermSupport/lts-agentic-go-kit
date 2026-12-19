# Scratch clone inventory

A one-time judgement, made before the daemon's scratch route (hooks-daemon #858) removes the
clones. The question for each clone: does it hold work its remote lacks, and is that work worth
keeping? The measurement: 81 clones, about 1.8 GB. For every one, `git rev-list --count --branches --not --remotes` is 0, so **no clone holds a local commit its remotes lack**. The only
unique work is uncommitted edits to tracked files, in 20 clones.

Per-clone names are not kept here: this repository is public and the clone names identify an
installation. The groups below cover every clone.

| Group                                                                                              | Clones   | Size each    | Unique work                                                                                                      | Value                                                                                                                                                                                    |
| -------------------------------------------------------------------------------------------------- | -------- | ------------ | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Clones of this repository made for the Plan 00001 mutation and fuzz passes                         | 12       | about 10 MB  | Uncommitted edits: findings-file wording, extra edge tests, fuzz targets, a CI fuzz job, an analyzer rename pass | None. Main holds the fuzz targets, the CI fuzz job, the mutation findings and the edge tests (`git log --grep fuzz`, `--grep mutation`). The analyzer edits predate the landed analyzers |
| Clones of this repository made for one-off gate runs                                               | 2        | about 11 MB  | A CI workflow tweak (3 lines); `StartUserUnit` and its test                                                      | None. `StartUserUnit` and its test are on main (`systemd/unit.go`, `systemd/unit_test.go`); the workflow tweak predates the landed workflow                                              |
| Clones of the kit's consumers, with a local `replace` of this module or a version bump in `go.mod` | 4        | 20 to 270 MB | `go.mod` and `go.sum` lines only; one 12-line edit to a vendored copy of `testkit/unitsandbox`                   | None. The `replace` lines point at a scratch path that no longer exists; the vendored edit is on main in this repository                                                                 |
| Clones of the ccy repository made for tier-3 launch work                                           | 3        | about 41 MB  | A test helper added to `internal/ccylaunch/tier3helpers_test.go` (8 to 15 lines each, three variants)            | Low, and not this repository's to land. Listed for the ccy owner; the helper is a three-line equality assert                                                                             |
| Throwaway clones made to read or test other repositories (reviews, gates, ports)                   | about 60 | 20 to 40 MB  | None (clean trees, no unpushed commits)                                                                          | None. Their commits are in the repositories they were cloned from                                                                                                                        |

## Not verified

The edits in the first group were compared with main by what main now contains (fuzz targets,
findings, edge tests present), not line by line. The ccy helper edits were not compared with that
repository's main.

## Removal

By the daemon's route once it can remove a clone with edits. None was removed by hand.
