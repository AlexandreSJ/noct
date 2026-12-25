package app

import (
	"image"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
)

// The answers of a question, as the confirmation's yes and cancel or the run again box's, are
// buttons side by side: a click answers as the button's key does, and the mouse over one lights
// it as it lights a list's row.

// button is one answer: its keys, as a hint in its key context writes them, and what it does.
type button struct {
	keys, label string
	press       func()
}

// buttonGap is the space between two buttons.
const buttonGap = 3

// buttonPieces is how a button reads: [ key label ], the key in the accent.
func (a *App) buttonPieces(context string, b button) []styledText {
	pal := a.palette
	return []styledText{
		{"[ ", pal.panelMuted}, {a.hint(context, b.keys), pal.focusedTitle},
		{" " + b.label, pal.panelText}, {" ]", pal.panelMuted},
	}
}

// buttonsWidth is how many cells the buttons take side by side.
func (a *App) buttonsWidth(context string, buttons []button) int {
	width := buttonGap * max(len(buttons)-1, 0)
	for _, b := range buttons {
		width += styledWidth(a.buttonPieces(context, b))
	}
	return width
}

// buttonRects are where the buttons go, side by side, centered in area on row y.
func (a *App) buttonRects(area image.Rectangle, y int, context string, buttons []button) []image.Rectangle {
	x := area.Min.X + max(area.Dx()-a.buttonsWidth(context, buttons), 0)/2
	rects := make([]image.Rectangle, len(buttons))
	for i, b := range buttons {
		width := styledWidth(a.buttonPieces(context, b))
		rects[i] = image.Rect(x, y, min(x+width, area.Max.X), y+1)
		x += width + buttonGap
	}
	return rects
}

// drawButtons draws the buttons where buttonRects puts them.
func (a *App) drawButtons(screen uv.Screen, area image.Rectangle, y int, context string, buttons []button) {
	for i, rect := range a.buttonRects(area, y, context, buttons) {
		x := rect.Min.X
		for _, piece := range a.buttonPieces(context, buttons[i]) {
			x = drawText(screen, x, y, area.Max.X, piece.text, piece.style)
		}
	}
}

// buttonAt is the button whose place holds point.
func buttonAt(rects []image.Rectangle, point image.Point) (int, bool) {
	for i, rect := range rects {
		if point.In(rect) {
			return i, true
		}
	}
	return 0, false
}
