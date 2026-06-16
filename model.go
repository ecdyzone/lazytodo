package main

import "time"

// model.go defines the application state and the Task type. As of Phase 1 the
// dummy []row data is gone: the Model is populated from a real parsed todo.txt
// and exposes derived, read-only views (visible tasks, filter rows). No
// mutations or file writes happen yet — those arrive in Phase 2.

// Task is the parsed representation of one todo.txt line. OriginalLine is always
// preserved so writebacks stay non-destructive. Zero-value dates (IsZero) mean
// the field was absent on disk.
type Task struct {
	OriginalLine   string
	LineNumber     int
	IsCompleted    bool
	Priority       string // "A".."Z", or "" for none
	CompletionDate time.Time
	CreationDate   time.Time
	Description    string // remaining text; also the future link key to today.txt
	Projects       []string
	Contexts       []string
	Pairs          map[string]string // key:value metadata (due:, pri:, ...)
}

// Focus identifies which pane receives navigation keys. The constant order
// defines the Tab cycle: Filters -> Tasks -> Schedule -> Details.
type Focus int

const (
	FocusFilters Focus = iota
	FocusTasks
	FocusSchedule
	FocusDetails
	focusCount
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

// filterRow is one displayed line in the Filters pane. Divider rows (PROJ/CTX
// section headers) are non-selectable and skipped by the cursor.
type filterRow struct {
	label      string
	item       FilterItem
	selectable bool
}

// Model is the single source of truth.
type Model struct {
	width  int
	height int
	ready  bool

	todoPath string

	// Parsed source of truth (file order preserved).
	tasks []Task

	// UI state.
	focus  Focus
	active FilterItem // currently applied filter (FilterAll by default)

	filterCursor int // index into filterRows()
	taskCursor   int // index into visibleTasks()
}

// initialModel builds the starting state from parsed tasks loaded at path.
func initialModel(path string, tasks []Task) Model {
	return Model{
		todoPath: path,
		tasks:    tasks,
		focus:    FocusTasks,
		active:   FilterItem{Kind: FilterAll},
	}
}

// visibleTasks returns the tasks currently shown in the Tasks pane: the master
// list narrowed by the active filter and sorted for display. Recomputed on
// demand so it always reflects the current filter.
func (m Model) visibleTasks() []Task {
	return sortTasks(applyFilter(m.tasks, m.active))
}

// selectedTask returns the task under the Tasks cursor, or (Task{}, false) when
// the visible list is empty.
func (m Model) selectedTask() (Task, bool) {
	vt := m.visibleTasks()
	if m.taskCursor < 0 || m.taskCursor >= len(vt) {
		return Task{}, false
	}
	return vt[m.taskCursor], true
}

// filterRows builds the Filters pane contents from the tags present in the task
// set: an "All" entry, then a PROJ section, then a CTX section. Sections with no
// tags are omitted.
func (m Model) filterRows() []filterRow {
	rows := []filterRow{
		{label: "All", item: FilterItem{Kind: FilterAll}, selectable: true},
	}
	projects, contexts := deriveTags(m.tasks)
	if len(projects) > 0 {
		rows = append(rows, filterRow{label: "─ PROJ ─"})
		for _, p := range projects {
			rows = append(rows, filterRow{
				label: p, item: FilterItem{Kind: FilterProject, Value: p}, selectable: true,
			})
		}
	}
	if len(contexts) > 0 {
		rows = append(rows, filterRow{label: "─ CTX ──"})
		for _, c := range contexts {
			rows = append(rows, filterRow{
				label: c, item: FilterItem{Kind: FilterContext, Value: c}, selectable: true,
			})
		}
	}
	return rows
}

// clampCursors keeps cursors within the bounds of their (possibly changed)
// lists — e.g. after applying a filter that shortens the visible task list.
func (m *Model) clampCursors() {
	if n := len(m.visibleTasks()); m.taskCursor >= n {
		m.taskCursor = n - 1
	}
	if m.taskCursor < 0 {
		m.taskCursor = 0
	}

	rows := m.filterRows()
	if m.filterCursor >= len(rows) {
		m.filterCursor = len(rows) - 1
	}
	if m.filterCursor < 0 {
		m.filterCursor = 0
	}
}
