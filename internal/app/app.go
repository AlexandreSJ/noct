// Package app is noct's workspace, run by the daemon: the home screen, tabs of panes, noct mode,
// the render loop and the terminal attached to it.
package app

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/config"
	"github.com/AlexandreSJ/noct/internal/flow"
	"github.com/AlexandreSJ/noct/internal/ipc"
	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/logstore"
	"github.com/AlexandreSJ/noct/internal/pty"
	"github.com/AlexandreSJ/noct/internal/script"
	saved "github.com/AlexandreSJ/noct/internal/session"
	"github.com/AlexandreSJ/noct/internal/theme"
	"github.com/AlexandreSJ/noct/internal/update"
)

// frameInterval caps rendering at about 60 frames per second; output only marks the screen dirty.
const frameInterval = time.Second / 60

// pruneInterval is how often logs past the configured limits are deleted while noct runs.
const pruneInterval = time.Hour

type App struct {
	// client is the attached terminal and screen draws on it; both are nil while detached.
	client *client
	screen *uv.TerminalScreen
	size   image.Point

	// session is the one on screen, among sessions, the most recently used first.
	session  *session
	sessions []*session
	nextPane layout.PaneID
	// shells are the panes running the user's shell, which a session opens again.
	shells map[layout.PaneID]*shell
	// flowRuns are the flows' runs out of sight, by flow (flow_runs.go).
	flowRuns map[string]*flowRun
	// sessionsPath keeps the sessions; sessionsSaved is what it holds, to write only changes.
	sessionsPath  string
	sessionsSaved saved.File
	// sessionRows are the sessions popup's rows, fixed while it is open; sessionSelected is its row.
	sessionRows     []*session
	sessionSelected int
	// sessionFilter keeps the rows whose names hold it, ignoring case; prefix+o clears it.
	sessionFilter string

	config     config.Config
	configPath string
	prefix     prefixKey
	shortcut   directShortcut
	keymap     keymap
	palette    palette

	mode      mode
	drag      *mouseDrag
	selection *textSelection
	// mouseHeld is the pane a button is down on; lastMouse is where the pointer last was inside
	// the window, where a drag whose release noct never saw ends.
	mouseHeld   *heldMouse
	lastMouse   image.Point
	configPanel configPanel
	prompt      textPrompt
	confirm     confirmation
	choice      choice
	form        paramsForm
	scriptForm  scriptForm
	// formsOpened counts script forms, so an editor exiting late finds the form it belongs to.
	formsOpened   int
	finder        finder
	info          infoPopup
	scrollOffset  int
	statusMessage string
	// notice is news that is not a problem, such as a copy done; it shows in the theme's accent.
	notice   string
	quitting bool
	// locked leaves the keys of noct's commands to the programs, but for moving around.
	locked bool
	// lockHint tells, after a command the lock held back, how to unlock.
	lockHint bool

	intro *intro
	// introHeldUntil keeps the home on screen over the session's panes while the intro plays,
	// with animate intro set to always.
	introHeldUntil time.Time
	// flickers holds when each clicked character of the home's art started flickering.
	flickers map[artCell]time.Time
	// hovered is the cell the pointer was last seen over on the home.
	hovered  image.Point
	homeTick <-chan time.Time
	// colors is the popup of the focused pane's and its tab's own colors.
	colors colorsPopup
	// templateSave is the popup that saves the tab as a template.
	templateSave templateSave
	// templates is the popup that opens a template as a new tab.
	templates templatesPopup
	setup     setupWizard
	// firstRun opens the setup on the first attach: noct had neither a config nor sessions.
	firstRun bool
	// animations are the ones running, animTick their next frame (nil when none runs), lastShot
	// what the last frame showed and lastFrame its cells, which a pane closing animates.
	animations []*animation
	// hoverTarget is what the mouse is over, shown as selected and animated once per visit,
	// hoverOn the animation that plays on it and hoverPoint where the mouse last moved to;
	// quietMotion tells that the last motion changed nothing on screen, so it needs no frame.
	hoverTarget string
	hoverOn     animation
	hoverPoint  image.Point
	quietMotion bool
	// lastPopup is the popup the last frame drew, which closing it animates. popupArea is where
	// the popup of the frame being drawn is, kept by drawPanel while drawingPopup.
	lastPopup    drawnPopup
	popupSel     *popupSelection
	popupArea    image.Rectangle
	drawingPopup bool
	// hintSpots are where the frame drew footers' keys, which a click presses; drawingPane is the
	// pane being drawn, whose they are.
	hintSpots   []hintSpot
	drawingPane layout.PaneID
	// paneTitles are where the frame being drawn put each pane's title, which hovering animates.
	paneTitles map[layout.PaneID]image.Rectangle
	// flowHistories are each flow's files before the inspect's changes, to undo and redo them.
	flowHistories map[string]*flowHistory
	// paneFilters are the terminals showing only the lines that match a pattern.
	paneFilters map[layout.PaneID]paneFilter
	// activity marks, per pane, that output out of sight was told; unseen are the panes that
	// pulsed and were not seen since.
	activity map[layout.PaneID]*atomic.Bool
	unseen   map[layout.PaneID]bool
	// clock is the time animations play by; nil is the system's, tests freeze it.
	clock     func() time.Time
	animTick  <-chan time.Time
	lastShot  shot
	lastFrame *uv.ScreenBuffer
	// stageTick ends a component's blink on the theme editor's stage.
	stageTick <-chan time.Time
	// noteTick is the next frame of a config note that scrolls, nil when none shows.
	noteTick <-chan time.Time
	// flowTick is the next frame of a flow's run in the inspect, nil when none shows.
	flowTick <-chan time.Time

	homeHintShown   bool
	homeHintExpired <-chan time.Time
	// resetExpired fires when a reset armed in the config lets go, to redraw without its prompt.
	resetExpired  <-chan time.Time
	homeQuitArmed bool

	shellArgv []string
	shellEnv  []string
	binary    binaryStamp
	// workDir is the attached terminal's directory: new terminals start there, and it decides
	// which project's scripts are shown.
	workDir string
	// launch starts a program in a new pane; tests replace it to run without processes.
	launch func(p program, size pty.Size) (view, error)
	// desktopNotify shows a notification of the desktop's, telling whether it could.
	desktopNotify func(title, body string) bool
	// openURL opens a link or path with the system's opener, telling whether it could.
	openURL func(target string) bool

	scripts script.Library
	// scriptsLoaded counts library loads, so panels know when what they cached is stale.
	scriptsLoaded int
	// scriptsSignature and flowsSignature sum up the files as last read (see checkLibrary).
	scriptsSignature, flowsSignature string
	// themes are the ones noct comes with and then the user's; themesSignature sums up the
	// themes folder as last read.
	themes          []theme.Theme
	themesSignature string
	// themeProblem is the broken theme last told, so reading the folder again does not repeat it.
	themeProblem string
	// expanded are the folders open in the scripts panels, by path; folders start closed.
	expanded map[string]bool
	// lastFlow is the flow or function the inspect selected last, which a new inspect opens on.
	lastFlow      string
	lastStepAdded []string
	// flowFolders and functionFolders are the folders the flows and functions are kept in, the
	// empty ones too, by their paths.
	flowFolders, functionFolders []string
	versions                     *script.Versions
	memory                       *script.Memory
	flows                        []flow.Flow
	// functions are the steps flows call by name (flow.FunctionsDir).
	functions []flow.Flow

	imagesEnabled    bool
	nextImageID      atomic.Uint32
	cellPixels       atomic.Value
	terminalGraphics chan []byte

	connections   chan connection
	screenChanged chan struct{}
	// loopTasks carries work from background goroutines, such as a program exiting, to the loop.
	loopTasks chan func()
	stopped   chan struct{}
	// programs counts the programs running in panes, so stopping can wait for their logs to close.
	programs sync.WaitGroup
	// quitConn is the noct quit that stopped the workspace; shutdown closes it last, so the
	// command returns once nothing is left to write.
	quitConn *ipc.Conn
	// triggered are the flows a trigger started that are still running.
	triggered map[string]bool
	// approvals are what AIs asked to do that wait for the user, the oldest first.
	approvals []*approval
	// aiClients are the AI clients running noct mcp right now; mcpSelected is the MCP popup's row.
	aiClients   []*aiClient
	mcpSelected int
	// agentsPopup is the config's default agent popup: the agents and their models.
	agentsPopup agentsPopup

	// version is the noct release the daemon runs, or update.Dev.
	version string
	updates updates
	// updateSource lists and downloads releases, and updateTarget is the binary an update
	// replaces; tests point both elsewhere.
	updateSource update.Source
	updateTarget string
	// updateCachePath keeps the last check between runs; empty keeps nothing.
	updateCachePath string
	// exitReason is what the attached terminal is told when noct stops: quit, or a restart.
	exitReason string
}

// New prepares the workspace of a daemon built as version.
func New(version string) *App {
	a := &App{
		version:          version,
		updateSource:     update.GitHub(),
		shellArgv:        userShell(),
		shellEnv:         paneEnvironment(os.Environ()),
		terminalGraphics: make(chan []byte),
		connections:      make(chan connection),
		screenChanged:    make(chan struct{}, 1),
		loopTasks:        make(chan func()),
		stopped:          make(chan struct{}),
		shells:           make(map[layout.PaneID]*shell),
		flowRuns:         map[string]*flowRun{},
		sessionsPath:     saved.Path(),
	}
	a.workDir, _ = os.Getwd() // until a terminal attaches and reports its own
	a.launch = a.startProgram
	a.desktopNotify = desktopNotification
	a.openURL = systemOpen
	a.binary = currentBinary()
	a.updateTarget, _ = update.Executable() // without it, updates can only be checked
	a.updateCachePath = filepath.Join(logstore.Dir(), update.CacheFile)
	a.loadUpdateCache()
	a.versions = script.NewVersions(a.notifyScreenChanged)
	if path, err := config.Path(); err == nil {
		a.firstRun = isFirstRun(path, a.sessionsPath)
	}
	a.loadConfig()
	a.loadMemory()
	a.reloadScripts()
	a.loadSessions()
	return a
}

// loadMemory reads the remembered parameter values; without them, parameters start from defaults.
func (a *App) loadMemory() {
	memory, err := script.LoadMemory(filepath.Join(logstore.Dir(), script.MemoryFile))
	if err != nil {
		a.statusMessage = err.Error()
	}
	a.memory = memory
}

// loadConfig reads the config file. Problems are shown in the tab bar and defaults take over.
func (a *App) loadConfig() {
	cfg := config.Default()
	path, err := config.Path()
	if err == nil {
		cfg, err = config.Load(path)
	}
	prefix, prefixErr := prefixFromConfig(cfg.Prefix)
	if prefixErr != nil {
		cfg.Prefix = config.Default().Prefix
		prefix, _ = prefixFromConfig(cfg.Prefix) // the default prefix is always valid
		err = errors.Join(err, prefixErr)
	}
	a.config, a.configPath, a.prefix = cfg, path, prefix
	a.shortcut = shortcutFromConfig(cfg.Shortcut)
	a.keymap = newKeymap(cfg.Keys)
	a.loadThemes()
	a.applyPalette()
	if err != nil {
		a.statusMessage = err.Error()
	}
}

// Serve runs the workspace for the terminals that connect through listener, until the user quits.
// Programs keep running while no terminal is attached.
func (a *App) Serve(listener net.Listener) (err error) {
	defer func() { err = errors.Join(err, a.shutdown()) }()
	go a.acceptClients(listener)
	go a.watchTriggers()
	defer listener.Close()
	return a.loop()
}

// loop reacts to input, pane output, pane exits, connections and timers, and redraws at most once
// per frame so heavy output cannot starve keyboard input.
func (a *App) loop() error {
	var nextFrame <-chan time.Time
	var lastFrame time.Time
	a.pruneLogs()
	prune := time.NewTicker(pruneInterval)
	defer prune.Stop()
	libraryCheck := time.NewTicker(libraryCheckInterval)
	defer libraryCheck.Stop()
	saveSessions := time.NewTicker(sessionSaveInterval)
	defer saveSessions.Stop()
	a.checkIfDue()
	updateCheck := time.NewTicker(updateDueTick)
	defer updateCheck.Stop()
	for !a.quitting {
		select {
		case event := <-a.clientEvents():
			if err := a.handleEvent(event); err != nil {
				return err
			}
			if a.quietMotion {
				continue // the mouse moved over nothing that follows it
			}
		case c := <-a.connections:
			a.handleConnection(c)
		case commands := <-a.terminalGraphics:
			a.writeTerminalGraphics(commands)
		case <-a.screenChanged:
		case task := <-a.loopTasks:
			task()
		case <-prune.C:
			a.pruneLogs()
		case <-libraryCheck.C:
			themes := a.checkThemes()
			if a.client == nil || !a.checkLibrary() && !themes {
				continue // nothing new to draw
			}
		case <-saveSessions.C:
			a.saveSessions()
		case <-updateCheck.C:
			a.checkIfDue()
		case <-a.homeTick:
			a.advanceHomeArt()
		case <-a.stageTick:
			a.stageTick = nil
			a.tickStagePreview()
		case <-a.animTick:
			a.advanceAnimations(a.now())
		case <-a.noteTick:
			a.noteTick = nil // drawing a note that still scrolls asks for the next
		case <-a.flowTick:
			a.flowTick = nil // drawing a run that still goes on asks for the next
		case <-a.resetExpired:
			a.resetExpired = nil
		case <-a.homeHintExpired:
			a.homeHintShown, a.homeHintExpired, a.homeQuitArmed = false, nil, false
		case <-nextFrame:
			nextFrame = nil
		}
		if a.quitting || nextFrame != nil || a.client == nil {
			continue
		}
		nextFrame, lastFrame = a.drawWhenDue(lastFrame)
	}
	return nil
}

func (a *App) writeTerminalGraphics(commands []byte) {
	if a.screen != nil {
		_, _ = a.screen.WriteString(string(commands)) // only queues; the next frame's flush reports failures
	}
}

// drawWhenDue draws a frame if one is due since lastFrame, or gives the timer for when it will be.
// It also returns when the latest frame was drawn.
func (a *App) drawWhenDue(lastFrame time.Time) (<-chan time.Time, time.Time) {
	if wait := frameInterval - time.Since(lastFrame); wait > 0 {
		return time.After(wait), lastFrame
	}
	if err := a.render(); err != nil {
		a.dropClient() // a client that cannot be drawn on is gone
		return nil, lastFrame
	}
	return nil, time.Now()
}

// clientEvents is nil while detached, which makes the loop ignore it.
func (a *App) clientEvents() <-chan uv.Event {
	if a.client == nil {
		return nil
	}
	return a.client.events
}

func (a *App) handleConnection(c connection) {
	switch c.hello.Purpose {
	case ipc.Quit:
		a.quitting = true
		_ = c.conn.SendJSON(ipc.KindExit, ipc.Exit{Reason: "quit"}) // best effort: the daemon stops either way
		a.quitConn = c.conn
	case ipc.OpenPane:
		a.openSession(a.session) // what a run asks for shows in the session on screen
		a.openRequestedPane(c)
	case ipc.Ask:
		a.answerRequest(c)
	default:
		a.attach(c)
	}
}

// attach makes c the workspace's terminal, showing the session it asks for. One terminal is
// attached at a time: a new one takes over from the previous.
func (a *App) attach(c connection) {
	template, err := a.templateToOpen(c.hello)
	var target *session
	if err == nil {
		target, err = a.sessionToAttach(c.hello)
	}
	if err != nil {
		_ = c.conn.SendJSON(ipc.KindExit, ipc.Exit{Reason: err.Error(), Refused: true}) // best effort: it is refused either way
		_ = c.conn.Close()
		return
	}
	if a.client != nil {
		a.detachClient("attached from another terminal")
	}
	if size := c.hello.Size; size.Cols > 0 && size.Rows > 0 {
		a.size = image.Pt(size.Cols, size.Rows) // shells a closed session starts again get their size at birth
	}
	a.switchSession(target)
	a.client = newClient(c)
	a.screen = a.client.screen
	a.imagesEnabled = outerShowsPlaceholders(c.hello.Env)
	if c.hello.Dir != "" && c.hello.Dir != a.workDir {
		a.workDir = c.hello.Dir
		a.reloadScripts()
	}
	if err := a.client.start(); err != nil {
		a.dropClient() // the client failed, not the workspace
		return
	}
	a.playIntro()
	if a.binary.rebuilt() {
		a.notice = rebuiltMessage
	}
	a.openSetupOnAttach(c.hello.Setup)
	if template != nil {
		if err := a.openTemplate(*template); err != nil {
			a.statusMessage = err.Error()
		}
	}
	a.applyMouseMode()
}

// detachClient hands the terminal back to its shell; the workspace keeps running.
func (a *App) detachClient(reason string) {
	a.leaveSession()
	a.client.end(reason)
	a.client, a.screen = nil, nil
	a.mode = normalMode
}

func (a *App) dropClient() {
	a.leaveSession()
	a.client.close()
	a.client, a.screen = nil, nil
}

func (a *App) handleEvent(event uv.Event) error {
	a.quietMotion = false
	switch event := event.(type) {
	case uv.CellSizeEvent:
		a.cellPixels.Store(image.Pt(event.Width, event.Height))
	case uv.WindowSizeEvent:
		return a.resize(image.Pt(event.Width, event.Height))
	case uv.KeyPressEvent:
		a.finishForKey() // and the key does what it does
		if a.releaseIntro() {
			return nil // the key only skips the intro
		}
		a.handleKey(event)
	case clientGone:
		if event.client == a.client {
			a.dropClient()
		}
	case uv.MouseClickEvent:
		if !a.releaseIntro() {
			a.handleMouse(event)
		}
	case uv.MouseEvent:
		a.handleMouse(event)
	case uv.PasteEvent:
		if a.pasteText(event.Content) {
			return nil
		}
		if t := a.currentTab(); t != nil && !t.isEmpty() && a.mode == normalMode {
			t.focusedView().Paste(event.Content)
		}
	case uv.ClipboardEvent:
		a.pasteText(event.Content)
	case uv.ModeReportEvent:
		a.useSynchronizedUpdates(event)
	}
	return nil
}

func (a *App) resize(size image.Point) error {
	a.size = size
	if a.screen == nil {
		return nil
	}
	if err := a.screen.Resize(size.X, size.Y); err != nil {
		return fmt.Errorf("resizing screen: %w", err)
	}
	for _, t := range a.session.tabs {
		t.resizeViews(a.workspaceArea())
	}
	return nil
}

// workspaceArea is the screen below the tab bar.
func (a *App) workspaceArea() image.Rectangle {
	return image.Rect(0, 1, a.size.X, a.size.Y)
}

func (a *App) currentTab() *tab {
	if len(a.session.tabs) == 0 {
		return nil
	}
	return a.session.tabs[a.session.activeTab]
}

// notifyScreenChanged is called by panes for every chunk of output; a pending notice is enough.
func (a *App) notifyScreenChanged() {
	select {
	case a.screenChanged <- struct{}{}:
	default:
	}
}

// onLoop runs task on the event loop, where the workspace may be changed. Tasks sent after the
// workspace stopped are dropped.
func (a *App) onLoop(task func()) {
	select {
	case a.loopTasks <- task:
	case <-a.stopped:
	}
}

func (a *App) shutdown() error {
	// Saved before the programs stop, while shells still tell their directories and commands.
	if a.client != nil {
		a.detachClient(cmp.Or(a.exitReason, "quit"))
	} else {
		a.leaveSession()
	}
	close(a.stopped)
	for _, s := range a.sessions {
		a.closeViews(s)
	}
	a.closeFlowRuns()
	a.waitForPrograms()
	if a.quitConn != nil {
		_ = a.quitConn.Close() // noct quit returns now; it only waits for the close
	}
	return nil
}

// programExitGrace bounds how long stopping waits for the programs it hung up to end and their
// logs to close; a program that ignores the hangup is left behind.
const programExitGrace = 2 * time.Second

func (a *App) waitForPrograms() {
	ended := make(chan struct{})
	go func() {
		a.programs.Wait()
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(programExitGrace):
	}
}
