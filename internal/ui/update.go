package ui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.syncScroll()

	case tea.KeyMsg:
		if cmd, done := m.handleKey(msg); done {
			return m, cmd
		}

	case convertDoneMsg:
		m.handleConvertDone(msg)

	case estimateMsg:
		m.handleEstimate(msg)
	}

	return m, m.requestEstimate()
}
