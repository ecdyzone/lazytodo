package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Init satisfies tea.Model. Phase 0 has no startup command (no files to load
// yet), so it returns nil.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update is the pure(ish) Msg -> Model transition. For Phase 0 it handles only
// three things: terminal resize, quitting, and moving focus/cursor around so we
// can confirm the scaffold reacts correctly.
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

		// Cycle focus across panes.
		case "tab":
			m.focus = (m.focus + 1) % focusCount
		case "shift+tab":
			m.focus = (m.focus - 1 + focusCount) % focusCount

		// Directional focus movement (clamped, no wrap — matches a spatial
		// left/right mental model).
		case "l":
			if m.focus < focusCount-1 {
				m.focus++
			}
		case "h":
			if m.focus > 0 {
				m.focus--
			}

		// Vertical navigation within the focused pane.
		case "j", "down":
			m.moveCursor(1)
		case "k", "up":
			m.moveCursor(-1)
		}
	}

	return m, nil
}

// moveCursor advances the focused pane's cursor by delta (+1 / -1), skipping
// non-selectable rows (section headers, blank spacers, dividers) and clamping at
// the list bounds. Panes without a cursor (Details) are no-ops.
func (m *Model) moveCursor(delta int) {
	cursor := m.cursorFor(m.focus)
	rows := m.rowsFor(m.focus)
	if cursor == nil || len(rows) == 0 {
		return
	}

	i := *cursor
	for {
		i += delta
		if i < 0 || i >= len(rows) {
			return // ran off the end; leave cursor where it was
		}
		if rows[i].selectable {
			*cursor = i
			return
		}
	}
}
