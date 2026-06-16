package main

// model.go holds all application state in a single struct, plus the dummy
// data used by the Phase 0 scaffold. No file I/O happens yet — every list
// below is hard-coded so we can verify layout, proportions, borders, focus
// cycling, and resize behavior in isolation.

// Focus identifies which pane currently receives navigation keys. The order of
// the constants defines the Tab cycle: Filters -> Tasks -> Schedule -> Details.
type Focus int

const (
	FocusFilters Focus = iota
	FocusTasks
	FocusSchedule
	FocusDetails
	focusCount // sentinel: number of focusable panes, used for wrap-around
)

func (f Focus) String() string {
	switch f {
	case FocusFilters:
		return "FILTERS"
	case FocusTasks:
		return "TASKS"
	case FocusSchedule:
		return "SCHEDULE"
	case FocusDetails:
		return "DETAILS"
	default:
		return "?"
	}
}

// row is a single displayable line in a pane. selectable rows can host the
// cursor; header/divider rows are skipped during j/k navigation. This lets the
// Filters and Schedule panes interleave section headers ("PROJ", "BACKLOG")
// with real, navigable entries while keeping the cursor logic uniform.
type row struct {
	text       string
	selectable bool
}

// Model is the single source of truth for the whole app. Phase 0 only needs a
// subset of the fields described in the design doc (no parsed Tasks/Schedule
// types yet), so the panes are populated from the dummy []row slices below.
type Model struct {
	// Terminal dimensions, updated on every tea.WindowSizeMsg.
	width  int
	height int

	// Which pane has focus.
	focus Focus

	// Per-pane cursor indices (into the corresponding []row slice).
	filterCursor   int
	taskCursor     int
	scheduleCursor int

	// Dummy content for each pane.
	filters  []row
	tasks    []row
	schedule []row

	// ready becomes true after the first WindowSizeMsg so View doesn't try to
	// lay out panes with zero width.
	ready bool
}

// initialModel builds the starting state with placeholder data that mirrors the
// mockup in the design document.
func initialModel() Model {
	return Model{
		focus: FocusTasks,
		filters: []row{
			{"● All", true},
			{"", false},
			{"─ PROJ ─", false},
			{"○ work", true},
			{"○ pers", true},
			{"", false},
			{"─ CTX ──", false},
			{"○ desk", true},
			{"○ phone", true},
		},
		tasks: []row{
			{"(A) Call client      [2]", true},
			{"(B) Write design doc [2]", true},
			{"    Draft email      [1]", true},
			{"  x Buy milk         [1]", true},
		},
		schedule: []row{
			{"08:00 ─ 09:00", false},
			{"Call client", true},
			{"", false},
			{"09:00 ─ 11:00", false},
			{"Write design doc", true},
			{"", false},
			{"── BACKLOG ─────────", false},
			{"(Unscheduled Tasks)", false},
		},
	}
}

// cursorFor returns a pointer to the active cursor for the given pane, or nil if
// the pane has no movable cursor (Details, in Phase 0).
func (m *Model) cursorFor(f Focus) *int {
	switch f {
	case FocusFilters:
		return &m.filterCursor
	case FocusTasks:
		return &m.taskCursor
	case FocusSchedule:
		return &m.scheduleCursor
	default:
		return nil
	}
}

// rowsFor returns the row slice backing the given pane.
func (m *Model) rowsFor(f Focus) []row {
	switch f {
	case FocusFilters:
		return m.filters
	case FocusTasks:
		return m.tasks
	case FocusSchedule:
		return m.schedule
	default:
		return nil
	}
}

// selectedTaskText returns the text of the currently highlighted task, used to
// give the Details pane something live to display.
func (m *Model) selectedTaskText() string {
	if m.taskCursor >= 0 && m.taskCursor < len(m.tasks) {
		return m.tasks[m.taskCursor].text
	}
	return ""
}
