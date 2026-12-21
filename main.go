package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/CapyBlaze/Bitshift/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func defaultStartDir(args []string) string {
	if len(args) > 0 && args[0] != "" {
		return args[0]
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		downloads := filepath.Join(home, "Downloads")
		if info, err := os.Stat(downloads); err == nil && info.IsDir() {
			return downloads
		}

		return home
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}

	return cwd
}

func main() {
	opts := parseFlags()
	if opts.headless() {
		os.Exit(runCLI(opts))
	}

	startDir := defaultStartDir(opts.paths)
	lipgloss.SetColorProfile(termenv.TrueColor)

	p := tea.NewProgram(ui.NewModel(startDir), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
