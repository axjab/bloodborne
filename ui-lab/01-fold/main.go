// Command 01-fold is the original doctor with one change: a card where all is
// well folds to a single line, and a card with trouble opens by itself. Any
// card opens and folds with a key. Quitting prints what was on screen, so it
// can still be scrolled and copied. Piped, every card is open.
package main

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"

	"bloodborne/ui-lab/internal/doctor"
	"bloodborne/ui-lab/internal/look"
)

const (
	noCursor = -1
	// Header, footer, and an empty line next to each.
	chrome = 4
	keys   = "↑↓ move · enter open/fold · a all · q quit"
)

func main() { os.Exit(run()) }

// run returns the same exit statuses as the original: 0 when ready, 1 when
// something needs fixing, 2 when the checks failed and 130 when interrupted.
func run() int {
	feed, report, err := doctor.Open(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "doctor:", err)
		return 2
	}
	defer feed.Close()

	m := &model{
		feed: feed, report: report, open: make([]bool, len(report)), width: 80,
		spin: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(look.Accent)),
	}
	if term.IsTerminal(os.Stdout.Fd()) && os.Getenv("TERM") != "dumb" {
		_, err = tea.NewProgram(m).Run()
	} else {
		err = m.collect()
	}
	if err == nil {
		err = m.err
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "doctor:", err)
		return 2
	}
	if !report.Done() {
		return 130
	}
	lipgloss.Println(look.Header() + "\n\n" + strings.Join(m.blocks(noCursor), "\n"))
	if fixes, _ := report.Todo(); len(fixes) > 0 {
		return 1
	}
	return 0
}

type model struct {
	feed   *doctor.Feed
	report doctor.Report
	open   []bool // per section
	cursor int    // a section, or the verdict after the last one
	top    int    // the first visible line of the body
	width  int
	height int // of the body
	spin   spinner.Model
	err    error
}

// collect waits for every check without a screen, and opens every card.
func (m *model) collect() error {
	for !m.report.Done() {
		e, err := m.feed.Next()
		if err != nil {
			return err
		}
		m.report.Apply(e)
	}
	for i := range m.open {
		m.open[i] = true
	}
	return nil
}

func (m *model) Init() tea.Cmd { return tea.Batch(m.spin.Tick, m.next) }

func (m *model) next() tea.Msg {
	e, err := m.feed.Next()
	if err != nil {
		return err
	}
	return e
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case error:
		m.err = msg
		return m, tea.Quit
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, max(1, msg.Height-chrome)
		m.showCursor()
	case doctor.Event:
		m.report.Apply(msg)
		if s := m.report[msg.Section]; s.Done {
			m.open[msg.Section] = s.Worst() > doctor.Good
			m.showCursor()
		}
		if !m.report.Done() {
			return m, m.next
		}
	case spinner.TickMsg:
		if m.report.Done() {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		return m, m.press(msg.String())
	}
	return m, nil
}

func (m *model) press(key string) tea.Cmd {
	start, end, _ := m.span()
	switch key {
	case "ctrl+c", "esc", "q":
		return tea.Quit
	case "down", "j": // a card taller than the screen scrolls first
		if end > m.top+m.height {
			m.top++
		} else if m.cursor < len(m.blocks(noCursor))-1 {
			m.cursor++
			m.showCursor()
		}
	case "up", "k":
		if start < m.top {
			m.top--
		} else if m.cursor > 0 {
			m.cursor--
			m.showCursor()
		}
	case "enter", "space":
		if m.cursor < len(m.report) && m.report[m.cursor].Done {
			m.open[m.cursor] = !m.open[m.cursor]
			m.showCursor()
		}
	case "a":
		m.toggleAll()
		m.showCursor()
	}
	return nil
}

// toggleAll opens every card. When all are open already, it folds the ones
// where all is well, as at the start.
func (m *model) toggleAll() {
	allOpen := true
	for i, s := range m.report {
		allOpen = allOpen && (m.open[i] || !s.Done)
	}
	for i, s := range m.report {
		m.open[i] = s.Done && (!allOpen || s.Worst() > doctor.Good)
	}
}

// span is where the block under the cursor starts and ends in the body, and
// how many lines the body has.
func (m *model) span() (start, end, total int) {
	for i, b := range m.blocks(noCursor) {
		n := lipgloss.Height(b)
		if i == m.cursor {
			start, end = total, total+n
		}
		total += n
	}
	return start, end, total
}

// showCursor scrolls as little as possible to show the block under the cursor.
// One taller than the screen shows the end where the cursor came in.
func (m *model) showCursor() {
	start, end, total := m.span()
	switch {
	case start < m.top && end < m.top+m.height:
		m.top = max(start, end-m.height)
	case start > m.top && end > m.top+m.height:
		m.top = min(start, end-m.height)
	}
	m.top = max(0, min(m.top, total-m.height))
}

func (m *model) View() tea.View {
	blocks := m.blocks(m.cursor)
	lines := strings.Split(strings.Join(blocks, "\n"), "\n")
	bottom := min(len(lines), m.top+m.height)

	footer := look.Faint.Render(keys)
	if m.report.Done() && bottom < len(lines) { // part of the verdict is below the screen
		fixes, _ := m.report.Todo()
		footer = look.VerdictTitle(len(fixes)) + "  " + footer
	}
	v := tea.NewView(look.Header() + "\n\n" + strings.Join(lines[m.top:bottom], "\n") +
		"\n\n" + ansi.Truncate(footer, m.width, "…"))
	v.AltScreen = true
	return v
}

// blocks draws every section and, when the checks are done, the verdict.
func (m *model) blocks(cursor int) []string {
	width := max(look.MinWidth, min(m.width, look.MaxWidth))
	var out []string
	for i, s := range m.report {
		if m.open[i] {
			out = append(out, openCard(s, i == cursor, width))
		} else {
			out = append(out, m.foldedCard(s, i == cursor, width))
		}
	}
	if m.report.Done() {
		fixes, notes := m.report.Todo()
		frame := look.OK
		if len(fixes) > 0 {
			frame = look.Bad
		}
		if cursor == len(m.report) {
			frame = look.Accent
		}
		out = append(out, look.Card(look.VerdictTitle(len(fixes)), look.VerdictLines(fixes, notes, width-4), width, frame))
	}
	return out
}

func openCard(s *doctor.Section, selected bool, width int) string {
	frame, name := look.Faint, look.Name
	if selected {
		frame, name = look.Accent, look.Accent
	}
	var lines []string
	for _, r := range s.Rows {
		lines = append(lines, look.Row(r, width-4))
	}
	return look.Card(frame.Render("▾")+" "+look.Mark(s.Worst())+" "+name.Render(s.Title), lines, width, frame)
}

// foldedCard is one line, with its arrow and title right where the open card
// has them. It names the lines inside, so that you know which card to open.
func (m *model) foldedCard(s *doctor.Section, selected bool, width int) string {
	arrow, name := look.Faint, look.Name
	if selected {
		arrow, name = look.Accent, look.Accent
	}
	mark, inside := look.Mark(s.Worst()), ""
	if s.Done {
		var labels []string
		for i, r := range s.Rows {
			if i == 0 || r.Label != s.Rows[i-1].Label {
				labels = append(labels, r.Label)
			}
		}
		inside = strings.Join(labels, " · ")
	} else {
		mark = strings.TrimSpace(m.spin.View())
		if s.Percent > 0 {
			inside = fmt.Sprintf("checking files %d%%", s.Percent)
		}
	}
	return ansi.Truncate("   "+arrow.Render("▸")+" "+mark+" "+look.Pad(name.Render(s.Title), look.LabelWidth)+
		" "+look.Faint.Render(inside), width-2, "…")
}
