package app

import (
	"image"
	"strings"
	"testing"

	"github.com/AlexandreSJ/noct/internal/layout"
)

func startedOutOfSight(t *testing.T) (*App, *inspectPanel, *launches) {
	t.Helper()
	a := testApp(t)
	a.size = image.Pt(160, 50)
	l := recordLaunches(a)
	saveFlow(t, "build", "steps:\n  - {run: 'true'}\n")
	pressDrawn(a, prefixPress, letter('i'))
	p := a.currentTab().focusedView().(*inspectPanel)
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
	if p.shownRun() == nil || !strings.Contains(screenText(a), "run of build") {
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
	id := a.flowRuns["build"].id
	pressDrawn(a, letter('T'))
	if _, ok := a.currentTab().views[id].(*runView); !ok || a.flowRuns["build"] != nil {
		t.Fatalf("T did not place the run as pane %d: %v", id, a.currentTab().views)
	}
}

func TestAPromptOutOfSightMarksTheRunWaiting(t *testing.T) {
	a, _, _ := startedOutOfSight(t)
	run := a.flowRuns["build"]
	if err := a.showPane(paneArgs{Pane: int(run.id)}); err != nil {
		t.Fatal(err)
	}
	if !run.waiting || !strings.Contains(a.notice, "waits for your answer") {
		t.Fatalf("waiting %v, notice %q", run.waiting, a.notice)
	}
	if text := screenText(a); !strings.Contains(text, "⏸ build") {
		t.Errorf("the list does not mark the run waiting:\n%s", text)
	}
	pressDrawn(a, letter('t'), enterPress)
	if run.waiting {
		t.Error("an answer did not end the wait")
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
