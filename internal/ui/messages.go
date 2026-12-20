package ui

import (
	"time"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	tea "github.com/charmbracelet/bubbletea"
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(100 * time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type convertDoneMsg struct {
	index  int
	result converter.Result
	err    error
}

type estimateMsg struct {
	key   string
	bytes int64
	after string
}
