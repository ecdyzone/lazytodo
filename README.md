# LazyTodo — Phases 0–2

A LazyGit-style TUI for `todo.txt`, built with Bubble Tea + Lip Gloss.

- **Phase 0** — 4-pane scaffold (layout, borders, focus cycling, resize).
- **Phase 1** — non-destructive `todo.txt` parser feeding the Filters, Tasks,
  and Details panes, with live filtering (read-only).
- **Phase 2** — *(current)* task mutations with atomic writeback. The app now
  edits `todo.txt`. The Today pane remains a placeholder until the Phase 3
  scheduler.

## What works now

**Mutations (Tasks pane, `NORMAL` mode)**

- `x` — toggle completion. Completing stamps today's date; reopening clears it.
- `+` / `-` — raise / lower priority. `+` on an unprioritized task sets `(A)`;
  `-` walks `A→B→…→Z→none`. No-op on completed tasks.
- `e` — edit the selected task's raw line in an inline editor.
- `n` — compose a new task (added to the end of the file, then selected).

**Inline editor (`EDIT` mode)** — `Enter` saves, `Esc` cancels, `←/→` `Home`
`End` move the caret, `Backspace`/`Delete` remove. An empty buffer cancels
rather than creating or blanking a task.

**Persistence** — every mutation triggers an *atomic* writeback (`persist.go`):
content is written to a temp file in the same directory and `os.Rename`d over
the target, so an interrupted write can never corrupt the file. A transient
`● saved` / `● save failed` indicator appears in the footer.

**Non-destructive guarantee** — tasks you never touched are written back
**byte-for-byte** (their original line). Only mutated tasks are re-serialized
from their fields; manually edited/added tasks are stored verbatim as typed.

Plus everything from Phases 0–1: filtering, sorting (incomplete first, then by
priority), the Details pane, full keyboard navigation, and resize-aware layout.

## Files

| File           | Responsibility                                              |
|----------------|-------------------------------------------------------------|
| `main.go`      | Resolve the todo.txt path, parse it, run the program        |
| `model.go`     | `Task` type + mutations, `Model` state, derived views       |
| `parser.go`    | Non-destructive `todo.txt` line parsing                     |
| `filter.go`    | Pure derive-tags / filter / sort helpers                    |
| `persist.go`   | Task serialization + atomic writeback                       |
| `update.go`    | `Msg → Model` (resize, nav, mutations, inline editor, save) |
| `view.go`      | `Model → string` rendering, editor bar, status footer       |
| `*_test.go`    | Parser, filter/sort, layout, mutation, persistence, editor  |
| `todo.txt`     | Sample data so `go run .` shows something immediately       |

## Run

```sh
go run .                 # uses ./todo.txt (or $TODO_FILE, or ~/todo.txt)
go run . /path/to/todo.txt
```

Path resolution: CLI arg → `$TODO_FILE` → `./todo.txt` → `~/todo.txt`.

## Keys

```
NORMAL   j/k move   Tab / h l focus   enter apply-filter (Filters pane)
         x done   + / - priority   e edit   n new   q quit
EDIT     enter save   esc cancel   ←/→ Home End move   ⌫ / del erase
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
