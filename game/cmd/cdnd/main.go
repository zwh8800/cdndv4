package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/zwh8800/cdndv4/game/internal/app"
)

func main() {
	p := tea.NewProgram(app.New())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
