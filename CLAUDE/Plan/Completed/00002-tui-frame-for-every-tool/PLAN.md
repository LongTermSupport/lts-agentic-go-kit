# Plan 00002: tui frame for every tool

**Status**: Complete (delivered in `70de472`, released as `v0.4.0`)
**Created**: 2026-12-08
**Owner**: repository-owner
**Priority**: Medium

## Overview

The owner's complaint about the Go tools' screens: it is not clear which level you are in, a page
does not keep the context of what you are doing, and the look copied the old bash tools. The ask is
a proper TUI library with good defaults, titles and breadcrumbs. This repository owns the shared
frame; each tool's screens migrate onto it in their own repository. Issue 11
(https://github.com/LongTermSupport/lts-agentic-go-kit/issues/11) is the request and keeps the
background.

Today `ui.Heading` draws the breadcrumb, step and context text for the line-based screens, and
`ui/frame` is a stub: a breadcrumb title and a quit key on Bubble Tea v2, Bubbles and Lip Gloss
(vendored, pinned). The frame grows from that stub into the one thing every full-screen model embeds:
a title band, an optional step bar, the body, and a footer of actions, all wrapped to the window.

## Goals

- A screen built on `frame` shows where you are (breadcrumbs, `step n/m`), what the page is about,
  and the keys that work here, on every screen, at any width down to 24 cells, losing nothing.
- One set of keys across tools: help, back, quit, and the actions of the screen in the footer.
- The frame reuses `ui.Heading` for the title text, so the line-based and full-screen screens read
  alike (DRY).
- Every behaviour has a deterministic test; none waits on a timer or on Bubble Tea's goroutines.

## Non-Goals

- Migrating any tool's screens: that belongs in each tool's repository.
- Huh forms (decision D3, below).
- Anything install-specific: a tool passes its titles and actions in.

## Decisions

Decided by the owner in issue 11: D1 Bubble Tea v2, Bubbles and Lip Gloss; D2 dependencies vendored and
pinned. Taken here as engineering choices, on the issue's recommendations:

- D3: Huh for forms is not used now. The frame has no form of its own; `ui/pathinput` and the
  `ui` pickers stay the inputs.
- D4: only the parts that survive the library swap are built first: the semantic `ui` API,
  actions, breadcrumbs in titles.
- D5: the order of migration is ccy-sessions, then ccy-teams, then the freeze tools; this repository
  ships the frame first and each tool takes it in that order.
- D8: the freeze tools take the shared frame.

Left to the owner's preference (a product look, not an engineering choice): D6, whether lxc-add's
role step is always shown, and D7, whether the mouse is on by default. The frame offers the mouse as an
option that is off until a tool turns it on, so neither blocks it.

## Tasks

### Phase 1: the frame's shape

- [x] ✅ **Task 1.1**: `frame.Screen` takes a `ui.Heading` (crumbs, step, context) and draws it as the
  title band, wrapped to the window width and following `tea.WindowSizeMsg`; a test at width 24
  loses no crumb (`ui/frame/screen_test.go`).
- [x] ✅ **Task 1.2**: the footer lists the actions of the screen from `ui`'s actions (one source
  for the key and its label, held to `ui.CheckActions`), with help toggled by `?`; a test shows an
  action's key in the footer. A back key is the body's to take, as its meaning is the tool's.
- [x] ✅ **Task 1.3**: the body is a `tea.Model` the frame wraps: it gets every message the frame
  does not own (everything but quit and help), and its view sits between the band and the footer.

### Phase 2: one reference screen

- [x] ✅ **Task 2.1**: `ExampleNewScreen` (`ui/frame/example_test.go`) is a small screen that uses all
  three bands, with its drawn output checked, no terminal and no timers.
- [x] ✅ **Task 2.2**: a real Bubble Tea program runs the screen at 80 and at 24 columns
  (`ui/frame/program_test.go`), its key held back until the first frame and the screen started at
  its width (`Screen.WithWidth`), so the window-size race that made the narrow `pathinput` test
  flaky cannot happen here. A pty adds nothing the program run does not prove, so none is used.

### Phase 3: screens that nest

- [x] ✅ **Task 3.0**: `frame.Stack` holds the open screens: `Open` and `Back` are the commands a body
  returns, Esc goes back one level (and leaves from the first), `q` leaves from any depth, only the top
  body gets messages, and every screen draws at the window width (`ui/frame/stack_test.go`).

- [x] ✅ **Task 3.1**: `frame.List` is a body of rows with a cursor, a menu per row opened as a
  screen, screen actions and menu actions on their keys, answered as a `ui.Picked` through the
  tool's pick function (`ui/frame/list_test.go`). The filter is left for its own landing.

- [x] ✅ **Task 3.2**: the list's filter: `/` opens it, every typed word must be in the row, the
  rows stay in their order, and while typing the frame's `q`, `?` and a Stack's Esc go to the list
  (`ListSpec.Filter`, a body's `Typing` method). Ranking by match score is left out.

- [x] ✅ **Task 3.3**: `frame.Confirm`, a yes/no body that starts on No unless told otherwise, has
  no y or n key, and, when destructive, ignores keys until it has been up for a moment so a key
  typed ahead cannot answer it (`ui/frame/confirm_test.go`).

- [x] ✅ **Task 3.4**: `frame.Line`, a one-line text body (check, secret, paste, Backspace, Ctrl+U,
  Ctrl+W, Esc back, `q` and `?` typed as text), and `frame.Typing`, which marks another package's
  line editor as taking every key (`ui/frame/line_test.go`). The cursor stays at the end of the line.

- [x] ✅ **Task 3.5**: `frame.Path` hosts `ui/pathinput`'s line as a body (`pathinput.Spec.Hosted` leaves
  the heading and hint to the screen; Esc goes back; the screen carries the line's cursor below the
  band) (`ui/frame/path_test.go`). The task as first written: host `ui/pathinput`'s model as a body: its view draws its own heading and
  hint, so it needs a mode that leaves both to the frame, and an Esc that goes back, not ends the
  program.

### Phase 4: hand over

- [x] ✅ **Task 4.1**: `v0.3.0` (signed) is tagged on `f0cfc0f`, which carries the Stack, List,
  Confirm, Line and Typing, and the coordinator is told, so the first tool's migration can pin it.

## Success Criteria

- [x] A tool can show a screen with a title band, a step bar and a footer of actions by passing
  those and a body model, with no layout code of its own.
- [x] The QA gate and CI are green, with the 90 percent coverage floor held and no suppression.

## Delivery & Milestones

- The frame (screen, stack, list, confirm, line, path) is on `main` and released as `v0.4.0`. Each
  tool's own screens migrate in the tool's repository, against that tag.
