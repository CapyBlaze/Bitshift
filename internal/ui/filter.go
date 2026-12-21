package ui

import (
	"cmp"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type sortMode int

const (
	sortName sortMode = iota
	sortSize
	sortType
	sortModeCount
)

func (s sortMode) String() string {
	switch s {
	case sortSize:
		return "size"
	case sortType:
		return "type"
	default:
		return "name"
	}
}

func (m Model) less(a, b fileItem) bool {
	if a.isParent != b.isParent {
		return a.isParent
	}

	if a.isDir != b.isDir {
		return a.isDir
	}

	r := 0
	switch m.sortBy {
	case sortSize:
		r = cmp.Compare(a.size, b.size)
	case sortType:
		r = strings.Compare(normExt(a.name), normExt(b.name))
	}

	if r == 0 {
		r = strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	}

	if m.sortDesc {
		r = -r
	}

	return r < 0
}

var typeFilters = []string{"", ".jpg", ".png", ".webp", ".avif", ".heic", ".gif", ".bmp", ".tiff", ".ico"}

func normExt(name string) string {
	ext := strings.ToLower(filepath.Ext(name))

	switch ext {
	case ".jpeg":
		return ".jpg"
	case ".tif":
		return ".tiff"
	case ".heif":
		return ".heic"
	}

	return ext
}

func (m *Model) clearFilters() {
	m.query = ""
	m.search.SetValue("")
	m.typeIdx = 0
	m.rebuildView()
}

func (m Model) current() (*fileItem, bool) {
	if m.cursor < 0 || m.cursor >= len(m.view) {
		return nil, false
	}

	return &m.files[m.view[m.cursor]], true
}

func (m *Model) rebuildView() {
	keepPath := ""
	if cur, ok := m.current(); ok {
		keepPath = cur.path
	}

	query := strings.ToLower(strings.TrimSpace(m.query))
	typ := typeFilters[m.typeIdx]

	view := make([]int, 0, len(m.files))
	for i, f := range m.files {
		if f.isParent {
			view = append(view, i)
			continue
		}

		if query != "" && !strings.Contains(strings.ToLower(f.name), query) {
			continue
		}

		if typ != "" && !f.isDir && normExt(f.name) != typ {
			continue
		}

		view = append(view, i)
	}

	sort.SliceStable(view, func(a, b int) bool {
		return m.less(m.files[view[a]], m.files[view[b]])
	})

	m.view = view

	m.cursor = 0
	for vi, fi := range m.view {
		if m.files[fi].path == keepPath {
			m.cursor = vi
			break
		}
	}

	m.syncScroll()
}

func (m *Model) startSearch() {
	m.searching = true
	m.search.SetValue(m.query)
	m.search.CursorEnd()
	m.search.Focus()
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return tea.Quit, true

	case "esc":
		m.searching = false
		m.search.Blur()
		m.search.SetValue("")
		m.query = ""
		m.rebuildView()
		return nil, false

	case "enter":
		m.searching = false
		m.search.Blur()
		return nil, false
	}

	m.search, _ = m.search.Update(msg)
	m.query = m.search.Value()

	if strings.EqualFold(strings.TrimSpace(m.query), secretWord) {
		m.searching = false
		m.search.Blur()
		m.search.SetValue("")
		m.query = ""
		m.rebuildView()
		m.cat = true

		return nil, false	
	}

	m.rebuildView()

	return nil, false
}

func (m Model) renderStatusBar() string {
	if m.searching {
		return m.search.View()
	}

	arrow := "↑"
	if m.sortDesc {
		arrow = "↓"
	}

	typ := "all"
	if t := typeFilters[m.typeIdx]; t != "" {
		typ = t
	}

	s := fmt.Sprintf("Sort: %s %s | Type: %s", m.sortBy, arrow, typ)
	if m.query != "" {
		s += fmt.Sprintf(" | Search: %q", m.query)
	}
	s += fmt.Sprintf(" | %d/%d shown", len(m.view), len(m.files))

	return helpStyle.Render(s)
}
