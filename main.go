package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

// main resolves the todo.txt path, parses it (non-destructively), seeds the
// Model, and runs the program. Phase 1 is read-only: the file is opened, parsed,
// and rendered, but never written back.
func main() {
	path := resolveTodoPath()

	tasks, err := ParseFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lazytodo: cannot read %s: %v\n", path, err)
		os.Exit(1)
	}

	p := tea.NewProgram(initialModel(path, tasks), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "lazytodo: %v\n", err)
		os.Exit(1)
	}
}

// resolveTodoPath picks the todo.txt to open, in priority order:
//  1. the first CLI argument
//  2. $TODO_FILE
//  3. ./todo.txt (current directory)
//  4. ~/todo.txt (home directory)
//
// The first candidate that exists wins. If none exist, ./todo.txt is returned so
// the app still starts (empty) and reports a sensible path in the header.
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
