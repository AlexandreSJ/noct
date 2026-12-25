package app

import (
	"image"
	"strings"
	"unicode"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/AlexandreSJ/noct/internal/layout"
)

// rerunPrompt is the mark before the command the box offers to run again.
const rerunPrompt = "$ "

// shell is a pane running the user's shell.
type shell struct {
	// log is the terminal's log, or "" when terminals are not logged.
	log string
	// rerun is what the terminal ran when its session closed, offered until run or cancelled.
	rerun string
}

// pendingRerun is the command a terminal offers to run again, or "".
func (a *App) pendingRerun(id layout.PaneID) string {
	if sh := a.shells[id]; sh != nil {
		return sh.rerun
	}
	return ""
}

// duplicateFocused opens a terminal beside the focused one, in its folder, offering to run what
// its shell runs.
func (a *App) duplicateFocused() {
	t := a.currentTab()
	if a.shells[t.focused] == nil {
		a.statusMessage = "only a terminal can be duplicated"
		return
	}
	command := ""
	if teller, ok := t.focusedView().(commandTeller); ok {
		command = teller.ForegroundCommand()
	}
	a.openPanel(func(id layout.PaneID, frame image.Rectangle) (view, error) {
		v, err := a.startTerminal(id, frame)
		if err == nil {
			a.offerRerun(id, command)
		}
		return v, err
	})
}

// offerRerun shows the box that runs command again in the terminal id. A command with a control
// character is not offered: typed as keys, the character would be a key.
func (a *App) offerRerun(id layout.PaneID, command string) {
	if !strings.ContainsFunc(command, unicode.IsControl) {
		a.shells[id].rerun = command
	}
}

// handleRerunKey answers the box over the focused terminal: enter runs the command again, esc
// forgets it. Other keys wait for an answer.
func (a *App) handleRerunKey(t *tab, key uv.KeyPressEvent) {
	key, ok := a.keymap.resolve("rerun", key)
	switch {
	case !ok:
	case key.MatchString("enter"):
		a.answerRerun(t, t.focused, true)
	case key.MatchString("esc"):
		a.answerRerun(t, t.focused, false)
	}
}

// answerRerun types the command into the terminal's shell, so it lands in the shell's history
// and the shell stays when it ends, or forgets it.
func (a *App) answerRerun(t *tab, id layout.PaneID, run bool) {
	sh := a.shells[id]
	if run {
		typeInView(t.views[id], sh.rerun, true)
	}
	sh.rerun = ""
}

// rerunButtons are the box's answers: run again, while a key runs it, and cancel.
func (a *App) rerunButtons(t *tab, id layout.PaneID) []button {
	buttons := []button{
		{keys: "{enter}", label: "run again", press: func() { a.answerRerun(t, id, true) }},
		{keys: "esc", label: "cancel", press: func() { a.answerRerun(t, id, false) }},
	}
	if a.hint("rerun", "{enter}") == "" {
		buttons = buttons[1:]
	}
	return buttons
}

// rerunLayout is where the box over the terminal id shows, centered in its content, and its
// buttons' places; false when the terminal offers nothing.
func (a *App) rerunLayout(t *tab, id layout.PaneID) (image.Rectangle, []image.Rectangle, bool) {
	command := a.pendingRerun(id)
	frame, shown := t.frameOf(id, a.workspaceArea())
	if command == "" || !shown {
		return image.Rectangle{}, nil, false
	}
	buttons := a.rerunButtons(t, id)
	width := max(a.buttonsWidth("rerun", buttons), ansi.StringWidth(rerunPrompt+command))
	box := centeredRect(contentRect(frame), width+6, panelHeight(3))
	inner := box.Inset(2)
	return box, a.buttonRects(inner, inner.Min.Y+2, "rerun", buttons), true
}

// clickRerun answers the box over the terminal id as the button clicked; a click elsewhere on
// the box does nothing, and one beside it goes on to the terminal. It tells whether the box took
// the click.
func (a *App) clickRerun(t *tab, id layout.PaneID, point image.Point) bool {
	box, rects, offered := a.rerunLayout(t, id)
	if !offered || !point.In(box) {
		return false
	}
	if i, ok := buttonAt(rects, point); ok {
		a.rerunButtons(t, id)[i].press()
	}
	return true
}

// drawRerun shows, centered over a terminal, what it ran before and the buttons that run it
// again or forget it: the command stands out in bold behind a prompt mark.
func (a *App) drawRerun(screen uv.Screen, t *tab, id layout.PaneID) {
	box, _, offered := a.rerunLayout(t, id)
	if !offered {
		return
	}
	pal := a.palette
	inner := a.drawPanel(screen, box, "run again?")
	command := a.pendingRerun(id)
	line := ansi.Truncate(command, inner.Dx()-ansi.StringWidth(rerunPrompt), "…")
	drawStyledCentered(screen, inner, inner.Min.Y, []styledText{{rerunPrompt, pal.focusedTitle}, {line, pal.panelHeading}})
	a.drawButtons(screen, inner, inner.Min.Y+2, "rerun", a.rerunButtons(t, id))
}

// styledText is a piece of a line drawn in its own style.
type styledText struct {
	text  string
	style uv.Style
}

// styledWidth is how many cells the pieces of a line take.
func styledWidth(pieces []styledText) int {
	width := 0
	for _, piece := range pieces {
		width += ansi.StringWidth(piece.text)
	}
	return width
}

// drawStyledCentered writes the pieces of a line one after another, centered in area on row y.
func drawStyledCentered(screen uv.Screen, area image.Rectangle, y int, pieces []styledText) {
	x := area.Min.X + max(area.Dx()-styledWidth(pieces), 0)/2
	for _, piece := range pieces {
		x = drawText(screen, x, y, area.Max.X, piece.text, piece.style)
	}
}

// typeInView types text into a view as keys, a newline as enter, and enter after it when asked.
func typeInView(v view, text string, enter bool) {
	for _, r := range text {
		if r == '\n' {
			v.SendKey(uv.KeyPressEvent{Code: uv.KeyEnter})
			continue
		}
		v.SendKey(uv.KeyPressEvent{Code: r, Text: string(r)})
	}
	if enter {
		v.SendKey(uv.KeyPressEvent{Code: uv.KeyEnter})
	}
}
