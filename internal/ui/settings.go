package ui

import (
	"slices"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	tea "github.com/charmbracelet/bubbletea"
)

type field int

const (
	fieldFormat field = iota
	fieldQuality
	fieldMaxDim
	fieldIco
)

var sizeSteps = []int{0, 128, 256, 512, 720, 1024, 1080, 1280, 1920, 2560, 3840}

func (m Model) isCustom() bool {
	return m.presets[m.presetIdx].IsCustom()
}

func (m *Model) custom() *converter.Preset {
	return &m.presets[m.presetIdx]
}

func (m Model) fields() []field {
	p := m.presets[m.presetIdx]

	fs := []field{fieldFormat}
	if p.HasQuality() {
		fs = append(fs, fieldQuality)
	}

	if p.Format == converter.FormatICO {
		fs = append(fs, fieldIco)
	} else {
		fs = append(fs, fieldMaxDim)
	}

	return fs
}

func (m *Model) openSettings() {
	if m.converting {
		return
	}

	m.presetIdx = len(m.presets) - 1
	m.quality = m.custom().Quality
	m.editing = true
	m.editField = 0
	m.icoCur = 0
}

func (m *Model) handleEditKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	fs := m.fields()
	m.editField = min(m.editField, len(fs) - 1)
	f := fs[m.editField]
	p := m.custom()
	s := msg.String()

	switch s {
	case "ctrl+c":
		m.quitting = true
		return tea.Quit, true
	case "esc", "enter", "c":
		m.editing = false
	case "up", "k":
		m.editField = max(0, m.editField - 1)
	case "down", "j":
		m.editField = min(len(fs) - 1, m.editField + 1)
	case "left", "h":
		m.adjustField(f, -1)
	case "right", "l":
		m.adjustField(f, 1)
	case " ":
		if f == fieldIco {
			m.toggleIcoSize()
		}
	case "backspace":
		if f == fieldMaxDim {
			p.MaxDim /= 10
		}
	default:
		if f == fieldMaxDim && len(s) == 1 && s[0] >= '0' && s[0] <= '9' {
			p.MaxDim = min(20000, p.MaxDim * 10 + int(s[0] - '0'))
		}
	}

	return nil, false
}

func (m *Model) adjustField(f field, d int) {
	p := m.custom()

	switch f {
	case fieldFormat:
		n := len(converter.CustomFormats)
		i := slices.Index(converter.CustomFormats, p.Format)
		p.Format = converter.CustomFormats[(i + d + n) % n]
		m.normalizeCustom()
	case fieldQuality:
		m.setQuality(m.quality + 5 * d)
	case fieldMaxDim:
		p.MaxDim = stepSize(p.MaxDim, d)
	case fieldIco:
		n := len(converter.IcoSizes)
		m.icoCur = (m.icoCur + d + n) % n
	}
}

func (m *Model) normalizeCustom() {
	p := m.custom()

	if p.HasQuality() && p.Quality <= 0 {
		p.Quality = 85
	}

	if p.Format == converter.FormatICO && len(p.Sizes) == 0 {
		p.Sizes = []int{16, 32, 48}
	}

	m.quality = p.Quality
	m.editField = min(m.editField, len(m.fields()) - 1)
}

func (m *Model) toggleIcoSize() {
	p := m.custom()
	size := converter.IcoSizes[m.icoCur]

	var next []int

	if slices.Contains(p.Sizes, size) {
		for _, s := range p.Sizes {
			if s != size {
				next = append(next, s)
			}
		}

		if len(next) == 0 {
			return
		}
	} else {
		next = append(slices.Clone(p.Sizes), size)
		slices.Sort(next)
	}

	p.Sizes = next
}

func stepSize(cur, d int) int {
	if d > 0 {
		for _, s := range sizeSteps {
			if s > cur {
				return s
			}
		}

		return cur
	}

	for i := len(sizeSteps) - 1; i >= 0; i-- {
		if sizeSteps[i] < cur {
			return sizeSteps[i]
		}
	}

	return 0
}
