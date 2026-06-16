package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Init has no startup command; the file is already parsed in main before the
// program starts.
func (m Model) Init() tea.Cmd { return nil }

// Update handles resize, quitting, focus movement, list navigation, and (new in
// Phase 1) applying a filter with Enter. Everything here is read-only — no task
// mutations or file writes until Phase 2.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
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

		case "enter", " ":
			m.applyFocusedFilter()
		}
	}

	return m, nil
}

// moveCursor advances the focused pane's cursor by delta, clamping at the list
// bounds. In the Filters pane it skips non-selectable divider rows.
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
		n := len(m.visibleTasks())
		i := m.taskCursor + delta
		if i >= 0 && i < n {
			m.taskCursor = i
		}

	// Schedule (placeholder until Phase 3) and Details have no cursor yet.
	default:
	}
}

// applyFocusedFilter sets the active filter from the highlighted Filters row.
// It only does anything when the Filters pane is focused.
func (m *Model) applyFocusedFilter() {
	if m.focus != FocusFilters {
		return
	}
	rows := m.filterRows()
	if m.filterCursor < 0 || m.filterCursor >= len(rows) {
		return
	}
	row := rows[m.filterCursor]
	if !row.selectable {
		return
	}
	m.active = row.item
	m.taskCursor = 0
	m.clampCursors()
}
