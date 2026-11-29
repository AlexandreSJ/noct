package app

import (
	"image"
	"slices"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/pty"
)

// A flow's terminal shows in the inspect (t) and, mirrored, in panes (T): each draws the same
// terminal and sends it the keys, so a run started from any of them goes on in all, and a prompt
// is answered from any. The terminal has one size, that of where it was last focused; elsewhere
// it is drawn at that size.

// terminalMirror is a pane that shows a flow's terminal. Closing it leaves the terminal and its
// run as they are.
type terminalMirror struct {
	*runView
	app *App
	run *flowRun
	id  layout.PaneID
}

func (m *terminalMirror) Draw(screen uv.Screen, area uv.Rectangle) {
	m.app.fitWhereFocused(m.run, m, area)
	m.runView.Draw(screen, area)
}

// Resize leaves the size to the focus: a mirror off focus does not take the terminal's.
func (m *terminalMirror) Resize(pty.Size) {}

func (m *terminalMirror) Close() {}

// SendKey gives the terminal the key, but the keys that close an ended run close the mirror.
func (m *terminalMirror) SendKey(key uv.KeyPressEvent) {
	if !m.running && slices.Contains([]string{"enter", "esc", "q", "ctrl+d"}, key.String()) {
		m.app.detachView(m.id)
		return
	}
	m.runView.SendKey(key)
}

// fitWhereFocused sizes the flow's terminal to area when holder, the inspect or a mirror drawing
// it there, has the focus.
func (a *App) fitWhereFocused(run *flowRun, holder view, area image.Rectangle) {
	t := a.currentTab()
	if t == nil || t.focusedView() != holder {
		return
	}
	if size := (pty.Size{Cols: area.Dx(), Rows: area.Dy()}); size != run.view.size {
		run.view.Resize(size)
	}
}

// mirrorTerminal shows the flow's terminal in a pane beside the focused one; a pane already
// showing it gets the focus.
func (a *App) mirrorTerminal(name string) {
	run := a.flowTerminal(name)
	if ids := a.mirrorsOf(run); len(ids) > 0 {
		a.bringPane(ids[0])
		return
	}
	a.openPanel(func(id layout.PaneID, _ image.Rectangle) (view, error) {
		return &terminalMirror{runView: run.view, app: a, run: run, id: id}, nil
	})
}

// mirrorsOf are the panes that show the flow's terminal, in any session.
func (a *App) mirrorsOf(run *flowRun) []layout.PaneID {
	var ids []layout.PaneID
	for _, s := range a.sessions {
		for _, t := range s.tabs {
			for id, v := range t.views {
				if m, ok := v.(*terminalMirror); ok && m.run == run {
					ids = append(ids, id)
				}
			}
		}
	}
	slices.Sort(ids)
	return ids
}
