package flow

import (
	"fmt"
	"strings"

	"github.com/AlexandreSJ/noct/internal/sections"
)

// debugValueWidth is how much of each value a pause shows, on one line.
const debugValueWidth = 80

// pause holds the run before a step marked debug until enter, showing in the full view what the
// step is about to run and the values it reads. A run with nobody at its terminal goes on.
func (x *running) pause(s Step) {
	if !s.Debug || x.Ask == nil {
		return
	}
	detail := ""
	if s.Kind() == ScriptStep || s.Kind() == CommandStep {
		if command, _, err := x.commandLine(s); err == nil {
			detail = "$ " + strings.Join(strings.Fields(command), " ")
		}
	}
	x.header("⏸", "debug · "+s.Label(), detail)
	x.part(sections.Full, func() {
		for _, line := range x.debugValues(s) {
			fmt.Fprintf(x.Out, "  \x1b[2m%s\x1b[0m\n", x.masked(line))
		}
	})
	if x.Attention != nil {
		x.Attention()
	}
	x.Ask("\x1b[2m⏸ " + x.masked(s.Label()) + " · enter continues\x1b[0m ")
}

// debugValues are the variables and step fields the step reads, each once, as name = value.
func (x *running) debugValues(s Step) []string {
	seen := map[reference]bool{}
	var lines []string
	for _, r := range s.reads() {
		for _, e := range r.exprs(x.known) {
			for _, path := range e.Names() {
				ref, ok := pathReference(path, x.known)
				if !ok || seen[ref] {
					continue
				}
				seen[ref] = true
				lines = append(lines, x.debugValue(ref))
			}
		}
	}
	return lines
}

func (x *running) debugValue(ref reference) string {
	name, value, set := ref.field, "", false
	if ref.step == "" {
		value, set = x.vars[ref.field]
	} else {
		name = ref.step + "." + ref.field
		value, set = x.steps[ref.step][ref.field]
	}
	if !set {
		return name + " is not set"
	}
	value = strings.Join(strings.Fields(value), " ")
	return name + " = " + truncate(value, debugValueWidth)
}
