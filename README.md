# lts-agentic-go-kit

The shared Go leaves of the LongTermSupport agentic tooling: running processes, the terminal,
prompts, files, git, shell words, durations, the clock seam and the test helpers that the other
`lts-agentic-*` repositories build on. It is a library module only; it ships no command.

Module path: `github.com/LongTermSupport/lts-agentic-go-kit`.

## Status

**Being extracted. Not yet usable.** The code is being moved here from the
[fedora-desktop](https://github.com/LongTermSupport/fedora-desktop) repository, where it lives
today under `src-go/internal/`. Until the first release (`v0.1.0`) this repository holds only its
scaffolding: the CI, the QA configuration, the agent tooling and one placeholder package
(`kitinfo`) so that every gate has something to run. The plan that brings the code over is
[CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/PLAN.md](CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/PLAN.md).

No history is carried over: the code arrives as one commit that names the fedora-desktop commit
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
