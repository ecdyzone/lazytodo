# LazyTodo — Phase 0 (Scaffold)

A LazyGit-style TUI for `todo.txt`. This is **Phase 0** from the design doc:
the 4-pane layout built with Bubble Tea + Lip Gloss, driven entirely by dummy
data. No file I/O, no mutations — the goal is to lock in proportions, borders,
focus handling, and resize behavior before any real logic lands.

## What works in Phase 0

- **4-pane layout** — Filters (15%), Tasks (35%), Today (30%), Details (20%),
  with a header bar and a two-line keybinding footer.
- **Resize-aware** — panes reflow on every `WindowSizeMsg`; the frame always
  fills the terminal exactly (verified 45×14 up to 130×34). Below 40×12 it shows
  a "too small" notice instead of a broken layout.
- **Focus cycling** — `Tab` / `Shift+Tab` cycle panes; `h` / `l` move focus
  left/right. The focused pane gets a bright border and highlighted title.
- **Navigation** — `j` / `k` move the cursor within the focused pane, skipping
  section headers, dividers, and blank spacers.
- **Live selection** — the Details pane reflects the currently selected task, so
  cross-pane plumbing is already exercised.
- `q` / `Ctrl+C` quit.

Everything below the surface (parsing, writes, the `s` schedule workflow) is
deferred to later phases per the design doc.

## Files

| File         | Responsibility                                        |
|--------------|-------------------------------------------------------|
| `main.go`    | Entrypoint; seeds the dummy model and runs Bubble Tea |
| `model.go`   | The single `Model` struct, `Focus` enum, dummy data   |
| `update.go`  | `Msg → Model` transitions (resize, focus, cursor)     |
| `view.go`    | `Model → string` rendering and all layout math        |
| `main_test.go` | Layout-fit, focus-cycle, and navigation tests       |

This mirrors the `model/update/view` split in the design doc; `filter.go`,
`parser.go`, and `persist.go` arrive in Phases 1–3.

## Run

```sh
go run .
```

## Build / test

```sh
go build -o lazytodo .
go test ./...
```

## Note on dependencies (offline / restricted networks)

This was built in a sandbox without access to `proxy.golang.org` or
`golang.org`. `go.mod` therefore sets up direct GitHub fetches and redirects the
`golang.org/x/*` packages to their GitHub mirrors via `replace` directives. On a
normal machine with default `GOPROXY`, you can drop those `replace` lines and run
`go mod tidy` to fetch the canonical module paths.
