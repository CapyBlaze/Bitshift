package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	secretWord = "meow"
)

func (m *Model) handleEggKey(msg tea.KeyMsg) bool {
	s := msg.String()
	if len(s) != 1 {
		m.typed = ""
		return false
	}

	m.typed += strings.ToLower(s)
	if len(m.typed) > len(secretWord) {
		m.typed = m.typed[len(m.typed) - len(secretWord):]
	}

	if m.typed == secretWord {
		m.typed = ""
		m.cat = true

		return true
	}

	return strings.HasSuffix(m.typed, secretWord[:3])
}

func (m *Model) clickLogo() {
	now := time.Now()
	if now.Sub(m.lastLogoClick) > 1500 * time.Millisecond {
		m.logoClicks = 0
	}

	m.lastLogoClick = now
	m.logoClicks++

	if m.logoClicks >= 5 {
		m.logoClicks = 0
		m.cat = true
	}
}

var catArt = []string{
	`    /\_/\                   `,
	`   ( o.o )    MIAM MIAM MIAM`,
	`    > ^ <                   `,
	`   /|   |\    ><(((o>       `,
	`  (_|   |_)                 `,
}

func (m Model) catView() string {
	lines := make([]string, 0, len(catArt) + 4)
	for i, l := range catArt {
		lines = append(lines, gradient(l, i * 12))
	}

	lines = append(lines, "", gradient("MEOWWW MEOWWW PURRRR NYAAAA :3", 0), "", helpStyle.Render("press any key to go back"))

	pad := max(0, (m.termWidth() - 34) / 2)
	top := max(0, (m.height - len(lines)) / 2)

	var b strings.Builder
	b.WriteString(strings.Repeat("\n", top))

	for _, l := range lines {
		b.WriteString(strings.Repeat(" ", pad))
		b.WriteString(l)
		b.WriteString("\n")
	}

	return b.String()
}
