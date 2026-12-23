# Adoption list: the four published packages

Read-only survey of the two consumers' default branches (fedora-desktop `F44`, lts-agentic-ccy
`main`), taken on 2026-12-23, against `qakit/{emit,rootargs,rootpath,qatrees}` on this module's
`main`. "Behaviour" is what a caller can observe; wording and parameter names are not.

## The copies

Each consumer holds its copy under a nested QA module's `internal/`, written once per consumer:

| Package    | fedora-desktop (`src-go/qa/internal/<p>/`)               | lts-agentic-ccy (`qa/internal/<p>/`)                                        |
| ---------- | -------------------------------------------------------- | --------------------------------------------------------------------------- |
| `emit`     | 32 importing files                                       | 2 (`lxcattach`, `nokill`)                                                   |
| `rootargs` | 24                                                       | 2 (`lxcattach`, `nokill`)                                                   |
| `rootpath` | 34                                                       | 3 (`discovery`, `lxcattach`, `nokill`)                                      |
| `qatrees`  | 6, 4 of them tests (`bashlimits`, `changed`, `ghscopes`) | 6, 5 of them tests (`bashlimits`, `discovery`, `cmd/qa-lxc-attach-streams`) |

The two repositories' copies of `emit`, `rootargs` and `rootpath` are byte-identical to each other;
their `qatrees` differ from each other only in the table's path constant, ccy's extra `LoadFile`
and ccy's exported `Excluded`.

## What differs from the published version

- **`emit`**: one comment line (the published one says both Emitters are required and a nil one
  panics). No behaviour difference. Tests identical.
- **`rootargs`**: identical, tests too.
- **`rootpath`**: parameters `path` renamed `p` and one comment sentence added (a relative path
  is judged by its spelling and a symlink inside the tree is not followed). No behaviour
  difference. Tests identical.
- **`qatrees`** (the only package where a call changes):
  - `Load(fsys)` becomes `Load(fsys, file)`: the table's path is a parameter. The consumer's own
    `File` constant (fedora-desktop `scripts/qa-trees.tsv`, ccy `qa/trees.tsv`) moves into the
    consumer, in one place, and is passed in. Every `qatrees.File` use (tests build a tree with
    it) becomes that constant.
  - `Parse(r, name)` is unchanged. Error texts still name the table by the file given, so the
    messages are the same; the published `Table` carries that name as `Source`.
  - ccy only: `LoadFile(path)` (an operating-system path) has no published equivalent. Its one
    caller gets `Load(os.DirFS(dir), base)`, or the consumer keeps a three-line wrapper if it
    needs the absolute path in the message.
  - `Excluded` is exported in the published package and in ccy's copy (its `discovery` calls it);
    fedora-desktop's copy keeps it unexported and has no outside caller. No change of meaning.
  - **Behaviour change:** the published shebang reader looks past `env`'s options, option
    arguments and `NAME=value` words. The consumers' copies take the word after `env` as the
    program, so a file whose first line is `#!/usr/bin/env -S python3 -I` and whose name does not
    end in `.py` was judged not Python and now is (a `.py` name is Python before the shebang is
    read, in both versions). Checked on both default branches: ccy has no such first line;
    fedora-desktop has 91 first lines of the form `env -S ...`, 90 of them `env -S bash -c '...'`
    (program `bash`, judged as before) and one `env -S python3 -I` in a file named `.py`, which is
    Python either way. So no file in either consumer changes list.
  - Tests: the consumers' `qatrees` tests differ from the published ones in the loader calls
    above; ccy's `onereader_test.go` has no published counterpart and moves with the call sites.

## What each file would import

Every importer replaces `<module>/qa/internal/<p>` with
`github.com/LongTermSupport/lts-agentic-go-kit/qakit/<p>` and nothing else in the file changes for
`emit`, `rootargs` and `rootpath`. The `internal/<p>` directories and their tests are then deleted.

## Preconditions

- **A release tag.** `v0.7.0` predates `qakit/`, so no tag holds the packages. The first consumer to
  adopt needs the next tag cut from `main` (with the gate and a review); until then nothing here
  is resolvable through the module proxy. No tag is cut for this list.
- **A requirement.** fedora-desktop's QA module pins the kit at v0.4.3 (its main module v0.5.0):
  the QA module's pin moves to the new tag. ccy's QA module does not require the kit at all
  (only its main module does, at v0.6.2): it gains the requirement, with its `go.sum` lines.

## Order

1. Cut the tag (one release, carrying `qakit/` and the packages that follow it).
2. lts-agentic-ccy first: three small packages, two importing files each (`emit`, `rootargs`),
   `rootpath` three, and the `qatrees` change at 6 files; one branch, `qatrees` last in it.
3. fedora-desktop second: the same four, in the order `rootargs`, `emit`, `rootpath` (identical
   code, many files, mechanical), then `qatrees`.
4. `proc`, `cmdmain`, `cmdmaintest` and `discovery` follow once Task 1.2b has landed; their
   copies differ from the published ones in more than names (the process runner's tree kill, the
   repository lists that became `Env.Extra`) and are not part of this list.

A consumer branch per consumer, gated by that consumer's own QA run; no consumer edit is made
from this module.
