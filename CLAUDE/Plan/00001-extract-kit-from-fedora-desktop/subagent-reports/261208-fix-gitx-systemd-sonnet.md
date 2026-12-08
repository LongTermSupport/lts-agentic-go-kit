# Task 6.1 fixes: gitx, systemd, hostvars, execx, ghlogin

Nothing committed. gofmt -l is empty on the five dirs; `go vet` and `go test -count=1` pass on gitx, systemd, hostvars, execx and ghlogin. No other package in the main module imports gitx. qa/rules only mentions gitx in comments and fixtures; it is a separate module and I did not run it.

## gitx (M1, M2, N2, S1/S2)

New API, in gitx.go:

- `type Option func(*Git)`

- `func New(r execx.Runner, opts ...Option) *Git`

- `func OwnRepositories(repos ...string) Option`

- `func TrustedRemotes(path string) Option`

- With no `TrustedRemotes` option no list is read, so the list is empty. `trustedRemotes` gained a `file` field, the path in use.

- `TrustedRemotesFile` is removed. `export_test.go` NewTrusting now calls `New(r, TrustedRemotes(file), OwnRepositories(own...))`.

- trusted.go comments now describe the list file with no mention of a play, run.bash or git_trusted_remotes.

- The `noted()` errors say "there is no trusted remotes list at <path>" when the file is missing. When the list is unusable they add "list read: <path>".

- The ssh gate refusal says "not a trusted remote of this host (trusted remotes list read: <path>)", or "(no trusted remotes list is configured)" when no path was given.

- `New` and `ownSSH` docs now say that a host starting with `github.com-` is one ssh-config convention for a per-account alias.

- Removed the Plan, review, B1/B2/S1 and Q14 references and the issue numbers (#471) from non-test and test comments. This covers harden.go, repo.go, remote.go, local.go, promptgit.go, promptfetch.go, release.go, upstream.go and the tests.

- Removed `project_git_unhardened`, `git-prompt-git`, play-\*.yml and run.bash.

- Kept `bash-git-prompt` because it is a public third-party tool.

- The "play-git-configure-and-tools.yml" assertion in trusted_test.go T5 now asserts "there is no trusted remotes list at". The path is already asserted there.

- Fixture `run.bash` in upstream_test.go is now `build.sh`.

## systemd (M3, S1)

- `HomeserverUp` is now `StateUp`, with its uses in systemd.go and systemd_test.go updated.
- `SetUserScopeMemory` doc keeps the plain description and drops the consumer and plan.
- The package doc no longer names a consumer's internal path.
- The test fixture unit `teamchat-server@ops.service` is now `example-server@ops.service`.

## hostvars

- The package doc now says plainly that it edits an Ansible host_vars file with ansible-vault encrypted values. "setup-rclone and vault-list share it" is gone.
- Left unchanged: the "ansible-vault ..." error strings in `ParseVault`. They name a public tool that is the function's stated purpose, and no test asserts on them.

## execx

- Removed the status-line, internal/ttyecho, internal/ui and Plan 00213/SPEC references from execx.go and session.go.
- The `WriteFile` example in secret.go no longer names ansible-playbook.
- Test fixtures `ccy-no-such-program` and `agent-bus` are now neutral names. The issue #182 reference in session_test.go is gone.

## ghlogin

- Nothing to change; the sweep found no references.

## Left

- Behaviour is unchanged except M1 to M3. The new no-option default of no list changes what a caller of the old `New(r)` gets: previously it read the default path, now it reads none.
- The doc comments on the other `Git` methods were not reviewed beyond the grep patterns. The patterns covered ccy, teamchat, agent-bus, lightning, run.bash, play-, internal/, Plan, SPEC-, issue numbers, project\_, review N, Q14, owner, ansible and lxc.
