package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

func (m *Model) moveCursor(delta int) {
	if m.converting {
		return
	}

	next := m.cursor + delta
	if next < 0 || next >= len(m.files) {
		return
	}

	m.cursor = next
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
	if m.converting || len(m.files) == 0 {
		return
	}

	cur := &m.files[m.cursor]
	if !cur.isParent {
		cur.selected = !cur.selected
	}
}

func (m *Model) toggleAll() {
	if m.converting {
		return
	}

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

	if !hasAny {
		return
	}

	for i := range m.files {
		if !m.files[i].isDir {
			m.files[i].selected = !all
		}
	}
}
