package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
)

func (m Model) editView() string {
	p := m.presets[m.presetIdx]

	var rows []string

	for i, f := range m.fields() {
		focused := i == m.editField

		label, value := "", ""

		switch f {
		case fieldFormat:
			label = "Format"
			value = fmt.Sprintf("< %s >", strings.ToUpper(string(p.Format)))
		case fieldQuality:
			label = "Quality"
			value = fmt.Sprintf("< %d >", p.Quality)
		case fieldMaxDim:
			label = "Max Size"
			if p.MaxDim == 0 {
				value = "original size"
			} else {
				value = fmt.Sprintf("%d px", p.MaxDim)
			}
		case fieldIco:
			label = "Sizes"
			value = m.renderIcoSizes(p, focused)
		}

		head := fmt.Sprintf("%-10s", label)
		if focused {
			head = activeStyle.Render("> " + head)
			if f != fieldIco {
				value = activeStyle.Render(value)
			}

		} else {
			head = "  " + head
		}

		rows = append(rows, head + " " + value)
	}

	hint := "↑/↓ field · ←/→ change · enter/esc close"

	switch m.fields()[min(m.editField, len(m.fields()) - 1)] {
	case fieldMaxDim:
		hint = "type a number · ←/→ common sizes · 0 = original · enter/esc close"
	case fieldIco:
		hint = "←/→ move · space tick/untick · enter/esc close"
	}

	return titleStyle.Render("BITSHIFT - Custom settings") + "\n\n" +
		boxStyle.Render(strings.Join(rows, "\n")) + "\n\n" +
		descStyle.Render("Result: " + p.Summary()) + "\n" +
		helpStyle.Render(hint) + "\n"
}

func (m Model) renderIcoSizes(p converter.Preset, focused bool) string {
	parts := make([]string, 0, len(converter.IcoSizes))

	for i, s := range converter.IcoSizes {
		cell := fmt.Sprintf("[ ] %d", s)
		if slices.Contains(p.Sizes, s) {
			cell = fmt.Sprintf("[x] %d", s)
		}

		if focused && i == m.icoCur {
			cell = curStyle.Render(cell)
		}

		parts = append(parts, cell)
	}

	return strings.Join(parts, "  ")
}
