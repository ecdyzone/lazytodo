package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// ---- time parsing ----------------------------------------------------------

func TestParseClock(t *testing.T) {
	cases := map[string]int{"08:00": 480, "8:00": 480, "8": 480, "23:59": 1439, "0:05": 5}
	for in, want := range cases {
		if got, ok := parseClock(in); !ok || got != want {
			t.Errorf("parseClock(%q) = %d,%v want %d", in, got, ok, want)
		}
	}
	for _, bad := range []string{"24:00", "8:60", "abc", "", "-1:00"} {
		if _, ok := parseClock(bad); ok {
			t.Errorf("parseClock(%q) should fail", bad)
		}
	}
}

func TestParseDurationAndResolveEnd(t *testing.T) {
	for in, want := range map[string]int{"1h": 60, "30m": 30, "1h30m": 90, "90m": 90} {
		if got, ok := parseDuration(in); !ok || got != want {
			t.Errorf("parseDuration(%q) = %d,%v want %d", in, got, ok, want)
		}
	}
	if _, ok := parseDuration("9"); ok {
		t.Error("bare number should not parse as duration")
	}
	// resolveEnd: duration vs clock
	if e, ok := resolveEnd(480, "1h"); !ok || e != 540 {
		t.Errorf("resolveEnd duration = %d,%v want 540", e, ok)
	}
	if e, ok := resolveEnd(480, "09:30"); !ok || e != 570 {
		t.Errorf("resolveEnd clock = %d,%v want 570", e, ok)
	}
	if _, ok := resolveEnd(480, "07:00"); ok {
		t.Error("end before start should fail")
	}
}

// ---- today.txt parse/serialize --------------------------------------------

func TestParseScheduleLine(t *testing.T) {
	b, ok := ParseScheduleLine("08:00-09:00 Call the client")
	if !ok || b.StartTime != "08:00" || b.EndTime != "09:00" || b.Description != "Call the client" {
		t.Errorf("parsed = %+v ok=%v", b, ok)
	}
	if _, ok := ParseScheduleLine("not a time block"); ok {
		t.Error("non-time line should not parse")
	}
	// normalization of a bare hour
	if b, ok := ParseScheduleLine("9-10 Standup"); !ok || b.StartTime != "09:00" || b.EndTime != "10:00" {
		t.Errorf("normalized = %+v ok=%v", b, ok)
	}
}

func TestScheduleRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "today.txt")
	blocks := []ScheduleBlock{
		{"09:00", "11:00", "Write design doc"},
		{"08:00", "09:00", "Call the client"},
	}
	if err := WriteToday(path, SerializeSchedule(blocks)); err != nil {
		t.Fatal(err)
	}
	got, _ := ParseTodayFile(path)
	if len(got) != 2 || got[0].StartTime != "08:00" {
		t.Fatalf("round-trip/chronological order wrong: %+v", got)
	}
	if got[1].Description != "Write design doc" {
		t.Errorf("second block = %+v", got[1])
	}
}

// ---- the s workflow --------------------------------------------------------

func schedModel(t *testing.T) (Model, string) {
	dir := t.TempDir()
	todo := filepath.Join(dir, "todo.txt")
	today := filepath.Join(dir, "today.txt")
	// seed a todo.txt so the non-destructive check has something to compare
	os.WriteFile(todo, []byte("(A) Call the client about API specs +work @phone\n"), 0o644)
	tasks, _ := ParseFile(todo)
	m := initialModel(todo, today, tasks, nil)
	m.ready, m.width, m.height = true, 100, 24
	m.focus = FocusTasks
	return m, today
}

func TestScheduleWorkflowWritesTodayOnly(t *testing.T) {
	m, todayPath := schedModel(t)
	todoBefore, _ := os.ReadFile(m.todoPath)

	m = update(m, runes("s"))
	if m.mode != ModeSchedule {
		t.Fatal("s did not enter schedule mode")
	}
	for _, ch := range "08:00" {
		m = update(m, runes(string(ch)))
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter}) // confirm start
	if m.scheduleStep != 1 {
		t.Fatalf("did not advance to step 1 (err=%q)", m.scheduleErr)
	}
	for _, ch := range "1h" {
		m = update(m, runes(string(ch)))
	}
	mm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // confirm end
	m = mm.(Model)

	if len(m.schedule) != 1 {
		t.Fatalf("block not added: %+v", m.schedule)
	}
	b := m.schedule[0]
	if b.StartTime != "08:00" || b.EndTime != "09:00" {
		t.Errorf("block times = %+v", b)
	}
	if m.mode != ModeNormal {
		t.Error("should return to normal mode after commit")
	}

	// Run the persist command and verify only today.txt changed.
	if cmd == nil {
		t.Fatal("expected persistTodayCmd")
	}
	cmd()
	todoAfter, _ := os.ReadFile(m.todoPath)
	if string(todoBefore) != string(todoAfter) {
		t.Error("scheduling must not modify todo.txt")
	}
	todayOut, _ := os.ReadFile(todayPath)
	if string(todayOut) != "08:00-09:00 Call the client about API specs +work @phone\n" {
		t.Errorf("today.txt = %q", todayOut)
	}
}

func TestScheduleInvalidStartShowsError(t *testing.T) {
	m, _ := schedModel(t)
	m = update(m, runes("s"))
	for _, ch := range "99:99" {
		m = update(m, runes(string(ch)))
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.mode != ModeSchedule || m.scheduleErr == "" {
		t.Errorf("invalid start should keep mode and set error; mode=%v err=%q", m.mode, m.scheduleErr)
	}
}

func TestScheduleEscCancels(t *testing.T) {
	m, _ := schedModel(t)
	m = update(m, runes("s"))
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ModeNormal || len(m.schedule) != 0 {
		t.Error("esc should cancel scheduling without adding a block")
	}
}
