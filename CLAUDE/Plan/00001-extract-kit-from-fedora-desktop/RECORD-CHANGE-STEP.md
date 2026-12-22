# One step for the owner: apply the record change

What it does: removes seven of the eight gosec exceptions from `qa/record.toml` (the code no
longer makes the flagged call, or `fifotest` was fixed on this branch), renews the one that stays
(`execx` G204) with its reason and a 14-day review, and lowers the ratchet and the budgets in
`qa/go-qa.toml` to the one entry left. The evidence is in `RECORD-REVIEW.md`. The agents cannot
write these two files, so the owner applies the patch by hand.

The review date is 14 days because `qa/go-qa.toml` gives a Sonnet-signed entry low trust and a
14-day review; 30 days would be refused.

## (a) Where

On the machine that holds the go-kit checkout, in that checkout's directory
(`<go-kit checkout>`; the ops coordinator names the machine and the directory when posting this).

## (b) The command

```bash
git fetch origin && git switch ci/record-review && git apply CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/qa-record-change.patch && git add qa/record.toml qa/go-qa.toml && git commit -S -m "Review the eight record exceptions: remove seven, renew execx G204 for 14 days" -m "Decided by the repository owner on 2026-12-22." && git push origin ci/record-review
```

Then tell the coordinator the commit is on `ci/record-review`; the agents run the gate on it and
land it by the usual signed merge.

## (c) What success looks like

- `git log -1 --stat` shows one signed commit touching `qa/record.toml` and `qa/go-qa.toml`.
- `git diff HEAD~1 --stat -- qa/record.toml` shows about 74 lines removed and a few added.
- The record stage passes: `go -C qa tool go-qa --root .. run --no-fix` no longer prints
  `gqaci.record.expired`. The agents prove this on the patched tree in a clean clone before this
  step is posted; their result is in the message that carries this file.

## (d) How to undo

Before pushing: `git reset --hard HEAD~1` on the branch, which drops the commit and restores both
files (the branch is the agents' topic branch, never `main`). After pushing: do not rewrite it;
ask the coordinator for a revert commit.
