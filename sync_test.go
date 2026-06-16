package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// syncModel seeds a temp todo.txt + today.txt with one task and one block.
func syncModel(t *testing.T, taskLine, blockDesc string) (Model, string, string) {
	dir := t.TempDir()
	todo := filepath.Join(dir, "todo.txt")
	today := filepath.Join(dir, "today.txt")
	os.WriteFile(todo, []byte(taskLine+"\n"), 0o644)
	os.WriteFile(today, []byte("08:00-09:00 "+blockDesc+"\n"), 0o644)
	tasks, _ := ParseFile(todo)
	sched, _ := ParseTodayFile(today)
	m := initialModel(todo, today, tasks, sched)
	m.ready, m.width, m.height = true, 100, 24
	return m, todo, today
}

func runBatch(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			runBatch(c)
		}
	}
}

func TestScheduleXSyncsTodoNotToday(t *testing.T) {
	m, todo, today := syncModel(t, "(A) Call client +work", "Call client +work")
	todayBefore, _ := os.ReadFile(today)

	m.focus = FocusSchedule
	m.scheduleCursor = 0
	mm, cmd := m.Update(runes("x"))
	m = mm.(Model)

	if !m.tasks[0].IsCompleted {
		t.Fatal("x in Schedule pane did not complete the linked task")
	}
	if cmd == nil {
		t.Fatal("expected a persist command")
	}
	cmd() // writes todo.txt

	todoOut, _ := os.ReadFile(todo)
	if !strings.HasPrefix(string(todoOut), "x ") {
		t.Errorf("todo.txt not synced to completed: %q", todoOut)
	}
	todayAfter, _ := os.ReadFile(today)
	if string(todayBefore) != string(todayAfter) {
		t.Error("x sync must not modify today.txt")
	}
}

func TestScheduleXOrphanedBlockIsNoOp(t *testing.T) {
	m, _, _ := syncModel(t, "(A) Call client +work", "Some other description")
	m.focus = FocusSchedule
	m.scheduleCursor = 0
	mm, _ := m.Update(runes("x"))
	m = mm.(Model)

	if m.tasks[0].IsCompleted {
		t.Error("orphaned block must not complete an unrelated task")
	}
	if m.status == "" || !m.statusErr {
		t.Errorf("expected an orphan status error, got %q (err=%v)", m.status, m.statusErr)
	}
}

func TestScheduleDeleteBlockTouchesTodayOnly(t *testing.T) {
	m, todo, today := syncModel(t, "(A) Call client +work", "Call client +work")
	todoBefore, _ := os.ReadFile(todo)

	m.focus = FocusSchedule
	m.scheduleCursor = 0
	mm, cmd := m.Update(runes("d"))
	m = mm.(Model)

	if len(m.schedule) != 0 {
		t.Fatalf("block not removed: %+v", m.schedule)
	}
	cmd() // writes today.txt

	todayOut, _ := os.ReadFile(today)
	if strings.TrimSpace(string(todayOut)) != "" {
		t.Errorf("today.txt should be empty after delete: %q", todayOut)
	}
	todoAfter, _ := os.ReadFile(todo)
	if string(todoBefore) != string(todoAfter) {
		t.Error("d must not modify todo.txt")
	}
}

func TestEditRelinksScheduleBlock(t *testing.T) {
	m, todo, today := syncModel(t, "Write doc +work", "Write doc +work")
	m.focus = FocusTasks
	m.taskCursor = 0

	m = update(m, runes("e"))
	for range []rune(m.input) {
		m = update(m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	for _, ch := range "Write the doc +work" {
		m = update(m, runes(string(ch)))
	}
	mm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = mm.(Model)

	if m.schedule[0].Description != "Write the doc +work" {
		t.Fatalf("schedule block not relinked: %q", m.schedule[0].Description)
	}
	runBatch(cmd) // performs both writes

	todoOut, _ := os.ReadFile(todo)
	if !strings.Contains(string(todoOut), "Write the doc +work") {
		t.Errorf("todo.txt not updated: %q", todoOut)
	}
	todayOut, _ := os.ReadFile(today)
	if !strings.Contains(string(todayOut), "Write the doc +work") {
		t.Errorf("today.txt not relinked: %q", todayOut)
	}
}
