# LazyTodo

A LazyGit-style terminal UI for `todo.txt`, built with Bubble Tea + Lip Gloss,
with an ephemeral daily schedule (`today.txt`) layered on top. Implements the
full design plan, Phases 0–4.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ lazytodo  ~/todo.txt                                                  9 tasks  │
├─────────┬──────────────────────────┬──────────────────────┬───────────────────┤
│ FILTERS │ TASKS         Sort: Prio │ TODAY                │ DETAILS           │
│ ● All   │ (A) Call client      [2] │ 08:00 ─ 09:00        │ Call client       │
│ ─PROJ─  │ (B) Write design doc [2] │ ▶ Call client        │ Status  Pending   │
│ ○ work  │     Draft email      [1] │                      │ Priority (A)      │
│ ─CTX─   │   x Buy milk             │ 09:00 ─ 11:00        │ +work  @phone     │
│ ○ phone │                          │   Write design doc   │                   │
│         │                          │ ── BACKLOG ───────   │                   │
├─────────┴──────────────────────────┴──────────────────────┴───────────────────┤
│ [j/k] nav  [x] done  [+/-] prio  [e] edit  [n] new  [s] schedule  [q] quit     │
└──────────────────────────────────────────────────────────────────────────────┘
```

![screenshot](img/screenshot.png)

> Disclaimer: This project is my first time with Go language, the code was written by claude.

## Features

- **Non-destructive `todo.txt`** — full parser (priority, completion/creation
  dates, `+projects`, `@contexts`, `key:value`). Untouched lines are written
  back byte-for-byte; only mutated tasks are re-serialized.
- **Filtering & sorting** — auto-derived project/context filters; tasks sorted
  incomplete-first, then by priority.
- **Mutations** — toggle done (`x`), raise/lower priority (`+`/`-`), inline edit
  (`e`) and add (`n`), each with an **atomic** writeback.
- **Daily scheduler** — `s` opens a two-step overlay (start time, then end clock
  or duration) and appends an `HH:MM-HH:MM` block to `today.txt`. The Today pane
  shows blocks chronologically plus a backlog of unscheduled tasks.
- **Cross-file sync** — `x` on a schedule block completes its linked task in
  `todo.txt`; `d` unschedules a block from `today.txt`. Editing a task's
  description auto-relinks its schedule block. The two files are always written
  independently and atomically.

## Files

| File          | Responsibility                                                |
|---------------|---------------------------------------------------------------|
| `main.go`     | Resolve `todo.txt` + `today.txt` paths, parse both, run        |
| `model.go`    | `Task` / `ScheduleBlock` types, `Model` state, mutations       |
| `parser.go`   | Non-destructive `todo.txt` and `today.txt` parsing             |
| `schedule.go` | Pure clock/duration parsing + chronological sort               |
| `filter.go`   | Pure derive-tags / filter / sort helpers                       |
| `persist.go`  | Serialization + atomic writeback for both files                |
| `update.go`   | `Msg → Model`: nav, mutations, editor, scheduler, sync, save   |
| `view.go`     | `Model → string`: 4-pane layout, overlays, status footer       |
| `*_test.go`   | 31 tests across parsing, filtering, layout, mutation, sync     |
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
GLOBAL    Tab / Shift+Tab cycle panes   h / l focus left/right   q quit
TASKS     j/k move   x done   + / - priority   e edit   n new   s schedule
SCHEDULE  j/k move   x done (syncs todo.txt)   d unschedule
FILTERS   j/k move   enter apply filter
EDIT      enter save     esc cancel   ←/→ Home End move   ⌫ / del erase
SCHEDULE  enter confirm  esc cancel   (start time, then end-clock or duration)
 input
```

## Test

```sh
go test ./...
```

## Design invariants (all enforced)

1. **Scheduling is non-destructive to the backlog** — assigning a task to
   `today.txt` never alters its `todo.txt` line. (`TestScheduleWorkflowWritesTodayOnly`)
2. **String-matching integrity** — `today.txt` links to tasks by description;
   editing a description auto-relinks the block. (`TestEditRelinksScheduleBlock`)
3. **Dual atomic writes** — `todo.txt` and `today.txt` are written
   independently via temp-file + rename. (`TestScheduleXSyncsTodoNotToday`,
   `TestScheduleDeleteBlockTouchesTodayOnly`)

## Note on dependencies (offline / restricted networks)

Built without access to `proxy.golang.org` / `golang.org`, so `go.mod` uses
direct GitHub fetching and `replace` directives pointing the `golang.org/x/*`
packages at their GitHub mirrors. On a normal machine, drop those `replace`
lines and run `go mod tidy` to restore the canonical module paths.

## First time with go?

Here are some commands to help you:

```bash
git clone https://github.com/ecdyzone/lazytodo
cd lazytodo
go get lazytodo
go build -o lazytodo .
go run .
go test ./...
```

---

# Next Steps

Features:

- add colors (todotxt syntax)
- add search bar (fuzzy finder)
- toggle panel locations (vertically to horizontally stacked)
- integrate mouse clicks (like lazygit)

Release and docs:

- Release the binary (automate with github actions)
- Write better README.md

Future:

- send pull request to include this project in <https://github.com/rothgar/awesome-tuis>
