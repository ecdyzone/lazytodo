package main

import "time"

// model.go defines application state, the Task type, and the in-memory task
// mutations. As of Phase 2 tasks can be toggled, re-prioritized, edited, and
// added; changes are persisted by update.go via an atomic writeback.

// Task is the parsed representation of one todo.txt line.
//
// Two unexported fields support editing without breaking the non-destructive
// contract:
//   - id:    a stable in-session identity, so the sorted/filtered view can map a
//     selected row back to its entry in the master slice.
//   - dirty: set when a task's fields have changed and the original line is no
//     longer authoritative; the serializer rebuilds dirty tasks and emits
//     clean ones verbatim.
type Task struct {
	OriginalLine   string
	LineNumber     int
	IsCompleted    bool
	Priority       string // "A".."Z", or "" for none
	CompletionDate time.Time
	CreationDate   time.Time
	Description    string
	Projects       []string
	Contexts       []string
	Pairs          map[string]string

	id    int
	dirty bool
}

// toggleDone flips completion. Completing stamps the completion date; reopening
// clears it. Priority is preserved in memory either way.
func (t *Task) toggleDone(now time.Time) {
	t.dirty = true
	if t.IsCompleted {
		t.IsCompleted = false
		t.CompletionDate = time.Time{}
		return
	}
	t.IsCompleted = true
	t.CompletionDate = now
}

// raisePriority moves priority toward A (higher). Unprioritized tasks jump to A.
// No-op on completed tasks or when already at A.
func (t *Task) raisePriority() {
	if t.IsCompleted {
		return
	}
	switch {
	case t.Priority == "":
		t.Priority = "A"
		t.dirty = true
	case t.Priority == "A":
		// already highest
	default:
		t.Priority = string(t.Priority[0] - 1)
		t.dirty = true
	}
}

// lowerPriority moves priority toward Z, then off entirely. No-op on completed
// or already-unprioritized tasks.
func (t *Task) lowerPriority() {
	if t.IsCompleted || t.Priority == "" {
		return
	}
	t.dirty = true
	if t.Priority == "Z" {
		t.Priority = ""
		return
	}
	t.Priority = string(t.Priority[0] + 1)
}

// ScheduleBlock is one time block in the ephemeral daily schedule (today.txt).
// Description links back to a Task by exact string match — todo.txt has no
// stable IDs, so the description is the join key between the two files.
type ScheduleBlock struct {
	StartTime   string // "HH:MM"
	EndTime     string // "HH:MM"
	Description string
}

// Focus identifies which pane receives navigation keys.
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

// Mode is the input mode. Phase 2 uses NORMAL and EDIT (the SCHEDULE/COMMAND
// modes from the design doc arrive with later phases).
type Mode int

const (
	ModeNormal Mode = iota
	ModeEdit
	ModeSchedule
)

// editKind distinguishes editing an existing task from composing a new one.
type editKind int

const (
	editNone editKind = iota
	editExisting
	editNew
)

// filterRow is one displayed line in the Filters pane.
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

	todoPath  string
	todayPath string

	tasks    []Task
	schedule []ScheduleBlock
	nextID   int

	focus  Focus
	mode   Mode
	active FilterItem

	filterCursor   int
	taskCursor     int
	scheduleCursor int

	// Inline editor state (valid while mode == ModeEdit).
	editing     editKind
	editID      int
	input       string
	inputCursor int

	// Scheduling overlay state (valid while mode == ModeSchedule).
	schedulingDesc string // task description being scheduled
	scheduleStart  string // captured start time after step 1
	scheduleStep   int    // 0 = entering start, 1 = entering end/duration
	scheduleErr    string // inline validation message

	// Transient save feedback shown in the footer.
	status    string
	statusErr bool
	statusSeq int
}

// initialModel seeds state from parsed tasks + schedule, assigning each task a
// stable id.
func initialModel(todoPath, todayPath string, tasks []Task, schedule []ScheduleBlock) Model {
	for i := range tasks {
		tasks[i].id = i + 1
	}
	return Model{
		todoPath:  todoPath,
		todayPath: todayPath,
		tasks:     tasks,
		schedule:  schedule,
		nextID:    len(tasks) + 1,
		focus:     FocusTasks,
		mode:      ModeNormal,
		active:    FilterItem{Kind: FilterAll},
	}
}

// visibleTasks is the filtered + sorted Tasks-pane view, recomputed on demand.
func (m Model) visibleTasks() []Task {
	return sortTasks(applyFilter(m.tasks, m.active))
}

// selectedTask returns the task under the Tasks cursor (a copy), or false.
func (m Model) selectedTask() (Task, bool) {
	vt := m.visibleTasks()
	if m.taskCursor < 0 || m.taskCursor >= len(vt) {
		return Task{}, false
	}
	return vt[m.taskCursor], true
}

// taskByID returns a pointer to the master-slice task with the given id.
func (m *Model) taskByID(id int) *Task {
	for i := range m.tasks {
		if m.tasks[i].id == id {
			return &m.tasks[i]
		}
	}
	return nil
}

// cursorToID positions the Tasks cursor on the task with the given id, if it is
// currently visible.
func (m *Model) cursorToID(id int) {
	for i, t := range m.visibleTasks() {
		if t.id == id {
			m.taskCursor = i
			return
		}
	}
}

// filterRows builds the Filters pane contents from the tags present in the task
// set: an "All" entry, then PROJ and CTX sections (omitted when empty).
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

// sortedSchedule returns the schedule blocks in chronological order.
func (m Model) sortedSchedule() []ScheduleBlock {
	return sortSchedule(m.schedule)
}

// selectedBlock returns the block under the Schedule cursor (a copy), or false.
func (m Model) selectedBlock() (ScheduleBlock, bool) {
	ss := m.sortedSchedule()
	if m.scheduleCursor < 0 || m.scheduleCursor >= len(ss) {
		return ScheduleBlock{}, false
	}
	return ss[m.scheduleCursor], true
}

// isScheduled reports whether a task description already has a time block.
func (m Model) isScheduled(desc string) bool {
	for _, b := range m.schedule {
		if b.Description == desc {
			return true
		}
	}
	return false
}

// unscheduledTasks returns incomplete tasks that have no matching schedule block
// — the "backlog" shown beneath the day's plan.
func (m Model) unscheduledTasks() []Task {
	var out []Task
	for _, t := range m.tasks {
		if !t.IsCompleted && !m.isScheduled(t.Description) {
			out = append(out, t)
		}
	}
	return out
}

// relinkSchedule updates schedule blocks that pointed at oldDesc to newDesc,
// preserving the today.txt ↔ todo.txt link when a task is renamed. Returns
// whether any block changed.
func (m *Model) relinkSchedule(oldDesc, newDesc string) bool {
	changed := false
	for i := range m.schedule {
		if m.schedule[i].Description == oldDesc {
			m.schedule[i].Description = newDesc
			changed = true
		}
	}
	return changed
}

// taskByDescription finds a task whose Description exactly matches desc (the
// link key from a schedule block back to a task).
func (m Model) taskByDescription(desc string) (Task, bool) {
	for _, t := range m.tasks {
		if t.Description == desc {
			return t, true
		}
	}
	return Task{}, false
}

// clampCursors keeps cursors within the bounds of their current lists.
func (m *Model) clampCursors() {
	if n := len(m.visibleTasks()); m.taskCursor >= n {
		m.taskCursor = n - 1
	}
	if m.taskCursor < 0 {
		m.taskCursor = 0
	}

	if n := len(m.schedule); m.scheduleCursor >= n {
		m.scheduleCursor = n - 1
	}
	if m.scheduleCursor < 0 {
		m.scheduleCursor = 0
	}

	rows := m.filterRows()
	if m.filterCursor >= len(rows) {
		m.filterCursor = len(rows) - 1
	}
	if m.filterCursor < 0 {
		m.filterCursor = 0
	}
}
