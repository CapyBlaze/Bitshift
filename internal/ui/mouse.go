package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	listFirstRowY        = 3
	checkboxX0           = 3
	checkboxX1           = 5
	wheelStep            = 1
	doubleClickThreshold = 400 * time.Millisecond 
)

func (m *Model) handleMouse(msg tea.MouseMsg) {
	if m.converting || m.showHelp || m.searching || m.editing || m.cat {
		return
	}

	if msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress && msg.Y == 0 {
		m.clickLogo()
		return
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.moveCursor(-wheelStep)
	case tea.MouseButtonWheelDown:
		m.moveCursor(wheelStep)
	case tea.MouseButtonLeft:
		if msg.Action == tea.MouseActionPress {
			m.clickRow(msg.X, msg.Y)
		}
	}
}

func (m Model) rowAt(x, y int) int {
	listW, _ := m.layout()
	if x > listW + 1 {
		return -1
	}

	row := y - listFirstRowY
	if m.offset > 0 {
		row--
	}

	idx := m.offset + row
	if row < 0 || row >= m.visibleRows() || idx >= len(m.view) {
		return -1
	}
	return idx
}

func (m *Model) clickRow(x, y int) {
	idx := m.rowAt(x, y)
	if idx < 0 {
		return
	}

	now := time.Now()
	double := idx == m.lastClickIdx && now.Sub(m.lastClickAt) < doubleClickThreshold
	m.lastClickIdx, m.lastClickAt = idx, now

	m.cursor = idx
	m.syncScroll()

	if x >= checkboxX0 && x <= checkboxX1 {
		m.toggleCurrent()
		return
	}

	if !double {
		return
	}

	cur, ok := m.current()
	if !ok {
		return
	}

	if cur.isDir {
		m.loadDir(cur.path)
	} else {
		m.toggleCurrent()
	}
}