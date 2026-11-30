package app

import (
	"image"
	"strings"
	"testing"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
)

func inspectOn(t *testing.T, yaml string) (*App, *inspectPanel, image.Point) {
	t.Helper()
	a := testApp(t)
	a.size = image.Pt(140, 40)
	saveFlow(t, "deploy", yaml)
	pressDrawn(a, prefixPress, letter('i'))
	tab := a.currentTab()
	p := tab.focusedView().(*inspectPanel)
	return a, p, contentRect(tab.layoutFrame(tab.focused, a.workspaceArea())).Min
}

func TestEnterOnAFlowOpensItAndFoldsTheList(t *testing.T) {
	a, p, _ := inspectOn(t, "steps: [{run: 'true'}]\n")
	pressDrawn(a, enterPress)
	if !p.listHidden || !p.focusChart {
		t.Fatalf("enter: list hidden %v, chart focused %v", p.listHidden, p.focusChart)
	}
	if text := screenText(a); !strings.Contains(text, "[ tab ]") || !strings.Contains(text, "[ s ]") {
		t.Errorf("the folded keys are missing:\n%s", text)
	}
}

func TestClickingTheListsNameFocusesIt(t *testing.T) {
	a, p, at := inspectOn(t, "steps: [{run: 'true'}]\n")
	p.focusChart = true
	drawnApp(a)
	name := p.folds["list-title"].Min.Add(at)
	a.handleMouse(uv.MouseClickEvent{X: name.X, Y: name.Y, Button: uv.MouseLeft})
	if p.focusChart {
		t.Error("a click on flows did not focus the list")
	}
}

func TestDraggingTheListsEdgeWidensIt(t *testing.T) {
	a, p, at := inspectOn(t, "steps: [{run: 'true'}]\n")
	edge := p.edges["list"].Min.Add(at)
	a.handleMouse(uv.MouseClickEvent{X: edge.X, Y: edge.Y + 3, Button: uv.MouseLeft})
	a.handleMouse(uv.MouseMotionEvent{X: edge.X + 10, Y: edge.Y + 3, Button: uv.MouseLeft})
	a.handleMouse(uv.MouseReleaseEvent{X: edge.X + 10, Y: edge.Y + 3, Button: uv.MouseLeft})
	drawnApp(a)
	if p.listWidth != flowsListWidth+10 || p.list.Dx() != flowsListWidth+10 {
		t.Errorf("list width %d, drawn %d; want %d", p.listWidth, p.list.Dx(), flowsListWidth+10)
	}
}

func TestVEditsTheFlowsVariables(t *testing.T) {
	a, p, _ := inspectOn(t, "variables: {env: {default: dev}}\nsteps: [{run: 'true'}]\n")
	pressDrawn(a, letter('v'))
	if _, ok := p.editor.(*paramsTable); !ok {
		t.Errorf("v opened %T, want the variables' table", p.editor)
	}
}

func TestShiftCCopiesTheChart(t *testing.T) {
	a, p, _ := inspectOn(t, "steps: [{id: build, run: make}]\n")
	pressDrawn(a, enterPress, letter('C'))
	if !strings.Contains(a.notice, "on the clipboard") || !strings.Contains(p.chart.text(), "build") {
		t.Errorf("notice %q, chart:\n%s", a.notice, p.chart.text())
	}
}
