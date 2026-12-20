package ui

func (m Model) helpView() string {
	h := m.help
	h.Width = m.termWidth() - 6

	return titleStyle.Render("BITSHIFT - Help") + "\n\n" +
		boxStyle.Render(h.FullHelpView(m.keys.FullHelp())) +
		"\n\nPress any key to close\n"
}
