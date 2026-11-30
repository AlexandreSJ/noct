package app

import (
	"image"
	"image/color"
	"testing"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
)

const branchesFlow = `steps:
  - {id: a, run: 'true'}
  - id: check
    if: 'true'
    then: [{id: y1, run: 'true'}, {id: y2, run: 'true'}]
    else: [{id: n1, run: 'true'}]
  - {id: z, run: 'true'}
`

func onChart(t *testing.T, yaml, selected string) (*App, *inspectPanel) {
	t.Helper()
	a, p, _ := inspectOn(t, yaml)
	pressDrawn(a, enterPress)
	p.selected = selected
	drawnApp(a)
	return a, p
}

func TestDownGoesThroughABranchThenPastTheIf(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("1"))
	want := []string{headKey(chartSlot{"1", "then"}), stepKey("1/then/0"), stepKey("1/then/1"), stepKey("2"), endKey}
	for _, key := range want {
		pressDrawn(a, letter('j'))
		if p.selected != key {
			t.Fatalf("down reached %q, want %q", p.selected, key)
		}
	}
	for _, key := range []string{stepKey("2"), stepKey("1/then/1")} {
		pressDrawn(a, letter('k'))
		if p.selected != key {
			t.Fatalf("up reached %q, want %q", p.selected, key)
		}
	}
}

func TestDownFromTheElseLeavesTheIf(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("1/else/0"))
	pressDrawn(a, letter('j'))
	if p.selected != stepKey("2") {
		t.Errorf("down from the else reached %q", p.selected)
	}
	pressDrawn(a, letter('k'), letter('k'), letter('k'), letter('k'))
	if p.selected != stepKey("1") {
		t.Errorf("up the then reached %q, want the if", p.selected)
	}
}

func TestSidesSwitchBranchesAndStayOnTheFlowsLine(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("1/then/0"))
	pressDrawn(a, letter('l'))
	if p.selected != stepKey("1/else/0") {
		t.Fatalf("right from yes reached %q, want no's step", p.selected)
	}
	pressDrawn(a, letter('h'))
	if p.selected != stepKey("1/then/0") {
		t.Fatalf("left reached %q", p.selected)
	}
	for _, key := range []string{stepKey("1"), stepKey("2")} {
		p.selected = key
		pressDrawn(a, letter('l'), letter('h'))
		if p.selected != key {
			t.Errorf("the sides moved %q of the flow's line to %q", key, p.selected)
		}
	}
}

const switchFlow = `steps:
  - id: env
    switch: target
    cases:
      - {is: dev, steps: [{id: d, run: 'true'}]}
      - {is: prod, steps: [{id: p, run: 'true'}]}
    else: [{id: e, run: 'true'}]
`

func TestSidesGoRoundASwitchsCases(t *testing.T) {
	a, p := onChart(t, switchFlow, stepKey("0/case0/0"))
	pressDrawn(a, letter('h'))
	if p.selected != stepKey("0/else/0") {
		t.Fatalf("left from the first case reached %q, want the else on the far right", p.selected)
	}
	pressDrawn(a, letter('l'))
	if p.selected != stepKey("0/case0/0") {
		t.Errorf("right from the else reached %q, want the first case", p.selected)
	}
}

func TestMovingSidewaysGoesRoundTheBranches(t *testing.T) {
	a, _ := onChart(t, branchesFlow, stepKey("1/else/0"))
	pressDrawn(a, letter('L'))
	if check := loadFlowSteps(t, "deploy")[1]; len(check.Else) != 0 || len(check.Then) != 3 || check.Then[0].ID != "n1" {
		t.Errorf("L on the no: then %v, else %v", check.Then, check.Else)
	}
}

func TestMovingAStepSidewaysTakesItToTheOtherBranch(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("1/then/1"))
	pressDrawn(a, letter('m'), letter('l'))
	check := loadFlowSteps(t, "deploy")[1]
	if len(check.Then) != 1 || len(check.Else) != 2 || check.Else[1].ID != "y2" {
		t.Fatalf("then %v, else %v", check.Then, check.Else)
	}
	if p.selected != stepKey("1/else/1") || !p.moving {
		t.Errorf("selected %q, moving %v", p.selected, p.moving)
	}
}

func TestShiftSidesMoveAStepToTheOtherBranch(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("1/then/0"))
	pressDrawn(a, letter('L'))
	if check := loadFlowSteps(t, "deploy")[1]; len(check.Then) != 1 || len(check.Else) != 2 || check.Else[0].ID != "y1" {
		t.Fatalf("L: then %v, else %v", check.Then, check.Else)
	}
	pressDrawn(a, letter('H'))
	if check := loadFlowSteps(t, "deploy")[1]; len(check.Then) != 2 || check.Then[0].ID != "y1" || p.selected != stepKey("1/then/0") {
		t.Errorf("H: then %v, selected %q", check.Then, p.selected)
	}
	pressDrawn(a, letter('J'), letter('J'))
	if steps := loadFlowSteps(t, "deploy"); len(steps) != 4 || steps[2].ID != "y1" {
		t.Errorf("J twice left the yes for the step after the if: %v", steps)
	}
}

func TestAOnTheEndAddsTheLastStep(t *testing.T) {
	a, p := onChart(t, branchesFlow, endKey)
	pressDrawn(a, letter('a'))
	if _, picking := p.editor.(*stepPicker); !picking {
		t.Fatalf("a on the end opened %T", p.editor)
	}
}

func TestCCentersTheChartOnTheStep(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("2"))
	pressDrawn(a, letter('c'))
	block, _ := p.selectedBlock()
	middle := block.rect.Min.Add(block.rect.Max).Div(2).Sub(p.pan)
	if want := p.chartArea.Size().Div(2); abs(middle.X-want.X) > 1 || abs(middle.Y-want.Y) > 1 {
		t.Errorf("the step's middle is at %v of the chart's area, want %v", middle, want)
	}
}

func TestTheListsFocusTakesTheAccentOffTheSelection(t *testing.T) {
	a, p := onChart(t, branchesFlow, stepKey("0"))
	accent := uv.Style{Fg: color.RGBA{R: 0xd0, G: 0x80, B: 0x20, A: 0xff}}
	a.palette.focusedFrame = accent
	corner := func() uv.Style {
		drawnApp(a)
		block, _ := p.selectedBlock()
		return p.chart.canvas.CellAt(block.rect.Min.X, block.rect.Min.Y).Style
	}
	if corner().Fg != accent.Fg {
		t.Fatal("the selection has no accent with the chart focused")
	}
	pressDrawn(a, escPress)
	if p.focusChart || corner().Fg == accent.Fg {
		t.Error("the selection keeps the accent while the list has the focus")
	}
}

func TestDAndSFoldWithTheListFocused(t *testing.T) {
	a, p, _ := inspectOn(t, branchesFlow)
	scope := p.showScope
	pressDrawn(a, letter('d'), letter('s'))
	if p.focusChart || !p.hideDetails || p.showScope == scope {
		t.Errorf("chart focused %v, details hidden %v, scope %v", p.focusChart, p.hideDetails, p.showScope)
	}
}

func TestClickingAFlowKeepsTheListOpen(t *testing.T) {
	a, p, at := inspectOn(t, branchesFlow)
	row := p.list.Min.Add(at).Add(image.Pt(3, 1))
	a.handleMouse(uv.MouseClickEvent{X: row.X, Y: row.Y, Button: uv.MouseLeft})
	a.handleMouse(uv.MouseReleaseEvent{X: row.X, Y: row.Y, Button: uv.MouseLeft})
	if p.listHidden {
		t.Error("a click on a flow folded the list")
	}
}
