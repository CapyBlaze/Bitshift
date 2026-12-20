package ui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width != m.width || msg.Height != m.height {
			m.preview = map[string]string{}
			m.afters = map[string]string{}
			m.estimates = map[string]int64{}
		}

		m.width, m.height = msg.Width, msg.Height
		m.progress.Width = max(10, min(40, msg.Width - 16))
		m.help.Width = msg.Width
		m.syncScroll()

	case tea.KeyMsg:
		if cmd, done := m.handleKey(msg); done {
			return m, cmd
		}

	case tickMsg:
		m.tick++
		return m, tea.Batch(tickCmd(), m.requestEstimate())

	case tea.MouseMsg:
		m.handleMouse(msg)

	case convertDoneMsg:
		m.handleConvertDone(msg)

	case estimateMsg:
		m.handleEstimate(msg)
	}

	return m, m.requestEstimate()
}
