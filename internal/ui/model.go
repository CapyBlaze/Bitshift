package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type fileItem struct {
	path     string
	name     string
	selected bool
	status   string
}

type convertDoneMsg struct {
	index  int
	result converter.Result
	err    error
}

type Model struct {
	dir 		string
	outDir 		string
	files 		[]fileItem
	cursor 		int
	presets 	[]converter.Preset
	presetIdx 	int
	converting 	bool
	doneCount 	int
	quitting 	bool
}

func NewModel(dir string, paths []string) Model {
	items := make([]fileItem, 0, len(paths))
	for _, path := range paths {
		items = append(items, fileItem{
			path: path,
			name: filepath.Base(path),
			status: "Done",
		})
	}

	return Model{
		dir: dir,
		outDir: filepath.Join(dir, "out"),
		files: items,
		presets: converter.DefaultPresets,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if !m.converting && m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if !m.converting && m.cursor < len(m.files) - 1 {
				m.cursor++
			}
		case " ":
			if !m.converting && len(m.files) > 0 {
				m.files[m.cursor].selected = !m.files[m.cursor].selected
			}
		case "a":
			if !m.converting && len(m.files) > 0 {
				allSelected := true
				for _, f := range m.files {
					if !f.selected {
						allSelected = false
						break
					}
				}

				for i := range m.files {
					m.files[i].selected = !allSelected
				}
			}
		case "tab", "right", "l":
			if !m.converting && len(m.presets) > 0 {
				m.presetIdx = (m.presetIdx + 1) % len(m.presets)
			}
		case "shift+tab", "left", "h":
			if !m.converting && len(m.presets) > 0 {
				m.presetIdx = (m.presetIdx - 1 + len(m.presets)) % len(m.presets)
			}
		case "enter":
			if !m.converting && len(m.files) > 0 {
				return m, m.startConversion()
			}
		}

	case convertDoneMsg:
		m.doneCount++
		if msg.err != nil {
			m.files[msg.index].status = fmt.Sprintf("Error: %v", msg.err)
		} else {
			m.files[msg.index].status = fmt.Sprintf("Done (%d bytes)", msg.result.OutputBytes)
		}

		if m.doneCount == m.selectedCount() {
			m.converting = false
		}
	}

	return m, nil
}

func (m Model) selectedCount() int {
	n := 0
	for _, f := range m.files {
		if f.selected {
			n++
		}
	}

	if n == 0 && len(m.files) > 0 {
		return 1
	}

	return n
}

func (m *Model) startConversion() tea.Cmd {
	preset := m.presets[m.presetIdx]
	outDir := m.outDir

	var targets []int
	for i, f := range m.files {
		if f.selected {
			targets = append(targets, i)
		}
	}

	if len(targets) == 0 {
		targets = []int{m.cursor}
	}

	m.converting = true
	m.doneCount = 0

	cmds := make([]tea.Cmd, 0, len(targets))
	for _, idx := range targets {
		src := m.files[idx].path
		m.files[idx].status = "Converting..."
		i := idx

		cmds = append(cmds, func() tea.Msg {
			res, err := converter.ConvertImage(src, outDir, preset)
			return convertDoneMsg{index: i, result: res, err: err}
		})
	}

	return tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	boxStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	activeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)

	preset := m.presets[m.presetIdx]
	header := titleStyle.Render("BITSHIFT") + fmt.Sprintf(" - %s | Preset: %s", m.dir, preset.Name)

	var listBuilder strings.Builder
	if len(m.files) == 0 {
		listBuilder.WriteString("No supported image files found in the directory.")
	} else {
		for i, f := range m.files {
			check := "[ ]"
			if f.selected {
				check = "[x]"
			}
			cursor := " "
			line := fmt.Sprintf("%s %s (%s)", check, f.name, f.status)
			if i == m.cursor {
				cursor = ">"
				line = activeStyle.Render(line)
			}
			listBuilder.WriteString(cursor + line + "\n")
		}
	}

	footer := "\n[j/k] Move  [space] Select  [a] Select All  [tab/shift+tab] Change Preset  [enter] Convert  [q] Quit\n"
	footer += fmt.Sprintf("Output: %s\n", m.outDir)

	return header + "\n" + boxStyle.Render(strings.TrimRight(listBuilder.String(), "\n")) + footer
}
