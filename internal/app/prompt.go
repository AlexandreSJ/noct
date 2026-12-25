package app

import (
	"image"
	"strings"

	"github.com/charmbracelet/x/ansi"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
)

// textPrompt asks for one line of text, such as a tab's or a new script's name.
type textPrompt struct {
	title  string
	hints  string
	input  textField
	submit func(text string)
	// cancel, when set, runs after esc.
	cancel func()
}

// confirmation asks before doing something that cannot be undone.
type confirmation struct {
	question string
	accept   func()
	// cancel, when set, runs after a no, such as going back to the panel that asked.
	cancel func()
	// again is the key that asked, which also confirms: prefix+q, then q again, quits.
	again string
}

func (a *App) openPrompt(title, initial, hints string, submit func(text string)) {
	a.prompt = textPrompt{title: title, hints: hints, input: newTextField(initial), submit: submit}
	a.mode = promptMode
}

func (a *App) startRename() {
	a.openPrompt("rename tab", a.currentTab().name, "{enter} save  esc cancel  empty follows the pane", func(name string) {
		if t := a.currentTab(); t != nil {
			t.name = name
		}
	})
}

// startPaneRename names the focused pane; an empty name gives it back its program's title.
func (a *App) startPaneRename() {
	t := a.currentTab()
	if t.isEmpty() {
		return
	}
	id := t.focused
	a.openPrompt("rename panel", t.paneNames[id], "{enter} save  esc cancel  empty follows the program", func(name string) {
		if name == "" {
			delete(t.paneNames, id)
			return
		}
		t.paneNames[id] = name
	})
}

// handlePromptKey edits the text; enter hands it, trimmed, to the prompt's owner.
func (a *App) handlePromptKey(key uv.KeyPressEvent) {
	switch key.String() {
	case "esc":
		a.mode = normalMode
		if a.prompt.cancel != nil {
			a.prompt.cancel()
		}
	case "enter":
		a.mode = normalMode // before submit, which may open another panel
		a.prompt.submit(strings.TrimSpace(a.prompt.input.String()))
	default:
		a.typeKey(key)
	}
}

func isPlainText(key uv.KeyPressEvent) bool {
	return key.Text != "" && key.Mod&(uv.ModCtrl|uv.ModAlt) == 0
}

func (a *App) drawPrompt(screen uv.Screen) {
	area := image.Rect(0, 0, a.size.X, a.size.Y)
	// wide enough for what is typed, such as an agent's command, up to the screen
	width := max(50, min(len(a.prompt.input.String())+8, a.size.X-4))
	hints := a.footer("prompt", a.prompt.hints)
	inner := a.drawPanel(screen, centeredRect(area, width, panelHeight(3+moreHintRows(hints, width))), a.prompt.title)
	a.prompt.input.draw(screen, inner.Min.X+1, inner.Min.Y, inner.Dx()-2, false, a.palette.typing(), a.palette.selectedRow)
	drawHints(screen, inner, hints, a.palette.panelMuted)
}

func (a *App) askToConfirm(question string, accept func()) {
	a.askToConfirmWith(question, "", accept)
}

func (a *App) askToConfirmWith(question, again string, accept func()) {
	a.confirm = confirmation{question: question, accept: accept, again: again}
	a.mode = confirmMode
}

// confirmButtons are the question's answers: yes, by enter or the key that asked, and cancel.
func (a *App) confirmButtons() []button {
	yes := "{enter}"
	if a.confirm.again != "" {
		yes += " / " + a.confirm.again
	}
	return []button{
		{keys: yes, label: "yes", press: func() { a.answerConfirm(true) }},
		{keys: "esc", label: "cancel", press: func() { a.answerConfirm(false) }},
	}
}

// confirmLayout is where the question shows: its popup, wide enough for the question and the
// buttons, and the buttons' places in it.
func (a *App) confirmLayout() (image.Rectangle, []image.Rectangle) {
	buttons := a.confirmButtons()
	width := max(36, ansi.StringWidth(a.confirm.question)+8, a.buttonsWidth("confirm", buttons)+6)
	area := centeredRect(image.Rect(0, 0, a.size.X, a.size.Y), min(width, a.size.X-2), panelHeight(1))
	inner := area.Inset(2)
	return area, a.buttonRects(inner, inner.Min.Y, "confirm", buttons)
}

func (a *App) drawConfirm(screen uv.Screen) {
	area, _ := a.confirmLayout()
	inner := a.drawPanel(screen, area, a.confirm.question)
	a.drawButtons(screen, inner, inner.Min.Y, "confirm", a.confirmButtons())
}

// clickConfirm answers as the button clicked; a click outside the popup cancels, as esc does.
func (a *App) clickConfirm(point image.Point) {
	area, rects := a.confirmLayout()
	if !point.In(area) {
		a.answerConfirm(false)
		return
	}
	if i, ok := buttonAt(rects, point); ok {
		a.confirmButtons()[i].press()
	}
}

func (a *App) handleConfirmKey(key uv.KeyPressEvent) {
	name := key.String()
	if name == a.confirm.again {
		name = "enter"
	}
	switch name {
	case "enter", "y":
		a.answerConfirm(true)
	case "esc", "n":
		a.answerConfirm(false)
	}
}

func (a *App) answerConfirm(yes bool) {
	a.mode = normalMode
	switch {
	case yes:
		a.confirm.accept()
	case a.confirm.cancel != nil:
		a.confirm.cancel()
	}
}
