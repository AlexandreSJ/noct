package app

import (
	"image"
	"strings"
	"testing"

	"github.com/AlexandreSJ/noct/internal/flow"
)

// A switch is added with its cases in two prompts, drawn with a branch for each case and the
// else, and the head of a case adds a step into it.
func TestASwitchIsAddedAndDrawnWithABranchPerCase(t *testing.T) {
	a := testApp(t)
	a.size = image.Pt(160, 60)
	saveFlow(t, "sort", "steps:\n  - {id: ask, run: 'echo bug'}\n")
	pressDrawn(a, prefixPress, letter('i'), tabPress)
	p := a.currentTab().focusedView().(*inspectPanel)
	p.selected = stepKey("0")
	addStep(a, "switch")
	setCell(a, "output")
	pressDrawn(a, letter('j'))
	addItems(a, "flaky", "bug|regression")
	pressDrawn(a, ctrlS)
	if a.statusMessage != "" {
		t.Fatalf("status: %s", a.statusMessage)
	}
	steps := loadFlowSteps(t, "sort")
	if len(steps) != 2 || steps[1].Switch != "output" || len(steps[1].Cases) != 2 || strings.Join(steps[1].Cases[1].Is, " ") != "bug regression" {
		t.Fatalf("steps = %+v", steps)
	}
	text := chartText(p.chart)
	for _, want := range []string{"◈ switch", "flaky", "bug|regression", "else"} {
		if !strings.Contains(text, want) {
			t.Errorf("chart lacks %q:\n%s", want, text)
		}
	}
	if _, ok := p.chart.block(headKey(chartSlot{parent: "1", branch: flow.CaseBranch(1)})); !ok {
		t.Fatalf("no head for the second case:\n%s", text)
	}
	p.selected = headKey(chartSlot{parent: "1", branch: flow.CaseBranch(1)})
	addCommand(a, "echo fix")
	f, _ := flow.Find(a.flows, "sort")
	if s, ok := f.Step("1/case1/0"); !ok || s.Run != "echo fix" {
		t.Fatalf("the step added at the case's head = %+v, %v", s, ok)
	}
}

func TestAForEachIsAddedAndTitledByItsLines(t *testing.T) {
	a := testApp(t)
	a.size = image.Pt(160, 60)
	saveFlow(t, "hosts", "steps:\n  - {id: list, run: 'printf \"a\\nb\\n\"'}\n")
	pressDrawn(a, prefixPress, letter('i'), tabPress)
	p := a.currentTab().focusedView().(*inspectPanel)
	p.selected = stepKey("0")
	addStep(a, "for each line")
	setCell(a, "list.output")
	pressDrawn(a, letter('j'))
	setCell(a, "host")
	pressDrawn(a, ctrlS)
	steps := loadFlowSteps(t, "hosts")
	if len(steps) != 2 || steps[1].Repeat == nil || steps[1].Repeat.Each != "list.output" || steps[1].Repeat.As != "host" {
		t.Fatalf("steps = %+v", steps)
	}
	if text := chartText(p.chart); !strings.Contains(text, "↻ for each host in list.output") {
		t.Errorf("chart lacks the for each title:\n%s", text)
	}
}

func TestTheStepFormSetsARetry(t *testing.T) {
	a := testApp(t)
	a.size = image.Pt(160, 60)
	saveFlow(t, "flaky", "steps:\n  - {id: test, run: 'true'}\n  - {wait: 1s}\n")
	pressDrawn(a, prefixPress, letter('i'), tabPress)
	p := a.currentTab().focusedView().(*inspectPanel)
	p.selected = stepKey("0")
	pressDrawn(a, letter('e'), letter('j'))
	setCell(a, "2")
	pressDrawn(a, letter('j'))
	setCell(a, "5s")
	pressDrawn(a, ctrlS)
	steps := loadFlowSteps(t, "flaky")
	if r := steps[0].Retry; r == nil || r.Max != 2 || r.Every != "5s" {
		t.Fatalf("retry = %+v", r)
	}
	if text := chartText(p.chart); !strings.Contains(text, "retry 2× every 5s") {
		t.Errorf("the card lacks the retry:\n%s", text)
	}
	pressDrawn(a, letter('e'), letter('j'))
	setCell(a, "")
	pressDrawn(a, ctrlS)
	if steps := loadFlowSteps(t, "flaky"); steps[0].Retry != nil {
		t.Errorf("an empty answer takes the retry away: %+v", steps[0].Retry)
	}
}

func TestBAddsABreakpoint(t *testing.T) {
	a := testApp(t)
	a.size = image.Pt(160, 60)
	saveFlow(t, "slow", "steps:\n  - {id: build, run: 'true'}\n")
	pressDrawn(a, prefixPress, letter('i'), tabPress)
	p := a.currentTab().focusedView().(*inspectPanel)
	p.selected = stepKey("0")
	pressDrawn(a, letter('b'))
	if steps := loadFlowSteps(t, "slow"); !steps[0].Debug {
		t.Fatalf("b did not mark the step: %+v", steps[0])
	}
	if text := chartText(p.chart); !strings.Contains(text, "◆") {
		t.Errorf("the card lacks the debug mark:\n%s", text)
	}
	pressDrawn(a, letter('b'))
	if steps := loadFlowSteps(t, "slow"); steps[0].Debug {
		t.Errorf("a second b did not take the mark away")
	}
}
