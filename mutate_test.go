package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// runes builds a KeyMsg for a printable key (e.g. "x", "+").
func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func update(m Model, msg tea.Msg) Model {
	mm, _ := m.Update(msg)
	return mm.(Model)
}

func modelFromSample(t *testing.T) Model {
	// Use a temp path so any persist command writes to scratch, never the sample.
	dir := t.TempDir()
	return initialModel(filepath.Join(dir, "todo.txt"), filepath.Join(dir, "today.txt"), sampleTasks(t), nil)
}

// ---- mutations -------------------------------------------------------------

func TestToggleDonePersistsAndStamps(t *testing.T) {
	m := modelFromSample(t)
	m.focus = FocusTasks
	m.taskCursor = 0
	before, _ := m.selectedTask()

	mm, cmd := m.Update(runes("x"))
	m = mm.(Model)

	tk := m.taskByID(before.id)
	if tk == nil || !tk.IsCompleted {
		t.Fatal("task not marked completed")
	}
	if tk.CompletionDate.IsZero() {
		t.Error("completion date not stamped")
	}
	if !tk.dirty {
		t.Error("mutated task should be dirty")
	}
	if cmd == nil {
		t.Fatal("expected a persist command")
	}
	if _, ok := cmd().(savedMsg); !ok {
		t.Error("persist command should yield savedMsg")
	}

	// Toggling back reopens and clears the date.
	m = update(m, runes("x"))
	tk = m.taskByID(before.id)
	if tk.IsCompleted || !tk.CompletionDate.IsZero() {
		t.Error("reopen did not clear completion")
	}
}

func TestPriorityRaiseLower(t *testing.T) {
	task := &Task{Description: "x"}
	task.raisePriority() // none -> A
	if task.Priority != "A" {
		t.Fatalf("raise from none = %q, want A", task.Priority)
	}
	task.raisePriority() // A stays A
	if task.Priority != "A" {
		t.Errorf("raise at A = %q, want A", task.Priority)
	}
	task.lowerPriority() // A -> B
	task.lowerPriority() // B -> C
	if task.Priority != "C" {
		t.Errorf("two lowers from A = %q, want C", task.Priority)
	}
	for i := 0; i < 30; i++ {
		task.lowerPriority() // walk to Z then off
	}
	if task.Priority != "" {
		t.Errorf("lowering past Z = %q, want empty", task.Priority)
	}
}

func TestPriorityNoOpOnCompleted(t *testing.T) {
	task := &Task{IsCompleted: true, Priority: "B"}
	task.raisePriority()
	task.lowerPriority()
	if task.Priority != "B" || task.dirty {
		t.Error("priority changes should be a no-op on completed tasks")
	}
}

// ---- serialization ---------------------------------------------------------

func TestSerializeCleanIsVerbatim(t *testing.T) {
	tasks := sampleTasks(t)
	for _, tk := range tasks {
		if got := serializeTask(tk); got != tk.OriginalLine {
			t.Errorf("clean task changed on serialize:\n  in:  %q\n  out: %q", tk.OriginalLine, got)
		}
	}
}

func TestSerializeDirtyRoundTrips(t *testing.T) {
	tk := ParseLine("(B) 2024-06-01 Write design doc +work @desk", 1)
	tk.toggleDone(time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC))
	line := serializeTask(tk)
	if !strings.HasPrefix(line, "x 2024-06-15 2024-06-01 ") {
		t.Fatalf("completed serialization = %q", line)
	}
	re := ParseLine(line, 1)
	if !re.IsCompleted || re.CompletionDate.Format(dateLayout) != "2024-06-15" ||
		re.CreationDate.Format(dateLayout) != "2024-06-01" {
		t.Errorf("round-trip lost data: %+v", re)
	}
	if !contains(re.Projects, "work") || !contains(re.Contexts, "desk") {
		t.Errorf("round-trip lost tags: %v / %v", re.Projects, re.Contexts)
	}
}

func TestNonDestructiveWriteback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todo.txt")
	original := "(A) keep me +x\n  weird   spacing   line\nx 2024-01-01 done thing\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	tasks, _ := ParseFile(path)
	m := initialModel(path, filepath.Join(dir, "today.txt"), tasks, nil)

	// Mutate only the first task, then persist.
	m.focus = FocusTasks
	m.cursorToID(m.tasks[0].id)
	_, cmd := m.Update(runes("x"))
	cmd() // perform the write

	out, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	// The untouched "weird   spacing" line must survive byte-for-byte.
	found := false
	for _, l := range lines {
		if l == "  weird   spacing   line" {
			found = true
		}
	}
	if !found {
		t.Errorf("untouched line was rewritten; got:\n%s", out)
	}
}

func TestAtomicWriteCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.txt")
	if err := WriteTodo(path, "hello\nworld\n"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "hello\nworld\n" {
		t.Errorf("content = %q", got)
	}
	// No stray temp files left behind.
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("expected 1 file, found %d", len(entries))
	}
}

// ---- inline editor ---------------------------------------------------------

func TestNewTaskFlow(t *testing.T) {
	m := modelFromSample(t)
	before := len(m.tasks)

	m = update(m, runes("n")) // open editor
	if m.mode != ModeEdit || m.editing != editNew {
		t.Fatal("n did not open the new-task editor")
	}
	for _, ch := range "Ship it +work" {
		m = update(m, runes(string(ch)))
	}
	mm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	mdl := mm.(Model)

	if len(mdl.tasks) != before+1 {
		t.Fatalf("task not added: %d -> %d", before, len(mdl.tasks))
	}
	sel, ok := mdl.selectedTask()
	if !ok || sel.Description != "Ship it +work" {
		t.Errorf("new task not selected/parsed: %+v", sel)
	}
	if cmd == nil {
		t.Error("expected persist after new task")
	}
}

func TestEmptyNewTaskCancels(t *testing.T) {
	m := modelFromSample(t)
	before := len(m.tasks)
	m = update(m, runes("n"))
	mm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := len(mm.(Model).tasks); got != before {
		t.Errorf("empty commit created a task: %d -> %d", before, got)
	}
}

func TestEditExistingReplacesVerbatim(t *testing.T) {
	m := modelFromSample(t)
	m.focus = FocusTasks
	m.taskCursor = 0
	sel, _ := m.selectedTask()

	m = update(m, runes("e"))
	if m.mode != ModeEdit || m.input == "" {
		t.Fatal("e did not seed the editor")
	}
	// Clear buffer and type a fresh line.
	for range []rune(m.input) {
		m = update(m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	for _, ch := range "(A) Edited line +work" {
		m = update(m, runes(string(ch)))
	}
	mm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	mdl := mm.(Model)

	tk := mdl.taskByID(sel.id)
	if tk == nil || tk.Description != "Edited line +work" || tk.Priority != "A" {
		t.Errorf("edit not applied: %+v", tk)
	}
	if serializeTask(*tk) != "(A) Edited line +work" {
		t.Errorf("verbatim edit not preserved: %q", serializeTask(*tk))
	}
}

func TestEscCancelsEdit(t *testing.T) {
	m := modelFromSample(t)
	m = update(m, runes("n"))
	m = update(m, runes("junk"))
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ModeNormal || m.input != "" {
		t.Error("esc did not cancel the editor")
	}
}
