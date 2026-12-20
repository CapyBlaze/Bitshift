package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

const (
	minWidth   = 40
	minHeight  = 12
	compactMax = 80
	defaultW   = 100
)

func (m Model) termWidth() int {
	if m.width <= 0 {
		return defaultW
	}

	return m.width
}

func (m Model) layout() (listW, previewW int) {
	w := m.termWidth()
	if w < compactMax {
		return w - 2, 0
	}

	avail := w - 5
	previewW = min(70, max(30, avail*2/5))
	listW = avail - previewW

	return listW, previewW
}

func (m Model) previewHidden() bool {
	_, pw := m.layout()
	return pw == 0
}

func (m Model) previewImgW() int {
	_, pw := m.layout()
	return max(8, pw-2)
}

func (m Model) tooSmall() bool {
	return m.width > 0 && (m.width < minWidth || m.height < minHeight)
}

func (m Model) tooSmallView() string {
	text := fmt.Sprintf("Terminal is too small (%dx%d). Resize to at least %dx%d to use Bitshift.",
		m.width, m.height, minWidth, minHeight)
	
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, text)
}

func (m Model) fit(s string) string {
	return lipgloss.NewStyle().MaxWidth(m.termWidth()).Render(s)
}
