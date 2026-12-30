## 01:20 · action · — — pins moved to v0.17.0

The pins move to go-qa-ci v0.17.0 (commit `c12e3f7f`) at the three workflow `uses:`, the
`go-qa-ci-ref` input and `qa/go.mod`, by `go get` and `go mod tidy`. `CLAUDE.md` names the steps.
The gate passed on one architecture, locally. Both architectures and the `go-qa` job logs' pin
line are read from the forge run of the push.
