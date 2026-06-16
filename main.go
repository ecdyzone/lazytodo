package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

// main resolves the todo.txt and today.txt paths, parses both
// (non-destructively), seeds the Model, and runs the program.
func main() {
	todoPath := resolveTodoPath()
	todayPath := resolveTodayPath(todoPath)

	tasks, err := ParseFile(todoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lazytodo: cannot read %s: %v\n", todoPath, err)
		os.Exit(1)
	}
	schedule, err := ParseTodayFile(todayPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lazytodo: cannot read %s: %v\n", todayPath, err)
		os.Exit(1)
	}

	model := initialModel(todoPath, todayPath, tasks, schedule)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "lazytodo: %v\n", err)
		os.Exit(1)
	}
}

// resolveTodoPath picks the todo.txt to open: CLI arg, then $TODO_FILE, then
// ./todo.txt, then ~/todo.txt. The first that exists wins; otherwise ./todo.txt.
func resolveTodoPath() string {
	if len(os.Args) > 1 && os.Args[1] != "" {
		return os.Args[1]
	}
	if env := os.Getenv("TODO_FILE"); env != "" {
		return env
	}

	candidates := []string{"todo.txt"}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "todo.txt"))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "todo.txt"
}

// resolveTodayPath picks today.txt: $TODAY_FILE if set, otherwise a sibling of
// the todo.txt file. Keeping it next to todo.txt means the two files travel
// together.
func resolveTodayPath(todoPath string) string {
	if env := os.Getenv("TODAY_FILE"); env != "" {
		return env
	}
	return filepath.Join(filepath.Dir(todoPath), "today.txt")
}
