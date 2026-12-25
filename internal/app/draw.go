package app

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/theme"
)

func (a *App) render() error {
	a.applyMouseMode() // the home follows every motion; leaving it or coming back switches
	a.placeCursor()
	if err := a.screen.Display(uv.DrawableFunc(a.draw)); err != nil {
		return fmt.Errorf("drawing screen: %w", err)
	}
	return nil
}

func (a *App) draw(screen uv.Screen, area uv.Rectangle) {
	screen = &hintScreen{Screen: screen, app: a}
	a.hintSpots = a.hintSpots[:0]
	at, shot := a.now(), a.takeShot()
	if shot.tab != nil {
		a.seen(shot.focused) // a pane in focus on screen has no activity to tell
	}
	a.startAnimations(a.lastShot, shot, at)
	a.lastShot = shot
	if a.palette.background != nil {
		fillRect(screen, area, uv.Style{Bg: a.palette.background})
	}
	a.drawTabBar(screen)
	if a.showsHome() {
		a.drawHome(screen)
	} else {
		a.drawPanes(screen, a.currentTab())
		if a.mode == normalMode {
			a.drawRowHovers(screen, at)
		}
	}
	a.drawAnimations(screen, at)
	a.drawOverlay(screen, at)
	if a.mode != normalMode {
		a.drawRowHovers(screen, at) // over the popup the rows are in
		a.drawPopupSelection(screen)
	}
	a.recordFrame(screen)
}

func (a *App) drawModeOverlay(screen uv.Screen) {
	switch a.mode {
	case commandMode:
		a.drawShortcutsPopup(screen, "commands", "commands", commandShortcuts, a.shortcutNote())
	case moveMode:
		a.drawShortcutsPopup(screen, "move", "move", moveShortcuts, "")
	case tabMoveMode:
		a.drawShortcutsPopup(screen, "move tab", "move-tab", tabMoveShortcuts, "")
	case resizeMode:
		a.drawShortcutsPopup(screen, "resize", "resize", resizeShortcuts, "")
	case choiceMode:
		a.drawChoice(screen)
	case promptMode:
		a.drawPrompt(screen)
	case configMode:
		a.drawConfigPanel(screen)
	case confirmMode:
		a.drawConfirm(screen)
	case formMode:
		a.drawForm(screen)
	case scriptFormMode:
		a.drawScriptForm(screen)
	case finderMode:
		a.drawFinder(screen)
	case infoMode:
		a.drawInfo(screen)
	case mcpMode:
		a.drawMCP(screen)
	case agentsMode:
		a.drawAgents(screen)
	case sessionsMode:
		a.drawSessions(screen)
	case updatesMode:
		a.drawUpdates(screen)
	case colorsMode:
		a.drawColors(screen)
	case templateSaveMode:
		a.drawTemplateSave(screen)
	case templatesMode:
		a.drawTemplates(screen)
	case setupMode:
		a.drawSetup(screen)
	}
}

func (a *App) drawPanes(screen uv.Screen, t *tab) {
	a.paneTitles = map[layout.PaneID]image.Rectangle{}
	for _, placed := range t.visible(a.workspaceArea()) {
		a.drawPlacedPane(screen, t, placed)
	}
}

// drawPlacedPane draws one pane in its frame, in its own colors: folded to its title in a stack,
// scrolled back in scroll mode, or its view as it is, with the box asking to run its command
// again over it.
func (a *App) drawPlacedPane(screen uv.Screen, t *tab, placed placedPane) {
	id, frame := placed.id, placed.frame
	pal := a.palette.forPane(t.paneColors[id])
	viewScreen := screen
	if pal.background != nil || pal.text != nil || pal.ansi != nil {
		viewScreen = themedScreen{Screen: screen, background: pal.background, text: pal.text, ansi: pal.ansi}
	}
	fillRect(screen, frame, uv.Style{Bg: pal.background}) // floating panes cover what is below
	lineStyle, titleStyle := pal.unfocusedFrame, pal.unfocusedTitle
	switch {
	case id == t.focused:
		lineStyle, titleStyle = pal.focusedFrame, pal.focusedTitle
	case a.hoverTarget == paneHoverName(id):
		titleStyle = pal.focusedTitle
	}
	title := a.paneTitle(t, id)
	if !t.fullscreen && t.tree.Folded(id) {
		a.paneTitles[id] = drawFoldedPane(screen, frame, title, lineStyle, titleStyle)
		return
	}
	var status []string
	if t.fullscreen {
		status = append(status, "⛶ fullscreen")
	}
	scrolled, isScrollable := t.views[id].(scrollable)
	if id == t.focused && a.mode == scrollMode && isScrollable {
		status = append(status, a.scrollPosition())
		a.paneTitles[id] = drawFrameStatus(screen, frame, title, strings.Join(status, "  "), lineStyle, titleStyle)
		a.drawExits(screen, t, frame, lineStyle)
		scrolled.DrawScrolled(viewScreen, contentRect(frame), a.scrollOffset)
		a.highlightSelection(screen, t, id)
		return
	}
	if f, filtered := a.paneFilters[id]; filtered {
		status = append(status, "filter: "+f.text)
	}
	a.paneTitles[id] = drawFrameStatus(screen, frame, title, strings.Join(status, "  "), lineStyle, titleStyle)
	a.drawExits(screen, t, frame, lineStyle)
	a.drawingPane = id
	if !a.drawFiltered(viewScreen, t.views[id], id, contentRect(frame)) {
		t.views[id].Draw(viewScreen, contentRect(frame))
	}
	a.drawingPane = 0
	a.drawRerun(screen, t, id)
	a.highlightSelection(screen, t, id)
}

// themedScreen gives cells that use the terminal's default colors the theme's colors instead.
type themedScreen struct {
	uv.Screen
	background color.Color
	text       color.Color
	ansi       *[theme.ANSICount]color.Color
}

func (s themedScreen) hintRecorder() *hintScreen { return recorderOf(s.Screen) }

func (s themedScreen) SetCell(x, y int, cell *uv.Cell) {
	if cell == nil {
		s.Screen.SetCell(x, y, cell)
		return
	}
	themed := *cell // the cell belongs to the pane's screen and must not change
	themed.Style.Fg = s.colorOf(themed.Style.Fg, s.text)
	themed.Style.Bg = s.colorOf(themed.Style.Bg, s.background)
	themed.Style.UnderlineColor = s.colorOf(themed.Style.UnderlineColor, nil)
	s.Screen.SetCell(x, y, &themed)
}

// colorOf is the color a program asked for as the theme draws it: unset, the default given; one of
// the terminal's 16, the theme's, when it has one.
func (s themedScreen) colorOf(c, unset color.Color) color.Color {
	n := -1
	switch c := c.(type) {
	case nil:
		return unset
	case ansi.BasicColor:
		n = int(c)
	case ansi.IndexedColor:
		n = int(c)
	}
	if s.ansi != nil && n >= 0 && n < theme.ANSICount && s.ansi[n] != nil {
		return s.ansi[n]
	}
	return c
}

// placeCursor puts the real cursor where the focused program has it, or hides it. Showing or
// hiding is sent only when it changes: a program redrawing a spinner would blink it otherwise.
func (a *App) placeCursor() {
	t := a.currentTab()
	if t == nil || t.isEmpty() || a.mode != normalMode && a.mode != commandMode && a.mode != moveMode {
		a.hideCursor()
		return
	}
	if _, filtered := a.paneFilters[t.focused]; filtered {
		a.hideCursor() // the program's cursor is on a line the filter may not show
		return
	}
	position, visible := t.focusedView().Cursor()
	frame, _ := t.frameOf(t.focused, a.workspaceArea())
	content := contentRect(frame)
	cursor := content.Min.Add(position)
	if !visible || !cursor.In(content) {
		a.hideCursor()
		return
	}
	_ = a.screen.SetCursorPosition(cursor.X, cursor.Y)
	if !a.screen.CursorVisible() {
		_ = a.screen.ShowCursor()
	}
}

func (a *App) hideCursor() {
	if a.screen.CursorVisible() {
		_ = a.screen.HideCursor() // cursor visibility is cosmetic
	}
}

// drawTabBarStatus shows, right-aligned, the latest message: a problem in the theme's attention
// color, a notice in its accent. Modes are not named there: their popups and titles say it.
// After it come noct's version, with a newer one in the accent, and the session's name.
func (a *App) drawTabBarStatus(screen uv.Screen, minX int) {
	text, style := a.statusParts()
	version, news := a.versionTabBarLabel()
	label := a.sessionTabBarLabel()
	x := max(a.size.X-ansi.StringWidth(text+version+news+label), minX)
	x = drawText(screen, x, 0, a.size.X, text, style)
	x = drawText(screen, x, 0, a.size.X, version, a.palette.tab)
	x = drawText(screen, x, 0, a.size.X, news, a.palette.focusedTitle)
	drawText(screen, x, 0, a.size.X, label, a.palette.tab)
}

// versionTabBarLabel is noct's version and, once there is one, the newer release: out, or
// installed and waiting for a restart.
func (a *App) versionTabBarLabel() (version, news string) {
	version = " noct " + a.version + " "
	if a.updates.installed != "" {
		return version, a.updates.installed + " ready: restart "
	}
	if newest, ok := a.newestRelease(); ok {
		return version, "↑ " + newest.Version + " "
	}
	return version, ""
}

// sessionTabBarLabel names the session on screen, once there is more than one to tell apart.
func (a *App) sessionTabBarLabel() string {
	if len(a.sessions) < 2 {
		return ""
	}
	return " ◆ " + a.session.name + " "
}

func (a *App) statusParts() (text string, style uv.Style) {
	style = a.palette.status
	switch {
	case a.statusMessage != "":
		text = " " + a.statusMessage + " "
	case a.lockHint:
		text, style = " "+a.unlockKeys()+" unlock ", a.palette.activeTab
	case a.notice != "":
		text, style = " "+a.notice+" ", a.palette.focusedTitle
	case len(a.approvals) > 0:
		text = fmt.Sprintf(" ⚑ %d waiting for approval: %s ", len(a.approvals), a.prefix.String()+" "+a.hint("commands", "{y}"))
	}
	return text, style
}

// tabBarStatus is what drawTabBarStatus shows, for the tab bar to leave room for it.
func (a *App) tabBarStatus() string {
	text, _ := a.statusParts()
	version, news := a.versionTabBarLabel()
	return text + version + news + a.sessionTabBarLabel()
}

func (a *App) tabLabel(t *tab) string {
	if t.name != "" {
		return t.name
	}
	return a.viewTitle(t, t.focused)
}

func (a *App) viewTitle(t *tab, id layout.PaneID) string {
	if t.isEmpty() {
		return "noct"
	}
	if name := t.paneNames[id]; name != "" {
		return name
	}
	if title := t.views[id].Title(); title != "" {
		return title
	}
	return filepath.Base(a.shellArgv[0])
}

// paneTitle is a pane's title on its frame: a shell that set no title of its own also tells the
// folder it is in.
func (a *App) paneTitle(t *tab, id layout.PaneID) string {
	title := a.viewTitle(t, id)
	teller, ok := t.views[id].(directoryTeller)
	if !ok || a.shells[id] == nil || t.paneNames[id] != "" || t.views[id].Title() != "" {
		return title
	}
	if dir := teller.Dir(); dir != "" {
		return title + " · " + underHome(dir)
	}
	return title
}

// underHome writes a folder in the home folder from ~.
func underHome(dir string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return dir
	}
	if dir == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(dir, home+string(filepath.Separator)); ok {
		return "~/" + rest
	}
	return dir
}

// drawFoldedPane draws a pane folded to its title, telling where the title is.
func drawFoldedPane(screen uv.Screen, frame image.Rectangle, title string, lineStyle, titleStyle uv.Style) image.Rectangle {
	if frame.Empty() {
		return image.Rectangle{}
	}
	for x := frame.Min.X; x < frame.Max.X; x++ {
		setRune(screen, x, frame.Min.Y, "─", lineStyle)
	}
	end := drawText(screen, frame.Min.X+2, frame.Min.Y, frame.Max.X-1, " ▸ "+title+" ", titleStyle)
	return image.Rect(frame.Min.X+2, frame.Min.Y, end, frame.Min.Y+1)
}

func drawFrame(screen uv.Screen, frame image.Rectangle, title string, lineStyle, titleStyle uv.Style) {
	drawFrameStatus(screen, frame, title, "", lineStyle, titleStyle)
}

// drawFrameStatus draws a frame with a status, such as the scroll position, at the right of its
// top line, telling where the title is.
func drawFrameStatus(screen uv.Screen, frame image.Rectangle, title, status string, lineStyle, titleStyle uv.Style) image.Rectangle {
	if frame.Dx() < 2 || frame.Dy() < 2 {
		return image.Rectangle{}
	}
	right, bottom := frame.Max.X-1, frame.Max.Y-1
	titleArea := drawTitleLine(screen, frame.Min.X+1, right, frame.Min.Y, title, status, lineStyle, titleStyle)
	for x := frame.Min.X + 1; x < right; x++ {
		setRune(screen, x, bottom, "─", lineStyle)
	}
	for y := frame.Min.Y + 1; y < bottom; y++ {
		setRune(screen, frame.Min.X, y, "│", lineStyle)
		setRune(screen, right, y, "│", lineStyle)
	}
	setRune(screen, frame.Min.X, frame.Min.Y, "┌", lineStyle)
	setRune(screen, right, frame.Min.Y, "┐", lineStyle)
	setRune(screen, frame.Min.X, bottom, "└", lineStyle)
	setRune(screen, right, bottom, "┘", lineStyle)
	return titleArea
}

// drawExits dashes, in fullscreen, the middle of each side of the frame that has a pane beyond
// it, a cell of line and a cell of gap in turn, so the focus keys show where they lead. Only cells
// still holding the plain line change: the title and the status stay over it. The config's
// fullscreen hint turns it off.
func (a *App) drawExits(screen uv.Screen, t *tab, frame image.Rectangle, lineStyle uv.Style) {
	if !t.fullscreen || !a.config.Appearance.FullscreenHint || frame.Dx() < 3 || frame.Dy() < 3 {
		return
	}
	right, bottom := frame.Max.X-1, frame.Max.Y-1
	sides := []struct {
		heading layout.Heading
		fixed   int
		across  bool // the side runs across the frame, from left to right
	}{
		{layout.Left, frame.Min.X, false}, {layout.Right, right, false},
		{layout.Up, frame.Min.Y, true}, {layout.Down, bottom, true},
	}
	for _, side := range sides {
		if _, ok := a.neighbor(t, side.heading); !ok {
			continue
		}
		if side.across {
			from, to := exitSpan(frame.Min.X+1, right)
			for x := from + 1; x < to; x += 2 {
				gapCell(screen, x, side.fixed, "─", lineStyle)
			}
			continue
		}
		from, to := exitSpan(frame.Min.Y+1, bottom)
		for y := from + 1; y < to; y += 2 {
			gapCell(screen, side.fixed, y, "│", lineStyle)
		}
	}
}

// exitSpan is the middle third of the cells from start up to end, at least 3 cells long. Its
// length is odd, so the dashes begin and end with line.
func exitSpan(start, end int) (from, to int) {
	cells := end - start
	length := min(max(cells/3, 3), cells)
	if length%2 == 0 {
		length--
	}
	from = start + (cells-length)/2
	return from, from + length
}

// gapCell blanks the cell when it holds the plain line.
func gapCell(screen uv.Screen, x, y int, plain string, style uv.Style) {
	if cell := screen.CellAt(x, y); cell != nil && cell.Content == plain {
		setRune(screen, x, y, " ", style)
	}
}

// drawTitleLine draws a frame's line from x up to maxX, with the title near its start and the
// status near its end. The title gives way to the status, cut with "…".
func drawTitleLine(screen uv.Screen, x, maxX, y int, title, status string, lineStyle, titleStyle uv.Style) image.Rectangle {
	for column := x; column < maxX; column++ {
		setRune(screen, column, y, "─", lineStyle)
	}
	titleEnd := maxX - 1
	if status != "" {
		status = " " + status + " "
		start := max(maxX-1-ansi.StringWidth(status), x+1)
		drawText(screen, start, y, maxX-1, status, titleStyle)
		titleEnd = start - 1
	}
	if room := titleEnd - x - 3; title != "" && room > 0 {
		end := drawText(screen, x+1, y, titleEnd, " "+ansi.Truncate(title, room, "…")+" ", titleStyle)
		return image.Rect(x+1, y, end, y+1)
	}
	return image.Rectangle{}
}

func fillRect(screen uv.Screen, area image.Rectangle, style uv.Style) {
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			setRune(screen, x, y, " ", style)
		}
	}
}

func setRune(screen uv.Screen, x, y int, content string, style uv.Style) {
	screen.SetCell(x, y, &uv.Cell{Content: content, Width: 1, Style: style})
}

// drawText writes text from column x up to maxX, cutting it at a grapheme boundary.
// It returns the column right after the last cell written.
func drawText(screen uv.Screen, x, y, maxX int, text string, style uv.Style) int {
	var marks *hintReader // a footer's keys, read only in the texts that mark them
	for text != "" {
		grapheme, width := ansi.FirstGraphemeCluster(text, ansi.GraphemeWidth)
		text = text[len(grapheme):]
		if width == 0 {
			if isHintMark(grapheme) {
				if marks == nil {
					marks = newHintReader(screen)
				}
				marks.mark(grapheme, x, y)
			}
			continue
		}
		if x+width > maxX {
			break
		}
		cell := uv.Cell{Content: grapheme, Width: width, Style: style}
		if marks != nil {
			marks.see(grapheme)
			cell.Style = marks.style(style)
		}
		screen.SetCell(x, y, &cell)
		x += width
	}
	return x
}

// maxHintRows is the most rows a line of hints wraps to; past them, the last row is cut with "…".
const maxHintRows = 4

// wrapHints breaks a line of hints into at most maxLines lines width wide, between hints (two
// spaces apart) so no key is parted from what it does; a hint wider than a line breaks between its
// words. What is left past the last line is cut with "…".
func wrapHints(hints string, width, maxLines int) []string {
	width = max(width, 1)
	var packed []string
	line := ""
	for _, hint := range strings.Split(hints, "  ") {
		switch {
		case line == "":
			line = hint
		case ansi.StringWidth(line+"  "+hint) > width:
			packed, line = append(packed, line), hint
		default:
			line += "  " + hint
		}
	}
	packed = append(packed, line)
	var lines []string
	for _, line := range packed {
		lines = append(lines, strings.Split(ansi.Wrap(line, width, ""), "\n")...)
	}
	if len(lines) > maxLines {
		rest := strings.Join(lines[maxLines-1:], " ")
		lines = append(lines[:maxLines-1], ansi.Truncate(rest, width, "…"))
	}
	return lines
}

// drawHints writes hints on the last rows of area, broken into lines where they would be cut, and
// returns how many rows they took.
func drawHints(screen uv.Screen, area image.Rectangle, hints string, style uv.Style) int {
	lines := wrapHints(hints, area.Dx()-1, maxHintRows)
	for i, line := range lines {
		drawText(screen, area.Min.X+1, area.Max.Y-len(lines)+i, area.Max.X, line, style)
	}
	return len(lines)
}

// moreHintRows are the rows hints take in a popup width wide past the one each popup keeps.
func moreHintRows(hints string, width int) int {
	return len(wrapHints(hints, width-5, maxHintRows)) - 1
}

// drawTextCut is drawText that ends a text too long for its room with "…", to show it goes on.
func drawTextCut(screen uv.Screen, x, y, maxX int, text string, style uv.Style) int {
	if ansi.StringWidth(text) > maxX-x {
		text = ansi.Truncate(text, max(maxX-x, 0), "…")
	}
	return drawText(screen, x, y, maxX, text, style)
}
