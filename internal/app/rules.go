package app

import (
	"image"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Inside a panel, areas are told apart by lines instead of boxes: a rule along the top of an
// editor or a run, with its title, that meets the pane's frame as ├ and ┤, and a divider down
// between areas side by side, which meets the frame as ┬ and ┴. An area that folds writes the key
// that folds it as [ s ].

// foldKey is how an area writes the key that folds and unfolds it.
func foldKey(key string) string {
	return "[ " + key + " ]"
}

// drawRule draws a rule along row y from x to maxX, its title at the left and its status at the
// right, meeting the frame or a divider at either end.
func drawRule(screen uv.Screen, x, maxX, y int, title, status string, line, titleStyle uv.Style) {
	drawTitleLine(screen, x, maxX, y, title, status, line, titleStyle)
	meet(screen, x-1, y, "│", "├")
	meet(screen, maxX, y, "│", "┤")
}

// drawDivider draws a line down column x from top to bottom, meeting a rule above and the
// frame below.
func drawDivider(screen uv.Screen, x, top, bottom int, line uv.Style) {
	for y := top; y < bottom; y++ {
		setRune(screen, x, y, "│", line)
	}
	meet(screen, x, top-1, "─", "┬")
	meet(screen, x, bottom, "─", "┴")
}

// meet turns the line at x, y into where another meets it, keeping its colors: only a cell that
// holds the plain line changes, so a title or a corner over it stays.
func meet(screen uv.Screen, x, y int, plain, joined string) {
	if c := screen.CellAt(x, y); c != nil && c.Content == plain {
		setRune(screen, x, y, joined, c.Style)
	}
}

// drawFoldedKey draws a folded area's key, dimmed, from x, and returns where it is.
func drawFoldedKey(screen uv.Screen, x, maxX, y int, text string, style uv.Style) image.Rectangle {
	if text == "" || x+ansi.StringWidth(text) > maxX {
		return image.Rectangle{}
	}
	end := drawText(screen, x, y, maxX, text, style)
	return image.Rect(x, y, end, y+1)
}
