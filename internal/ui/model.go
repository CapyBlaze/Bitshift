package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var sem = make(chan struct{}, max(2, runtime.NumCPU()))

type fileItem struct {
	path     string
	name     string
	isDir    bool
	isParent bool
	selected bool
	status   string
	size     int64
}

type convertDoneMsg struct {
	index  int
	result converter.Result
	err    error
}

type estimateMsg struct {
	key   string
	bytes int64
	after string
}

type job struct {
	path string
	idx  int
}

type Model struct {
	dir        string
	files      []fileItem
	cursor     int
	presets    []converter.Preset
	presetIdx  int
	converting bool
	doneCount  int
	totalJobs  int
	quitting   bool
	errMsg     string
	offset     int
	height     int
	preview    map[string]string
	estimates  map[string]int64
	afters     map[string]string
	progress   progress.Model
	sumIn      int64
	sumOut     int64
	failed     int
	summary    string
	quality    int
	outSub     bool
	showAfter  bool
	showHelp   bool
}

func NewModel(startDir string) Model {
	m := Model{
		presets:   converter.DefaultPresets,
		preview:   map[string]string{},
		estimates: map[string]int64{},
		afters:    map[string]string{},
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(40)),
	}

	m.loadDir(startDir)
	m.quality = m.presets[0].Quality

	return m
}

func (m Model) previewRows() int {
	boxH := m.height - 8
	if boxH < 6 {
		boxH = 12
	}

	return max(4, (boxH-4)/2)
}

func (m Model) outDirFor(src string) string {
	d := filepath.Dir(src)
	if m.outSub {
		return filepath.Join(d, converter.OutSubDir)
	}

	return d
}

func (m Model) estimateKey(path string) string {
	p := m.currentPreset()
	return fmt.Sprintf("%s|%s|%d|%d|%d", path, p.Format, p.Quality, p.MaxDim, m.previewRows())
}

func (m *Model) requestEstimate() tea.Cmd {
	if m.converting || len(m.files) == 0 || m.files[m.cursor].isDir {
		return nil
	}

	path := m.files[m.cursor].path
	key := m.estimateKey(path)
	if _, ok := m.estimates[key]; ok {
		return nil
	}

	m.estimates[key] = -1
	p := m.currentPreset()
	rows := m.previewRows()

	return func() tea.Msg {
		sem <- struct{}{}
		defer func() { <-sem }()

		n, img, err := converter.Simulate(path, p)
		if err != nil {
			return estimateMsg{key: key, bytes: -2}
		}

		after := ""
		if img != nil {
			after = renderImage(img, 28, rows)
		}

		return estimateMsg{key: key, bytes: n, after: after}
	}
}

func (m Model) estimateLine(f fileItem) string {
	est, ok := m.estimates[m.estimateKey(f.path)]

	switch {
	case !ok || est == -1:
		return "Estimating..."
	case est < 0:
		return "Error estimating"
	}

	d := 0.0
	if f.size > 0 {
		d = float64(est-f.size) / float64(f.size) * 100
	}

	return fmt.Sprintf("Output: %s (%+.0f%%)", converter.FormatBytes(est), d)
}

func truncateName(name string, maxLen int) string {
	r := []rune(name)
	if len(r) <= maxLen {
		return name
	}

	if maxLen <= 1 {
		return "..."
	}

	return string(r[:maxLen-3]) + "..."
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

	m.quality = min(100, max(5, m.quality+d))
}

func (m *Model) loadDir(dir string) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}

	entries, err := os.ReadDir(absDir)
	if err != nil {
		m.errMsg = fmt.Sprintf("Error reading directory: %v", err)
		return
	}

	var dirs []fileItem
	var imgs []fileItem

	parent := filepath.Dir(absDir)
	if parent != absDir {
		dirs = append(dirs, fileItem{
			path:     parent,
			name:     "..",
			isDir:    true,
			isParent: true,
			status:   "parent",
		})
	}

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}

		fullPath := filepath.Join(absDir, name)
		if entry.IsDir() {
			dirs = append(dirs, fileItem{
				path:   fullPath,
				name:   name,
				isDir:  true,
				status: "directory",
			})
		} else if converter.IsSupportedImage(fullPath) {
			var size int64
			if info, err := entry.Info(); err == nil {
				size = info.Size()
			}

			imgs = append(imgs, fileItem{
				path:   fullPath,
				name:   name,
				size:   size,
				status: "image",
			})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].isParent {
			return true
		}

		if dirs[j].isParent {
			return false
		}

		return strings.ToLower(dirs[i].name) < strings.ToLower(dirs[j].name)
	})

	sort.Slice(imgs, func(i, j int) bool {
		return strings.ToLower(imgs[i].name) < strings.ToLower(imgs[j].name)
	})

	m.dir = absDir
	m.files = append(dirs, imgs...)
	m.cursor = 0
	m.errMsg = ""
	m.offset = 0
}

func (m Model) visibleRows() int {
	if m.height <= 0 {
		return 10
	}

	rows := m.height - 10
	if rows < 3 {
		return 3
	}

	return rows
}

func (m *Model) syncScroll() {
	vis := m.visibleRows()
	if len(m.files) == 0 {
		m.offset = 0
		m.cursor = 0
		return
	}

	if m.cursor < m.offset {
		m.offset = m.cursor
	} else if m.cursor >= m.offset + vis {
		m.offset = m.cursor - vis + 1
	}

	maxOffset := len(m.files) - vis
	if maxOffset < 0 {
		maxOffset = 0
	}

	if m.offset > maxOffset {
		m.offset = maxOffset
	}
}

func (m Model) Init() tea.Cmd {
	return m.requestEstimate()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.syncScroll()

	case tea.KeyMsg:
		if m.showHelp && msg.String() != "ctrl+c" && msg.String() != "q" {
			m.showHelp = false
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "?":
			m.showHelp = true
		case "v":
			m.showAfter = !m.showAfter
		case "up", "k":
			if !m.converting && m.cursor > 0 {
				m.cursor--
				m.syncScroll()
			}
		case "down", "j":
			if !m.converting && m.cursor < len(m.files)-1 {
				m.cursor++
				m.syncScroll()
			}
		case "backspace", "b":
			if !m.converting {
				parentDir := filepath.Dir(m.dir)
				if parentDir != m.dir {
					m.loadDir(parentDir)
				}
			}
		case " ":
			if !m.converting && len(m.files) > 0 {
				cur := &m.files[m.cursor]
				if !cur.isParent {
					cur.selected = !cur.selected
				}
			}
		case "a":
			if !m.converting {
				all, hasAny := true, false
				for _, f := range m.files {
					if f.isDir {
						continue
					}

					hasAny = true
					if !f.selected {
						all = false
						break
					}
				}

				if hasAny {
					for i := range m.files {
						if !m.files[i].isDir {
							m.files[i].selected = !all
						}
					}
				}
			}
		case "o":
			if !m.converting {
				m.outSub = !m.outSub
			}
		case "tab", "right", "l":
			if !m.converting && len(m.presets) > 0 {
				m.shiftPreset(1)
			}
		case "shift+tab", "left", "h":
			if !m.converting && len(m.presets) > 0 {
				m.shiftPreset(-1)
			}
		case "+", "=":
			m.adjustQuality(5)
		case "-", "_":
			m.adjustQuality(-5)
		case "enter":
			if !m.converting && len(m.files) > 0 {
				cur := m.files[m.cursor]
				if cur.isDir {
					m.loadDir(cur.path)
					return m, m.requestEstimate()
				}

				return m, m.startConversion()
			}
		}

	case convertDoneMsg:
		m.doneCount++
		if msg.err != nil {
			m.failed++
			if msg.index >= 0 {
				m.files[msg.index].status = "Error: " + truncateName(msg.err.Error(), 20)
			}
		} else {
			m.sumIn += msg.result.InputBytes
			m.sumOut += msg.result.OutputBytes

			if msg.index >= 0 {
				m.files[msg.index].status = fmt.Sprintf("Ok %+.0f%%", msg.result.DeltaPct)
				m.files[msg.index].selected = false
			}
		}

		if m.doneCount >= m.totalJobs {
			m.converting = false
			pct := 0.0

			if m.sumIn > 0 {
				pct = float64(m.sumOut-m.sumIn) / float64(m.sumIn) * 100
			}

			m.summary = fmt.Sprintf("%d converted, %d failed: %s -> %s (%+.0f%%)",
				m.doneCount-m.failed, m.failed,
				converter.FormatBytes(m.sumIn), converter.FormatBytes(m.sumOut), pct)

			for i := range m.files {
				if m.files[i].isDir {
					m.files[i].selected = false
				}
			}
		}

	case estimateMsg:
		m.estimates[msg.key] = msg.bytes
		if msg.after != "" {
			m.afters[msg.key] = msg.after
		}
	}

	return m, m.requestEstimate()
}

func (m *Model) startConversion() tea.Cmd {
	preset := m.currentPreset()

	var jobs []job
	for i, f := range m.files {
		if f.isParent || !f.selected {
			continue
		}

		m.files[i].status = "Converting..."
		if f.isDir {
			for _, p := range converter.CollectImages(f.path, true) {
				jobs = append(jobs, job{path: p, idx: -1})
			}
		} else {
			jobs = append(jobs, job{path: f.path, idx: i})
		}
	}

	if len(jobs) == 0 {
		m.errMsg = "No files selected for conversion"
		return nil
	}

	m.errMsg = ""
	m.converting = true
	m.summary = ""
	m.doneCount, m.failed, m.sumIn, m.sumOut = 0, 0, 0, 0
	m.totalJobs = len(jobs)

	cmds := make([]tea.Cmd, 0, len(jobs))
	for _, j := range jobs {
		j := j
		out := m.outDirFor(j.path)
		cmds = append(cmds, func() tea.Msg {
			sem <- struct{}{}
			defer func() { <-sem }()
			res, err := converter.ConvertFile(j.path, out, preset)
			return convertDoneMsg{index: j.idx, result: res, err: err}
		})
	}

	return tea.Batch(cmds...)
}

func (m Model) helpView() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	boxStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)

	text := strings.Join([]string{
		"j / k, up / down     Move",
		"space                Select / unselect (files and folders)",
		"a                    Select / unselect all files",
		"enter                Open folder / Convert selection",
		"backspace, b         Parent folder",
		"tab / shift+tab      Change preset",
		"+ / -                Change quality (JPG, WebP)",
		"o                    Output: same folder / bitshift_out/",
		"v                    Preview: original / after conversion",
		"?                    Toggle this help",
		"q, ctrl+c            Quit",
	}, "\n")

	return titleStyle.Render("BITSHIFT - Help") + "\n\n" + boxStyle.Render(text) + "\n\nPress any key to close\n"
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.showHelp {
		return m.helpView()
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	dirStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	boxStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	activeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)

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

	var listBuilder strings.Builder

	if len(m.files) == 0 {
		listBuilder.WriteString("Folder is empty or no images were found")
	} else {
		vis := m.visibleRows()

		start := m.offset
		if start > len(m.files) {
			start = len(m.files)
		}

		end := start + vis
		if end > len(m.files) {
			end = len(m.files)
		}

		if start > 0 {
			listBuilder.WriteString(fmt.Sprintf("... (showing %d-%d of %d)\n", start, end, len(m.files)))
		}

		for i := start; i < end; i++ {
			f := m.files[i]
			var line string
			if f.isDir {
				if f.isParent {
					line = dirStyle.Render("[DIR] ..")
				} else {
					check := "[ ]"
					if f.selected {
						check = "[x]"
					}

					line = dirStyle.Render(check + " [DIR] " + truncateName(f.name, 26) + "/")
				}
			} else {
				check := "[ ]"
				if f.selected {
					check = "[x]"
				}

				line = fmt.Sprintf("%s %s (%s)", check, truncateName(f.name, 26), f.status)
			}

			cursor := " "
			if i == m.cursor {
				cursor = ">"
				line = activeStyle.Render(line)
			}

			listBuilder.WriteString(cursor)
			listBuilder.WriteString(line)
			listBuilder.WriteString("\n")
		}

		if end < len(m.files) {
			listBuilder.WriteString(fmt.Sprintf("... (showing %d-%d of %d)", start+1, end, len(m.files)))
		}
	}

	footer := "\n[?] Help  [space] Select  [tab] Preset  [+/-] Quality  [v] Before/After  [enter] Convert  [q] Quit\n"

	maxBoxH := m.visibleRows() + 4
	if m.height > 0 && m.height-4 > 6 {
		maxBoxH = m.height - 4
	}

	left := boxStyle.
		Width(48).
		MaxHeight(maxBoxH).
		Render(strings.TrimRight(listBuilder.String(), "\n"))

	boxH := m.height - 8
	if boxH < 6 {
		boxH = 12
	}

	rows := m.previewRows()

	previewContent := "Select an image to preview"
	if len(m.files) > 0 && !m.files[m.cursor].isDir {
		f := m.files[m.cursor]

		var pv string
		if m.showAfter {
			key := m.estimateKey(f.path)
			if a, ok := m.afters[key]; ok {
				pv = "AFTER (simulation)\n\n" + a
			} else if m.estimates[key] == -2 {
				pv = "AFTER (simulation)\n\nNot available"
			} else {
				pv = "AFTER (simulation)\n\nComputing..."
			}
		} else {
			key := fmt.Sprintf("%s|%d", f.path, rows)
			cached, ok := m.preview[key]
			if !ok {
				cached = renderPreview(f.path, 28, rows)
				m.preview[key] = cached
			}

			pv = cached
		}

		previewContent = pv + "\n\n" + m.estimateLine(f)
	}

	right := boxStyle.
		Width(34).
		MaxHeight(boxH + 2).
		Render(previewContent)

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)

	errLine := ""
	if m.errMsg != "" {
		errLine = "\n" + lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Render(m.errMsg)
	}

	status := ""
	if m.converting {
		status = "\n" + m.progress.ViewAs(float64(m.doneCount)/float64(m.totalJobs)) +
			fmt.Sprintf(" %d/%d", m.doneCount, m.totalJobs)
	} else if m.summary != "" {
		status = "\n" + activeStyle.Render(m.summary)
	}

	return header + "\n" + body + errLine + status + footer
}
