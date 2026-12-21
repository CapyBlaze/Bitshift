package ui

import (
	"path/filepath"
	"time"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	// UI state
	dir        string
	files      []fileItem
	cursor     int
	offset     int
	width      int
	height     int
	errMsg     string

	// Conversion state
	presets    []converter.Preset
	presetIdx  int
	quality    int
	outSub     bool

	// Conversion progress state
	converting bool
	doneCount  int
	totalJobs  int
	failed     int
	sumIn      int64
	sumOut     int64
	summary    string
	progress   progress.Model

	// Preview state
	preview    map[string]string
	estimates  map[string]int64
	afters     map[string]string
	showAfter  bool

	// Custom settings panel state
	editing   bool
	editField int
	icoCur    int

	// Easter egg
	cat           bool
	typed         string
	logoClicks    int
	lastLogoClick time.Time

	// Misc state
	showHelp   bool
	quitting   bool
	keys       KeyMap
	help       help.Model
	tick       int

	// Sort / filter / search state
	view      []int
	sortBy    sortMode
	sortDesc  bool
	typeIdx   int
	query     string
	searching bool
	search    textinput.Model

	// Mouse state
	lastClickIdx int
	lastClickAt  time.Time
}

func NewModel(startDir string) Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "Search..."
	ti.CharLimit = 64
	ti.Width = 30

	m := Model{
		search:    ti,
		presets:   converter.AllPresets(),
		preview:   map[string]string{},
		estimates: map[string]int64{},
		afters:    map[string]string{},
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(40)),
		keys:      newKeyMap(),
		help:      help.New(),
	}

	m.loadDir(startDir)
	m.quality = m.presets[0].Quality
	m.help.ShortSeparator = " · "
	m.help.Styles.ShortKey = keyStyle
	m.help.Styles.ShortDesc = descStyle
	m.help.Styles.ShortSeparator = helpStyle

	return m
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.requestEstimate(), tickCmd())
}

func (m Model) currentPreset() converter.Preset {
	p := m.presets[m.presetIdx]
	if p.HasQuality() && m.quality > 0 {
		p.Quality = m.quality
	}

	return p
}

func (m *Model) shiftPreset(d int) {
	n := len(m.presets)
	m.presetIdx = (m.presetIdx + d + n) % n
	m.quality = m.presets[m.presetIdx].Quality
}

func (m *Model) adjustQuality(d int) {
	if m.converting || !m.currentPreset().HasQuality() {
		return
	}

	m.setQuality(m.quality + d)
}

func (m *Model) setQuality(q int) {
	m.quality = min(100, max(5, q))
	if m.isCustom() {
		m.presets[m.presetIdx].Quality = m.quality
	}
}

func (m Model) outDirFor(src string) string {
	d := filepath.Dir(src)
	if m.outSub {
		return filepath.Join(d, converter.OutSubDir)
	}

	return d
}
