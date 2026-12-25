package app

import (
	"image"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/layout"
)

// wheelLines is how many lines one wheel step scrolls a terminal's history.
const wheelLines = 3

// mouseAware views take mouse events at some places, positioned relative to their content:
// terminals whose program asked for them, and the clickable parts of noct's own panels. Anywhere
// else, dragging selects text.
type mouseAware interface {
	WantsMouseAt(point image.Point) bool
	SendMouse(event uv.MouseEvent)
}

type dragKind int

const (
	dragDivider        dragKind = iota // the line between two tiles, resizing them
	dragFloatingMove                   // a floating pane by its border, moving it
	dragFloatingResize                 // sides of a floating pane, resizing it
)

type mouseDrag struct {
	kind    dragKind
	tab     *tab
	divider layout.Divider
	pane    layout.PaneID
	// grab is where the pane was grabbed, relative to its frame.
	grab  image.Point
	edges floatingEdges
}

// applyMouseMode asks the attached terminal to report the mouse, or to stop, as configured.
// Reports include motion while a button is held, which dragging a divider needs. On the home they
// include every motion, so the art can follow the pointer; nowhere else, as panes need none.
func (a *App) applyMouseMode() {
	if a.screen == nil {
		return
	}
	mode := a.mouseMode()
	if mode == a.screen.MouseMode() {
		return
	}
	if a.screen.MouseMode() == uv.MouseModeMotion {
		_ = a.screen.SetMouseMode(uv.MouseModeNone) // turning on drag reports leaves every motion on
	}
	_ = a.screen.SetMouseMode(mode) // only queued; the next frame's flush reports failures
}

// mouseMode is what the terminal reports of the mouse: every motion where something follows the
// pointer (the home, the config's rows, hovering when it animates), else only while dragging.
func (a *App) mouseMode() uv.MouseMode {
	switch {
	case !a.config.Mouse:
		return uv.MouseModeNone
	case a.onHome() || a.mode == configMode || a.effectFor(momentHover) != effectNone:
		return uv.MouseModeMotion
	}
	return uv.MouseModeDrag
}

// onHome tells whether the home shows, with no menu over it.
func (a *App) onHome() bool {
	return a.mode == normalMode && a.showsHome()
}

// heldMouse is the pane a button was pressed on, which gets the motion and the release until the
// button goes up, wherever the pointer is, so a drag that leaves it still ends there.
type heldMouse struct {
	tab  *tab
	pane layout.PaneID
}

func (a *App) handleMouse(event uv.MouseEvent) {
	if !a.config.Mouse {
		return
	}
	if a.letGoUnseen(event) {
		return
	}
	switch event.(type) {
	case uv.MouseClickEvent:
		a.handleClick(event)
	case uv.MouseMotionEvent:
		a.handleMouseMotion(event)
	case uv.MouseReleaseEvent:
		a.handleMouseRelease(event)
	case uv.MouseWheelEvent:
		a.handleWheel(event)
	}
}

// mouseDown tells whether a button is held for noct: dragging a divider or a floating pane,
// selecting text, or pressed on a pane that takes the mouse, such as the inspect's chart.
func (a *App) mouseDown() bool {
	return a.drag != nil || a.selection != nil && a.selection.dragging || a.mouseHeld != nil || a.popupSel != nil && a.popupSel.dragging
}

// letGoUnseen ends a drag whose button went up where noct could not see it. A terminal tells
// nothing once the pointer leaves its window, so the release outside never arrives: motion past
// the window's cells, or motion with no button held (reported where the pointer moves without
// one), means the button is up, and the drag ends where the pointer last was inside. It tells
// whether the event is used up; motion with no button goes on as hovering.
func (a *App) letGoUnseen(event uv.MouseEvent) bool {
	m := event.Mouse()
	point := image.Pt(m.X, m.Y)
	outside := !point.In(image.Rect(0, 0, a.size.X, a.size.Y))
	if !outside {
		defer func() { a.lastMouse = point }()
	}
	if _, motion := event.(uv.MouseMotionEvent); !motion || !a.mouseDown() || !outside && m.Button != uv.MouseNone {
		return false
	}
	a.handleMouseRelease(uv.MouseReleaseEvent(uv.Mouse{X: a.lastMouse.X, Y: a.lastMouse.Y, Button: uv.MouseLeft}))
	return outside
}

func (a *App) handleMouseMotion(event uv.MouseEvent) {
	a.quietMotion = false
	point := image.Pt(event.Mouse().X, event.Mouse().Y)
	switch {
	case a.drag != nil && a.drag.kind == dragDivider:
		a.dragDivider(event.Mouse())
	case a.drag != nil:
		a.dragFloating(point)
	case a.selection != nil && a.selection.dragging:
		a.extendSelection(event.Mouse())
	case a.popupSel != nil && a.popupSel.dragging:
		a.extendPopupSelection(point)
	case a.onHome():
		a.hoverHome(point)
		a.hoverAt(point)
	case a.mode == configMode:
		a.hoverConfig(point)
		a.hoverAt(point)
	default:
		hovered := a.hoverAt(point)
		a.quietMotion = !a.forwardMouse(event) && !hovered
	}
}

func (a *App) handleMouseRelease(event uv.MouseEvent) {
	switch {
	case a.drag != nil:
		a.drag = nil
	case a.selection != nil && a.selection.dragging:
		a.finishSelection()
	case a.popupSel != nil && a.popupSel.dragging:
		a.finishPopupSelection()
	default:
		a.forwardMouse(event)
	}
}

// handleClick runs the command clicked in the noct popup, selects the tab clicked in the tab bar,
// starts dragging a divider, or focuses the pane clicked and passes the click on to it; on text,
// it starts selecting instead.
func (a *App) handleClick(event uv.MouseEvent) {
	m := event.Mouse()
	// A release outside the window may never arrive; a new click ends that drag or selection.
	a.drag, a.selection, a.mouseHeld, a.popupSel = nil, nil, nil, nil
	point := image.Pt(m.X, m.Y)
	if m.Button == uv.MouseLeft && (a.pressHintAt(point) || a.closePopupOutside(point)) {
		return
	}
	if before := a.mode; isPopupMode(before) {
		defer func() {
			if a.mode == before && m.Button == uv.MouseLeft {
				a.startPopupSelection(image.Pt(m.X, m.Y))
			}
		}()
	}
	switch a.mode {
	case infoMode:
		a.clickInfo(image.Pt(m.X, m.Y)) // a click outside closes it, as a key does
	case commandMode:
		a.clickCommandShortcut(image.Pt(m.X, m.Y))
	case configMode:
		if m.Button == uv.MouseLeft {
			a.clickConfig(image.Pt(m.X, m.Y))
		}
	case agentsMode:
		if m.Button == uv.MouseLeft {
			a.clickAgents(image.Pt(m.X, m.Y))
		}
	case choiceMode:
		a.clickChoice(image.Pt(m.X, m.Y))
	case confirmMode:
		if m.Button == uv.MouseLeft {
			a.clickConfirm(image.Pt(m.X, m.Y))
		}
	case finderMode:
		a.clickFinder(image.Pt(m.X, m.Y))
	case normalMode, scrollMode:
		if m.Y == 0 {
			if index, ok := a.tabAt(m.X); ok {
				a.session.activeTab = index
			}
			return
		}
		a.clickInWorkspace(event)
	}
}

// closePopupOutside closes the popup open when the click is outside it, as esc does there: a
// popup over another goes back to it, and one that asks before losing what was typed asks.
func (a *App) closePopupOutside(point image.Point) bool {
	if !isPopupMode(a.mode) || a.popupArea.Empty() || point.In(a.popupArea) {
		return false
	}
	esc, _ := keyEvent("esc")
	a.handleKey(esc)
	return true
}

// clickInWorkspace handles a click below the tab bar, on the panes.
func (a *App) clickInWorkspace(event uv.MouseEvent) {
	t := a.currentTab()
	if t == nil || t.isEmpty() {
		return
	}
	m := event.Mouse()
	point := image.Pt(m.X, m.Y)
	id, ok := t.paneAt(point, a.workspaceArea())
	if !ok {
		return
	}
	if a.mode == scrollMode && id != t.focused {
		a.mode = normalMode // another pane: scrolling this one ends
	}
	if a.startDrag(t, id, point, m.Button) {
		return
	}
	a.focusPane(t, id)
	t.raise(id)
	if m.Button == uv.MouseLeft && a.clickRerun(t, id, point) {
		return
	}
	frame, _ := t.frameOf(id, a.workspaceArea())
	content := contentRect(frame)
	if m.Button == uv.MouseLeft && m.Mod.Contains(uv.ModCtrl) && point.In(content) && a.openLinkAt(t, id, point) {
		return
	}
	if !point.In(content) || a.forwardMouse(event) {
		return
	}
	if m.Button == uv.MouseLeft {
		a.startSelection(t, id, point)
	}
}

// startDrag grabs what is under a click on a border: a floating pane's frame (left button moves
// it, right button resizes it) or the divider between two tiles.
func (a *App) startDrag(t *tab, id layout.PaneID, point image.Point, button uv.MouseButton) bool {
	if f := t.floatingPane(id); f != nil && !t.fullscreen {
		edges, onBorder := edgesAt(f.frame, point)
		if !onBorder || (button != uv.MouseLeft && button != uv.MouseRight) {
			return false
		}
		t.focus(id)
		t.raise(id)
		a.drag = &mouseDrag{kind: dragFloatingMove, tab: t, pane: id, grab: point.Sub(f.frame.Min)}
		if button == uv.MouseRight {
			a.drag.kind, a.drag.edges = dragFloatingResize, edges
		}
		return true
	}
	if t.fullscreen || button != uv.MouseLeft {
		return false
	}
	divider, ok := t.tree.DividerAt(a.workspaceArea(), point)
	if ok {
		a.drag = &mouseDrag{kind: dragDivider, tab: t, divider: divider}
	}
	return ok
}

func (a *App) dragDivider(m uv.Mouse) {
	if a.drag.tab.isEmpty() || !a.drag.tab.tree.MoveDivider(a.drag.divider, a.workspaceArea(), image.Pt(m.X, m.Y), minPaneRect) {
		a.drag = nil // the split went away while dragging
		return
	}
	a.drag.tab.resizeViews(a.workspaceArea())
}

// handleWheel over the tab bar changes tab. Elsewhere it goes to a view that takes the mouse,
// or scrolls the terminal's history.
func (a *App) handleWheel(event uv.MouseEvent) {
	switch a.mode {
	case configMode:
		a.wheelConfig(event.Mouse().Button)
		return
	case updatesMode:
		a.wheelUpdates(event.Mouse().Button)
		return
	case infoMode:
		a.wheelInfo(event.Mouse().Button)
		return
	}
	t := a.currentTab()
	if t == nil || (a.mode != normalMode && a.mode != scrollMode) {
		return
	}
	m := event.Mouse()
	selecting := a.selection != nil && a.selection.dragging
	if m.Y == 0 && !selecting {
		a.wheelTabs(m.Button)
		return
	}
	if t.isEmpty() {
		return
	}
	id, ok := t.paneAt(image.Pt(m.X, m.Y), a.workspaceArea())
	if selecting {
		if a.selection.tab != t || t.views[a.selection.pane] == nil {
			a.selection = nil // the selected pane closed or is in another tab
			return
		}
		id, ok = a.selection.pane, true // while selecting, the wheel scrolls the selected pane
	}
	if !ok {
		return
	}
	if a.mode == scrollMode && id != t.focused {
		a.mode = normalMode // the wheel over another pane scrolls that one instead
	}
	a.focusPane(t, id)
	if a.forwardMouse(event) {
		return
	}
	a.wheelScrollback(t, m)
}

func (a *App) wheelConfig(button uv.MouseButton) {
	switch button {
	case uv.MouseWheelUp:
		a.moveConfigSelection(-1)
	case uv.MouseWheelDown:
		a.moveConfigSelection(1)
	}
}

// wheelUpdates scrolls the updates popup's changelog, stopping where its end shows.
func (a *App) wheelUpdates(button uv.MouseButton) {
	last := max(a.updates.lines-a.updates.visible, 0)
	switch button {
	case uv.MouseWheelUp:
		a.updates.first = max(a.updates.first-wheelLines, 0)
	case uv.MouseWheelDown:
		a.updates.first = min(a.updates.first+wheelLines, last)
	}
}

// wheelScrollback scrolls the focused terminal's history, entering scroll mode and leaving it
// back at the live screen.
func (a *App) wheelScrollback(t *tab, m uv.Mouse) {
	s, ok := t.focusedView().(scrollable)
	if !ok || s.ScrollbackLen() == 0 {
		return
	}
	switch m.Button {
	case uv.MouseWheelUp:
		if a.mode == normalMode {
			a.mode, a.scrollOffset = scrollMode, 0
		}
		a.scrollTo(s, a.scrollOffset+wheelLines)
	case uv.MouseWheelDown:
		a.scrollTo(s, a.scrollOffset-wheelLines)
		if a.scrollOffset == 0 {
			a.mode = normalMode
		}
	}
	if a.selection != nil && a.selection.dragging {
		a.selection.mouse = image.Pt(m.X, m.Y)
		a.followSelection() // selecting while scrolling: the end stays under the mouse
	}
}

// forwardMouse passes the event to the focused view when it is over the view's content and the
// view takes mouse events. It reports whether the view got it.
func (a *App) forwardMouse(event uv.MouseEvent) bool {
	switch event.(type) {
	case uv.MouseMotionEvent, uv.MouseReleaseEvent:
		if a.mouseHeld != nil {
			return a.sendHeldMouse(event)
		}
	}
	t := a.currentTab()
	if a.mode != normalMode || t == nil || t.isEmpty() {
		return false
	}
	target, ok := t.focusedView().(mouseAware)
	if !ok {
		return false
	}
	frame, _ := t.frameOf(t.focused, a.workspaceArea())
	content := contentRect(frame)
	m := event.Mouse()
	point := image.Pt(m.X, m.Y)
	if !point.In(content) || !target.WantsMouseAt(point.Sub(content.Min)) {
		return false
	}
	target.SendMouse(relativeTo(event, content.Min))
	if _, click := event.(uv.MouseClickEvent); click {
		a.mouseHeld = &heldMouse{tab: t, pane: t.focused}
	}
	return true
}

// mouseAnywhere views take a held button's motion and release wherever the pointer is, even past
// their own cells: the inspect leaves a card where it was when it is let go off the chart.
type mouseAnywhere interface{ mouseAnywhere() }

func (p *inspectPanel) mouseAnywhere() {}

// sendHeldMouse gives the pane a button was pressed on the motion or the release, at the point
// nearest the pointer inside it, or where it is for a mouseAnywhere view; the release ends the
// hold. It tells whether the pane got it.
func (a *App) sendHeldMouse(event uv.MouseEvent) bool {
	h := a.mouseHeld
	if _, release := event.(uv.MouseReleaseEvent); release {
		a.mouseHeld = nil
	}
	target, ok := h.tab.views[h.pane].(mouseAware)
	frame, placed := h.tab.frameOf(h.pane, a.workspaceArea())
	if !ok || !placed {
		a.mouseHeld = nil // the pane closed while the button was down
		return false
	}
	content := contentRect(frame)
	m := event.Mouse()
	if content.Empty() {
		return false
	}
	if _, anywhere := target.(mouseAnywhere); !anywhere {
		m.X = min(max(m.X, content.Min.X), content.Max.X-1) // a program reads only its own cells
		m.Y = min(max(m.Y, content.Min.Y), content.Max.Y-1)
	}
	switch event.(type) {
	case uv.MouseReleaseEvent:
		event = uv.MouseReleaseEvent(m)
	default:
		event = uv.MouseMotionEvent(m)
	}
	target.SendMouse(relativeTo(event, content.Min))
	return true
}

// relativeTo moves the event's position to be relative to origin, keeping its kind.
func relativeTo(event uv.MouseEvent, origin image.Point) uv.MouseEvent {
	m := event.Mouse()
	m.X, m.Y = m.X-origin.X, m.Y-origin.Y
	switch event.(type) {
	case uv.MouseClickEvent:
		return uv.MouseClickEvent(m)
	case uv.MouseReleaseEvent:
		return uv.MouseReleaseEvent(m)
	case uv.MouseMotionEvent:
		return uv.MouseMotionEvent(m)
	}
	return uv.MouseWheelEvent(m)
}
