package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/CapyBlaze/Bitshift/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current directory: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
		os.Exit(1)
	}

	var images []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		fullPath := filepath.Join(dir, entry.Name())
		if converter.IsSupportedImage(fullPath) {
			images = append(images, fullPath)
		}
	}

	p := tea.NewProgram(ui.NewModel(dir, images))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	} 
}
