package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// ---- Palette ----------------------------------------------------------------

var (
	colBorder      = lipgloss.Color("240")
	colBorderFocus = lipgloss.Color("39")
	colTitle       = lipgloss.Color("39")
	colDim         = lipgloss.Color("244")
	colMuted       = lipgloss.Color("240")
	colSelBg       = lipgloss.Color("236")
	colSelFg       = lipgloss.Color("231")
	colBarBg       = lipgloss.Color("237")
	colBarFg       = lipgloss.Color("252")
	colActive      = lipgloss.Color("42") // active-filter marker
)

var (
	dimStyle    = lipgloss.NewStyle().Foreground(colDim)
	mutedStyle  = lipgloss.NewStyle().Foreground(colMuted)
	selStyle    = lipgloss.NewStyle().Foreground(colSelFg).Background(colSelBg)
	activeStyle = lipgloss.NewStyle().Foreground(colActive)
)

// Border + padding overhead per pane.
const (
	hBorder  = 2
	hPadding = 2
	vBorder  = 2
	hChrome  = hBorder + hPadding
)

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

// View renders header + four-pane body + footer, reflowing from m.width/height.
func (m Model) View() string {
	if !m.ready {
		return "initializing lazytodo…"
	}
	if m.width < 40 || m.height < 12 {
		return fmt.Sprintf("terminal too small (%dx%d) — need at least 40x12", m.width, m.height)
	}

	header := m.renderHeader()
	footer := m.renderFooter()

	var inputBar string
	extra := 0
	if m.mode != ModeNormal {
		inputBar = m.renderInputBar()
		extra = lipgloss.Height(inputBar)
	}

	bodyHeight := m.height - lipgloss.Height(header) - lipgloss.Height(footer) - extra
	if bodyHeight < vBorder+1 {
		bodyHeight = vBorder + 1
	}
	body := m.renderBody(bodyHeight)

	sections := []string{header, body}
	if m.mode != ModeNormal {
		sections = append(sections, inputBar)
	}
	sections = append(sections, footer)
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// renderInputBar dispatches to the editor or scheduler overlay.
func (m Model) renderInputBar() string {
	if m.mode == ModeSchedule {
		return m.renderScheduleInput()
	}
	return m.renderInput()
}

// renderScheduleInput draws the two-step scheduling overlay.
func (m Model) renderScheduleInput() string {
	desc := m.schedulingDesc
	if len(desc) > 28 {
		desc = string([]rune(desc)[:27]) + "…"
	}

	var prompt string
	if m.scheduleStep == 0 {
		prompt = fmt.Sprintf("sched ▸ %s | start: ", desc)
	} else {
		prompt = fmt.Sprintf("sched ▸ %s | %s– end/dur: ", desc, m.scheduleStart)
	}

	label := lipgloss.NewStyle().Foreground(colSelFg).Background(colBorderFocus).Bold(true).Render(" " + prompt)
	line := label + m.bufferWithCaret()
	if m.scheduleErr != "" {
		line += lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Render("   ⚠ " + m.scheduleErr)
	}

	return lipgloss.NewStyle().Width(m.width).Background(colBarBg).Render(truncate(line, m.width))
}

// renderInput draws the single-line inline editor with a visible caret.
func (m Model) renderInput() string {
	label := "  new ▸ "
	if m.editing == editExisting {
		label = " edit ▸ "
	}
	labelStyled := lipgloss.NewStyle().Foreground(colSelFg).Background(colBorderFocus).Bold(true).Render(label)
	line := labelStyled + m.bufferWithCaret()
	return lipgloss.NewStyle().Width(m.width).Background(colBarBg).Render(truncate(line, m.width))
}

// bufferWithCaret renders the current input buffer with a reverse-video caret at
// the cursor position.
func (m Model) bufferWithCaret() string {
	runes := []rune(m.input)
	cur := m.inputCursor
	if cur > len(runes) {
		cur = len(runes)
	}
	before := string(runes[:cur])
	after := string(runes[cur:])

	caret := lipgloss.NewStyle().Reverse(true).Render(" ")
	if after != "" {
		caret = lipgloss.NewStyle().Reverse(true).Render(string([]rune(after)[0]))
		after = string([]rune(after)[1:])
	}
	return before + caret + after
}

// renderHeader shows the app name, file path, live task count, and active
// filter.
func (m Model) renderHeader() string {
	name := lipgloss.NewStyle().Bold(true).Foreground(colTitle).Render("lazytodo")
	path := dimStyle.Render("  " + m.todoPath)

	right := fmt.Sprintf("%d tasks", len(m.tasks))
	if lbl := m.activeFilterLabel(); lbl != "" {
		right += "  ·  filter: " + lbl
	}

	leftPart := name + path
	rightPart := dimStyle.Render(right)
	gap := m.width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart)
	if gap < 1 {
		gap = 1
	}
	line := leftPart + strings.Repeat(" ", gap) + rightPart

	return lipgloss.NewStyle().
		Width(m.width).Background(colBarBg).Foreground(colBarFg).
		Render(truncate(line, m.width))
}

func (m Model) renderFooter() string {
	var line1 string
	switch m.mode {
	case ModeEdit:
		line1 = " [enter] save   [esc] cancel   [←/→] move   [⌫] delete"
	case ModeSchedule:
		line1 = " [enter] confirm   [esc] cancel   (start e.g. 08:00, then 09:00 or 1h)"
	default:
		// Focus-aware hints in normal mode.
		switch m.focus {
		case FocusTasks:
			line1 = " [j/k] nav  [x] done  [+/-] prio  [e] edit  [n] new  [s] schedule  [Tab] pane  [q] quit"
		case FocusSchedule:
			line1 = " [j/k] nav  [x] done (syncs todo.txt)  [d] unschedule  [Tab] pane  [q] quit"
		case FocusFilters:
			line1 = " [j/k] nav  [enter] apply filter  [Tab] pane  [q] quit"
		default:
			line1 = " [Tab] pane  [h/l] focus  [q] quit"
		}
	}

	// Second line: transient save status when present, else the phase hint.
	line2 := " Phase 4 — sync & polish"
	line2Style := lipgloss.NewStyle().Width(m.width).Foreground(colDim)
	if m.status != "" {
		color := colActive
		if m.statusErr {
			color = lipgloss.Color("203") // red
		}
		line2 = " ● " + m.status
		line2Style = lipgloss.NewStyle().Width(m.width).Foreground(color)
	}

	hintStyle := lipgloss.NewStyle().Width(m.width).Foreground(colDim)
	return lipgloss.JoinVertical(lipgloss.Left,
		hintStyle.Render(truncate(line1, m.width)),
		line2Style.Render(truncate(line2, m.width)),
	)
}

func (m Model) activeFilterLabel() string {
	switch m.active.Kind {
	case FilterProject:
		return "+" + m.active.Value
	case FilterContext:
		return "@" + m.active.Value
	default:
		return ""
	}
}

func (m Model) renderBody(height int) string {
	widths := computeWidths(m.width)
	panes := make([]string, len(paneSpecs))
	for i, spec := range paneSpecs {
		panes[i] = m.renderPane(spec, widths[i], height)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, panes...)
}

// computeWidths splits total width by fraction, giving rounding remainder to the
// Tasks pane so the row fills the terminal exactly.
func computeWidths(total int) []int {
	widths := make([]int, len(paneSpecs))
	used := 0
	for i, spec := range paneSpecs {
		w := int(float64(total) * spec.frac)
		if w < hChrome+1 {
			w = hChrome + 1
		}
		widths[i] = w
		used += w
	}
	widths[1] += total - used
	if widths[1] < hChrome+1 {
		widths[1] = hChrome + 1
	}
	return widths
}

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

	titleText := spec.title
	if spec.focus == FocusTasks {
		titleText = padBetween(spec.title, "Sort: Prio", innerW)
	}
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(colTitle)
	if focused {
		titleStyle = titleStyle.Foreground(colSelFg).Background(colBorderFocus).Width(innerW)
	}
	title := titleStyle.Render(truncate(titleText, innerW))

	lines := []string{title, ""}
	lines = append(lines, m.paneLines(spec.focus, innerW)...)
	lines = fitHeight(lines, innerH)

	borderColor := colBorder
	if focused {
		borderColor = colBorderFocus
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1).
		Width(innerW + hPadding).
		Height(innerH).
		Render(strings.Join(lines, "\n"))
}

// paneLines dispatches to the per-pane content builder.
func (m Model) paneLines(f Focus, innerW int) []string {
	switch f {
	case FocusFilters:
		return m.renderFilterLines(innerW)
	case FocusTasks:
		return m.renderTaskLines(innerW)
	case FocusSchedule:
		return m.renderTodayLines(innerW)
	case FocusDetails:
		return m.renderDetailLines(innerW)
	default:
		return nil
	}
}

// renderFilterLines lists All + project/context sections. ● marks the active
// filter, ○ the others; the cursor row (when focused) is highlighted. Segments
// are budgeted against innerW so the row never exceeds the pane width even when
// it's only a couple of columns wide.
func (m Model) renderFilterLines(innerW int) []string {
	rows := m.filterRows()
	out := make([]string, 0, len(rows))
	for i, r := range rows {
		if !r.selectable {
			out = append(out, mutedStyle.Render(truncate(r.label, innerW)))
			continue
		}

		selected := i == m.filterCursor && m.focus == FocusFilters
		gutter := "  "
		if selected {
			gutter = "▶ "
		}
		marker := "○ "
		markerStyle := dimStyle
		if r.item.same(m.active) {
			marker = "● "
			markerStyle = activeStyle
		}

		// Budget each plain segment so the composed width is <= innerW.
		budget := innerW
		g := truncate(gutter, budget)
		budget -= runewidth.StringWidth(g)
		mk := truncate(marker, budget)
		budget -= runewidth.StringWidth(mk)
		lbl := truncate(r.label, budget)

		if selected {
			out = append(out, selStyle.Width(innerW).Render(g+mk+lbl))
		} else {
			out = append(out, g+markerStyle.Render(mk)+lbl)
		}
	}
	return out
}

// renderTaskLines renders the filtered, sorted task list with a priority/status
// column and a right-aligned tag-count badge.
func (m Model) renderTaskLines(innerW int) []string {
	vt := m.visibleTasks()
	if len(vt) == 0 {
		return []string{dimStyle.Render(truncate("  (no tasks)", innerW))}
	}
	out := make([]string, 0, len(vt))
	for i, t := range vt {
		status := "    "
		switch {
		case t.IsCompleted:
			status = "  x "
		case t.Priority != "":
			status = "(" + t.Priority + ") "
		}

		badge := ""
		if n := len(t.Projects) + len(t.Contexts); n > 0 {
			badge = fmt.Sprintf("[%d]", n)
		}

		selected := i == m.taskCursor && m.focus == FocusTasks
		cursor := "  "
		if selected {
			cursor = "▶ "
		}

		body := padBetween(status+t.Description, badge, innerW-2)
		line := truncate(cursor+body, innerW)

		switch {
		case selected:
			out = append(out, selStyle.Width(innerW).Render(line))
		case t.IsCompleted:
			out = append(out, dimStyle.Strikethrough(true).Render(line))
		default:
			out = append(out, line)
		}
	}
	return out
}

// renderTodayLines renders the daily schedule chronologically: each block as a
// time-range header plus its description, followed by a BACKLOG section listing
// unscheduled incomplete tasks.
func (m Model) renderTodayLines(innerW int) []string {
	blocks := m.sortedSchedule()
	var out []string

	if len(blocks) == 0 {
		out = append(out, dimStyle.Render(truncate("(nothing scheduled)", innerW)))
		out = append(out, "")
		out = append(out, dimStyle.Render(truncate("Press s on a task to", innerW)))
		out = append(out, dimStyle.Render(truncate("add a time block.", innerW)))
	}

	for i, b := range blocks {
		header := b.StartTime + " ─ " + b.EndTime
		out = append(out, mutedStyle.Render(truncate(header, innerW)))

		selected := i == m.scheduleCursor && m.focus == FocusSchedule
		cursor := "  "
		if selected {
			cursor = "▶ "
		}
		descLine := truncate(cursor+b.Description, innerW)

		// Reflect completion synced from todo.txt: a block whose linked task is
		// done is dimmed and struck through.
		linkedDone := false
		if t, ok := m.taskByDescription(b.Description); ok && t.IsCompleted {
			linkedDone = true
		}

		switch {
		case selected:
			out = append(out, selStyle.Width(innerW).Render(descLine))
		case linkedDone:
			out = append(out, dimStyle.Strikethrough(true).Render(descLine))
		default:
			out = append(out, descLine)
		}
		out = append(out, "")
	}

	// Backlog section.
	backlog := m.unscheduledTasks()
	out = append(out, mutedStyle.Render(truncate("── BACKLOG ─────────", innerW)))
	if len(backlog) == 0 {
		out = append(out, dimStyle.Render(truncate("(all tasks scheduled)", innerW)))
	}
	for _, t := range backlog {
		out = append(out, dimStyle.Render(truncate("  "+t.Description, innerW)))
	}
	return out
}

// renderDetailLines shows metadata for the focused item: a schedule block when
// the Schedule pane is focused, otherwise the selected task.
func (m Model) renderDetailLines(innerW int) []string {
	if m.focus == FocusSchedule {
		return m.renderScheduleDetail(innerW)
	}
	return m.renderTaskDetail(innerW)
}

// renderScheduleDetail shows the selected block's time span and links back to
// its matching task (if any).
func (m Model) renderScheduleDetail(innerW int) []string {
	b, ok := m.selectedBlock()
	if !ok {
		return []string{dimStyle.Render(truncate("(no block selected)", innerW))}
	}

	var out []string
	out = append(out, wrap(b.Description, innerW)...)
	out = append(out, "")
	out = append(out, dimStyle.Render(truncate("Time", innerW)))
	out = append(out, truncate("  "+b.StartTime+" – "+b.EndTime, innerW))

	if startMin, ok := parseClock(b.StartTime); ok {
		if endMin, ok := parseClock(b.EndTime); ok && endMin > startMin {
			dur := endMin - startMin
			out = append(out, dimStyle.Render(truncate("Duration", innerW)))
			out = append(out, truncate(fmt.Sprintf("  %dh %02dm", dur/60, dur%60), innerW))
		}
	}

	out = append(out, dimStyle.Render(truncate("Linked task", innerW)))
	if t, ok := m.taskByDescription(b.Description); ok {
		status := "Pending"
		if t.IsCompleted {
			status = "Completed"
		}
		out = append(out, truncate("  "+status, innerW))
	} else {
		out = append(out, dimStyle.Render(truncate("  (orphaned)", innerW)))
	}
	return out
}

// renderTaskDetail shows metadata for the selected task.
func (m Model) renderTaskDetail(innerW int) []string {
	t, ok := m.selectedTask()
	if !ok {
		return []string{dimStyle.Render(truncate("(no task selected)", innerW))}
	}

	var out []string
	out = append(out, wrap(t.Description, innerW)...)
	out = append(out, "")

	add := func(label, value string) {
		if value == "" {
			value = "—"
		}
		out = append(out, dimStyle.Render(truncate(label, innerW)),
			truncate("  "+value, innerW))
	}

	status := "Pending"
	if t.IsCompleted {
		status = "Completed"
	}
	add("Status", status)

	pri := ""
	if t.Priority != "" {
		pri = "(" + t.Priority + ")"
	}
	add("Priority", pri)

	add("Created", fmtDate(t.CreationDate))
	if t.IsCompleted {
		add("Completed on", fmtDate(t.CompletionDate))
	}
	add("Projects", joinTags("+", t.Projects))
	add("Contexts", joinTags("@", t.Contexts))

	if m.isScheduled(t.Description) {
		add("Scheduled", "yes")
	}
	return out
}

// ---- helpers ----------------------------------------------------------------

func fmtDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dateLayout)
}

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

func padBetween(a, b string, w int) string {
	gap := w - runewidth.StringWidth(a) - runewidth.StringWidth(b)
	if gap < 1 {
		return truncate(a, w)
	}
	return a + strings.Repeat(" ", gap) + b
}

func fitHeight(lines []string, h int) []string {
	if len(lines) > h {
		return lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return lines
}

// wrap breaks s into lines no wider than w (greedy word wrap; long words are
// hard-truncated).
func wrap(s string, w int) []string {
	if w <= 0 || s == "" {
		return []string{""}
	}
	var lines []string
	var cur string
	for _, word := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = word
		case runewidth.StringWidth(cur)+1+runewidth.StringWidth(word) <= w:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	for i, l := range lines {
		lines[i] = truncate(l, w)
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

func joinTags(prefix string, tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	parts := make([]string, len(tags))
	for i, t := range tags {
		parts[i] = prefix + t
	}
	return strings.Join(parts, " ")
}
