package app

import (
	"image"
	"slices"
	"time"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/flow"
	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/pty"
	"github.com/AlexandreSJ/noct/internal/script"
)

// A flow runs as a program does: one run at a time, in the flow's own terminal. The terminal
// exists before a run, once t shows it in place of the chart or T mirrors it in a pane, and r
// runs the flow there, out of sight while nothing shows it. The list marks it while it runs and
// while it waits for an answer. The workspace keeps it, so it outlives the inspect and a detach.

// flowRun is a flow's terminal. id is its own, as a pane's, which its program knows as NOCT_PANE,
// for the steps that open panes and the prompts that call for attention to find it.
type flowRun struct {
	id   layout.PaneID
	flow string
	view *runView
}

// spinnerFrames turn in the list beside a flow that runs; a frame each spinnerStep.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const spinnerStep = flowingStep

func spinnerAt(at time.Time) string {
	return spinnerFrames[int(at.UnixMilli()/spinnerStep.Milliseconds())%len(spinnerFrames)]
}

// flowTerminal is the flow's terminal, idle when the flow had none.
func (a *App) flowTerminal(name string) *flowRun {
	if run, ok := a.flowRuns[name]; ok {
		return run
	}
	run := &flowRun{id: a.newPaneID(), flow: name}
	run.view = newIdleRunView("flow "+name, &a.palette, a.flowRunSize(), a.workDir)
	run.view.close = func() {
		a.dropFlowRun(run)
		for _, id := range a.mirrorsOf(run) {
			a.detachView(id)
		}
	}
	run.view.rerun = func() { a.runFlowNamed(name) }
	a.flowRuns[name] = run
	return run
}

// startFlowRun runs p in the flow's terminal, after asking to stop a run still going there.
func (a *App) startFlowRun(name string, record script.Run, p program) {
	run := a.flowTerminal(name)
	if !run.view.running {
		a.launchFlowRun(run, record, p)
		return
	}
	a.askToConfirm("flow "+name+" still runs: stop it and run it again?", func() {
		a.launchFlowRun(run, record, p)
	})
}

func (a *App) launchFlowRun(run *flowRun, record script.Run, p program) {
	if err := run.view.launch(a.trackedStarter(record, p, run.id, func(string) {})); err != nil {
		a.statusMessage = err.Error()
		return
	}
	if !a.flowRunShown(run) {
		a.notice = "flow " + run.flow + " runs: t in the inspect shows it"
	}
}

// flowRunSize is a terminal's size before the inspect or a pane shows it: the workspace's.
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

// dropFlowRun forgets the terminal, once closed; a newer one of the flow stays.
func (a *App) dropFlowRun(run *flowRun) {
	if a.flowRuns[run.flow] == run {
		delete(a.flowRuns, run.flow)
	}
}

// stopFlowRun stops the flow's run, as ctrl+c in its terminal would end it.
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

// flowRunWaits tells the user the flow waits for an answer, unless its terminal shows: a pane
// mirroring it comes to the screen, or else noct tells.
func (a *App) flowRunWaits(run *flowRun) {
	if a.flowRunShown(run) {
		return
	}
	if ids := a.mirrorsOf(run); len(ids) > 0 && a.bringPane(ids[0]) {
		a.notice = "flow " + run.flow + " waits for your answer"
		return
	}
	text := "flow " + run.flow + " waits for your answer: t in the inspect shows it"
	a.notice = text
	a.notify(text)
}

// flowRunShown tells whether the terminal is on screen: in a pane mirroring it, or in an inspect
// that shows it in place of the chart.
func (a *App) flowRunShown(run *flowRun) bool {
	if slices.ContainsFunc(a.mirrorsOf(run), a.inSight) {
		return true
	}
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

// closeFlowRuns ends every flow's terminal, as noct quits.
func (a *App) closeFlowRuns() {
	for name, run := range a.flowRuns {
		delete(a.flowRuns, name)
		run.view.Close()
	}
}

func (a *App) flowRunning() bool {
	for _, run := range a.flowRuns {
		if run.view.running && !run.view.waiting {
			return true
		}
	}
	return false
}

// runStateText tells, above the chart, how the flow's terminal goes.
func runStateText(run *flowRun) string {
	v := run.view
	switch {
	case v.waiting:
		return "⏸ waits for your answer · t"
	case v.running:
		return spinnerAt(time.Now()) + " running · t shows it"
	case v.idle():
		return "terminal open · r runs it"
	case v.exitCode == 0:
		return "✓ ran · t shows it"
	}
	return "✗ failed · t shows it"
}

// shownRun is the terminal shown in place of the chart, nil while the chart shows.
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

// showTerminal shows the flow's terminal in place of the chart.
func (p *inspectPanel) showTerminal(f flow.Flow) {
	p.app.flowTerminal(f.Name)
	p.showRun, p.focusChart = true, true
}

// runKey gives the terminal every key but esc, which goes back to the chart.
func (p *inspectPanel) runKey(run *flowRun, key uv.KeyPressEvent) {
	if key.String() == "esc" {
		p.showRun = false
		return
	}
	run.view.SendKey(key)
}

// drawRun draws the terminal where the chart goes, at that size.
func (p *inspectPanel) drawRun(screen uv.Screen, area image.Rectangle, f flow.Flow, run *flowRun) {
	line, title := p.frameStyles(true)
	drawRule(screen, area.Min.X, area.Max.X, area.Min.Y, "terminal of "+f.Name, "", line, title)
	inner := image.Rect(area.Min.X, area.Min.Y+1, area.Max.X, area.Max.Y)
	p.app.fitWhereFocused(run, p, inner)
	run.view.Draw(screen, inner)
	p.runArea = inner
}
