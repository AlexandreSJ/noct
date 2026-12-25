package app

import (
	"image"
	"strings"
	"testing"
)

// drawnKeys are the footer keys the last frame drew, in order.
func drawnKeys(a *App) []string {
	var keys []string
	for _, spot := range a.hintSpots {
		keys = append(keys, spot.key)
	}
	return keys
}

func TestAFootersKeysAreKeptWhereTheyAreDrawn(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	a.openPrompt("rename tab", "", "{shift+up}{shift+down} range  {J} {K} move  {ctrl+p}/{down} pick  esc cancel  letters, / for directories", func(string) {})
	drawnApp(a)
	want := []string{"shift+up", "shift+down", "J", "K", "ctrl+p", "down", "esc"}
	if got := drawnKeys(a); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("keys %q, want %q", got, want)
	}
	drawnCell(t, a, "shift+↑↓ range  J K move", 0) // the marks take no cells
}

func TestClickingAPopupsFooterKeyPressesIt(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	submitted := ""
	a.openPrompt("rename tab", "", "{enter} save  esc cancel", func(text string) { submitted = "saved " + text })
	typeText(a, "logs")
	enter := drawnCell(t, a, "enter save", 0)
	click(a, enter.X+1, enter.Y)
	if submitted != "saved logs" || a.mode != normalMode {
		t.Errorf("clicking enter: %q, mode %v", submitted, a.mode)
	}
}

func TestClickingOutsideAPopupClosesItAsEsc(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	cancelled := false
	a.openPrompt("rename tab", "", "{enter} save  esc cancel", func(string) { t.Error("a click outside saved") })
	a.prompt.cancel = func() { cancelled = true }
	drawnApp(a)
	click(a, 1, a.size.Y-2)
	if a.mode != normalMode || !cancelled {
		t.Errorf("mode %v, cancelled %v after a click outside", a.mode, cancelled)
	}
}

func TestClickingAPanesFooterKeyFocusesItAndPressesIt(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	openScriptsPanel(t, a)
	panel := focusedPaneID(a)
	a.focusPane(a.currentTab(), 1)
	key := drawnCell(t, a, "a new", 0)
	click(a, key.X, key.Y)
	if focusedPaneID(a) != panel || a.mode != scriptFormMode {
		t.Errorf("focus %d (panel %d), mode %v; want the panel's new script form", focusedPaneID(a), panel, a.mode)
	}
}

func TestTheMouseOverAFootersKeyLightsIt(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	a.openPrompt("rename tab", "", "{enter} save  esc cancel", func(string) {})
	enter := drawnCell(t, a, "enter save", 0)
	a.hoverAt(image.Pt(enter.X+2, enter.Y))
	_, row, _, ok := a.listRowAt(image.Pt(enter.X+2, enter.Y))
	if a.hoverTarget == "" || !ok || row != image.Rect(enter.X, enter.Y, enter.X+len("enter"), enter.Y+1) {
		t.Errorf("hovering enter: target %q, lit %v %v", a.hoverTarget, row, ok)
	}
}

func TestTheUpdatesActionsStandOut(t *testing.T) {
	a := testApp(t, newTab(1, &fakeView{}))
	a.mode = updatesMode
	buf := drawnApp(a)
	at := drawnCell(t, a, "c check", 0)
	key, word := buf.CellAt(at.X, at.Y), buf.CellAt(at.X+2, at.Y)
	if key.Style != a.palette.focusedTitle || word.Style != a.palette.panelText {
		t.Errorf("c check drawn as %v and %v, want the accent and the text's color", key.Style, word.Style)
	}
	scroll := drawnCell(t, a, "scroll", at.Y)
	if buf.CellAt(scroll.X, scroll.Y).Style != a.palette.panelMuted {
		t.Error("the other hints stopped being dimmed")
	}
}
