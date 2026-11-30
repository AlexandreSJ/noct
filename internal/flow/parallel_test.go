package flow

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParallelRunsItsLanesAtOnce(t *testing.T) {
	r, out := testRunner(t, nil)
	f := parse(t, `
variables: {seen: "none"}
steps:
  - id: both
    parallel:
      - name: api
        steps: [{run: 'sleep 0.3; echo api up', capture: {api_state: 'api (\w+)'}}]
      - name: web
        steps: [{run: 'sleep 0.3; echo web up'}, {set: {seen: web}}]
    export: {api_state: ""}
  - run: 'echo $seen $api_state'
`)
	start := time.Now()
	result := r.Run(f, nil)
	if took := time.Since(start); took > 550*time.Millisecond {
		t.Errorf("the lanes took %s: they ran one after the other", took)
	}
	text := out.String()
	if !result.OK || !strings.Contains(text, "[web]\x1b[0m web up\n") || !strings.Contains(text, "[api]\x1b[0m api up\n") {
		t.Fatalf("ok %v, the lanes' lines are not after their names:\n%s", result.OK, text)
	}
	if result.Steps["1"].Output != "web up" {
		t.Errorf("the step after reads %q, want the lanes' values", result.Steps["1"].Output)
	}
	if result.Steps["0/lane0/0"].Status != StatusOK || result.Steps["0/lane1/1"].Status != StatusOK {
		t.Errorf("the lanes' steps are not in the result: %v", result.Steps)
	}
}

func TestALaneThatStopsTheFlowStopsTheOthers(t *testing.T) {
	r, _ := testRunner(t, nil)
	f := parse(t, `
steps:
  - parallel:
      - {name: quick, steps: [{run: 'exit 3'}]}
      - {name: slow, steps: [{run: 'sleep 5'}, {run: 'echo never'}]}
  - run: 'echo after'
`)
	start := time.Now()
	result := r.Run(f, nil)
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("the run took %s: the slow lane was not stopped", took)
	}
	if result.OK || result.Exit != 3 || !strings.Contains(result.Steps["0"].Message, "quick:") {
		t.Fatalf("ok %v, exit %d, message %q", result.OK, result.Exit, result.Steps["0"].Message)
	}
	if _, ran := result.Steps["0/lane1/1"]; ran {
		t.Error("the stopped lane went on")
	}
	if _, ran := result.Steps["1"]; ran {
		t.Error("the flow went on after the lane stopped it")
	}
}

func TestARepeatEachRunsItsPassesAtOnce(t *testing.T) {
	r, out := testRunner(t, nil)
	f := parse(t, `
steps:
  - repeat: {each: 'split("a b c d", " ")', as: host, parallel: 2}
    steps: [{run: 'sleep 0.25; echo at $host'}]
`)
	start := time.Now()
	result := r.Run(f, nil)
	took := time.Since(start)
	if !result.OK || took < 450*time.Millisecond || took > 900*time.Millisecond {
		t.Fatalf("ok %v in %s, want two at a time:\n%s", result.OK, took, out)
	}
	for _, host := range []string{"a", "b", "c", "d"} {
		if !strings.Contains(out.String(), "["+host+"]\x1b[0m at "+host) {
			t.Errorf("no line of pass %s after its name:\n%s", host, out)
		}
	}
}

func TestAnAsyncStepGoesOnBesideTheFlowUntilAwaited(t *testing.T) {
	r, out := testRunner(t, nil)
	f := parse(t, `
steps:
  - {id: slow, async: true, run: 'sleep 0.3; echo built'}
  - run: 'echo meanwhile'
  - await: slow
  - run: 'echo got $slow.output'
`)
	result := r.Run(f, nil)
	text := out.String()
	if !result.OK || !strings.Contains(text, "got built") {
		t.Fatalf("ok %v:\n%s", result.OK, text)
	}
	if strings.Index(text, "meanwhile") > strings.Index(text, "built") {
		t.Errorf("the flow waited for the async step before going on:\n%s", text)
	}
	if result.Steps["0"].Status != StatusOK || result.Steps["2"].Status != StatusOK {
		t.Errorf("results: %v", result.Steps)
	}
}

func TestAnAsyncStepNotAwaitedEndsWithTheFlow(t *testing.T) {
	r, _ := testRunner(t, nil)
	f := parse(t, `
steps:
  - {id: check, async: true, run: 'sleep 0.1; exit 4'}
  - run: 'true'
`)
	result := r.Run(f, nil)
	if result.OK || result.Exit != 4 || result.Steps["0"].Status != StatusFailed {
		t.Fatalf("ok %v, exit %d, steps %v", result.OK, result.Exit, result.Steps)
	}
}

func TestALaneWaitsForTheAsyncStepsItStarted(t *testing.T) {
	r, _ := testRunner(t, nil)
	f := parse(t, `
steps:
  - parallel:
      - {name: a, steps: [{id: inner, async: true, run: 'sleep 0.2; echo late'}]}
      - {name: b, steps: [{run: 'true'}]}
  - run: 'echo $inner.output'
`)
	result := r.Run(f, nil)
	if !result.OK || result.Steps["1"].Output != "late" {
		t.Fatalf("ok %v, the step after read %q", result.OK, result.Steps["1"].Output)
	}
}

func TestAFunctionRunsInManyPassesAtOnce(t *testing.T) {
	functions := functionsIn(t, map[string]string{"double": `
variables: {n: {type: number}}
steps: [{run: 'sleep 0.2'}]
returns: {twice: '${n * 2}'}
`})
	r, out := testRunner(t, nil)
	r.Function = func(name string) (Flow, bool) { return Find(functions, name) }
	f := parse(t, `
steps:
  - repeat: {each: '[1, 2, 3]', as: n, parallel: 3}
    steps: [{id: d, call: double, with: {n: $n}}, {print: 'n, "->", d.twice'}]
`)
	start := time.Now()
	result := r.Run(f, nil)
	if !result.OK || time.Since(start) > 500*time.Millisecond {
		t.Fatalf("ok %v in %s:\n%s", result.OK, time.Since(start), out)
	}
	for _, want := range []string{"1 -> 2", "2 -> 4", "3 -> 6"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q:\n%s", want, out)
		}
	}
}

func TestAsyncAndParallelAreChecked(t *testing.T) {
	for yaml, want := range map[string]string{
		"steps: [{async: true, run: 'true'}]":                                   "needs an id",
		"steps: [{await: nobody}]":                                              "no async step",
		"steps: [{id: a, async: true, wait: 1s}]":                               "async belongs",
		"steps: [{repeat: {times: 2, parallel: 2}, steps: [{run: 'true'}]}]":    "needs each",
		"steps: [{parallel: [{name: x, steps: []}, {name: x, steps: []}]}]":     "named twice",
		"steps: [{repeat: {each: 'a', until: 'true', parallel: 2}, steps: []}]": "no until",
	} {
		f := parse(t, yaml)
		if err := f.Validate(nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", yaml, err, want)
		}
	}
}

func TestALaneThatWritesMidLineBreaksTheOthersLine(t *testing.T) {
	var out bytes.Buffer
	s := newScreen(&out)
	own, lane := s.writer(""), s.writer("api")
	_, _ = own.Write([]byte("asking: "))
	_, _ = lane.Write([]byte("one\ntwo"))
	_, _ = own.Write([]byte("yes\n"))
	want := "asking: \n\x1b[2m[api]\x1b[0m one\n\x1b[2m[api]\x1b[0m two\nyes\n"
	if out.String() != want {
		t.Errorf("got %q\nwant %q", out.String(), want)
	}
}
