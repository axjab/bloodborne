// Package doctor gives the experiments the results of the real checks, while
// they run. They come from bin/feed (see _feed), or from a file in samples/
// when DOCTOR_SAMPLE names one.
package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type Status int

const (
	Info Status = iota // a fact with nothing to judge
	Good
	Warn
	Bad
)

func (s *Status) UnmarshalText(b []byte) error {
	i := slices.Index([]string{"info", "good", "warn", "bad"}, string(b))
	if i < 0 {
		return fmt.Errorf("unknown status %q", b)
	}
	*s = Status(i)
	return nil
}

// Row is one line of a card. Advice says what to do about a Warn or Bad one.
type Row struct {
	Status               Status
	Label, Value, Advice string
}

type Section struct {
	Title   string
	Done    bool
	Percent int // of the slow checks, 0 when unknown
	Rows    []Row
}

func (s *Section) Worst() Status {
	st := Good
	for _, r := range s.Rows {
		st = max(st, r.Status)
	}
	return st
}

// Event is news about one section: it is finished, or Percent is set.
type Event struct {
	Titles  []string
	Section int
	Percent *int
	Rows    []Row
}

type Report []*Section

func (r Report) Apply(e Event) {
	s := r[e.Section]
	if e.Percent != nil {
		s.Percent = *e.Percent
		return
	}
	s.Rows, s.Done = e.Rows, true
}

func (r Report) Done() bool {
	return !slices.ContainsFunc(r, func(s *Section) bool { return !s.Done })
}

// Todo lists what must be fixed and what is worth knowing. Each label names
// its section too.
func (r Report) Todo() (fixes, notes []Row) {
	for _, s := range r {
		for _, row := range s.Rows {
			row.Label = s.Title + " · " + row.Label
			switch row.Status {
			case Bad:
				fixes = append(fixes, row)
			case Warn:
				notes = append(notes, row)
			}
		}
	}
	return fixes, notes
}

type Feed struct {
	dec    *json.Decoder
	cmd    *exec.Cmd // nil for a sample
	stderr strings.Builder
}

// Open starts the checks. The report has every section, all unfinished.
func Open(args []string) (*Feed, Report, error) {
	f := &Feed{}
	if err := f.start(args); err != nil {
		return nil, nil, err
	}
	first, err := f.Next()
	if err != nil {
		return nil, nil, err
	}
	var r Report
	for _, t := range first.Titles {
		r = append(r, &Section{Title: t})
	}
	return f, r, nil
}

func (f *Feed) start(args []string) error {
	if sample := os.Getenv("DOCTOR_SAMPLE"); sample != "" {
		file, err := os.Open(sample)
		f.dec = json.NewDecoder(file)
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	f.cmd = exec.Command(filepath.Join(filepath.Dir(self), "feed"), args...)
	f.cmd.Stderr = &f.stderr
	out, err := f.cmd.StdoutPipe()
	if err != nil {
		return err
	}
	f.dec = json.NewDecoder(out)
	return f.cmd.Start()
}

// Next waits for the next event. Stop asking once the report is Done.
func (f *Feed) Next() (Event, error) {
	var e Event
	err := f.dec.Decode(&e)
	if err == io.EOF {
		err = errors.New("the checks stopped early")
		if f.cmd != nil {
			f.cmd.Wait() // stderr is complete after this
			if s := strings.TrimSpace(f.stderr.String()); s != "" {
				err = errors.New(s)
			}
		}
	}
	return e, err
}

// Close stops checks that are still running.
func (f *Feed) Close() {
	if f.cmd != nil {
		f.cmd.Process.Kill()
	}
}
