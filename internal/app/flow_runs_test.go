package app

import (
	"image"
	"strings"
	"testing"

	"github.com/AlexandreSJ/noct/internal/layout"
)

func inspectOfBuild(t *testing.T) (*App, *inspectPanel, *launches) {
	t.Helper()
	a := testApp(t)
	a.size = image.Pt(160, 50)
	l := recordLaunches(a)
	saveFlow(t, "build", "steps:\n  - {run: 'true'}\n")
	pressDrawn(a, prefixPress, letter('i'))
	return a, a.currentTab().focusedView().(*inspectPanel), l
}

func startedOutOfSight(t *testing.T) (*App, *inspectPanel, *launches) {
	t.Helper()
	a, p, l := inspectOfBuild(t)
	panes := len(a.currentTab().views)
	pressDrawn(a, letter('r'))
	if len(l.programs) != 1 || len(a.currentTab().views) != panes || a.flowRuns["build"] == nil {
		t.Fatalf("r opened a pane or ran nothing: %d programs, %d panes", len(l.programs), len(a.currentTab().views))
	}
	return a, p, l
}

func TestRRunsAFlowOutOfSightAndTShowsIt(t *testing.T) {
	a, p, l := startedOutOfSight(t)
	if text := screenText(a); !strings.Contains(text, "running · t shows it") {
		t.Errorf("the chart does not tell the run goes on:\n%s", text)
	}
	pressDrawn(a, letter('t'))
	if p.shownRun() == nil || !strings.Contains(screenText(a), "terminal of build") {
		t.Fatalf("t did not show the run:\n%s", screenText(a))
	}
	pressDrawn(a, letter('x'))
	if keys := l.views[0].keys; len(keys) != 1 || keys[0].Text != "x" {
		t.Errorf("the run's terminal got %v, want x", keys)
	}
	pressDrawn(a, escPress)
	if p.shownRun() != nil || p.chart == nil {
		t.Errorf("esc did not go back to the chart")
	}
}

func TestShiftTMirrorsTheRunInAPane(t *testing.T) {
	a, p, l := startedOutOfSight(t)
	run, inspect := a.flowRuns["build"], a.currentTab().focused
	pressDrawn(a, letter('T'))
	m, ok := a.currentTab().focusedView().(*terminalMirror)
	if !ok || m.runView != run.view || a.flowRuns["build"] != run {
		t.Fatalf("T did not mirror the terminal: %T", a.currentTab().focusedView())
	}
	tab := a.currentTab()
	if pane := contentRect(tab.layoutFrame(tab.focused, a.workspaceArea())); run.view.size.Cols != pane.Dx() {
		t.Errorf("the focused mirror left the terminal %d wide, want its pane's %d", run.view.size.Cols, pane.Dx())
	}
	pressDrawn(a, letter('x'))
	if keys := l.views[0].keys; len(keys) != 1 || keys[0].Text != "x" {
		t.Errorf("the mirror sent %v to the run, want x", keys)
	}
	a.focusPane(a.currentTab(), inspect)
	pressDrawn(a, letter('t'))
	if p.shownRun() != run {
		t.Error("t does not show the terminal in the inspect while a pane mirrors it")
	}
}

func TestTOpensTheTerminalBeforeARunAndRRunsInIt(t *testing.T) {
	a, p, l := inspectOfBuild(t)
	pressDrawn(a, letter('t'))
	run := p.shownRun()
	if run == nil || len(l.programs) != 0 || !strings.Contains(screenText(a), "r runs it") {
		t.Fatalf("t did not show an idle terminal: %d programs\n%s", len(l.programs), screenText(a))
	}
	pressDrawn(a, letter('r'))
	if len(l.programs) != 1 || p.shownRun() != run || !run.view.running {
		t.Fatalf("r in the terminal: %d programs, running %v", len(l.programs), run.view.running)
	}
}

func TestRRunsInTheTerminalAPaneMirrors(t *testing.T) {
	a, _, l := inspectOfBuild(t)
	inspect := a.currentTab().focused
	pressDrawn(a, letter('T'))
	mirror := a.currentTab().focused
	run := a.flowRuns["build"]
	if _, ok := a.currentTab().views[mirror].(*terminalMirror); !ok || len(l.programs) != 0 {
		t.Fatalf("T did not mirror an idle terminal: %d programs", len(l.programs))
	}
	a.focusPane(a.currentTab(), inspect)
	panes := len(a.currentTab().views)
	pressDrawn(a, letter('r'))
	if len(l.programs) != 1 || !run.view.running || len(a.currentTab().views) != panes {
		t.Fatalf("r did not run in the mirrored terminal: %d programs, %d panes", len(l.programs), len(a.currentTab().views))
	}
	pressDrawn(a, letter('T'))
	if a.currentTab().focused != mirror || len(a.currentTab().views) != panes {
		t.Errorf("a second T opened another mirror instead of focusing the first")
	}
}

func TestClosingAMirrorLeavesTheRun(t *testing.T) {
	a, _, l := startedOutOfSight(t)
	pressDrawn(a, letter('T'))
	a.closeFocused()
	if run := a.flowRuns["build"]; run == nil || l.views[0].closed {
		t.Error("closing the mirror ended the flow's terminal")
	}
}

func TestAPromptOutOfSightMarksTheRunWaiting(t *testing.T) {
	a, _, _ := startedOutOfSight(t)
	run := a.flowRuns["build"]
	if err := a.attention(attentionArgs{Pane: int(run.id)}); err != nil {
		t.Fatal(err)
	}
	if !run.view.waiting || !strings.Contains(a.notice, "waits for your answer") {
		t.Fatalf("waiting %v, notice %q", run.view.waiting, a.notice)
	}
	text := screenText(a)
	if !strings.Contains(text, "⏸ build") || !strings.Contains(text, "⏸ waits for your answer") {
		t.Errorf("the inspect does not tell the run waits:\n%s", text)
	}
	if err := a.attention(attentionArgs{Pane: int(run.id), Answered: true}); err != nil {
		t.Fatal(err)
	}
	if run.view.waiting {
		t.Error("the answer did not end the wait")
	}
}

func TestFlowRunOfFindsARunByItsID(t *testing.T) {
	a, _, _ := startedOutOfSight(t)
	if a.flowRunOf(a.flowRuns["build"].id) == nil || a.flowRunOf(layout.PaneID(9999)) != nil {
		t.Fatal("flowRunOf does not find the run by its id")
	}
}

func TestShiftSStopsTheRun(t *testing.T) {
	a, _, l := startedOutOfSight(t)
	pressDrawn(a, letter('S'))
	if !l.views[0].closed || !strings.Contains(a.notice, "stopping flow build") {
		t.Errorf("S: closed %v, notice %q", l.views[0].closed, a.notice)
	}
}
