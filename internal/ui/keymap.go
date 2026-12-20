package ui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up          key.Binding
	Down        key.Binding
	Parent      key.Binding
	Open        key.Binding
	Select      key.Binding
	SelectAll   key.Binding
	PresetNext  key.Binding
	PresetPrev  key.Binding
	QualityUp   key.Binding
	QualityDown key.Binding
	ToggleOut   key.Binding
	ToggleAfter key.Binding
	Help        key.Binding
	Quit        key.Binding
}

func newKeyMap() KeyMap {
	return KeyMap{
		Up:          key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:        key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Parent:      key.NewBinding(key.WithKeys("backspace", "b"), key.WithHelp("bksp", "parent folder")),
		Open:        key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open / convert")),
		Select:      key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "select")),
		SelectAll:   key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "select all")),
		PresetNext:  key.NewBinding(key.WithKeys("tab", "right", "l"), key.WithHelp("tab/→", "next preset")),
		PresetPrev:  key.NewBinding(key.WithKeys("shift+tab", "left", "h"), key.WithHelp("shift+tab/←", "previous preset")),
		QualityUp:   key.NewBinding(key.WithKeys("+", "="), key.WithHelp("+", "quality up")),
		QualityDown: key.NewBinding(key.WithKeys("-", "_"), key.WithHelp("-", "quality down")),
		ToggleOut:   key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "output folder")),
		ToggleAfter: key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "before/after")),
		Help:        key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:        key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Select, k.PresetNext, k.Open, k.ToggleAfter, k.Help, k.Quit}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Parent, k.Open},
		{k.Select, k.SelectAll, k.ToggleOut},
		{k.PresetNext, k.PresetPrev, k.QualityUp, k.QualityDown},
		{k.ToggleAfter, k.Help, k.Quit},
	}
}
