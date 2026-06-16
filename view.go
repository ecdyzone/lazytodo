package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// ---- Palette ----------------------------------------------------------------

var (
	colBorder      = lipgloss.Color("240") // dim grey, unfocused pane border
	colBorderFocus = lipgloss.Color("39")  // bright cyan, focused pane border
	colTitle       = lipgloss.Color("39")
	colDim         = lipgloss.Color("244")
	colSelBg       = lipgloss.Color("236") // selected-row background
	colSelFg       = lipgloss.Color("231")
	colBarBg       = lipgloss.Color("237")
	colBarFg       = lipgloss.Color("252")
)

// Border overhead: rounded border adds 1 col/row each side, and we apply 1 col
// of horizontal padding each side. So a pane's total footprint is its inner
// content size plus these constants.
const (
	hBorder  = 2 // left + right border
	hPadding = 2 // left + right padding
	vBorder  = 2 // top + bottom border
	hChrome  = hBorder + hPadding
)

// paneSpec describes one pane's proportional share of the available width.
type paneSpec struct {
	focus Focus
	title string
	frac  float64
}

var paneSpecs = []paneSpec{
	{FocusFilters, "FILTERS", 0.15},
	{FocusTasks, "TASKS", 0.35},
	{FocusSchedule, "TODAY", 0.30},
	{FocusDetails, "DETAILS", 0.20},
}

// View renders the whole UI: header bar, the four-pane body, and the footer
// hint bar. Everything is recomputed from m.width / m.height so it reflows on
// resize.
func (m Model) View() string {
	if !m.ready {
		return "initializing lazytodo…"
	}

	// Gracefully refuse to draw in a terminal too small to be meaningful.
	if m.width < 40 || m.height < 12 {
		return fmt.Sprintf("terminal too small (%dx%d) — need at least 40x12", m.width, m.height)
	}

	header := m.renderHeader()
	footer := m.renderFooter()
	bodyHeight := m.height - lipgloss.Height(header) - lipgloss.Height(footer)
	if bodyHeight < vBorder+1 {
		bodyHeight = vBorder + 1
	}

	body := m.renderBody(bodyHeight)

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

// renderHeader draws the top title bar spanning the full terminal width.
func (m Model) renderHeader() string {
	left := lipgloss.NewStyle().Bold(true).Foreground(colTitle).Render("lazytodo")
	path := lipgloss.NewStyle().Foreground(colDim).Render("  ~/todo.txt & ~/today.txt")
	right := lipgloss.NewStyle().Foreground(colDim).Render("42 tasks")

	leftPart := left + path
	gap := m.width - lipgloss.Width(leftPart) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	line := leftPart + strings.Repeat(" ", gap) + right

	return lipgloss.NewStyle().
		Width(m.width).
		Background(colBarBg).
		Foreground(colBarFg).
		Render(truncate(line, m.width))
}

// renderFooter draws the two-line keybinding hint bar at the bottom.
func (m Model) renderFooter() string {
	line1 := " [j/k] nav   [Tab] pane   [h/l] focus   [q] quit"
	line2 := " [x] toggle done   [e] edit   [s] schedule   [n] new   (Phase 0: nav only)"

	style := lipgloss.NewStyle().Width(m.width).Foreground(colDim)
	return lipgloss.JoinVertical(lipgloss.Left,
		style.Render(truncate(line1, m.width)),
		style.Render(truncate(line2, m.width)),
	)
}

// renderBody computes each pane's width from its fractional share, renders the
// four panes, and joins them horizontally.
func (m Model) renderBody(height int) string {
	widths := computeWidths(m.width)

	panes := make([]string, len(paneSpecs))
	for i, spec := range paneSpecs {
		panes[i] = m.renderPane(spec, widths[i], height)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, panes...)
}

// computeWidths distributes total terminal width across the four panes by their
// fractions, then hands any leftover columns (from integer rounding) to the
// widest pane so the panes always sum to exactly total. The returned values are
// each pane's *total* footprint (content + border + padding).
func computeWidths(total int) []int {
	widths := make([]int, len(paneSpecs))
	used := 0
	for i, spec := range paneSpecs {
		w := int(float64(total) * spec.frac)
		if w < hChrome+1 { // guarantee at least 1 content column
			w = hChrome + 1
		}
		widths[i] = w
		used += w
	}

	// Reconcile rounding drift against the Tasks pane (index 1, the widest).
	diff := total - used
	widths[1] += diff
	if widths[1] < hChrome+1 {
		widths[1] = hChrome + 1
	}
	return widths
}

// renderPane renders a single bordered pane: a styled title line followed by the
// pane's content rows, padded/truncated to fit, all wrapped in a border whose
// color reflects focus.
func (m Model) renderPane(spec paneSpec, totalWidth, totalHeight int) string {
	innerW := totalWidth - hChrome
	if innerW < 1 {
		innerW = 1
	}
	innerH := totalHeight - vBorder
	if innerH < 1 {
		innerH = 1
	}

	focused := m.focus == spec.focus

	// Title line (with a small sort indicator on the Tasks pane to mirror the
	// mockup). Reverse-highlighted when the pane is focused.
	titleText := spec.title
	if spec.focus == FocusTasks {
		titleText = padBetween(spec.title, "Sort: Prio", innerW)
	}
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(colTitle)
	if focused {
		titleStyle = titleStyle.Foreground(colSelFg).Background(colBorderFocus).Width(innerW)
	}
	title := titleStyle.Render(truncate(titleText, innerW))

	// Body lines for this pane.
	var lines []string
	lines = append(lines, title)
	lines = append(lines, "") // spacer under the title

	for _, l := range m.paneLines(spec.focus, innerW) {
		lines = append(lines, l)
	}

	// Pad/clip the block to exactly innerH lines.
	lines = fitHeight(lines, innerH, innerW)

	content := strings.Join(lines, "\n")

	borderColor := colBorder
	if focused {
		borderColor = colBorderFocus
	}
	// lipgloss Width() covers content + padding (not border). innerW is the
	// text width, so the style width must add the horizontal padding back.
	paneStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1).
		Width(innerW + hPadding).
		Height(innerH)

	return paneStyle.Render(content)
}

// paneLines produces the per-pane content rows (excluding title), applying the
// cursor highlight to the focused pane's selected row.
func (m Model) paneLines(f Focus, innerW int) []string {
	if f == FocusDetails {
		return m.detailLines(innerW)
	}

	rows := m.rowsFor(f)
	cursor := -1
	if c := m.focusedCursorValue(f); c >= 0 {
		cursor = c
	}

	out := make([]string, 0, len(rows))
	for i, r := range rows {
		text := r.text
		if r.text == "" {
			out = append(out, "")
			continue
		}

		selected := i == cursor && m.focus == f
		prefix := "  "
		if selected {
			prefix = "▶ "
		} else if !r.selectable {
			prefix = ""
		}

		line := truncate(prefix+text, innerW)
		if selected {
			line = lipgloss.NewStyle().
				Foreground(colSelFg).
				Background(colSelBg).
				Width(innerW).
				Render(line)
		} else if !r.selectable {
			line = lipgloss.NewStyle().Foreground(colDim).Render(line)
		}
		out = append(out, line)
	}
	return out
}

// focusedCursorValue returns the cursor index for a pane, or -1 if none.
func (m Model) focusedCursorValue(f Focus) int {
	switch f {
	case FocusFilters:
		return m.filterCursor
	case FocusTasks:
		return m.taskCursor
	case FocusSchedule:
		return m.scheduleCursor
	default:
		return -1
	}
}

// detailLines renders the Details pane, reflecting whatever task is selected so
// we can confirm cross-pane selection plumbing works even in the scaffold.
func (m Model) detailLines(innerW int) []string {
	sel := m.selectedTaskText()
	dim := lipgloss.NewStyle().Foreground(colDim)
	return []string{
		truncate("▶ "+strings.TrimSpace(sel), innerW),
		"",
		dim.Render(truncate("Status:   Pending", innerW)),
		dim.Render(truncate("Priority: (A)", innerW)),
		dim.Render(truncate("Project:  +work", innerW)),
		dim.Render(truncate("Context:  @phone", innerW)),
		"",
		dim.Render(truncate("(dummy metadata)", innerW)),
	}
}

// ---- text helpers -----------------------------------------------------------

// truncate clips s to a maximum display width of w, appending an ellipsis when
// it cuts. Width is measured in terminal cells (runewidth), so wide runes and
// box-drawing characters behave correctly.
func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	return runewidth.Truncate(s, w, "…")
}

// padBetween left-justifies a and right-justifies b within width w.
func padBetween(a, b string, w int) string {
	gap := w - runewidth.StringWidth(a) - runewidth.StringWidth(b)
	if gap < 1 {
		return truncate(a, w)
	}
	return a + strings.Repeat(" ", gap) + b
}

// fitHeight pads a block of lines up to exactly h rows (adding blank lines) or
// clips it down, so every pane is the same height regardless of content.
func fitHeight(lines []string, h, w int) []string {
	if len(lines) > h {
		return lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return lines
}
