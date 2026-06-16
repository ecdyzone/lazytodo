# LazyTodo — Phases 0–3

A LazyGit-style TUI for `todo.txt`, built with Bubble Tea + Lip Gloss, with an
ephemeral daily schedule layered on top.

- **Phase 0** — 4-pane scaffold (layout, borders, focus cycling, resize).
- **Phase 1** — non-destructive `todo.txt` parser → Filters / Tasks / Details,
  with live filtering.
- **Phase 2** — task mutations (`x` / `+` / `-` / `e` / `n`) with atomic
  writeback.
- **Phase 3** — *(current)* the daily scheduler. A second file, `today.txt`,
  holds `HH:MM-HH:MM Description` time blocks shown in the Today pane.

## What works now

**Scheduling (`s` on a task)** — opens a two-step overlay:

1. `start:` enter a start time (`08:00`, `8:00`, or `8`).
2. `end/dur:` enter an end clock (`09:00`) **or** a duration (`1h`, `90m`,
   `1h30m`).

The resulting block is appended to `today.txt`, which is written atomically and
**independently of `todo.txt`** — scheduling never modifies the backlog (a core
design invariant, enforced by a test).

**Today pane** — blocks rendered chronologically (time-range header + linked
task), followed by a `BACKLOG` of incomplete tasks that aren't scheduled yet.
`j`/`k` navigate the blocks when the pane is focused.

**Linked Details** — focusing the Today pane shows the selected block's time
span, duration, and the status of its matching task (`today.txt` links back to a
task by exact description match, since `todo.txt` has no stable IDs).

Plus everything from Phases 0–2: parsing, filtering, sorting, completion,
priority, inline editing, atomic writeback, and resize-aware layout.

## Files

| File          | Responsibility                                                |
|---------------|---------------------------------------------------------------|
| `main.go`     | Resolve `todo.txt` + `today.txt` paths, parse both, run        |
| `model.go`    | `Task` / `ScheduleBlock` types, `Model` state, derived views   |
| `parser.go`   | Non-destructive `todo.txt` **and** `today.txt` parsing         |
| `schedule.go` | Pure clock/duration parsing + chronological sort               |
| `filter.go`   | Pure derive-tags / filter / sort helpers                       |
| `persist.go`  | Serialization + atomic writeback for both files                |
| `update.go`   | `Msg → Model`: nav, mutations, inline editor, scheduler, save  |
| `view.go`     | `Model → string`: panes, overlays, status footer               |
| `*_test.go`   | Parser, filter, layout, mutation, persistence, scheduler tests |
| `todo.txt`    | Sample data for `go run .`                                      |

## Run

```sh
go run .                 # ./todo.txt + ./today.txt (sibling files)
go run . /path/to/todo.txt
```

Paths: `todo.txt` via CLI arg → `$TODO_FILE` → `./todo.txt` → `~/todo.txt`;
`today.txt` via `$TODAY_FILE` → a sibling of the resolved `todo.txt`.

## Keys

```
NORMAL    j/k move   Tab / h l focus   enter apply-filter (Filters pane)
          x done   + / - priority   e edit   n new   s schedule   q quit
EDIT      enter save     esc cancel   ←/→ Home End move   ⌫ / del erase
SCHEDULE  enter confirm  esc cancel   (start, then end-clock or duration)
```

## Test

```sh
go test ./...
```

## Note on dependencies (offline / restricted networks)

Built without access to `proxy.golang.org` / `golang.org`, so `go.mod` uses
direct GitHub fetching and `replace` directives pointing the `golang.org/x/*`
packages at their GitHub mirrors. On a normal machine, drop those `replace`
lines and run `go mod tidy` to restore the canonical module paths.
