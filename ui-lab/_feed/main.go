// This file takes the place of tools/doctor/main.go when `just try` builds the
// feed: the real checks of doctor, written as JSON lines instead of a report.
// The original stays untouched, and the experiments never copy a check.
// internal/doctor reads these lines.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type jsonRow struct {
	Status string `json:"status"`
	Label  string `json:"label"`
	Value  string `json:"value"`
	Advice string `json:"advice,omitempty"`
}

type event struct {
	Titles  []string  `json:"titles,omitempty"` // only in the first line
	Section int       `json:"section"`
	Percent *int      `json:"percent,omitempty"` // still checking
	Rows    []jsonRow `json:"rows,omitempty"`    // finished
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	sections := cfg.sections()
	out := json.NewEncoder(os.Stdout)
	var first event
	for _, sec := range sections {
		first.Titles = append(first.Titles, sec.title)
	}
	out.Encode(first)

	finished := make(chan event)
	for i, sec := range sections {
		go func() { finished <- event{Section: i, Rows: jsonRows(sec.check())} }()
	}
	tick := time.NewTicker(100 * time.Millisecond)
	done := make([]bool, len(sections))
	for left := len(sections); left > 0; {
		select {
		case e := <-finished:
			done[e.Section] = true
			left--
			out.Encode(e)
		case <-tick.C:
			for i, sec := range sections {
				if sec.progress == nil || done[i] {
					continue
				}
				if n, ok := sec.progress.percent(); ok {
					out.Encode(event{Section: i, Percent: &n})
				}
			}
		}
	}
}

func jsonRows(rows []row) []jsonRow {
	names := map[status]string{info: "info", good: "good", warn: "warn", bad: "bad"}
	var out []jsonRow
	for _, r := range rows {
		out = append(out, jsonRow{names[r.st], r.label, r.value, r.advice})
	}
	return out
}
