package ui

import (
	"fmt"
	"runtime"

	"github.com/CapyBlaze/Bitshift/internal/converter"
	tea "github.com/charmbracelet/bubbletea"
)

var sem = make(chan struct{}, max(2, runtime.NumCPU()))

type job struct {
	path string
	idx  int
}

func (m *Model) startConversion() tea.Cmd {
	preset := m.currentPreset()

	var jobs []job
	for _, i := range m.view {
		f := m.files[i]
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

func (m *Model) handleConvertDone(msg convertDoneMsg) {
	m.doneCount++

	if msg.err != nil {
		m.failed++
		m.errMsg = msg.err.Error()
		if msg.index >= 0 {
			m.files[msg.index].status = "Error"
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
		m.finishConversion()
	}
}

func (m *Model) finishConversion() {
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

	m.preview = map[string]string{}
	m.afters = map[string]string{}
	m.estimates = map[string]int64{}
	m.reloadDir()
}
