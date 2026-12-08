# Moving a consumer from kit v0.1.0 to v0.4.0

The three consumers (lts-agentic-teamchat, lts-agentic-ccy, fedora-desktop) require the kit at
`v0.1.0`. This is the work each has to do to require `v0.4.0`, from a read-only compile check
(`go get` of the new version, then `go vet ./...`, which compiles the tests too) over a clone of
each, taken against the commits named below. Nothing was pushed to any of them. The API changes
are in [PHASE5-RUNBOOK.md](PHASE5-RUNBOOK.md) section 1a; this file is what they cost each repository.

The order is the import order of the split: teamchat, then ccy, then fedora-desktop. A consumer
that requires `v0.4.0` while another it depends on still holds `v0.1.0` is fine for the module
system (the higher version wins), so each step compiles on its own once its own sites are fixed.

## lts-agentic-teamchat (checked at `f802d51`)

Builds and vets clean against `v0.4.0`: it uses none of the changed APIs (no `gitx.New`, no
`systemd.HomeserverUp`).

- Change `go.mod` to `github.com/LongTermSupport/lts-agentic-go-kit v0.4.0` and refresh `go.sum`
  (`go get github.com/LongTermSupport/lts-agentic-go-kit@v0.4.0`).
- Tag a release that holds the new pin, so ccy and fedora-desktop require it.

## lts-agentic-ccy (checked at `a40d757`, requiring teamchat `v0.1.5`)

Does not compile against `v0.4.0`. Two changes.

1. `systemd.HomeserverUp` is `systemd.StateUp` (a rename of the constant, same value `"up"`), at
   14 sites:
   `internal/teams/board/snapshot.go:224`, `internal/teams/chooser/chooser.go:435`,
   `internal/teams/chooser/unknown.go:49` and `:79`, `internal/teams/hot/list.go:323`,
   `internal/teams/hot/add.go:107`, `internal/teams/hot/remove.go:34`,
   `internal/teams/hot/move.go:64`, `internal/teams/picker/picker.go:275`,
   `internal/teams/picker/sessions.go:360`, `internal/teams/picker/menu.go:232`,
   `internal/teams/picker/offers.go:390`, `internal/teams/picker/menu_test.go:331`,
   `internal/teams/seats/seats.go:191`.
2. `gitx.New(runner)` now trusts no remote by itself. These compile, and fail at run time (a fetch
   over ssh finds no trusted remote) until the caller passes
   `gitx.TrustedRemotes(<the path of the host's trusted list>)` and
   `gitx.OwnRepositories("<org>/<name>", ...)`. In v0.1.0 both were fixed inside the package.
   Production sites: `internal/agentbus/agentbus.go:299`, `internal/ccc/app.go:155`,
   `internal/ccproject/app.go:119`, `internal/ccylaunch/inrepo.go:166`,
   `internal/sessions/app.go:339`, `internal/teams/host/host.go:234`. Test sites (the fake runner
   needs no list, so `gitx.New(f)` there can stay): `internal/ccc/folder_test.go:19` and `:127`,
   `internal/hostcheckout/hostcheckout_test.go:49` and `:184`,
   `internal/teams/create/wizard_test.go:351` and `:1291`.
   Make the six production sites call one constructor in the repository that holds the two values,
   not six copies of them.

## fedora-desktop (checked at F44 `cd14eaf1b`, which requires kit `v0.1.0`)

The switch to the kit is already done there at `v0.1.0` (the kit trees are gone from
`src-go/internal`). Same two changes as ccy, and a third consequence of the split order.

1. `systemd.HomeserverUp` to `systemd.StateUp` at 14 sites under `src-go/internal/teams`: the same
   files and lines as the ccy list above (`board/snapshot.go:224`, `chooser/chooser.go:435`,
   `chooser/unknown.go:49` and `:79`, `hot/list.go:323`, `hot/remove.go:34`, `hot/move.go:64`,
   `hot/add.go:107`, `picker/menu.go:232`, `picker/offers.go:390`, `picker/menu_test.go:331`,
   `picker/sessions.go:360`, `picker/picker.go:275`, `seats/seats.go:191`).
2. `gitx.New(runner)` with options, at 21 sites: `cmd/checkout-gate/main.go:22`,
   `cmd/release-plan/main.go:35`, `internal/agentbus/agentbus.go:299`, `internal/ccc/app.go:155`,
   `internal/ccproject/app.go:119`, `internal/ccylaunch/inrepo.go:166`,
   `internal/promptgit/promptgit.go:65`, `internal/promptfetch/promptfetch.go:84`,
   `internal/sessions/app.go:339`, `internal/teams/host/host.go:234`,
   `internal/vmtest/app.go:289`, `internal/watchlist/app.go:53`; tests (a fake runner, so they may
   stay): `internal/ccc/folder_test.go:19` and `:127`,
   `internal/checkoutgate/checkoutgate_test.go:78`, `:281` and `:327`,
   `internal/hostcheckout/hostcheckout_test.go:49` and `:184`,
   `internal/teams/create/wizard_test.go:351` and `:1291`.
3. The constructor cannot sit in a `stays` package. By the `repoGroups` table in
   `qa/rules/table.go`, `internal/ccc`, `internal/ccproject`, `internal/ccylaunch`,
   `internal/sessions`, `internal/teams` and `internal/hostcheckout` are in the ccy group, which
   may import only the teamchat group and the kit (`kit <- teamchat <- ccy <- stays`,
   `qa/rules/repoboundary.go`); `internal/agentbus` is `stays-v1`, and `internal/promptgit`,
   `internal/promptfetch`, `internal/checkoutgate`, `internal/vmtest`, `internal/watchlist`,
   `cmd/checkout-gate` and `cmd/release-plan` are `stays`. A helper in a `stays` package imported by
   a ccy package is refused by the rule. Put it in the lowest group that needs it (the ccy group
   for the ccy sites, which `stays` may import), or let each group build its own.

## Checks per consumer

`go build ./...` and `go vet ./...` clean over the module and its tests; the consumer's own
`qa` gate green on both architectures in CI; for the two `gitx.New` changes, one test per
constructor that a fetch of the consumer's own repository over ssh finds its remote trusted (the
failure is silent in a compile, and loud only at a real fetch).
