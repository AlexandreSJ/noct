package flow

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/AlexandreSJ/noct/internal/script"
)

// Certainty tells whether a variable is set when a point of the flow is reached.
type Certainty int

const (
	// Set is always set: its step ran before the point.
	Set Certainty = iota
	// ThisPass is set by a step earlier in the pass of the repeat around the point; each pass
	// forgets the one before.
	ThisPass
	// Maybe is set only when the branch of an earlier if that holds its step ran.
	Maybe
)

// Variable is a value a template can read at a point of the flow: a parameter, a variable a set
// or prompt step gives, or a field of a step that runs before the point.
type Variable struct {
	// Step is the id of the step, or "" for a variable.
	Step string
	// Path is where the step is; for a variable, the step that last set it, or "" for a
	// parameter's default.
	Path string
	// Field is output, exit, ok, a capture or one of the script's outputs; a variable's name.
	Field     string
	Certainty Certainty
}

// Name is how an expression reads the variable: name, or step.field.
func (v Variable) Name() string {
	if v.Step == "" {
		return v.Field
	}
	return v.Step + "." + v.Field
}

// Dollar is how a text reads the variable: $name, or $step.field.
func (v Variable) Dollar() string { return "$" + v.Name() }

// Readable are vars as an expression reads them most simply, the short names first: a step's
// field is left out where its short name, field, reads that same step; a field a later step set
// again stays, since only step.field reaches it.
func Readable(vars []Variable) []Variable {
	setBy := map[string]string{}
	for _, v := range vars {
		if v.Step == "" {
			setBy[v.Field] = v.Path
		}
	}
	var short, long []Variable
	for _, v := range vars {
		path, set := setBy[v.Field]
		switch {
		case v.Step == "":
			short = append(short, v)
		case !set || path != v.Path:
			long = append(long, v)
		}
	}
	return append(short, long...)
}

// Scope lists what a template can read at index of parent's branch (parent "" for the flow's own
// steps): the parameters, then the fields of the steps that run before that point, in order.
func (f Flow) Scope(parent, branch string, index int, lookup func(id string) (script.Script, bool)) []Variable {
	return f.scope(parent, branch, index, lookup).vars
}

func (f Flow) scope(parent, branch string, index int, lookup func(id string) (script.Script, bool)) *scope {
	sc := &scope{cleared: map[string]bool{}, ended: map[string]bool{}, lookup: lookup, functions: f.functions}
	for _, name := range f.ParamNames() {
		sc.vars = append(sc.vars, Variable{Field: name})
	}
	levels := f.levelsTo(parent, branch, index)
	innermostRepeat := -1
	for i, l := range levels {
		if l.repeatBody {
			innermostRepeat = i
		}
	}
	for i, l := range levels {
		certainty := Set
		if i >= innermostRepeat && innermostRepeat >= 0 {
			certainty = ThisPass
		}
		if l.each != "" {
			sc.set(l.each, l.parent, certainty)
		}
		for j, s := range l.steps[:min(l.index, len(l.steps))] {
			sc.add(s, Path(l.parent, l.branch, j), certainty)
		}
	}
	return sc
}

// scope is what is readable at a point, built step by step, and what unset steps cleared on the
// way there.
type scope struct {
	vars []Variable
	// cleared holds the names and steps.<id> unset before the point and not set again; ended, the
	// variables an if, a switch or a repeat made, which went when it ended.
	cleared map[string]bool
	ended   map[string]bool
	// functions finds the functions call steps name, for what they return.
	functions func(name string) (Flow, bool)
	lookup    func(id string) (script.Script, bool)
}

// level is one list of steps on the way from the flow's own steps to a point, and the index the
// way goes on at.
type level struct {
	steps          []Step
	parent, branch string
	index          int
	repeatBody     bool
	// each is the variable a repeat each gives its steps each line in.
	each string
}

func (f Flow) levelsTo(parent, branch string, index int) []level {
	if parent == "" {
		return []level{{steps: f.Steps, index: index}}
	}
	up, upBranch, at := SplitPath(parent)
	levels := f.levelsTo(up, upBranch, at)
	s, ok := f.Step(parent)
	if !ok {
		return levels
	}
	var list []Step
	if inner := s.branch(branch); inner != nil {
		list = *inner
	}
	l := level{steps: list, parent: parent, branch: branch, index: index, repeatBody: branch == "steps"}
	if l.repeatBody && s.Repeat != nil && s.Repeat.Each != "" {
		l.each = s.Repeat.EachVar()
	}
	return append(levels, l)
}

// add takes in what a step that ran does to the scope, and what the steps inside it do: an if's
// branches may not have run, and a repeat's steps ran at least once.
func (sc *scope) add(s Step, path string, certainty Certainty) {
	if s.Async {
		certainty = Maybe // what it makes is there once an await waits for it
	}
	fields := s.fields(sc.lookup, sc.functions)
	if s.ID != "" {
		delete(sc.cleared, stepsPrefix+s.ID)
		for _, field := range fields {
			sc.vars = append(sc.vars, Variable{Step: s.ID, Path: path, Field: field, Certainty: certainty})
		}
	}
	for _, field := range fields {
		if isVariable(field) {
			sc.set(field, path, certainty)
		}
	}
	switch s.Kind() {
	case SetStep:
		for _, name := range slices.Sorted(maps.Keys(s.Set)) {
			root, _ := splitField(name)
			sc.set(root, path, certainty)
		}
	case PromptStep:
		sc.set(s.Var, path, certainty)
	case UnsetStep:
		for _, name := range s.Unset {
			sc.unset(name, certainty)
		}
	case AwaitStep:
		for i, v := range sc.vars {
			if slices.Contains(s.Await, v.Step) {
				sc.vars[i].Certainty = certainty
			}
		}
	}
	outside := sc.variableNames()
	exported := func(string) Certainty { return certainty }
	inner := certainty // a repeat's steps run at least once
	if s.Kind() == IfStep || s.Kind() == SwitchStep {
		inner = Maybe // only one of the branches runs
		sure := sc.setByEveryBranch(s, path, certainty)
		exported = func(name string) Certainty { return map[bool]Certainty{true: certainty, false: Maybe}[sure[name]] }
	}
	if s.Repeat != nil && s.Repeat.Each != "" {
		inner = Maybe // a repeat each runs no pass when there are no lines
		exported = func(string) Certainty { return Maybe }
		sc.set(s.Repeat.EachVar(), path, certainty)
	}
	for _, list := range s.Branches() {
		for i, child := range list.Steps {
			sc.add(child, Path(path, list.Name, i), inner)
		}
	}
	if s.IsBlock() {
		sc.closeBlock(s, path, outside, exported)
	}
}

// setByEveryBranch are the variables an if or a switch leaves set whichever of its branches runs.
func (sc *scope) setByEveryBranch(s Step, path string, certainty Certainty) map[string]bool {
	var sure map[string]bool
	for _, branch := range s.Branches() {
		trial := sc.clone()
		for i, child := range branch.Steps {
			trial.add(child, Path(path, branch.Name, i), certainty)
		}
		set := map[string]bool{}
		for _, v := range trial.vars {
			if v.Step == "" && v.Certainty != Maybe {
				set[v.Field] = true
			}
		}
		if sure == nil {
			sure = set
		} else {
			maps.DeleteFunc(sure, func(name string, _ bool) bool { return !set[name] })
		}
	}
	return sure
}

func (sc *scope) clone() *scope {
	c := *sc
	c.vars = slices.Clone(sc.vars)
	c.cleared = maps.Clone(sc.cleared)
	c.ended = maps.Clone(sc.ended)
	return &c
}

// variableNames are the names of the variables in the scope now.
func (sc *scope) variableNames() map[string]bool {
	names := map[string]bool{}
	for _, v := range sc.vars {
		if v.Step == "" {
			names[v.Field] = true
		}
	}
	return names
}

// closeBlock takes out the variables a block made, those not in outside, giving its
// exports their names outside, as surely set as exported says.
func (sc *scope) closeBlock(s Step, path string, outside map[string]bool, exported func(name string) Certainty) {
	made := map[string]bool{}
	for _, v := range sc.vars {
		if v.Step == "" && !outside[v.Field] {
			made[v.Field] = true
		}
	}
	sc.vars = slices.DeleteFunc(sc.vars, func(v Variable) bool { return v.Step == "" && made[v.Field] })
	for name := range made {
		sc.ended[name] = true
	}
	for _, inner := range slices.Sorted(maps.Keys(s.Export)) {
		if made[inner] || outside[inner] {
			sc.set(cmp.Or(s.Export[inner], inner), path, exported(inner))
		}
	}
}

// set records a step giving a variable its value. A branch that may not run leaves a variable
// that was surely set as it was.
func (sc *scope) set(name, path string, certainty Certainty) {
	delete(sc.cleared, name)
	delete(sc.ended, name)
	i := slices.IndexFunc(sc.vars, func(v Variable) bool { return v.Step == "" && v.Field == name })
	switch {
	case i < 0:
		sc.vars = append(sc.vars, Variable{Path: path, Field: name, Certainty: certainty})
	case certainty != Maybe || sc.vars[i].Certainty == Maybe:
		sc.vars[i].Path, sc.vars[i].Certainty = path, certainty
	}
}

// unset takes a variable, or a step's fields, out of the scope; in a branch that may not run,
// they only may not be there anymore.
func (sc *scope) unset(name string, certainty Certainty) {
	step, isStep := strings.CutPrefix(name, stepsPrefix)
	matches := func(v Variable) bool {
		if isStep {
			return v.Step == step
		}
		return v.Step == "" && v.Field == name
	}
	if certainty == Maybe {
		for i := range sc.vars {
			if matches(sc.vars[i]) {
				sc.vars[i].Certainty = Maybe
			}
		}
		return
	}
	sc.vars = slices.DeleteFunc(sc.vars, matches)
	sc.cleared[name] = true
}

// fields are what later templates read from a step: output, exit and ok, the captures, and the
// outputs its script declares. Only script and run steps have them.
func (s Step) fields(lookup func(id string) (script.Script, bool), functions func(name string) (Flow, bool)) []string {
	kind := s.Kind()
	if kind != ScriptStep && kind != CommandStep && kind != CallStep && kind != AgentStep {
		return nil
	}
	fields := []string{"output", "exit", "ok"}
	if kind == AgentStep {
		fields = append(fields, "answer")
	}
	named := slices.Sorted(maps.Keys(s.Capture))
	if kind == CallStep && functions != nil {
		if fn, ok := functions(s.Call); ok {
			named = append(named, slices.Sorted(maps.Keys(fn.Returns))...)
		}
	}
	if lookup != nil && kind == ScriptStep {
		if sc, ok := lookup(s.Script); ok {
			named = append(named, sc.Outputs...)
		}
	}
	for _, name := range named {
		if !slices.Contains(fields, name) {
			fields = append(fields, name)
		}
	}
	return fields
}
