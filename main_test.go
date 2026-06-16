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

func sized(w, h int) Model {
	m, _ := initialModel().Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m.(Model)
}

// The rendered frame must fill exactly the terminal box at any size: every line
// no wider than the width, and exactly `height` lines tall.
func TestRenderFitsTerminal(t *testing.T) {
	for _, sz := range [][2]int{{80, 20}, {96, 22}, {120, 30}, {130, 34}, {45, 14}} {
		w, h := sz[0], sz[1]
		lines := strings.Split(strip(sized(w, h).View()), "\n")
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

// Tab cycles focus Filters -> Tasks -> Schedule -> Details -> wrap.
func TestFocusCycle(t *testing.T) {
	m := sized(96, 22) // starts focused on Tasks
	want := []Focus{FocusSchedule, FocusDetails, FocusFilters, FocusTasks}
	for i, w := range want {
		mm, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = mm.(Model)
		if m.focus != w {
			t.Errorf("tab %d: focus=%v want %v", i, m.focus, w)
		}
	}
}

// j/k navigation skips blank spacers and section dividers.
func TestNavSkipsHeaders(t *testing.T) {
	m := sized(96, 22)
	m.focus = FocusFilters
	m.moveCursor(1)
	m.moveCursor(1)
	if got := m.filters[m.filterCursor].text; got != "○ pers" {
		t.Errorf("two j on filters landed on %q, want '○ pers'", got)
	}
}

// Below the minimum size the app shows a notice instead of a broken layout.
func TestTooSmall(t *testing.T) {
	if !strings.Contains(sized(30, 8).View(), "too small") {
		t.Error("expected a too-small notice")
	}
}
