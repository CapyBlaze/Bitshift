package ui

import (
	"fmt"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) estimateKey(path string) string {
	p := m.currentPreset()
	return fmt.Sprintf("%s|%s|%d|%d|%v|%d|%d", 
		path, p.Format, p.Quality, p.MaxDim, p.Sizes, m.previewImgW(), m.previewRows())
}

func (m *Model) requestEstimate() tea.Cmd {
	cur, ok := m.current()
	if m.converting || m.editing || m.previewHidden() || !ok || cur.isDir {
		return nil
	}

	path := cur.path
	key := m.estimateKey(path)
	if _, ok := m.estimates[key]; ok {
		return nil
	}

	m.estimates[key] = -1
	p := m.currentPreset()
	rows := m.previewRows()
	imgW := m.previewImgW()

	return func() tea.Msg {
		sem <- struct{}{}
		defer func() { <-sem }()

		n, img, err := converter.Simulate(path, p)
		if err != nil {
			return estimateMsg{key: key, bytes: -2}
		}

		after := ""
		if img != nil {
			after = renderImage(img, imgW, rows)
		}

		return estimateMsg{key: key, bytes: n, after: after}
	}
}

func (m *Model) handleEstimate(msg estimateMsg) {
	m.estimates[msg.key] = msg.bytes
	if msg.after != "" {
		m.afters[msg.key] = msg.after
	}
}

func (m Model) estimateLine(f fileItem) string {
	est, ok := m.estimates[m.estimateKey(f.path)]

	switch {
	case !ok || est == -1:
		return "Estimating..."
	case est < 0:
		return "Error estimating"
	}

	d := 0.0
	if f.size > 0 {
		d = float64(est-f.size) / float64(f.size) * 100
	}

	return fmt.Sprintf("Output: %s (%+.0f%%)", converter.FormatBytes(est), d)
}
