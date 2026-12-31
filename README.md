<img src="assets/branding/agentic-favicon.svg" width="48" alt="lts-agentic">

# lts-agentic-go-kit

The shared Go leaves of the LongTermSupport agentic tooling: running processes, the terminal,
prompts, files, git, shell words, durations, the clock seam and the test helpers that the other
`lts-agentic-*` repositories build on. It is a library module only; it ships no command.

Module path: `github.com/LongTermSupport/lts-agentic-go-kit`.

## Status

**Released, before `v1`.** The code was extracted from the
[fedora-desktop](https://github.com/LongTermSupport/fedora-desktop) repository, where it lived
under `src-go/internal/` (`ui/frame` has grown here since); releases are tagged from `main` and
resolve through the module proxy.
Until `v1` a change to an exported identifier is a minor version. The packages, at the module
root: `clock`, `desktopenv` (the user manager's environment, to start a desktop application with),
`duration`, `execx`, `fsx`, `ghlogin`, `gitx`, `hostvars`, `reexec`, `release`
(the newest signed release inside a version range, installed and recorded), `shellword`,
`stdinread`, `sudo`, `systemd`, `term`, `testkit/...`, `ttyecho` and `ui` (with `ui/frame`, the
shared title band, body and footer of a full-screen tool, `ui/pathinput` and `ui/esckey`).
`qakit/...` is the plumbing a repository's own QA commands share: `emit`, `rootargs`, `rootpath`,
`qatrees` (the table of trees no gate opens), `proc` (the process seam, built on `execx`),
`cmdmain` and `cmdmaintest` (a command's entry point and its test harness), `gittree` (the one
place a QA package builds a git command) and `discovery` (which files git would publish). The plan that brought the code over is
[CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/PLAN.md](CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/PLAN.md).

No history is carried over: the code arrived as one commit that names the fedora-desktop commit
it was taken from, and the plan's `HANDOVER.md` says how to read its earlier history there.

## Related repositories

- [lts-agentic-teamchat](https://github.com/LongTermSupport/lts-agentic-teamchat): the agent-team
  bus. Requires this module.
- [lts-agentic-ccy](https://github.com/LongTermSupport/lts-agentic-ccy): the container launcher.
  Requires this module and teamchat.
- [go-qa-ci](https://github.com/LongTermSupport/go-qa-ci): the QA and CI library this repository
  installs and runs (`go tool go-qa`, pinned in `qa/go.mod`).

## Quality gates

Every push and every pull request runs go-qa-ci's reusable workflows:
[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs go-qa on amd64 and arm64, a static
cross build for linux/amd64 and linux/arm64, and actions-qa-ci over the workflows;
[`.github/workflows/public-safety.yml`](.github/workflows/public-safety.yml) runs gitleaks and the
public-safety denylist over the tree and the history. `main` moves only to a commit that passed.

Run the Go gate locally with:

```bash
go -C qa tool go-qa --root .. run --no-fix
```

## Licence

MIT. See [LICENSE](LICENSE).
