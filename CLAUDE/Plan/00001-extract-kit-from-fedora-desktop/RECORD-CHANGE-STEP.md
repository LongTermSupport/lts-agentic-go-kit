# One step for the owner: apply the record change

What it does: removes seven of the eight gosec exceptions from `qa/record.toml` (the code no
longer makes the flagged call, or `fifotest` was fixed on this branch), renews the one that stays
(`execx` G204) with its reason and a 14-day review, and lowers the ratchet and the budgets in
`qa/go-qa.toml` to the one entry left. The evidence is in `RECORD-REVIEW.md` beside this file. The
agents cannot write these two files, so the owner applies the patch by hand.

The review date is 14 days because `qa/go-qa.toml` gives a Sonnet-signed entry low trust and a
14-day review; 30 days would be refused.

## (a) Where, and what it needs

Any directory on a machine that has git, push access to the repository and a signing key
configured for `git commit -S` (with `user.name` and `user.email` set). The clone below creates a
`lts-agentic-go-kit` directory under the one he runs it in. The ops coordinator names the machine
and the directory when posting this; this public file does not.

## (b) The command

```bash
git clone git@github.com:LongTermSupport/lts-agentic-go-kit.git && cd lts-agentic-go-kit && git switch ci/record-review && git apply CLAUDE/Plan/00001-extract-kit-from-fedora-desktop/qa-record-change.patch && git add qa/record.toml qa/go-qa.toml && git commit -S -m "Review the eight record exceptions: remove seven, renew execx G204 for 14 days" -m "Decided by the repository owner on 2026-12-22." && git push origin ci/record-review
```

If `git commit -S` fails for want of a signing key or a user name, the apply and the add have
already run: fix the key or the name and run only the `git commit` and `git push` parts. On an
existing checkout instead of a clone, run `git status` first and use `git fetch origin` in place
of the clone and the `cd`; `git apply` refuses, changing nothing, if either file has local edits.

Then tell the coordinator the commit is on `ci/record-review`; the agents run the gate on it and
land it by the usual signed merge.

## (c) What success looks like

- `git log -1 --stat` shows one signed commit touching `qa/record.toml` and `qa/go-qa.toml`.
- `git diff HEAD~1 --stat -- qa/record.toml` shows about 74 fewer lines.
- Optional, and only with a Go toolchain: `go -C qa tool go-qa --root .. run --no-fix` no longer
  prints `gqaci.record.expired`. The agents prove this on the patched tree in a clean clone
  before this step is posted; their result is in the message that carries this file.

## (d) How to undo

`git revert HEAD`, then `git push origin ci/record-review`. It adds a commit and rewrites nothing,
before or after the push.
