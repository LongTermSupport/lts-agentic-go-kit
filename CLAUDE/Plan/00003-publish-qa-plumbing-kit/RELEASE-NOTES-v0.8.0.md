# v0.8.0 release notes (draft)

Draft only: no tag is cut from this file. It is what the release page would say if `main` were
tagged now; the packages held on Task 1.2b are not in it and are added if they land first. The
sudo changes are in `v0.7.0` already and are not repeated.

## qakit

New packages, the plumbing a repository's own QA commands share, so no repository carries a second
copy:

- `qakit/emit`: how a gate writes its two streams: an `Emitter` remembers the first write error
  instead of losing it, and `Finish` turns a stream that could not be written into the gate's
  "cannot run" exit code.
- `qakit/rootargs`: the command line the repository-root gates share (`-h`/`--help`, `--root DIR`,
  `--scripts DIR`), refusing a missing, empty or dash-led value.
- `qakit/rootpath`: turning a gate's root and the files it was named into slash paths under the
  root, symlinks resolved, with the checkout path kept out of what a gate prints.
- `qakit/qatrees`: the table of trees no gate opens, read from the path a repository gives, and
  the judgement of which list a file belongs to. A shebang behind `env` is read past `env`'s
  options, option arguments and `NAME=value` words, so `#!/usr/bin/env -S python3` is Python.

## execx

- `Cmd.KillTree` runs a command in a process group of its own and, when its context ends, kills
  the command and everything it started, in whatever group or session each is. The tree is found
  from the parent links in `/proc` (Linux only; a process whose parent already ended is not found)
  and held still before the kill; `Run` can take up to two seconds past the context's end for them
  to be gone. A command that ends on its own, with any exit status, but leaves a process in its
  group has that group killed and `Result.Leftover` set. It is refused beside `NewSession`, a
  credential or a user namespace.
- `Result.Leftover` reports it. Without `KillTree` nothing changes.

## Compatibility

Additions only: no exported identifier is removed or changed, so this is a minor release before
`v1`.

## Record

The project record is unchanged: one entry (`gosec` G204 in `execx`), which `KillTree` is built
under without a second one.
