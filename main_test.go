package main

import (
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
)

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

func strip(s string) string { return ansiRE.ReplaceAllString(s, "") }

// sampleTasks parses the bundled todo.txt so tests exercise real data.
func sampleTasks(t *testing.T) []Task {
	t.Helper()
	tasks, err := ParseFile("todo.txt")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatal("no tasks parsed from todo.txt")
	}
	return tasks
}

func sized(t *testing.T, w, h int) Model {
	m, _ := initialModel("todo.txt", "today.txt", sampleTasks(t), nil).Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m.(Model)
}

// ---- parser ----------------------------------------------------------------

func TestParseCompletedWithDates(t *testing.T) {
	task := ParseLine("x (D) 2024-06-10 2024-06-08 Set up repo +work @desk", 1)
	if !task.IsCompleted {
		t.Error("expected completed")
	}
	if task.CompletionDate.Format(dateLayout) != "2024-06-10" {
		t.Errorf("completion date = %v", task.CompletionDate)
	}
	if task.CreationDate.Format(dateLayout) != "2024-06-08" {
		t.Errorf("creation date = %v", task.CreationDate)
	}
	if task.Priority != "D" {
		t.Errorf("priority = %q want D", task.Priority)
	}
	if !contains(task.Projects, "work") || !contains(task.Contexts, "desk") {
		t.Errorf("tags = %v / %v", task.Projects, task.Contexts)
	}
}

func TestParsePriorityAndCreation(t *testing.T) {
	task := ParseLine("(B) 2024-06-01 Write design doc +work @desk", 2)
	if task.IsCompleted || task.Priority != "B" {
		t.Errorf("got completed=%v pri=%q", task.IsCompleted, task.Priority)
	}
	if task.CreationDate.Format(dateLayout) != "2024-06-01" {
		t.Errorf("creation = %v", task.CreationDate)
	}
	if !task.CompletionDate.IsZero() {
		t.Error("incomplete task should have no completion date")
	}
}

func TestParsePairsAndPlain(t *testing.T) {
	task := ParseLine("Pay bill +home due:2024-06-18", 3)
	if task.Pairs["due"] != "2024-06-18" {
		t.Errorf("due = %q", task.Pairs["due"])
	}
	if task.OriginalLine != "Pay bill +home due:2024-06-18" {
		t.Error("OriginalLine must be preserved verbatim")
	}
}

// ---- filter & sort ---------------------------------------------------------

func TestSortOrder(t *testing.T) {
	m := initialModel("todo.txt", "today.txt", sampleTasks(t), nil)
	vt := m.visibleTasks()
	// First task must be an incomplete (A); completed tasks must be last.
	if vt[0].Priority != "A" || vt[0].IsCompleted {
		t.Errorf("first visible = %+v, want incomplete (A)", vt[0])
	}
	for i := 1; i < len(vt); i++ {
		if vt[i-1].IsCompleted && !vt[i].IsCompleted {
			t.Error("completed task sorted before an incomplete one")
		}
	}
}

func TestApplyFilterContext(t *testing.T) {
	all := sampleTasks(t)
	got := applyFilter(all, FilterItem{Kind: FilterContext, Value: "errands"})
	if len(got) == 0 || len(got) >= len(all) {
		t.Fatalf("errands filter returned %d of %d", len(got), len(all))
	}
	for _, task := range got {
		if !contains(task.Contexts, "errands") {
			t.Errorf("task without @errands leaked through: %q", task.Description)
		}
	}
}

// ---- layout & navigation ---------------------------------------------------

func TestRenderFitsTerminal(t *testing.T) {
	for _, sz := range [][2]int{{80, 20}, {96, 22}, {120, 30}, {45, 14}} {
		w, h := sz[0], sz[1]
		lines := strings.Split(strip(sized(t, w, h).View()), "\n")
		if len(lines) != h {
			t.Errorf("%dx%d: %d lines, want %d", w, h, len(lines), h)
		}
		for i, ln := range lines {
			if got := runewidth.StringWidth(ln); got > w {
				t.Errorf("%dx%d line %d: width %d > %d", w, h, i, got, w)
			}
		}
	}
}

func TestFocusCycle(t *testing.T) {
	m := sized(t, 96, 22) // starts on Tasks
	want := []Focus{FocusSchedule, FocusDetails, FocusFilters, FocusTasks}
	for i, w := range want {
		mm, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = mm.(Model)
		if m.focus != w {
			t.Errorf("tab %d: focus=%v want %v", i, m.focus, w)
		}
	}
}

func TestFilterSelectionNarrowsTasks(t *testing.T) {
	m := sized(t, 96, 22)
	full := len(m.visibleTasks())

	// Focus Filters, step to the first project, apply it.
	m.focus = FocusFilters
	m.moveCursor(1) // off "All" onto first selectable below the PROJ divider
	mm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = mm.(Model)

	if m.active.Kind == FilterAll {
		t.Fatal("filter did not change away from All")
	}
	if got := len(m.visibleTasks()); got == 0 || got >= full {
		t.Errorf("after filter: %d visible of %d total", got, full)
	}
}

func TestMissingFileIsEmptyNotError(t *testing.T) {
	tasks, err := ParseFile("does-not-exist.txt")
	if err != nil {
		t.Errorf("missing file should not error, got %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("missing file should yield 0 tasks, got %d", len(tasks))
	}
}
