package app

import (
	"strings"
	"testing"
)

const lanesFlow = `steps:
  - id: builds
    parallel:
      - {name: api, steps: [{id: api_build, run: 'true'}]}
      - {name: web, steps: [{id: web_build, run: 'true'}]}
  - {id: tests, run: 'true'}
`

func TestTheChartDrawsAParallelsLanesSideBySide(t *testing.T) {
	a, p := onChart(t, lanesFlow, stepKey("0/lane0/0"))
	text := screenText(a)
	for _, want := range []string{"⫴ builds", "api", "web", "api_build", "web_build"} {
		if !strings.Contains(text, want) {
			t.Errorf("the chart has no %q:\n%s", want, text)
		}
	}
	pressDrawn(a, letter('l'))
	if p.selected != stepKey("0/lane1/0") {
		t.Errorf("right from the api lane reached %q, want the web lane", p.selected)
	}
	pressDrawn(a, letter('j'))
	if p.selected != stepKey("1") {
		t.Errorf("down past the lane reached %q, want the step after the parallel", p.selected)
	}
}

func TestAmpersandMakesAStepAsyncWithAnID(t *testing.T) {
	a, p := onChart(t, "steps: [{run: 'make'}, {run: 'true'}]\n", stepKey("0"))
	pressDrawn(a, letter('&'))
	step := loadFlowSteps(t, "deploy")[0]
	if !step.Async || step.ID == "" || !strings.Contains(a.notice, "runs async") {
		t.Fatalf("async %v, id %q, notice %q", step.Async, step.ID, a.notice)
	}
	if !strings.Contains(screenText(a), "⇉") {
		t.Errorf("the card does not mark the step async:\n%s", screenText(a))
	}
	p.selected = stepKey("0")
	pressDrawn(a, letter('&'))
	if loadFlowSteps(t, "deploy")[0].Async {
		t.Error("a second & did not make the step run in turn")
	}
}

func TestParallelLanesKeepTheirStepsWhenRenamed(t *testing.T) {
	onChart(t, lanesFlow, stepKey("0"))
	step := loadFlowSteps(t, "deploy")[0]
	lanes := parallelLanes(step.Parallel, []string{"api", "frontend", "docs"})
	if len(lanes) != 3 || lanes[1].Name != "frontend" || len(lanes[1].Steps) != 1 || lanes[1].Steps[0].ID != "web_build" || len(lanes[2].Steps) != 0 {
		t.Errorf("lanes %+v", lanes)
	}
}
