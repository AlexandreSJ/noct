package flow

import (
	"strings"
	"testing"
)

func TestADebugStepPausesWithWhatItReads(t *testing.T) {
	r, out := testRunner(t, nil)
	var asked []string
	r.Ask = func(question string) string {
		asked = append(asked, question)
		if !strings.Contains(out.String(), "greeting = hello") {
			t.Errorf("the pause comes before the values it reads:\n%s", out)
		}
		if strings.Contains(out.String(), "hello world") {
			t.Error("the step ran before enter")
		}
		return ""
	}
	f := parse(t, "variables:\n  greeting: {default: hello}\nsteps:\n  - {id: say, run: echo $greeting world, debug: true}\n  - {print: '\"done\"'}\n")
	res := r.Run(f, nil)
	if !res.OK {
		t.Fatalf("run failed: %+v\n%s", res, out)
	}
	if len(asked) != 1 || !strings.Contains(asked[0], "say") {
		t.Errorf("asked = %q, want one pause at say", asked)
	}
	if !strings.Contains(out.String(), "$ echo 'hello' world") {
		t.Errorf("the pause lacks the command it runs:\n%s", out)
	}
}

func TestADebugStepGoesOnWithNobodyAtTheTerminal(t *testing.T) {
	r, out := testRunner(t, nil)
	f := parse(t, "steps:\n  - {run: echo ran, debug: true}\n")
	if res := r.Run(f, nil); !res.OK || strings.Contains(out.String(), "debug") {
		t.Errorf("a run without a terminal paused: %+v\n%s", res, out)
	}
}
