# Phase 5 runbook: fedora-desktop consumes the kit

The steps fedora-desktop takes once the kit is released (fedora-desktop Plan 00270 Tasks 2.5 and
2.6), written from this repository's side so each step names the evidence that it worked. The pin
is `v0.4.0`, the newest release; `v0.1.0` was the first, and its API is not the one to pin (see
section 1a). The steps run in fedora-desktop; this repository's part is to answer a defect with a
fix and a patch release, never a change to a tag.

## 1. What switches to the kit module

Every kit package of Plan 00270's INVENTORY.md. Its import path moves from
`github.com/LongTermSupport/fedora-desktop/src-go/internal/<name>` to the module path, by the table
in [HANDOVER.md](HANDOVER.md) (the one source for the mapping; the rewrite tool reads it):

| Old directory under `src-go/internal/` | Import path in this module              |
| -------------------------------------- | --------------------------------------- |
| `clock`                                | `.../lts-agentic-go-kit/clock`          |
| `duration`, `execx`, `fsx`, `ghlogin`  | `.../lts-agentic-go-kit/<name>`         |
| `gitx`, `hostvars`, `reexec`           | `.../lts-agentic-go-kit/<name>`         |
| `shellword`, `stdinread`, `term`       | `.../lts-agentic-go-kit/<name>`         |
| `ttyecho`, `ui`                        | `.../lts-agentic-go-kit/<name>`         |
| `sudo`, `systemd` (the generic halves) | `.../lts-agentic-go-kit/<name>`         |
| `fifotest`, `leakcheck`, `procend`     | `.../lts-agentic-go-kit/testkit/<name>` |
| `testchild`, `testconn`, `unitsandbox` | `.../lts-agentic-go-kit/testkit/<name>` |

What stays in fedora-desktop: the root path constants of `sudo` (their owners), the homeserver
units of `systemd` (teamchat) and the Element scope (the desktop tools). Those files import the
kit's generic halves, so they switch too; they are not deleted.

## 1a. What a consumer sees that `v0.1.0` did not have

The rewrite tool maps import paths only; these are the API changes a fedora-desktop caller must
make by hand, each a breaking change before `v1` (the minor versions `v0.2.0` and after):

- `gitx.New(runner, opts...)` takes options: `gitx.OwnRepositories(...)` names the repositories
  the caller owns (it was fixed in the package), and `gitx.TrustedRemotes(path)` names the trusted
  remotes file. The `TrustedRemotesFile` constant is gone; the caller passes its own path.
- `systemd.HomeserverUp` is `systemd.StateUp`.
- `stdinread.System` is gone: use `clock.System`.
- `reexec`'s helper environment variable is `REEXEC_HELPER_MODE` (it was `TEAMCHAT_REEXEC_HELPER`):
  a test that sets it by hand changes. The package is test support that imports `testing`: import
  it from tests only.
- `kitinfo` is deleted.
- `sudo.Capture` judges a password refusal as `AsRoot` does (the whole line, exit 1); a command
  whose own output starts like sudo's is no longer taken for sudo asking.
- New, not breaking: `ui/frame` (Screen, Stack, List, Confirm, Line, Typing, Path), `ui.CheckActions`,
  `pathinput.Spec.Hosted`.

## 2. The pin

- `go get github.com/LongTermSupport/lts-agentic-go-kit@v0.4.0`: the tag, never a pseudo-version,
  never a `replace` directive.
- `go mod vendor`, with the vendor tree committed in the same commit as the `go.mod` change.
- One `go-deps.allowlist` row for the module, with its reason.
- Evidence: `go list -m github.com/LongTermSupport/lts-agentic-go-kit` prints `v0.4.0`, and
  `vendor/modules.txt` lists the module at that version.

## 3. The order

Each step is its own commit on fedora-desktop's protected line, signed, never a force push or a
history rewrite.

1. Pin, vendor and allowlist row (section 2). The old tree still sits beside it, unused.
2. Rewrite the imports with the import-rewrite tool of this plan's Task 2.4 over fedora-desktop. It refuses an import it does not
   map that starts with the old module path, so a kit package missing from the table stops the
   run. Only import lines change.
3. Prove the switch, before anything is deleted: `go build ./...`, `go vet ./...`, every command in
   `scripts/go-binary-suites.tsv` passing its suite unchanged, and `qa-all.bash` green on F44 and
   F44-arm. A defect found here is answered by a fix in this repository and the next patch release,
   then a new pin; a tag already pushed is never moved.
4. One plain deletion commit removes the kit tree from `src-go/internal/`, and the freeze gate's row
   in `src-go/extracted-trees.tsv` goes in with it (Plan 00270 Task 2.6).
5. Run the gates below once more over the result.

## 4. The gates that prove nothing imports the old paths

- No Go file imports `github.com/LongTermSupport/fedora-desktop/src-go/internal/<kit package>`:
  `project_repo_boundary` blocks it with an empty ratchet (Plan 00270 Task 1.1), after the kit
  directories are added to the paths it forbids.
- The freeze gate refuses a commit to any deleted path, naming this repository as the new home
  (proved red against a test commit).
- `go list -deps ./...` names the module at `v0.4.0` and names no kit directory of fedora-desktop.
- `go mod verify` and `govulncheck` pass over the vendored tree; the allowlist gate fails on a
  module without a row.
- `qa-all.bash` is green on both architectures after the deletion.
- lts-agentic-teamchat and lts-agentic-ccy are extracted by their own plans and require the same
  tag (Task 5.3); a change they need here is a pull request here and a new release.
