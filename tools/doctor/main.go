// Command doctor shows what this PC has for Bloodborne seamless co-op and
// whether it is ready to play. It only reads, except for its own cache of
// checksums. `just doctor` runs it, and passes the settings in the environment.
//
// On a terminal, a Bubble Tea view shows progress while the checks run in
// parallel. The report is then printed as ordinary output, so it can be
// scrolled, copied or piped. The exit status is 0 when ready, 1 when
// something needs fixing and 130 when interrupted.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

func main() { os.Exit(run()) }

func run() int {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "doctor:", err)
		return 2
	}
	s := newStyles(lipgloss.NewRenderer(os.Stdout))
	sections := cfg.sections()
	width := 80
	if term.IsTerminal(os.Stdout.Fd()) && os.Getenv("TERM") != "dumb" {
		if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
			width = w
		}
		m := newModel(s, sections)
		if _, err := tea.NewProgram(m, tea.WithInputTTY()).Run(); err != nil {
			fmt.Fprintln(os.Stderr, "doctor:", err)
			return 1
		}
		if m.interrupted {
			return 130
		}
	} else {
		for _, sec := range sections {
			sec.rows = sec.check()
		}
	}
	report, ready := s.report(sections, width)
	fmt.Println(report)
	if !ready {
		return 1
	}
	return 0
}
