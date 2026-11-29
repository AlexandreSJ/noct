package app

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"time"

	"github.com/AlexandreSJ/noct/internal/flow"
	"github.com/AlexandreSJ/noct/internal/ipc"
	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/pty"
)

// paneEnv names, for a flow's run, its pane: where the panes its steps ask for open.
const paneEnv = "NOCT_PANE"

// openRequestedPane opens a flow step's pane beside the run that asks. A step that waits gets the
// focus and its exit code when it ends; one in the background is answered at once.
func (a *App) openRequestedPane(c connection) {
	req := c.hello.Pane
	answer := func(exit ipc.Exit) {
		_ = c.conn.SendJSON(ipc.KindExit, exit) // a run that stopped listening has nothing to learn
		_ = c.conn.Close()
	}
	if req == nil {
		answer(ipc.Exit{Reason: "no pane was asked for"})
		return
	}
	t, near := a.tabOfPane(layout.PaneID(req.Near))
	if t == nil && a.flowRunOf(layout.PaneID(req.Near)) != nil && a.currentTab() != nil {
		t = a.currentTab() // a run out of sight opens its steps' panes where the user is
	}
	if t == nil {
		a.openEmptyTab()
		t, near = a.currentTab(), 0
	}
	start := a.requestedPaneStarter(req, answer)
	var err error
	if t.isEmpty() {
		if err = a.openFirstPane(t, a.newPaneID(), start); err != nil {
			a.session.removeTabIfEmpty(t)
		}
	} else {
		err = a.openPanelBeside(t, orTile(t, near), a.newPaneID(), start)
	}
	switch {
	case err != nil:
		answer(ipc.Exit{Reason: err.Error()})
	case !req.Wait:
		if near != 0 {
			a.focusPane(t, near)
		}
		answer(ipc.Exit{Reason: ipc.PaneOpened})
	}
}

// stoppable is a program that can be stopped: SIGTERM, then SIGKILL after grace.
type stoppable interface {
	Stop(grace time.Duration)
}

// requestedPaneStarter starts a step's command as a run view; a step that waits is answered with
// its exit code when it ends, and stopped when it runs past its timeout.
func (a *App) requestedPaneStarter(req *ipc.PaneRequest, answer func(ipc.Exit)) viewStarter {
	argv := append(slices.Clone(a.shellArgv), "-c", req.Command)
	title := orDefault(req.Title, "step")
	dir := orDefault(req.Dir, a.workDir)
	return func(id layout.PaneID, frame image.Rectangle) (view, error) {
		run := func(size pty.Size, onExit func(int)) (view, error) {
			p := program{argv: argv, dir: dir, logName: "step-" + title}
			var timeout *time.Timer
			p.onExit = func(code int) {
				if timeout != nil {
					timeout.Stop()
				}
				if req.Wait {
					answer(ipc.Exit{Reason: ipc.PaneExited, Code: code})
				}
				onExit(code)
			}
			v, err := a.launch(p, size)
			if target, ok := v.(stoppable); ok && err == nil && req.Wait && req.Timeout > 0 {
				timeout = time.AfterFunc(req.Timeout, func() { target.Stop(flow.StopGrace) })
			}
			return v, err
		}
		return newRunView(title, &a.palette, run, func() { a.detachView(id) }, contentSize(frame), dir)
	}
}

// showPane brings a flow's run to the screen and focuses it, for a prompt that waits for the
// user's answer there.
func (a *App) showPane(args paneArgs) error {
	if run := a.flowRunOf(layout.PaneID(args.Pane)); run != nil {
		a.flowRunWaits(run)
		return nil
	}
	s, t := a.paneOwner(layout.PaneID(args.Pane))
	if t == nil {
		return fmt.Errorf("there is no pane %d", args.Pane)
	}
	id := layout.PaneID(args.Pane)
	if s != a.session {
		a.switchSession(s)
	}
	a.session.activeTab = slices.Index(a.session.tabs, t)
	a.focusPane(t, id)
	a.notice = a.viewTitle(t, id) + " waits for your answer"
	return nil
}

// tabOfPane finds the tab a pane is in, in any session.
func (a *App) tabOfPane(id layout.PaneID) (*tab, layout.PaneID) {
	if _, t := a.paneOwner(id); t != nil {
		return t, id
	}
	return nil, 0
}

func (a *App) paneOwner(id layout.PaneID) (*session, *tab) {
	for _, s := range a.sessions {
		for _, t := range s.tabs {
			if _, ok := t.views[id]; ok {
				return s, t
			}
		}
	}
	return nil, nil
}

// orTile is the pane when it is a tile of the tab, or the tile a new pane would split.
func orTile(t *tab, id layout.PaneID) layout.PaneID {
	if t.tree.Contains(id) {
		return id
	}
	return t.tiledFocus()
}

func paneEnvFor(id layout.PaneID) string {
	return paneEnv + "=" + strconv.Itoa(int(id))
}
