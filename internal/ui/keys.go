package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	key := msg.String()

	if m.showHelp && msg.String() != "ctrl+c" && msg.String() != "q" {
		m.showHelp = false
		return nil, true
	}

	switch key {
	case "ctrl+c", "q":
		m.quitting = true
		return tea.Quit, true
	case "?":
		m.showHelp = true
	case "v":
		m.showAfter = !m.showAfter
	case "up", "k":
		m.moveCursor(-1)
	case "down", "j":
		m.moveCursor(1)
	case "backspace", "b":
		m.goToParent()
	case " ":
		m.toggleCurrent()
	case "a":
		m.toggleAll()
	case "o":
		if !m.converting {
			m.outSub = !m.outSub
		}
	case "tab", "right", "l":
		if !m.converting {
			m.shiftPreset(1)
		}
	case "shift+tab", "left", "h":
		if !m.converting {
			m.shiftPreset(-1)
		}
	case "+", "=":
		m.adjustQuality(5)
	case "-", "_":
		m.adjustQuality(-5)
	case "enter":
		return m.activate()
	}

	return nil, false
}

func (m *Model) activate() (tea.Cmd, bool) {
	if m.converting || len(m.files) == 0 {
		return nil, false
	}

	cur := m.files[m.cursor]
	if cur.isDir {
		m.loadDir(cur.path)
		return m.requestEstimate(), true
	}

	return m.startConversion(), true
}
