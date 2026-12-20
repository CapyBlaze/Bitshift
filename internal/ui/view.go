package ui

import (
	"fmt"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.tooSmall() {
		return m.tooSmallView()
	}

	if m.showHelp {
		return m.helpView()
	}

	listW, previewW := m.layout()

	left := boxStyle.
		Width(listW).
		MaxHeight(m.listMaxHeight()).
		Render(strings.TrimRight(m.renderList(listW), "\n"))

	body := boxStyle.
		Width(listW).
		MaxHeight(m.listMaxHeight()).
		Render(strings.TrimRight(m.renderList(listW), "\n"))

	if previewW > 0 {
		right := boxStyle.
			Width(previewW).
			MaxHeight(m.boxHeight() + 2).
			Render(m.renderPreviewContent())
	
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	}
	
	return m.fit(m.renderHeader()) + "\n" + body + "\n" + m.fit(m.renderStatusBar()) + 
		m.renderMessages() + "\n" + m.help.View(m.keys) + "\n"
}

func (m Model) renderHeader() string {
	preset := m.currentPreset()

	header := titleStyle.Render("BITSHIFT") + fmt.Sprintf(" - %s | Preset: %s", m.dir, preset.Name)
	if preset.HasQuality() {
		header += fmt.Sprintf(" | Quality: %d", preset.Quality)
	}

	if m.outSub {
		header += " | Out: " + converter.OutSubDir + "/"
	} else {
		header += " | Out: same folder"
	}

	return header
}

func (m Model) listMaxHeight() int {
	if m.height > 0 && m.height - 4 > 6 {
		return m.height - 4
	}

	return m.visibleRows() + 4
}

func checkbox(selected bool) string {
	if selected {
		return "[x]"
	}

	return "[ ]"
}

func (m Model) renderList(listW int) string {
	if len(m.view) == 0 {
		if len(m.files) > 0 {
			return "No match (esc to clear search/filter)"
		}

		return "Folder is empty or no images were found"
	}

	vis := m.visibleRows()

	start := m.offset
	if start > len(m.view) {
		start = len(m.view)
	}

	end := start + vis
	if end > len(m.view) {
		end = len(m.view)
	}

	var builder strings.Builder
	
	if start > 0 {
		builder.WriteString(fmt.Sprintf("... (showing %d-%d of %d)\n", start + 1, end, len(m.files)))
	}

	for i := start; i < end; i++ {
		line := m.renderFileLine(m.files[m.view[i]], listW)

		cursor := " "
		if i == m.cursor {
			cursor = ">"
			line = activeStyle.Render(line)
		}

		builder.WriteString(cursor)
		builder.WriteString(line)
		builder.WriteString("\n")
	}

	if end < len(m.files) {
		builder.WriteString(fmt.Sprintf("... (showing %d-%d of %d)", start + 1, end, len(m.files)))
	}

	return builder.String()
}

func (m Model) renderFileLine(f fileItem, listW int) string {
	if f.isDir {
		if f.isParent {
			return dirStyle.Render("[DIR] ..")
		}

		return dirStyle.Render(checkbox(f.selected) + " [DIR] " + truncateName(f.name, max(8, listW - 15)) + "/")
	}

	return fmt.Sprintf("%s %s (%s)", checkbox(f.selected), truncateName(f.name, max(8, listW - 23)), f.status)
}

func (m Model) renderPreviewContent() string {
	cur, ok := m.current()
	if !ok || cur.isDir {
		return "Select an image to preview"
	}

	f := *cur
	
	var pv string
	if m.showAfter {
		pv = m.renderAfter(f)
	} else {
		key := fmt.Sprintf("%s|%d|%d", f.path, m.previewImgW(), m.previewRows())
		cached, ok := m.preview[key]
		if !ok {
			cached = renderPreview(f.path, m.previewImgW(), m.previewRows())
			m.preview[key] = cached
		}

		pv = cached
	}

	return pv + "\n\n" + m.estimateLine(f)
}

func (m Model) renderAfter(f fileItem) string {
	const title = "AFTER (simulation)\n\n"

	key := m.estimateKey(f.path)
	if a, ok := m.afters[key]; ok {
		return title + a
	}

	if m.estimates[key] == -2 {
		return title + "Not available"
	}

	return title + "Computing..."
}

func (m Model) renderMessages() string {
	out := ""

	if m.errMsg != "" {
		out += "\n" + m.fit(errStyle.Render(m.errMsg))
	}

	if m.converting {
		out += "\n" + m.fit(m.progress.ViewAs(float64(m.doneCount) / float64(m.totalJobs)) +
			fmt.Sprintf(" %d/%d", m.doneCount, m.totalJobs))
	} else if m.summary != "" {
		out += "\n" + m.fit(activeStyle.Render(m.summary))
	}

	return out
}
