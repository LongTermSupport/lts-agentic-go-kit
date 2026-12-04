# Plan 00001: handover from fedora-desktop

Where the code of this repository came from, and how to read its history before it arrived. No
history was carried over (fedora-desktop Plan 00270, decision Q2): the code arrived as one commit
of the tree as it stood at one fedora-desktop commit. This file is completed by Task 2.8, when
that commit exists; until then the values marked `<to fill>` are unknown.

## Source

- Repository: <https://github.com/LongTermSupport/fedora-desktop>
- Source commit: `<to fill: the full sha the initial commit's message names>`
- Initial commit here: `<to fill>`
- Old module path: `github.com/LongTermSupport/fedora-desktop/src-go`
- New module path: `github.com/LongTermSupport/lts-agentic-go-kit`

## Where each path landed

One row per moved directory (Task 2.3). The test helpers go under `testkit/`.

| fedora-desktop path (at the source commit) | Path here     |
| ------------------------------------------ | ------------- |
| `src-go/internal/<package>/`               | `<package>/`  |
| `<to fill: one row per moved package>`     | `<to fill>`   |

## Reading the earlier history

Run these in a clone of fedora-desktop, with `SHA` set to the source commit above and `PATH_OLD`
to a path from the left column:

```bash
git log --follow SHA -- PATH_OLD           # every commit that touched the file, across renames
git blame SHA -- PATH_OLD                  # who last changed each line, as of the move
git log --follow -p SHA -- PATH_OLD        # the same commits with their diffs
```

A file split during the move (for example the generic half of `sudo` or `systemd`, Task 1.2) has
its history under the fedora-desktop path of the file it was split from; the split commit in
fedora-desktop names both halves.
