package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/CapyBlaze/Bitshift/internal/converter"
)

type fileItem struct {
	path     string
	name     string
	isDir    bool
	isParent bool
	selected bool
	status   string
	size     int64
}

func truncateName(name string, maxLen int) string {
	r := []rune(name)
	if len(r) <= maxLen {
		return name
	}

	if maxLen <= 3 {
		return "..."
	}

	return string(r[:maxLen-3]) + "..."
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

	m.dir = absDir
	m.files = append(dirs, imgs...)
	m.errMsg = ""
	m.offset = 0
	m.query = ""
	m.search.SetValue("")
	m.view = nil
	m.rebuildView()
}

func (m Model) visibleRows() int {
	if m.height <= 0 {
		return 10
	}

	rows := m.height - 11
	if rows < 3 {
		return 3
	}

	return rows
}

func (m *Model) syncScroll() {
	vis := m.visibleRows()
	if len(m.view) == 0 {
		m.offset = 0
		m.cursor = 0
		return
	}

	if m.cursor < m.offset {
		m.offset = m.cursor
	} else if m.cursor >= m.offset + vis {
		m.offset = m.cursor - vis + 1
	}

	maxOffset := len(m.view) - vis
	if maxOffset < 0 {
		maxOffset = 0
	}

	if m.offset > maxOffset {
		m.offset = maxOffset
	}
}

func (m *Model) moveCursor(delta int) {
	if m.converting || len(m.view) == 0 {
		return
	}

	m.cursor = min(len(m.view) - 1, max(0, m.cursor + delta))
	m.syncScroll()
}

func (m *Model) goToParent() {
	if m.converting {
		return
	}

	parent := filepath.Dir(m.dir)
	if parent != m.dir {
		m.loadDir(parent)
	}
}

func (m *Model) toggleCurrent() {
	cur, ok := m.current()
	if m.converting || !ok {
		return
	}

	if !cur.isParent {
		cur.selected = !cur.selected
	}
}

func (m *Model) toggleAll() {
	if m.converting {
		return
	}

	all, hasAny := true, false
	for _, i := range m.view {
		f := m.files[i]
		if f.isDir {
			continue
		}

		hasAny = true
		if !f.selected {
			all = false
			break
		}
	}

	if !hasAny {
		return
	}

	for _, i := range m.view {
		if !m.files[i].isDir {
			m.files[i].selected = !all
		}
	}
}

func (m *Model) reloadDir() {
	type saved struct {
		status   string
		selected bool
	}

	old := make(map[string]saved, len(m.files))
	for _, f := range m.files {
		old[f.path] = saved{f.status, f.selected}
	}

	keepPath := ""
	if cur, ok := m.current(); ok {
		keepPath = cur.path
	}

	query, offset, errMsg := m.query, m.offset, m.errMsg

	m.loadDir(m.dir)

	for i := range m.files {
		if s, ok := old[m.files[i].path]; ok {
			m.files[i].status = s.status
			m.files[i].selected = s.selected
		}
	}

	m.query = query
	m.search.SetValue(query)

	if m.errMsg == "" {
		m.errMsg = errMsg
	}

	m.rebuildView()

	m.offset = offset
	for vi, fi := range m.view {
		if m.files[fi].path == keepPath {
			m.cursor = vi
			break
		}
	}

	m.syncScroll()
}