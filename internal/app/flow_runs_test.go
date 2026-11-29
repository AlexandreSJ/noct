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

func TestShiftTTakesTheRunOutToAPaneUnderItsID(t *testing.T) {
	a, _, _ := startedOutOfSight(t)
	run := a.flowRuns["build"]
	pressDrawn(a, letter('T'))
	if v, ok := a.currentTab().views[run.id].(*runView); !ok || v != run.view || a.flowRuns["build"] != run {
		t.Fatalf("T did not place the terminal as pane %d: %v", run.id, a.currentTab().views)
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

func TestRRunsInTheTerminalAlreadyInAPane(t *testing.T) {
	a, p, l := inspectOfBuild(t)
	inspect := a.currentTab().focused
	pressDrawn(a, letter('T'))
	run := a.flowRuns["build"]
	if _, ok := a.currentTab().views[run.id]; !ok || len(l.programs) != 0 {
		t.Fatalf("T did not put an idle terminal in a pane: %d programs", len(l.programs))
	}
	a.focusPane(a.currentTab(), inspect)
	panes := len(a.currentTab().views)
	pressDrawn(a, letter('r'))
	if len(l.programs) != 1 || !run.view.running || len(a.currentTab().views) != panes {
		t.Fatalf("r did not run in the pane: %d programs, %d panes", len(l.programs), len(a.currentTab().views))
	}
	pressDrawn(a, letter('t'))
	if a.currentTab().focused != run.id || p.shownRun() != nil {
		t.Errorf("t did not focus the terminal's pane")
	}
}

func TestClosingTheTerminalsPaneForgetsIt(t *testing.T) {
	a, _, _ := inspectOfBuild(t)
	pressDrawn(a, letter('T'))
	a.closeFocused()
	if a.flowRuns["build"] != nil {
		t.Error("the closed terminal is still the flow's")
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
