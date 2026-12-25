package app

import "testing"

func TestClickingAQuestionsButtonsAnswersIt(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	accepted, cancelled := 0, 0
	ask := func() {
		a.askToConfirmWith("quit noct?", "q", func() { accepted++ })
		a.confirm.cancel = func() { cancelled++ }
	}

	ask()
	yes := drawnCell(t, a, "[ enter / q yes ]", 0)
	click(a, yes.X+2, yes.Y)
	if accepted != 1 || a.mode != normalMode {
		t.Fatalf("clicking yes accepted %d times, mode %v", accepted, a.mode)
	}

	ask()
	cancel := drawnCell(t, a, "[ esc cancel ]", 0)
	click(a, cancel.X+2, cancel.Y)
	if accepted != 1 || cancelled != 1 || a.mode != normalMode {
		t.Fatalf("clicking cancel: accepted %d, cancelled %d, mode %v", accepted, cancelled, a.mode)
	}

	ask()
	click(a, yes.X+2, yes.Y-1) // inside the popup, on no button
	if a.mode != confirmMode {
		t.Fatal("a click beside the buttons answered")
	}
	click(a, 0, a.size.Y-1)
	if accepted != 1 || cancelled != 2 || a.mode != normalMode {
		t.Errorf("a click outside: accepted %d, cancelled %d, mode %v; want it cancelled", accepted, cancelled, a.mode)
	}
}

func TestTheMouseOverAButtonLightsItAlone(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	a.askToConfirm("delete it?", func() {})
	_, rects := a.confirmLayout()
	if len(rects) != 2 || rects[0].Min.Y != rects[1].Min.Y {
		t.Fatalf("buttons %v, want two side by side", rects)
	}
	a.hoverAt(rects[0].Min)
	yes := a.hoverTarget
	a.hoverAt(rects[1].Min)
	if yes == "" || a.hoverTarget == "" || a.hoverTarget == yes {
		t.Errorf("hovering yes then cancel: %q then %q, want each its own", yes, a.hoverTarget)
	}
	if _, row, _, ok := a.listRowAt(rects[1].Min); !ok || row != rects[1] {
		t.Errorf("the light covers %v, want the button %v", row, rects[1])
	}
}

func TestClickingTheRunAgainBoxsButtons(t *testing.T) {
	a := sessionsApp(t)
	v, id := restoredTerminal(t, a, "htop -d 5")
	run := drawnCell(t, a, "[ enter run again ]", 0)
	click(a, run.X+2, run.Y-1) // the box, beside its buttons
	if len(v.keys) != 0 || a.pendingRerun(id) == "" {
		t.Fatalf("a click beside the buttons typed %q, offering %q", typed(v), a.pendingRerun(id))
	}
	click(a, run.X+2, run.Y)
	if got := typed(v); got != "htop -d 5\n" || a.pendingRerun(id) != "" {
		t.Errorf("clicking run again typed %q, still offering %q", got, a.pendingRerun(id))
	}

	v, id = restoredTerminal(t, a, "htop")
	a.session.activeTab = len(a.session.tabs) - 1
	cancel := drawnCell(t, a, "[ esc cancel ]", 0)
	click(a, cancel.X+2, cancel.Y)
	if len(v.keys) != 0 || a.pendingRerun(id) != "" {
		t.Errorf("clicking cancel typed %q, still offering %q", typed(v), a.pendingRerun(id))
	}
}
