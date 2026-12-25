// Package look draws like the original doctor (tools/doctor/report.go and
// styles.go), so that an experiment differs from it in one thing only.
package look

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"bloodborne/ui-lab/internal/doctor"
)

const (
	MaxWidth   = 84 // wider lines are harder to read
	MinWidth   = 32
	LabelWidth = 14
)

var (
	Purple = lipgloss.Color("#7D56F4")
	Pink   = lipgloss.Color("#F25D94")
	Mint   = lipgloss.Color("#04B575")
	Amber  = lipgloss.Color("#FFB86C")
	Red    = lipgloss.Color("#FF5F5F")
	Gray   = lipgloss.Color("#767676")
	Cream  = lipgloss.Color("#FFFDF5")

	Badge  = lipgloss.NewStyle().Bold(true).Foreground(Cream).Background(Purple).Padding(0, 1)
	Accent = lipgloss.NewStyle().Bold(true).Foreground(Pink)
	Name   = lipgloss.NewStyle().Bold(true)
	OK     = lipgloss.NewStyle().Foreground(Mint)
	Warn   = lipgloss.NewStyle().Foreground(Amber)
	Bad    = lipgloss.NewStyle().Foreground(Red)
	Faint  = lipgloss.NewStyle().Foreground(Gray)
)

func Header() string {
	return Badge.Render("bloodborne") + " " + Accent.Render("doctor") + Faint.Render(" · seamless co-op")
}

func Mark(st doctor.Status) string {
	switch st {
	case doctor.Good:
		return OK.Render("✓")
	case doctor.Warn:
		return Warn.Render("!")
	case doctor.Bad:
		return Bad.Render("✗")
	}
	return Faint.Render("·")
}

// Row is a mark, a label and a value on one line, cut to fit.
func Row(r doctor.Row, w int) string {
	value := r.Value
	switch r.Status {
	case doctor.Warn:
		value = Warn.Render(value)
	case doctor.Bad:
		value = Bad.Render(value)
	}
	return ansi.Truncate(Mark(r.Status)+" "+Faint.Render(Pad(r.Label, LabelWidth))+" "+value, w, "…")
}

func VerdictTitle(fixes int) string {
	switch fixes {
	case 0:
		return OK.Bold(true).Render("✓ Ready to play")
	case 1:
		return Bad.Bold(true).Render("✗ Not ready yet · 1 thing to fix")
	}
	return Bad.Bold(true).Render(fmt.Sprintf("✗ Not ready yet · %d things to fix", fixes))
}

// VerdictLines is everything there is to do, in lines of w columns.
func VerdictLines(fixes, notes []doctor.Row, w int) []string {
	var lines []string
	for i, r := range fixes {
		lines = append(lines, todo(Bad.Render(fmt.Sprintf("%d.", i+1)), r, w)...)
	}
	if len(fixes) > 0 && len(notes) > 0 {
		lines = append(lines, "")
	}
	for _, r := range notes {
		lines = append(lines, todo(Warn.Render("! "), r, w)...)
	}
	if len(lines) == 0 {
		lines = strings.Split(ansi.Wrap("Start Nightwatch from your Steam library. Good hunt!", w, ""), "\n")
	}
	return lines
}

// todo is a bold label with its advice wrapped underneath.
func todo(mark string, r doctor.Row, w int) []string {
	lines := []string{ansi.Truncate(mark+" "+Name.Render(r.Label), w, "…")}
	for _, l := range strings.Split(ansi.Wrap(r.Advice, w-3, ""), "\n") {
		lines = append(lines, "   "+l)
	}
	return lines
}

// Card draws a rounded box with its title in the top border. Every line must
// already fit in width-4 columns: two borders and two spaces.
func Card(title string, lines []string, width int, frame lipgloss.Style) string {
	title = ansi.Truncate(title, width-6, "…")
	fill := width - 5 - lipgloss.Width(title)
	out := []string{frame.Render("╭─") + " " + title + " " + frame.Render(strings.Repeat("─", fill)+"╮")}
	for _, l := range lines {
		out = append(out, frame.Render("│")+" "+Pad(l, width-4)+" "+frame.Render("│"))
	}
	return strings.Join(append(out, frame.Render("╰"+strings.Repeat("─", width-2)+"╯")), "\n")
}

// Pad fills s with spaces to n columns, counting what the terminal shows.
func Pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-lipgloss.Width(s)))
}
