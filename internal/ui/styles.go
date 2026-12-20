package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("135"))
	dirStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("141")).Bold(true)
	activeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	keyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	descStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	helpKeyCol = keyStyle.Width(14)

	curStyle = lipgloss.NewStyle().Reverse(true).Bold(true)
)
