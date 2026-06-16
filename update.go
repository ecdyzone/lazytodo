package main

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Init has no startup command; the file is parsed in main before the program
// starts.
func (m Model) Init() tea.Cmd { return nil }

// setStatus sets the transient footer message and returns a command that clears
// it after a short delay (unless a newer status supersedes it first).
func (m *Model) setStatus(text string, isErr bool) tea.Cmd {
	m.statusSeq++
	seq := m.statusSeq
	m.status, m.statusErr = text, isErr
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		return clearStatusMsg{seq: seq}
	})
}

// savedMsg reports the result of an atomic writeback.
type savedMsg struct{ err error }

// clearStatusMsg auto-dismisses the transient save indicator. seq guards against
// a stale timer wiping a newer status.
type clearStatusMsg struct{ seq int }

// Update routes messages. Resize and save results are handled regardless of
// mode; key handling branches on whether the inline editor is open.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case savedMsg:
		if msg.err != nil {
			return m, m.setStatus("save failed: "+msg.err.Error(), true)
		}
		return m, m.setStatus("saved", false)

	case clearStatusMsg:
		if msg.seq == m.statusSeq {
			m.status, m.statusErr = "", false
		}
		return m, nil

	case tea.KeyMsg:
		switch m.mode {
		case ModeEdit:
			return m.handleEditKey(msg)
		case ModeSchedule:
			return m.handleScheduleKey(msg)
		default:
			return m.handleNormalKey(msg)
		}
	}

	return m, nil
}

// ---- NORMAL mode ------------------------------------------------------------

func (m Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {

	case "q", "ctrl+c":
		return m, tea.Quit

	case "tab":
		m.focus = (m.focus + 1) % focusCount
	case "shift+tab":
		m.focus = (m.focus - 1 + focusCount) % focusCount
	case "l":
		if m.focus < focusCount-1 {
			m.focus++
		}
	case "h":
		if m.focus > 0 {
			m.focus--
		}

	case "j", "down":
		m.moveCursor(1)
	case "k", "up":
		m.moveCursor(-1)

	case "enter":
		if m.focus == FocusFilters {
			m.applyFocusedFilter()
		}

	// --- mutations (Tasks pane) ---
	case "x":
		switch m.focus {
		case FocusTasks:
			return m.mutateSelected(func(t *Task) { t.toggleDone(time.Now()) })
		case FocusSchedule:
			return m.toggleScheduledTask()
		}
	case "+", "=": // '=' is the unshifted '+' on most layouts
		return m.mutateSelected((*Task).raisePriority)
	case "-", "_":
		return m.mutateSelected((*Task).lowerPriority)

	// --- unschedule (Schedule pane) ---
	case "d":
		if m.focus == FocusSchedule {
			return m.deleteSelectedBlock()
		}

	// --- inline editor ---
	case "e":
		m.beginEditExisting()
	case "n":
		m.beginEditNew()

	// --- scheduler ---
	case "s":
		m.beginScheduling()
	}

	return m, nil
}

// mutateSelected applies fn to the task under the Tasks cursor (when focused),
// keeps the cursor on that task across any re-sort, and persists.
func (m Model) mutateSelected(fn func(*Task)) (tea.Model, tea.Cmd) {
	if m.focus != FocusTasks {
		return m, nil
	}
	sel, ok := m.selectedTask()
	if !ok {
		return m, nil
	}
	t := m.taskByID(sel.id)
	if t == nil {
		return m, nil
	}
	fn(t)
	m.cursorToID(sel.id)
	m.clampCursors()
	return m, m.persistCmd()
}

// toggleScheduledTask completes/reopens the task linked to the selected schedule
// block (matched by description) and syncs the change to todo.txt. The block
// itself stays in today.txt. Orphaned blocks (no matching task) are a no-op with
// a status note.
func (m Model) toggleScheduledTask() (tea.Model, tea.Cmd) {
	b, ok := m.selectedBlock()
	if !ok {
		return m, nil
	}
	var target *Task
	for i := range m.tasks {
		if m.tasks[i].Description == b.Description {
			target = &m.tasks[i]
			break
		}
	}
	if target == nil {
		return m, m.setStatus("no matching task — orphaned block", true)
	}
	target.toggleDone(time.Now())
	return m, m.persistCmd()
}

// deleteSelectedBlock removes the selected block from today.txt without touching
// todo.txt (the backlog is unaffected).
func (m Model) deleteSelectedBlock() (tea.Model, tea.Cmd) {
	b, ok := m.selectedBlock()
	if !ok {
		return m, nil
	}
	for i, bb := range m.schedule {
		if bb == b {
			m.schedule = append(m.schedule[:i], m.schedule[i+1:]...)
			break
		}
	}
	m.clampCursors()
	return m, m.persistTodayCmd()
}

func (m *Model) moveCursor(delta int) {
	switch m.focus {
	case FocusFilters:
		rows := m.filterRows()
		i := m.filterCursor
		for {
			i += delta
			if i < 0 || i >= len(rows) {
				return
			}
			if rows[i].selectable {
				m.filterCursor = i
				return
			}
		}
	case FocusTasks:
		i := m.taskCursor + delta
		if i >= 0 && i < len(m.visibleTasks()) {
			m.taskCursor = i
		}
	case FocusSchedule:
		i := m.scheduleCursor + delta
		if i >= 0 && i < len(m.schedule) {
			m.scheduleCursor = i
		}
	}
}

func (m *Model) applyFocusedFilter() {
	rows := m.filterRows()
	if m.filterCursor < 0 || m.filterCursor >= len(rows) {
		return
	}
	if row := rows[m.filterCursor]; row.selectable {
		m.active = row.item
		m.taskCursor = 0
		m.clampCursors()
	}
}

// ---- inline editor ----------------------------------------------------------

func (m *Model) beginEditExisting() {
	if m.focus != FocusTasks {
		return
	}
	sel, ok := m.selectedTask()
	if !ok {
		return
	}
	t := m.taskByID(sel.id)
	if t == nil {
		return
	}
	m.mode = ModeEdit
	m.editing = editExisting
	m.editID = sel.id
	m.input = serializeTask(*t) // current line (verbatim if clean)
	m.inputCursor = len([]rune(m.input))
}

func (m *Model) beginEditNew() {
	m.mode = ModeEdit
	m.editing = editNew
	m.editID = 0
	m.input = ""
	m.inputCursor = 0
}

func (m *Model) resetEditor() {
	m.mode = ModeNormal
	m.editing = editNone
	m.editID = 0
	m.input = ""
	m.inputCursor = 0
}

// applyBufferKey handles caret movement, insertion, and deletion for the shared
// input buffer (used by both the inline editor and the scheduling overlay). It
// returns true if it consumed the key.
func (m *Model) applyBufferKey(msg tea.KeyMsg) bool {
	runes := []rune(m.input)
	switch msg.Type {
	case tea.KeyLeft:
		if m.inputCursor > 0 {
			m.inputCursor--
		}
	case tea.KeyRight:
		if m.inputCursor < len(runes) {
			m.inputCursor++
		}
	case tea.KeyHome, tea.KeyCtrlA:
		m.inputCursor = 0
	case tea.KeyEnd, tea.KeyCtrlE:
		m.inputCursor = len(runes)
	case tea.KeyBackspace:
		if m.inputCursor > 0 {
			runes = append(runes[:m.inputCursor-1], runes[m.inputCursor:]...)
			m.input = string(runes)
			m.inputCursor--
		}
	case tea.KeyDelete:
		if m.inputCursor < len(runes) {
			runes = append(runes[:m.inputCursor], runes[m.inputCursor+1:]...)
			m.input = string(runes)
		}
	case tea.KeySpace:
		m.insertRunes([]rune{' '})
	case tea.KeyRunes:
		m.insertRunes(msg.Runes)
	default:
		return false
	}
	return true
}

// handleEditKey drives the inline line editor: caret movement, insertion,
// deletion, commit (Enter), and cancel (Esc).
func (m Model) handleEditKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch msg.Type {
	case tea.KeyEsc:
		m.resetEditor()
	case tea.KeyEnter:
		return m.commitEdit()
	default:
		m.applyBufferKey(msg)
	}
	return m, nil
}

func (m *Model) insertRunes(ins []rune) {
	runes := []rune(m.input)
	out := make([]rune, 0, len(runes)+len(ins))
	out = append(out, runes[:m.inputCursor]...)
	out = append(out, ins...)
	out = append(out, runes[m.inputCursor:]...)
	m.input = string(out)
	m.inputCursor += len(ins)
}

// commitEdit applies the buffer. An empty buffer cancels. Manually entered text
// is kept verbatim (the user's exact line lands on disk). If an edit changes a
// task's description, any schedule blocks pointing at the old description are
// relinked to the new one (preserving the today.txt ↔ todo.txt link), which can
// trigger a second atomic write.
func (m Model) commitEdit() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.input)
	if text == "" {
		m.resetEditor()
		return m, nil
	}

	var cmds []tea.Cmd
	switch m.editing {
	case editExisting:
		if t := m.taskByID(m.editID); t != nil {
			oldDesc := t.Description
			nt := ParseLine(text, t.LineNumber)
			nt.id = t.id
			*t = nt
			m.cursorToID(t.id)
			if nt.Description != oldDesc && m.relinkSchedule(oldDesc, nt.Description) {
				cmds = append(cmds, m.persistTodayCmd())
			}
		}
		cmds = append(cmds, m.persistCmd())

	case editNew:
		nt := ParseLine(text, len(m.tasks)+1)
		nt.id = m.nextID
		m.nextID++
		m.tasks = append(m.tasks, nt)
		m.focus = FocusTasks
		m.active = FilterItem{Kind: FilterAll} // ensure the new task is visible
		m.cursorToID(nt.id)
		cmds = append(cmds, m.persistCmd())
	}

	m.resetEditor()
	m.clampCursors()
	return m, tea.Batch(cmds...)
}

// persistCmd snapshots the current tasks into file content and writes it
// atomically off the UI path.
func (m Model) persistCmd() tea.Cmd {
	content := SerializeTasks(m.tasks)
	path := m.todoPath
	return func() tea.Msg {
		return savedMsg{err: WriteTodo(path, content)}
	}
}

// ---- scheduler --------------------------------------------------------------

// beginScheduling opens the two-step scheduling overlay for the selected task.
// Per the design invariant, scheduling never touches todo.txt.
func (m *Model) beginScheduling() {
	if m.focus != FocusTasks {
		return
	}
	sel, ok := m.selectedTask()
	if !ok {
		return
	}
	m.mode = ModeSchedule
	m.schedulingDesc = sel.Description
	m.scheduleStep = 0
	m.scheduleStart = ""
	m.scheduleErr = ""
	m.input = ""
	m.inputCursor = 0
}

func (m *Model) resetScheduler() {
	m.mode = ModeNormal
	m.schedulingDesc = ""
	m.scheduleStart = ""
	m.scheduleStep = 0
	m.scheduleErr = ""
	m.input = ""
	m.inputCursor = 0
}

// handleScheduleKey drives the scheduling overlay: step 0 captures the start
// time, step 1 captures an end time or duration and commits the block.
func (m Model) handleScheduleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch msg.Type {
	case tea.KeyEsc:
		m.resetScheduler()
		return m, nil
	case tea.KeyEnter:
		return m.advanceScheduling()
	default:
		m.applyBufferKey(msg)
		return m, nil
	}
}

// advanceScheduling validates the current field and either moves to step 1 or
// commits the finished block (persisting today.txt).
func (m Model) advanceScheduling() (tea.Model, tea.Cmd) {
	value := strings.TrimSpace(m.input)

	if m.scheduleStep == 0 {
		startMin, ok := parseClock(value)
		if !ok {
			m.scheduleErr = "invalid start time (try 08:00)"
			return m, nil
		}
		m.scheduleStart = formatClock(startMin)
		m.scheduleStep = 1
		m.scheduleErr = ""
		m.input = ""
		m.inputCursor = 0
		return m, nil
	}

	// Step 1: end time or duration.
	startMin, _ := parseClock(m.scheduleStart)
	endMin, ok := resolveEnd(startMin, value)
	if !ok {
		m.scheduleErr = "invalid end/duration (try 09:00 or 1h)"
		return m, nil
	}

	block := ScheduleBlock{
		StartTime:   m.scheduleStart,
		EndTime:     formatClock(endMin),
		Description: m.schedulingDesc,
	}
	m.schedule = append(m.schedule, block)

	// Put the Schedule cursor on the newly added block.
	desc := block.Description
	m.resetScheduler()
	for i, b := range m.sortedSchedule() {
		if b.Description == desc && b.StartTime == block.StartTime {
			m.scheduleCursor = i
			break
		}
	}
	m.clampCursors()
	return m, m.persistTodayCmd()
}

// persistTodayCmd snapshots the schedule into file content and writes today.txt
// atomically. todo.txt is untouched.
func (m Model) persistTodayCmd() tea.Cmd {
	content := SerializeSchedule(m.schedule)
	path := m.todayPath
	return func() tea.Msg {
		return savedMsg{err: WriteToday(path, content)}
	}
}
