package ui

import (
	"fmt"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/charmbracelet/lipgloss"
)

const (
	listWidth   = 48
	previewBoxW = 34
	footerText  = "\n[?] Help  [space] Select  [tab] Preset  [+/-] Quality  [v] Before/After  [enter] Convert  [q] Quit\n"
)

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.showHelp {
		return m.helpView()
	}

	left := boxStyle.
		Width(listWidth).
		MaxHeight(m.listMaxHeight()).
		Render(strings.TrimRight(m.renderList(), "\n"))

	right := boxStyle.
		Width(previewBoxW).
		MaxHeight(m.boxHeight() + 2).
		Render(m.renderPreviewContent())

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	
	return m.renderHeader() + "\n" + body + m.renderMessages() + footerText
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

func (m Model) renderList() string {
	if len(m.files) == 0 {
		return "Folder is empty or no images were found"
	}

	vis := m.visibleRows()

	start := m.offset
	if start > len(m.files) {
		start = len(m.files)
	}

	end := start + vis
	if end > len(m.files) {
		end = len(m.files)
	}

	var builder strings.Builder
	
	if start > 0 {
		builder.WriteString(fmt.Sprintf("... (showing %d-%d of %d)\n", start, end, len(m.files)))
	}

	for i := start; i < end; i++ {
		line := m.renderFileLine(m.files[i])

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
		builder.WriteString(fmt.Sprintf("... (showing %d-%d of %d)", start+1, end, len(m.files)))
	}

	return builder.String()
}

func (m Model) renderFileLine(f fileItem) string {
	if f.isDir {
		if f.isParent {
			return dirStyle.Render("[DIR] ..")
		}

		return dirStyle.Render(checkbox(f.selected) + " [DIR] " + truncateName(f.name, 26) + "/")
	}

	return fmt.Sprintf("%s %s (%s)", checkbox(f.selected), truncateName(f.name, 26), f.status)
}

func (m Model) renderPreviewContent() string {
	if len(m.files) == 0 || m.files[m.cursor].isDir {
		return "Select an image to preview"
	}

	f := m.files[m.cursor]

	var pv string
	if m.showAfter {
		pv = m.renderAfter(f)
	} else {
		key := fmt.Sprintf("%s|%d", f.path, m.previewRows())
		cached, ok := m.preview[key]
		if !ok {
			cached = renderPreview(f.path, previewWidth, m.previewRows())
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
		out += "\n" + errStyle.Render(m.errMsg)
	}

	if m.converting {
		out += "\n" + m.progress.ViewAs(float64(m.doneCount) / float64(m.totalJobs)) +
			fmt.Sprintf(" %d/%d", m.doneCount, m.totalJobs)
	} else if m.summary != "" {
		out += "\n" + activeStyle.Render(m.summary)
	}

	return out
}
