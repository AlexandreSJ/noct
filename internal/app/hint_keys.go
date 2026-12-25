package app

import (
	"image"
	"slices"
	"strings"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/layout"
)

// The keys of a footer are clickable: footer marks each key of its hints with characters that
// take no cell, drawText notes where each marked key lands, and a click there presses the key, as
// typing it would, in the popup or the pane that drew it. The mouse over one lights it as a
// list's row. An emphasized part of a footer, as the updates' c check, shows its key in the
// accent and its words in the text's color instead of the footer's dimmed one.

const (
	keyOpen   = "\u2060"
	keyClose  = "\u2061"
	emphOpen  = "\u2062"
	emphClose = "\u2063"
)

var hintMarks = strings.NewReplacer(keyOpen, "", keyClose, "", emphOpen, "", emphClose, "")

// stripMarks is text with no marks, as a hint is.
func stripMarks(text string) string { return hintMarks.Replace(text) }

func markKey(key string) string { return keyOpen + key + keyClose }

func markEach(keys []string) []string {
	marked := make([]string, len(keys))
	for i, key := range keys {
		marked[i] = markKey(key)
	}
	return marked
}

// emphasize marks a part of a footer, its key and words, to stand out from the rest.
func emphasize(part string) string { return emphOpen + part + emphClose }

// markEsc marks esc where a part of a footer starts with it: footers write it without braces, as
// "esc cancel", since it is no action's key.
func markEsc(hints string) string {
	parts := strings.Split(hints, "  ")
	for i, part := range parts {
		if part == "esc" || strings.HasPrefix(part, "esc ") {
			parts[i] = markKey("esc") + strings.TrimPrefix(part, "esc")
		}
	}
	return strings.Join(parts, "  ")
}

// footerText is footer for keys no context holds, written as they are, as the run view's.
func footerText(text string) string {
	var a App
	return a.footer("", text)
}

// hintSpot is where a footer's key was drawn, the key, and what drew it: a popup, or a pane.
type hintSpot struct {
	rect  image.Rectangle
	key   string
	popup bool
	pane  layout.PaneID
}

// hintScreen is the screen a frame is drawn on, which keeps where footers' keys land.
type hintScreen struct {
	uv.Screen
	app *App
}

// hintRecorder is a screen that keeps footers' keys, itself or the screen it draws on.
type hintRecorder interface {
	hintRecorder() *hintScreen
}

func (s *hintScreen) hintRecorder() *hintScreen { return s }

func recorderOf(screen uv.Screen) *hintScreen {
	if r, ok := screen.(hintRecorder); ok {
		return r.hintRecorder()
	}
	return nil
}

// hintReader follows the marks of one text drawn by drawText: where a key starts and its name,
// the modifiers a group written together shares, and whether the text is emphasized.
type hintReader struct {
	rec            *hintScreen
	inKey, inEmph  bool
	start, lastEnd int
	key            strings.Builder
	shared         string
}

func newHintReader(screen uv.Screen) *hintReader {
	return &hintReader{rec: recorderOf(screen), lastEnd: -1}
}

// mark reads a mark at x on row y: a key that closes is kept where it was drawn.
func (r *hintReader) mark(mark string, x, y int) {
	switch mark {
	case keyOpen:
		r.inKey, r.start = true, x
		r.key.Reset()
	case keyClose:
		r.inKey = false
		name := r.key.String()
		if r.start == r.lastEnd && !strings.Contains(name, "+") {
			name = r.shared + name // the ↓ of shift+↑↓
		} else {
			r.shared = keyModifiers(name)
		}
		r.lastEnd = x
		if r.rec != nil && x > r.start {
			r.rec.add(image.Rect(r.start, y, x, y+1), keyName(name))
		}
	case emphOpen:
		r.inEmph = true
	case emphClose:
		r.inEmph = false
	}
}

// see notes a character drawn, part of a key's name while a key is open.
func (r *hintReader) see(grapheme string) {
	if r.inKey {
		r.key.WriteString(grapheme)
	}
}

// style is how a character shows: emphasized, a key in the accent and words in the text's color.
func (r *hintReader) style(style uv.Style) uv.Style {
	if !r.inEmph || r.rec == nil {
		return style
	}
	if r.inKey {
		return r.rec.app.palette.focusedTitle
	}
	return r.rec.app.palette.panelText
}

func isHintMark(grapheme string) bool {
	return grapheme == keyOpen || grapheme == keyClose || grapheme == emphOpen || grapheme == emphClose
}

// add keeps a key drawn in rect, with what is being drawn: a popup or a pane.
func (s *hintScreen) add(rect image.Rectangle, key string) {
	if _, ok := keyEvent(key); !ok {
		return
	}
	a := s.app
	a.hintSpots = append(a.hintSpots, hintSpot{rect: rect, key: key, popup: a.drawingPopup, pane: a.drawingPane})
}

// keyName is the key a footer writes as name: the arrows and del as the keys they are.
func keyName(name string) string {
	mods := keyModifiers(name)
	switch bare := strings.TrimPrefix(name, mods); bare {
	case "↑", "↓", "←", "→", "del":
		return mods + map[string]string{"↑": "up", "↓": "down", "←": "left", "→": "right", "del": "delete"}[bare]
	}
	return name
}

// hintSpotAt is the footer's key at point that a click there would press: a popup's while one is
// open, else the one of the pane shown at point.
func (a *App) hintSpotAt(point image.Point) (hintSpot, bool) {
	popup := isPopupMode(a.mode)
	var pane layout.PaneID
	if !popup {
		t := a.currentTab()
		if t == nil || t.isEmpty() || a.showsHome() {
			return hintSpot{}, false
		}
		id, ok := t.paneAt(point, a.workspaceArea())
		if !ok {
			return hintSpot{}, false
		}
		pane = id
	}
	for _, spot := range slices.Backward(a.hintSpots) {
		if point.In(spot.rect) && spot.popup == popup && (popup || spot.pane == pane) {
			return spot, true
		}
	}
	return hintSpot{}, false
}

// pressHintAt presses the footer's key clicked, in its popup, or in its pane, which it focuses
// first. It tells whether there was a key at point.
func (a *App) pressHintAt(point image.Point) bool {
	spot, ok := a.hintSpotAt(point)
	if !ok {
		return false
	}
	key, _ := keyEvent(spot.key)
	if !spot.popup {
		t := a.currentTab()
		if a.mode == scrollMode && spot.pane != t.focused {
			a.mode = normalMode
		}
		a.focusPane(t, spot.pane)
		t.raise(spot.pane)
	}
	a.handleKey(key)
	return true
}

// hoverPane is the pane a hovered key lights for: the popup's, or its own.
func (spot hintSpot) hoverPane() layout.PaneID {
	if spot.popup {
		return popupPane
	}
	return spot.pane
}
