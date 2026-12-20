package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

type helpRow struct{ key, desc string }

type helpGroup struct {
	title string
	rows  []helpRow
}

func rowsOf(bs ...key.Binding) []helpRow {
	rows := make([]helpRow, 0, len(bs))
	for _, b := range bs {
		h := b.Help()
		rows = append(rows, helpRow{h.Key, h.Desc})
	}

	return rows
}

func (k KeyMap) helpGroups() (left, right []helpGroup) {
	left = []helpGroup{
		{"Navigation", rowsOf(k.Up, k.Down, k.Parent, k.Open)},
		{"Selection", rowsOf(k.Select, k.SelectAll)},
		{"Mouse", []helpRow{
			{"wheel", "scroll"},
			{"click", "select row"},
			{"click [ ]", "tick / untick"},
			{"double-click", "open folder / tick"},
		}},
	}

	right = []helpGroup{
		{"Sort / filter / search", rowsOf(k.Search, k.Sort, k.SortReverse, k.FilterType, k.Clear)},
		{"Conversion", rowsOf(k.Custom, k.PresetNext, k.PresetPrev, k.QualityUp, k.QualityDown, k.ToggleOut, k.ToggleAfter)},
		{"Other", rowsOf(k.Help, k.Quit)},
	}

	return left, right
}

func renderGroups(gs []helpGroup) string {
	parts := make([]string, 0, len(gs))

	for _, g := range gs {
		lines := []string{titleStyle.Render(g.title)}
		for _, r := range g.rows {
			lines = append(lines, helpKeyCol.Render(r.key) + descStyle.Render(r.desc))
		}

		parts = append(parts, strings.Join(lines, "\n"))
	}

	return strings.Join(parts, "\n\n")
}

func (m Model) helpView() string {
	left, right := m.keys.helpGroups()

	var body string
	if m.termWidth() >= 80 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, renderGroups(left), "      ", renderGroups(right))
	} else {
		body = renderGroups(append(left, right...))
	}

	return titleStyle.Render("BITSHIFT - Help") + "\n\n" +
		boxStyle.Render(body) +
		"\n" + helpStyle.Render("Press any key to close") + "\n"
}
