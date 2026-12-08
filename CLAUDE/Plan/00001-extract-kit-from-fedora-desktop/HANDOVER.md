# Plan 00001: handover from fedora-desktop

Where the code of this repository came from, and how to read its history before it arrived. No
history was carried over (fedora-desktop Plan 00270, decision Q2): the code arrived as one commit
of the tree as it stood at one fedora-desktop commit.

## Source

- Repository: <https://github.com/LongTermSupport/fedora-desktop>
- Source commit: `a588f2e9e3df5291ad8ced8582810d22b4c08515` (on fedora-desktop's `F44`)
- Initial commit here: `7e8e2e00d2aa712cb81a0c0d0a4eb81d1b974b21`; the imports were rewritten to
  this module in `8a1918f`
- Old module path: `github.com/LongTermSupport/fedora-desktop/src-go`
- New module path: `github.com/LongTermSupport/lts-agentic-go-kit`

One file changed in fedora-desktop after the source commit and before its freeze gate held the
kit trees: `src-go/internal/ttyecho/ttyecho_test.go` (fedora-desktop `1c7a3d7d6`, an interrupted
`select` retried on `EINTR`). It is carried here as `ttyecho/ttyecho_test.go`, by commit `6d9fdec`
(the one that completed this file).

## Where each path landed

| fedora-desktop path (at the source commit) | Path here              |
| ------------------------------------------ | ---------------------- |
| `src-go/internal/clock/`                   | `clock/`               |
| `src-go/internal/duration/`                | `duration/`            |
| `src-go/internal/execx/`                   | `execx/`               |
| `src-go/internal/fsx/`                     | `fsx/`                 |
| `src-go/internal/ghlogin/`                 | `ghlogin/`             |
| `src-go/internal/gitx/`                    | `gitx/`                |
| `src-go/internal/hostvars/`                | `hostvars/`            |
| `src-go/internal/reexec/`                  | `reexec/`              |
| `src-go/internal/shellword/`               | `shellword/`           |
| `src-go/internal/stdinread/`               | `stdinread/`           |
| `src-go/internal/sudo/`                    | `sudo/`                |
| `src-go/internal/systemd/`                 | `systemd/`             |
| `src-go/internal/term/`                    | `term/`                |
| `src-go/internal/ttyecho/`                 | `ttyecho/`             |
| `src-go/internal/ui/`                      | `ui/`                  |
| `src-go/internal/fifotest/`                | `testkit/fifotest/`    |
| `src-go/internal/leakcheck/`               | `testkit/leakcheck/`   |
| `src-go/internal/procend/`                 | `testkit/procend/`     |
| `src-go/internal/testchild/`               | `testkit/testchild/`   |
| `src-go/internal/testconn/`                | `testkit/testconn/`    |
| `src-go/internal/unitsandbox/`             | `testkit/unitsandbox/` |

A sub-package keeps its place below its parent (`src-go/internal/ui/esckey/` is `ui/esckey/`).
`ui/pathinput` and `ui/frame` came with `ui/` (`src-go/internal/ui/pathinput/` and
`src-go/internal/ui/frame/` in fedora-desktop). `ui/frame` was a title-and-quit stub there; its
`Screen` (heading band, body, footer of actions) is built here (Plan 00002) and has no fedora-desktop
history.

## Reading the earlier history

Run these in a clone of fedora-desktop, with `SHA` set to the source commit above and `PATH_OLD`
to a file under a path from the left column (for example `src-go/internal/execx/exec.go`):

```bash
git log --follow SHA -- PATH_OLD           # every commit that touched the file, across renames
git blame SHA -- PATH_OLD                  # who last changed each line, as of the move
git log --follow -p SHA -- PATH_OLD        # the same commits with their diffs
```

A file split before the move (the generic halves of `sudo` and `systemd`, fedora-desktop Plan
00270 Task 1.2) has its earlier history under the fedora-desktop path of the file it was split
from; the split commit there names both halves.
