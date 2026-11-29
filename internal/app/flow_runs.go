package app

import (
	"image"
	"time"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/flow"
	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/pty"
	"github.com/AlexandreSJ/noct/internal/script"
)

// A flow's run goes on out of sight, without a pane: the inspect shows its terminal in place of
// the chart (t), the list marks it while it runs and while it waits for an answer, and O takes it
// out to a pane. The workspace keeps it, so it outlives the inspect and a detach.

// flowRun is a run out of sight. id is its own, as a pane's, which its program knows as NOCT_PANE
// and keeps when it goes out to a pane.
type flowRun struct {
	id   layout.PaneID
	flow string
	view *runView
	// waiting is a prompt, an on_fail: ask or a debug step waiting for the user.
	waiting bool
}

// spinnerFrames turn in the list beside a flow that runs; a frame each spinnerStep.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const spinnerStep = flowingStep

func spinnerAt(at time.Time) string {
	return spinnerFrames[int(at.UnixMilli()/spinnerStep.Milliseconds())%len(spinnerFrames)]
}

// startFlowRun runs p out of sight as the flow's run. A run of the flow still going goes out to
// a pane first, after asking, so neither is lost.
func (a *App) startFlowRun(name, title string, record script.Run, p program) {
	if old, ok := a.flowRuns[name]; ok && old.view.running {
		a.askToConfirm("flow "+name+" still runs: run it again? the run before goes to a pane", func() {
			a.flowRunToPane(name)
			a.startFlowRun(name, title, record, p)
		})
		return
	}
	a.closeFlowRun(name)
	run := &flowRun{id: a.newPaneID(), flow: name}
	v, err := a.trackedRunView(title, record, p, run.id, a.flowRunSize(), func() { a.dropFlowRun(run) }, func(string) {})
	if err != nil {
		a.statusMessage = err.Error()
		return
	}
	run.view = v
	a.flowRuns[name] = run
	a.notice = "flow " + name + " runs: t in the inspect shows it"
}

// flowRunSize is a run's size before the inspect shows it: the workspace's.
func (a *App) flowRunSize() pty.Size {
	return contentSize(a.workspaceArea())
}

func (a *App) flowRunOf(id layout.PaneID) *flowRun {
	for _, run := range a.flowRuns {
		if run.id == id {
			return run
		}
	}
	return nil
}

// dropFlowRun forgets the run, once closed; a newer run of the flow stays.
func (a *App) dropFlowRun(run *flowRun) {
	if a.flowRuns[run.flow] == run {
		delete(a.flowRuns, run.flow)
	}
}

// closeFlowRun ends the flow's run out of sight and forgets it.
func (a *App) closeFlowRun(name string) {
	if run, ok := a.flowRuns[name]; ok {
		delete(a.flowRuns, name)
		run.view.Close()
	}
}

// flowRunInPane shows the flow's run in a pane: the run out of sight, or a new one.
func (a *App) flowRunInPane(f flow.Flow) {
	if _, ok := a.flowRuns[f.Name]; ok {
		a.flowRunToPane(f.Name)
		return
	}
	a.runFlowAt(f, true)
}

// stopFlowRun stops the flow's run out of sight, as ctrl+c in its terminal would end it.
func (a *App) stopFlowRun(name string) {
	run, ok := a.flowRuns[name]
	if !ok || !run.view.running {
		a.notice = "flow " + name + " has no run going"
		return
	}
	if target, ok := run.view.terminal.(stoppable); ok {
		target.Stop(flow.StopGrace)
	} else {
		run.view.terminal.Close()
	}
	a.notice = "stopping flow " + name
}

// flowRunToPane takes the flow's run out to a pane beside the focused one, under its own id, so
// the steps that open panes and the prompts that call for attention still find it.
func (a *App) flowRunToPane(name string) {
	run, ok := a.flowRuns[name]
	if !ok {
		a.notice = "flow " + name + " has no run out of sight: r runs it"
		return
	}
	delete(a.flowRuns, name)
	run.view.close = func() { a.detachView(run.id) }
	a.openPanelAs(run.id, func(layout.PaneID, image.Rectangle) (view, error) { return run.view, nil })
}

// flowRunWaits marks the run as waiting for an answer, and tells the user unless it shows.
func (a *App) flowRunWaits(run *flowRun) {
	run.waiting = true
	text := "flow " + run.flow + " waits for your answer: t in the inspect shows it"
	if a.flowRunShown(run) {
		return
	}
	a.notice = text
	a.notify(text)
}

// flowRunShown tells whether an inspect on screen shows the run's terminal.
func (a *App) flowRunShown(run *flowRun) bool {
	t := a.currentTab()
	if t == nil || a.client == nil {
		return false
	}
	for _, v := range t.views {
		if p, ok := v.(*inspectPanel); ok && p.shownRun() == run {
			return true
		}
	}
	return false
}

// closeFlowRuns ends every run out of sight, as noct quits.
func (a *App) closeFlowRuns() {
	for name := range a.flowRuns {
		a.closeFlowRun(name)
	}
}

// runStateText tells, above the chart, how the run out of sight goes.
func runStateText(run *flowRun) string {
	switch {
	case run.waiting:
		return "⏸ waits for you · t"
	case run.view.running:
		return spinnerAt(time.Now()) + " running · t shows it"
	case run.view.exitCode == 0:
		return "✓ ran · t shows it"
	}
	return "✗ failed · t shows it"
}

// shownRun is the run whose terminal shows in place of the chart, nil while the chart shows.
func (p *inspectPanel) shownRun() *flowRun {
	if !p.showRun || p.editor != nil {
		return nil
	}
	f, _, ok := p.current()
	if !ok {
		return nil
	}
	return p.app.flowRuns[f.Name]
}

func (p *inspectPanel) toggleRun(f flow.Flow) {
	if p.app.flowRuns[f.Name] == nil {
		p.app.notice = "flow " + f.Name + " has no run out of sight: r runs it"
		return
	}
	p.showRun, p.focusChart = true, true
}

// runKey gives the run every key but esc, which goes back to the chart.
func (p *inspectPanel) runKey(run *flowRun, key uv.KeyPressEvent) {
	if key.String() == "esc" {
		p.showRun = false
		return
	}
	run.waiting = false
	run.view.SendKey(key)
}

// drawRun draws the run's terminal where the chart goes, at that size.
func (p *inspectPanel) drawRun(screen uv.Screen, area image.Rectangle, f flow.Flow, run *flowRun) {
	line, title := p.frameStyles(true)
	drawRule(screen, area.Min.X, area.Max.X, area.Min.Y, "run of "+f.Name, "", line, title)
	inner := image.Rect(area.Min.X, area.Min.Y+1, area.Max.X, area.Max.Y)
	if size := (pty.Size{Cols: inner.Dx(), Rows: inner.Dy()}); size != run.view.size {
		run.view.Resize(size)
	}
	run.view.Draw(screen, inner)
	p.runArea = inner
	if run.view.running {
		p.app.keepFlowing()
	}
}

func (a *App) flowRunning() bool {
	for _, run := range a.flowRuns {
		if run.view.running {
			return true
		}
	}
	return false
}
