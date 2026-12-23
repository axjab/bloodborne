package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	maxWidth   = 84 // wider lines are harder to read
	minWidth   = 32
	labelWidth = 14
)

// report renders one card per section, then the verdict with everything
// there is to do. ready is false when something must be fixed.
func (s styles) report(sections []*section, width int) (text string, ready bool) {
	width = max(minWidth, min(width, maxWidth))
	var fixes, notes []row
	out := []string{s.header(), ""}
	for _, sec := range sections {
		var lines []string
		for _, r := range sec.rows {
			lines = append(lines, s.row(r, width-4))
			r.label = sec.title + " · " + r.label // the to-do list names the card
			switch r.st {
			case bad:
				fixes = append(fixes, r)
			case warn:
				notes = append(notes, r)
			}
		}
		out = append(out, card(s.name.Render(sec.title), lines, width, s.faint))
	}
	return strings.Join(append(out, s.verdict(fixes, notes, width)), "\n"), len(fixes) == 0
}

// row is a mark, a label and a value on one line, cut to fit.
func (s styles) row(r row, w int) string {
	value := r.value
	switch r.st {
	case warn:
		value = s.warn.Render(value)
	case bad:
		value = s.bad.Render(value)
	}
	return ansi.Truncate(s.mark(r.st)+" "+s.faint.Render(pad(r.label, labelWidth))+" "+value, w, "…")
}

func (s styles) verdict(fixes, notes []row, width int) string {
	title, frame := s.ok.Bold(true).Render("✓ Ready to play"), s.ok
	if n := len(fixes); n > 0 {
		things := "things"
		if n == 1 {
			things = "thing"
		}
		title, frame = s.bad.Bold(true).Render(fmt.Sprintf("✗ Not ready yet · %d %s to fix", n, things)), s.bad
	}
	var lines []string
	for i, r := range fixes {
		lines = append(lines, s.todo(s.bad.Render(fmt.Sprintf("%d.", i+1)), r, width-4)...)
	}
	if len(fixes) > 0 && len(notes) > 0 {
		lines = append(lines, "")
	}
	for _, r := range notes {
		lines = append(lines, s.todo(s.warn.Render("! "), r, width-4)...)
	}
	if len(lines) == 0 {
		lines = []string{"Start Nightwatch from your Steam library. Good hunt!"}
	}
	return card(title, lines, width, frame)
}

// todo is a bold label with its advice wrapped underneath.
func (s styles) todo(mark string, r row, w int) []string {
	lines := []string{ansi.Truncate(mark+" "+s.name.Render(r.label), w, "…")}
	for _, l := range strings.Split(ansi.Wrap(r.advice, w-3, ""), "\n") {
		lines = append(lines, "   "+l)
	}
	return lines
}

// card draws a rounded box with its title in the top border. Every line must
// already fit in width-4 columns: two borders and two spaces.
func card(title string, lines []string, width int, frame lipgloss.Style) string {
	title = ansi.Truncate(title, width-6, "…")
	fill := width - 5 - lipgloss.Width(title)
	out := []string{frame.Render("╭─") + " " + title + " " + frame.Render(strings.Repeat("─", fill)+"╮")}
	for _, l := range lines {
		out = append(out, frame.Render("│")+" "+pad(l, width-4)+" "+frame.Render("│"))
	}
	return strings.Join(append(out, frame.Render("╰"+strings.Repeat("─", width-2)+"╯")), "\n")
}

// pad fills s with spaces to n columns, counting what the terminal shows.
func pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-lipgloss.Width(s)))
}
