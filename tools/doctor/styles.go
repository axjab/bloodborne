package main

import "github.com/charmbracelet/lipgloss"

// The Charm palette, as in axjab/config's tools/run.
var (
	purple = lipgloss.Color("#7D56F4")
	pink   = lipgloss.Color("#F25D94")
	mint   = lipgloss.Color("#04B575")
	amber  = lipgloss.Color("#FFB86C")
	red    = lipgloss.Color("#FF5F5F")
	gray   = lipgloss.Color("#767676")
	cream  = lipgloss.Color("#FFFDF5")
)

type styles struct {
	badge, accent, name, ok, warn, bad, faint lipgloss.Style
}

// newStyles sets the background instead of asking the terminal for it: the
// palette needs no adaptive colours.
func newStyles(r *lipgloss.Renderer) styles {
	r.SetHasDarkBackground(true)
	lipgloss.SetHasDarkBackground(true)
	return styles{
		badge:  r.NewStyle().Bold(true).Foreground(cream).Background(purple).Padding(0, 1),
		accent: r.NewStyle().Bold(true).Foreground(pink),
		name:   r.NewStyle().Bold(true),
		ok:     r.NewStyle().Foreground(mint),
		warn:   r.NewStyle().Foreground(amber),
		bad:    r.NewStyle().Foreground(red),
		faint:  r.NewStyle().Foreground(gray),
	}
}

func (s styles) header() string {
	return s.badge.Render("bloodborne") + " " + s.accent.Render("doctor") + s.faint.Render(" · seamless co-op")
}

func (s styles) mark(st status) string {
	switch st {
	case good:
		return s.ok.Render("✓")
	case warn:
		return s.warn.Render("!")
	case bad:
		return s.bad.Render("✗")
	}
	return s.faint.Render("·")
}
