package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// main is the entrypoint. In later phases this is where todo.txt / today.txt
// get loaded into the Model before tea.Run; for Phase 0 the model is seeded
// with dummy data and we just start the program.
func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "lazytodo: %v\n", err)
		os.Exit(1)
	}
}
