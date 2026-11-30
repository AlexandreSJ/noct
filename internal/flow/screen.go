package flow

import (
	"bytes"
	"io"
	"strings"
	"sync"

	"github.com/AlexandreSJ/noct/internal/sections"
)

// screen is the run's terminal, which the parts running at once share. Each part writes through
// a writer of its own, at once, each line after the part's name; when another part writes in the
// middle of its line, that line ends there and the part goes on in a line of its own.
type screen struct {
	mu  sync.Mutex
	out io.Writer
	// open is the writer whose line is not ended yet.
	open *laneWriter
}

func newScreen(out io.Writer) *screen { return &screen{out: out} }

// writer writes as the part named name; the run's own, named "", writes its lines as they are.
func (s *screen) writer(name string) io.Writer {
	w := &laneWriter{screen: s, atStart: true}
	if name != "" {
		w.prefix = "\x1b[2m[" + name + "]\x1b[0m "
	}
	return w
}

type laneWriter struct {
	screen  *screen
	prefix  string
	atStart bool
}

func (w *laneWriter) Write(p []byte) (int, error) {
	s := w.screen
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []byte
	if s.open != nil && s.open != w {
		s.open.atStart = true
		out = append(out, '\n')
	}
	for rest := p; len(rest) > 0; {
		line := rest
		if i := bytes.IndexByte(rest, '\n'); i >= 0 {
			line = rest[:i+1]
		}
		rest = rest[len(line):]
		if w.atStart && w.prefix != "" {
			marks := leadingMarks(line)
			out, line = append(out, line[:marks]...), line[marks:]
			if len(line) == 0 {
				continue
			}
			if line[0] != '\n' {
				out = append(out, w.prefix...)
			}
		}
		out = append(out, line...)
		w.atStart = line[len(line)-1] == '\n'
	}
	s.open = nil
	if !w.atStart {
		s.open = w
	}
	if _, err := s.out.Write(out); err != nil {
		return 0, err
	}
	return len(p), nil
}

// leadingMarks is how many bytes of the line are the marks of the views' sections before its
// text, which go before the part's name so the name shows in the line's view.
func leadingMarks(line []byte) int {
	n := 0
	for {
		rest := string(line[n:])
		mark := ""
		for _, m := range []string{sections.Full, sections.Clean, sections.Both} {
			if strings.HasPrefix(rest, m) {
				mark = m
			}
		}
		if mark == "" {
			return n
		}
		n += len(mark)
	}
}
