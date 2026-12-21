package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	k := m.keys

	if m.showHelp && !key.Matches(msg, k.Quit) {
		m.showHelp = false
		return nil, true
	}

	if m.cat && !key.Matches(msg, k.Quit) {
		m.cat = false
		return nil, true
	}

	if m.searching {
		return m.handleSearchKey(msg)
	}

	if m.editing {
		return m.handleEditKey(msg)
	}

	if m.handleEggKey(msg) {
		return nil, true
	}

	switch {
	case key.Matches(msg, k.Quit):
		m.quitting = true
		return tea.Quit, true
	case key.Matches(msg, k.Help):
		m.showHelp = true
	case key.Matches(msg, k.ToggleAfter):
		m.showAfter = !m.showAfter
	case key.Matches(msg, k.Up):
		m.moveCursor(-1)
	case key.Matches(msg, k.Down):
		m.moveCursor(1)
	case key.Matches(msg, k.Parent):
		m.goToParent()
	case key.Matches(msg, k.Select):
		m.toggleCurrent()
	case key.Matches(msg, k.SelectAll):
		m.toggleAll()
	case key.Matches(msg, k.ToggleOut):
		if !m.converting {
			m.outSub = !m.outSub
		}
	case key.Matches(msg, k.PresetNext):
		if !m.converting {
			m.shiftPreset(1)
		}
	case key.Matches(msg, k.PresetPrev):
		if !m.converting {
			m.shiftPreset(-1)
		}
	case key.Matches(msg, k.QualityUp):
		m.adjustQuality(5)
	case key.Matches(msg, k.QualityDown):
		m.adjustQuality(-5)
	case key.Matches(msg, k.Open):
		return m.activate()
	case key.Matches(msg, k.Sort):
		m.sortBy = (m.sortBy + 1) % sortModeCount
		m.rebuildView()
	case key.Matches(msg, k.SortReverse):
		m.sortDesc = !m.sortDesc
		m.rebuildView()
	case key.Matches(msg, k.FilterType):
		m.typeIdx = (m.typeIdx + 1) % len(typeFilters)
		m.rebuildView()
	case key.Matches(msg, k.Clear):
		m.clearFilters()
	case key.Matches(msg, k.Search):
		m.startSearch()
	case key.Matches(msg, k.Custom):
		m.openSettings()
	}

	return nil, false
}

func (m *Model) activate() (tea.Cmd, bool) {
	cur, ok := m.current()
	if m.converting || !ok {
		return nil, false
	}

	if cur.isDir {
		m.loadDir(cur.path)
		return m.requestEstimate(), true
	}

	return m.startConversion(), true
}
