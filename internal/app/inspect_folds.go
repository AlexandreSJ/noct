package app

import (
	"cmp"
	"image"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// The inspect's areas fold: the list (tab), the scope (s) and the description (d). Each area's
// first row ends with its key, as [ s ], dimmed until the mouse is over it; a click there folds
// the area, and a folded area leaves only that key, where a click opens it again. Dragging the
// line between two areas, or the description's top line, changes their size.

// Least sizes of the areas a drag resizes, and the chart's, which a drag never takes.
const (
	leastListWidth  = 14
	leastSideWidth  = 24
	leastChartWidth = 30
)

// areaResize is a drag of an area's edge: which, where it started and the area's size then.
type areaResize struct {
	edge       string
	from, size int
}

func (p *inspectPanel) toggleFold(name string) {
	switch name {
	case "list":
		_, _, hasFlow := p.current()
		p.listHidden = !p.listHidden && hasFlow
		p.focusChart = p.listHidden
	case "list-title":
		p.focusChart = false
	case "scope":
		p.showScope = !p.showScope
	case "details":
		p.hideDetails = !p.hideDetails
	}
}

// fold keeps where a click folds or unfolds the area, drawn at rect on the screen.
func (p *inspectPanel) fold(name string, rect image.Rectangle) {
	if !rect.Empty() {
		p.folds[name] = rect.Sub(p.origin)
	}
}

// edge keeps where a drag resizes the area, drawn at rect on the screen.
func (p *inspectPanel) edge(name string, rect image.Rectangle) {
	if !rect.Empty() {
		p.edges[name] = rect.Sub(p.origin)
	}
}

func areaAt(areas map[string]image.Rectangle, point image.Point) string {
	for name, rect := range areas {
		if point.In(rect) {
			return name
		}
	}
	return ""
}

func (p *inspectPanel) foldAt(point image.Point) string { return areaAt(p.folds, point) }

// foldMouse folds what a click lands on and drags the edges of the areas; it tells whether the
// event was one of those.
func (p *inspectPanel) foldMouse(event uv.MouseEvent, point image.Point) bool {
	switch event.(type) {
	case uv.MouseClickEvent:
		if event.Mouse().Button != uv.MouseLeft {
			return false
		}
		if name := p.foldAt(point); name != "" {
			p.toggleFold(name)
			return true
		}
		if name := areaAt(p.edges, point); name != "" {
			p.resizing = &areaResize{edge: name, from: point.X, size: p.areaSize(name)}
			if name == "details" {
				p.resizing.from = point.Y
			}
			return true
		}
	case uv.MouseMotionEvent:
		if p.resizing != nil {
			p.resize(point)
			return true
		}
	case uv.MouseReleaseEvent:
		if p.resizing != nil {
			p.resizing = nil
			return true
		}
	}
	return false
}

func (p *inspectPanel) areaSize(edge string) int {
	switch edge {
	case "details":
		return p.details.Dy()
	case "list":
		return p.listCols()
	case "scope":
		return p.scopeCols()
	}
	return p.helpCols()
}

// resize gives the area being dragged the size the pointer at point makes; the list grows to the
// right, the others away from the edge.
func (p *inspectPanel) resize(point image.Point) {
	r := p.resizing
	switch r.edge {
	case "details":
		p.detailsRows = max(r.size+r.from-point.Y, detailsLeastRows)
	case "list":
		p.listWidth = max(r.size+point.X-r.from, leastListWidth)
	case "scope":
		p.scopeWidth = max(r.size+r.from-point.X, leastSideWidth)
	case "help":
		p.helpWidth = max(r.size+r.from-point.X, leastSideWidth)
	}
}

func (p *inspectPanel) listCols() int  { return cmp.Or(p.listWidth, flowsListWidth) }
func (p *inspectPanel) scopeCols() int { return cmp.Or(p.scopeWidth, scopeWidth) }
func (p *inspectPanel) helpCols() int  { return cmp.Or(p.helpWidth, editorHelpWidth) }

// foldKeyOf writes the key of the inspect's action that folds an area, as the binds have it.
func (p *inspectPanel) foldKeyOf(key string) string {
	return foldKey(p.app.hint("flows", "{"+key+"}"))
}

// drawHeader draws an area's first row: its name, and at the right its key, dimmed. It returns
// where the name and the key are.
func (p *inspectPanel) drawHeader(screen uv.Screen, x, maxX, y int, name, key string, nameStyle uv.Style) (nameAt, keyAt image.Rectangle) {
	key = p.foldKeyOf(key)
	start := maxX - 1 - ansi.StringWidth(key)
	keyAt = drawFoldedKey(screen, start, maxX-1, y, key, p.app.palette.panelMuted)
	end := drawText(screen, x+1, y, max(start-1, x+1), name, nameStyle)
	return image.Rect(x+1, y, end, y+1), keyAt
}

// drawLine draws the description's top line, from x to maxX: a rule with its title and status,
// clear of the panel's frame, and its key at the right, dimmed. It returns where the key is.
func (p *inspectPanel) drawLine(screen uv.Screen, x, maxX, y int, title, status string, line uv.Style) image.Rectangle {
	key := p.foldKeyOf("d")
	start := maxX - 1 - ansi.StringWidth(key)
	keyAt := drawFoldedKey(screen, start, maxX-1, y, key, p.app.palette.panelMuted)
	drawTitleLine(screen, x+1, start-1, y, title, status, line, p.app.palette.panelHeading)
	return keyAt
}

// drawChartTop draws the chart's first row: the description and the run shown, between the keys
// of the list and the scope while they are folded.
func (p *inspectPanel) drawChartTop(screen uv.Screen, area image.Rectangle, info string) {
	y, x, end := area.Min.Y, area.Min.X+1, area.Max.X-1
	muted := p.app.palette.panelMuted
	if p.listHidden {
		if key := drawFoldedKey(screen, x, end, y, p.foldKeyOf("tab"), muted); !key.Empty() {
			p.fold("list", key)
			x = key.Max.X + 2
		}
	}
	if !p.showScope {
		label := p.foldKeyOf("s")
		if start := end - ansi.StringWidth(label); start > x+12 {
			p.fold("scope", drawFoldedKey(screen, start, end, y, label, muted))
			end = start - 2
		}
	}
	drawText(screen, x, y, end, info, muted)
}

// detailsHeight is the details' rows in a chart total rows high: as dragged, or their share.
func (p *inspectPanel) detailsHeight(total int) int {
	if p.detailsRows > 0 {
		return min(p.detailsRows, total-detailsLeastChart)
	}
	return max(total*detailsShare/100, detailsLeastRows)
}
