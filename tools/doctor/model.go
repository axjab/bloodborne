package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type doneMsg struct {
	i    int
	rows []row
}

// model is the live view: one line per section while the checks run. It
// clears itself at the end, because the report that follows can be taller
// than the terminal, and Bubble Tea would cut off its top.
type model struct {
	s           styles
	sections    []*section
	spin        spinner.Model
	left        int
	interrupted bool
}

func newModel(s styles, sections []*section) *model {
	return &model{
		s: s, sections: sections, left: len(sections),
		spin: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(s.accent)),
	}
}

func (m *model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	for i, sec := range m.sections {
		cmds = append(cmds, func() tea.Msg { return doneMsg{i, sec.check()} })
	}
	return tea.Batch(cmds...)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			m.interrupted = true
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case doneMsg:
		m.sections[msg.i].rows = msg.rows
		if m.left--; m.left == 0 {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *model) View() string {
	if m.left == 0 || m.interrupted {
		return ""
	}
	var b strings.Builder
	b.WriteString(m.s.header() + "\n\n")
	for _, sec := range m.sections {
		mark := m.spin.View()
		if sec.rows != nil {
			mark = m.s.mark(sec.worst()) + " "
		}
		b.WriteString("  " + mark + m.s.name.Render(sec.title))
		if sec.rows == nil && sec.progress != nil {
			if n, ok := sec.progress.percent(); ok {
				b.WriteString(m.s.faint.Render(fmt.Sprintf(" · checking files %d%%", n)))
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
