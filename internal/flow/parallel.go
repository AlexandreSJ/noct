package flow

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Parts of a run go on at once: the lanes of a parallel step, the passes of a repeat each with
// parallel, and async steps. Each part runs on a fork of the run, a copy of its values with
// results of its own, so no two goroutines share a map, and writes to the run's terminal after
// its name. When a part ends the run joins it, taking its results and the variables it changed
// or made as if it had run there, in the order the parts are written. A part that stops the flow
// stops the others beside it.

// shared is what all the parts of a run hold together: one question at a time to whoever
// answers, and one report of progress at a time.
type shared struct {
	asking   sync.Mutex
	progress sync.Mutex
}

// asyncPart is an async step on its way.
type asyncPart struct {
	path   string
	part   *running
	cancel context.CancelFunc
	done   chan struct{}
	ran    bool
}

// forkedFrom is what the run had when a part forked from it, to tell what the part changed.
type forkedFrom struct {
	vars, jsonVars, types map[string]string
	steps                 map[string]map[string]string
	secrets               int
}

// laneNameWidth is how much of a repeat's item names its pass in the output.
const laneNameWidth = 16

func (x *running) context() context.Context {
	return cmp.Or(x.ctx, context.Background())
}

// cancelled tells whether the part was told to stop, because a part beside it stopped the flow.
func (x *running) cancelled() bool {
	return x.ctx != nil && x.ctx.Err() != nil
}

// fork copies the run for a part named lane, which stops when ctx ends.
func (x *running) fork(lane string, ctx context.Context) *running {
	r := *x.Runner
	r.Out, r.Stdin = x.screen.writer(lane), nil
	y := *x
	y.Runner, y.lane, y.ctx = &r, lane, ctx
	y.vars, y.jsonVars, y.types, y.steps = maps.Clone(x.vars), maps.Clone(x.jsonVars), maps.Clone(x.types), maps.Clone(x.steps)
	y.from = &forkedFrom{vars: maps.Clone(x.vars), jsonVars: maps.Clone(x.jsonVars), types: maps.Clone(x.types), steps: maps.Clone(x.steps), secrets: len(x.secrets)}
	y.secrets = slices.Clone(x.secrets)
	y.result.Steps, y.result.OK, y.reason = map[string]StepResult{}, true, ""
	y.blocks, y.retried, y.pending = nil, nil, nil
	return &y
}

// join takes back what the part y did, as if it had run here.
func (x *running) join(y *running) {
	maps.Copy(x.result.Steps, y.result.Steps)
	from := y.from
	applyChanges(from.vars, y.vars, x.assign, func(name string) { delete(x.vars, name) })
	applyChanges(from.jsonVars, y.jsonVars, func(name, value string) { x.jsonVars[name] = value }, func(name string) { delete(x.jsonVars, name) })
	applyChanges(from.types, y.types, func(name, value string) { x.types[name] = value }, func(name string) { delete(x.types, name) })
	for _, id := range slices.Sorted(maps.Keys(y.steps)) {
		if before, had := from.steps[id]; !had || !maps.Equal(before, y.steps[id]) {
			x.steps[id] = y.steps[id]
		}
	}
	for id := range from.steps {
		if _, still := y.steps[id]; !still {
			delete(x.steps, id)
		}
	}
	x.secrets = append(x.secrets, y.secrets[from.secrets:]...)
}

// applyChanges tells set what after has new or changed from before, and unset what it lost.
func applyChanges(before, after map[string]string, set func(name, value string), unset func(name string)) {
	for _, name := range slices.Sorted(maps.Keys(after)) {
		if value, had := before[name]; !had || value != after[name] {
			set(name, after[name])
		}
	}
	for name := range before {
		if _, still := after[name]; !still {
			unset(name)
		}
	}
}

// together runs a part for each name at once, at most limit of them at a time (0 is no limit),
// and joins them in order. It returns the first part that stopped the flow, nil when none did.
func (x *running) together(names []string, limit int, run func(i int, part *running) bool) *running {
	ctx, cancel := context.WithCancel(x.context())
	defer cancel()
	parts := make([]*running, len(names))
	turns := make(chan struct{}, cmp.Or(limit, len(names)))
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		stopped *running
	)
	for i, name := range names {
		parts[i] = x.fork(name, ctx)
		wg.Add(1)
		go func() {
			defer wg.Done()
			turns <- struct{}{}
			defer func() { <-turns }()
			if ctx.Err() != nil || parts[i].settle(run(i, parts[i])) {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if stopped == nil && !parts[i].cancelled() {
				stopped = parts[i]
				cancel()
			}
		}()
	}
	wg.Wait()
	for _, part := range parts {
		x.join(part)
	}
	return stopped
}

// stopFor stops the run at the step at path for the part that stopped.
func (x *running) stopFor(path string, part *running) bool {
	return x.stop(path, part.lane+": "+part.reason, max(part.result.Exit, 1))
}

// runParallel runs the step's lanes at once and waits for them all; one that stops the flow
// stops the others.
func (x *running) runParallel(s Step, path string) bool {
	names := make([]string, len(s.Parallel))
	for i, l := range s.Parallel {
		names[i] = l.LaneName(i)
	}
	x.header("⫴", s.Label(), strings.Join(names, " · "))
	start := time.Now()
	x.openBlock()
	defer x.closeBlock(s.Export)
	stopped := x.together(names, 0, func(i int, part *running) bool {
		return part.runSteps(s.Parallel[i].Steps, path, LaneBranch(i))
	})
	if stopped != nil {
		return x.stopFor(path, stopped)
	}
	x.result.Steps[path] = StepResult{Status: StatusOK, Duration: time.Since(start), Message: fmt.Sprintf("%d lanes", len(names))}
	return true
}

// runPassesAtOnce runs a repeat each's passes at once, Parallel of them at a time, each with its
// item in the repeat's variable.
func (x *running) runPassesAtOnce(s Step, path string, items []string, start time.Time) bool {
	r := s.Repeat
	x.forget(s.Steps)
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = passName(item, i)
	}
	stopped := x.together(names, r.Parallel, func(i int, part *running) bool {
		part.assign(r.EachVar(), items[i])
		part.header("↻", fmt.Sprintf("%s %d of %d", s.Label(), i+1, len(items)), r.EachVar()+" = "+items[i])
		return part.runSteps(s.Steps, path, "steps")
	})
	if stopped != nil {
		return x.stopFor(path, stopped)
	}
	x.result.Steps[path] = StepResult{Status: StatusOK, Duration: time.Since(start), Message: fmt.Sprintf("%d passes, %d at a time", len(items), min(r.Parallel, len(items)))}
	return true
}

// passName names a pass in the output by the first line of its item, cut short.
func passName(item string, index int) string {
	line, _, _ := strings.Cut(strings.TrimSpace(item), "\n")
	if line == "" {
		return fmt.Sprintf("pass %d", index+1)
	}
	if utf8.RuneCountInString(line) > laneNameWidth {
		line = string([]rune(line)[:laneNameWidth-1]) + "…"
	}
	return line
}

// startAsync starts the step as a part and goes on. The same step still on its way from a pass
// before is waited for first.
func (x *running) startAsync(s Step, path string) bool {
	if _, going := x.pending[s.ID]; going && !x.awaitPart(s.ID, path) {
		return false
	}
	ctx, cancel := context.WithCancel(x.context())
	a := &asyncPart{path: path, part: x.fork(s.ID, ctx), cancel: cancel, done: make(chan struct{})}
	s.Async = false
	go func() {
		defer close(a.done)
		a.ran = a.part.runKind(s, path)
	}()
	if x.pending == nil {
		x.pending = map[string]*asyncPart{}
	}
	x.pending[s.ID] = a
	return true
}

// awaitPart waits for the async step id and joins it; a failure stops the run at the step at
// path.
func (x *running) awaitPart(id, path string) bool {
	a := x.pending[id]
	delete(x.pending, id)
	select {
	case <-a.done:
	case <-x.context().Done():
		a.cancel()
		<-a.done
	}
	a.cancel()
	x.join(a.part)
	if !a.ran {
		return x.stopFor(path, a.part)
	}
	return true
}

// runAwait waits for the async steps it names; one that already ended, or never started, is
// not waited for.
func (x *running) runAwait(s Step, path string) bool {
	x.header("⇇", s.Label(), "for "+strings.Join(s.Await, ", "))
	start := time.Now()
	for _, id := range s.Await {
		if _, going := x.pending[id]; going && !x.awaitPart(id, path) {
			return false
		}
	}
	x.result.Steps[path] = StepResult{Status: StatusOK, Duration: time.Since(start)}
	return true
}

// settle waits for the async steps still on their way when the steps end, ran telling whether
// they ran to the end: then each is joined, else stopped. It tells whether the run goes on.
func (x *running) settle(ran bool) bool {
	for _, id := range slices.Sorted(maps.Keys(x.pending)) {
		a := x.pending[id]
		if ran {
			ran = x.awaitPart(id, a.path)
			continue
		}
		delete(x.pending, id)
		a.cancel()
		<-a.done
		maps.Copy(x.result.Steps, a.part.result.Steps)
	}
	return ran
}
