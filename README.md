# LazyTodo — Phases 0–1

A LazyGit-style TUI for `todo.txt`, built with Bubble Tea + Lip Gloss.

- **Phase 0** — the 4-pane scaffold (layout, borders, focus cycling, resize).
- **Phase 1** — *(current)* a non-destructive `todo.txt` parser feeding the
  Filters, Tasks, and Details panes, with live filtering. **Read-only**: the
  file is parsed and rendered but never written. Mutations land in Phase 2; the
  Today pane is a placeholder until the Phase 3 scheduler.

## What works now

- **Parser** (`parser.go`) — handles completion marker, priority, completion +
  creation dates, projects (`+x`), contexts (`@x`), and `key:value` pairs. Every
  `Task` keeps its exact `OriginalLine` so future writebacks stay faithful. A
  missing file is treated as an empty list, not an error.
- **Tasks pane** — filtered + sorted view: incomplete before complete, then by
  priority (A→Z, unprioritized last). Priority/status column, a `[n]` tag-count
  badge, completed tasks dimmed and struck through.
- **Filters pane** — `All` plus auto-derived `PROJ` and `CTX` sections. `●`
  marks the active filter. Press `Enter` (or `Space`) to apply the highlighted
  filter; the Tasks pane and header update immediately.
- **Details pane** — metadata for the selected task: description (word-wrapped),
  status, priority, dates, projects, contexts.
- **Navigation** — `j`/`k` within a pane, `Tab`/`Shift+Tab` and `h`/`l` between
  panes, `q` to quit. Layout reflows to any terminal size (verified 45×14 up to
  120×30).

## Files

| File          | Responsibility                                          |
|---------------|---------------------------------------------------------|
| `main.go`     | Resolve the todo.txt path, parse it, run the program    |
| `model.go`    | `Task` type, `Model` state, derived read-only views     |
| `parser.go`   | Non-destructive `todo.txt` line parsing                 |
| `filter.go`   | Pure derive-tags / filter / sort helpers                |
| `update.go`   | `Msg → Model` (resize, focus, nav, apply filter)        |
| `view.go`     | `Model → string` rendering and layout math              |
| `main_test.go`| Parser, filter/sort, layout-fit, and navigation tests   |
| `todo.txt`    | Sample data so `go run .` shows something immediately   |

## Run

```sh
go run .                 # uses ./todo.txt (or $TODO_FILE, or ~/todo.txt)
go run . /path/to/todo.txt
```

Path resolution order: CLI arg → `$TODO_FILE` → `./todo.txt` → `~/todo.txt`.

## Test

```sh
go test ./...
```

## Note on dependencies (offline / restricted networks)

Built without access to `proxy.golang.org` / `golang.org`, so `go.mod` uses
direct GitHub fetching and `replace` directives pointing the `golang.org/x/*`
packages at their GitHub mirrors. On a normal machine, drop those `replace`
lines and run `go mod tidy` to restore the canonical module paths.
