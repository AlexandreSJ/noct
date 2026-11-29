package app

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"

	"github.com/AlexandreSJ/noct/internal/flow"
	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/pty"
	saved "github.com/AlexandreSJ/noct/internal/session"
)

const (
	flowsListHints = "{up}{down} flow  {enter} open  {a} new  {r} run  {f} filter  {?} all keys  {tab} hide list"
	flowStepHints  = "{up}{down}{left}{right} select  {enter} about  {a} add below  {e} edit  {r} run  {?} all keys  {tab} list"
	flowMoveHints  = "{up}{down} move the step, in and out of blocks  {m} {enter} {esc} put it down"
	flowPanHints   = "{up}{down}{left}{right} pan the chart  {0} center  {w} {enter} {esc} done"
	flowRunHints   = "{esc} chart  ctrl+c stops  the keys go to the run"
	flowGapHints   = "{up}{down}{left}{right} select  {a} add here  {r} run  {?} all keys  {tab} list"
	// flowsListWidth is the list of flows beside the chart, in panels wide enough for both.
	flowsListWidth = 24
	// panStep is how far shift+arrows move the chart.
	panStep = 4
)

// inspectPanel lists the flows and draws the selected one as a flowchart, to read it, build it
// step by step, run it and see how its last run went.
type inspectPanel struct {
	app   *App
	close func()

	flowName string
	// rowKey is the folder selected in the list, or "" while the selection is flowName's row.
	rowKey     string
	focusChart bool
	listHidden bool
	// showRun shows the flow's run out of sight in place of the chart (t), while it has one.
	showRun bool
	// runArea is where the run's terminal is, from the panel's top left.
	runArea image.Rectangle
	// folds are where a click folds or unfolds an area, by the area, and edges where a drag
	// resizes one; from the panel's top left.
	folds, edges map[string]image.Rectangle
	resizing     *areaResize
	// The areas' sizes as dragged, 0 for their own: the details' rows, the others' columns.
	detailsRows, listWidth, scopeWidth, helpWidth int
	// anchor is the step a range started at with shift, or "" for the selected step alone.
	anchor    string
	showScope bool
	// hideDetails gives the details' rows under the chart to the chart, until v shows them again.
	hideDetails bool
	// moving moves the selected step with the arrows, until m, enter or esc.
	moving bool
	// panning moves the chart with the arrows or hjkl, until w, enter or esc.
	panning bool
	// warnings are the flow's, found when it is drawn.
	warnings []flow.Warning
	// run is a run opened from the logs, shown instead of the flow's last one.
	run      *flow.Result
	selected string
	zoom     int
	// pan is the chart's point at the chart area's top left; while centered, it follows the
	// selection instead.
	pan      image.Point
	centered bool

	chart     *flowChart
	list      image.Rectangle
	chartArea image.Rectangle
	// details tell about the selected block under the chart; detailsFirst is the first of their
	// lines shown, back to 0 when detailsKey, the block, changes.
	details      image.Rectangle
	detailsFirst int
	detailsKey   string
	drag         *chartDrag
	listDrag     *listDrag
	lastClick    time.Time
	clickedKey   string
	// filter narrows the list to the flows that hold what is typed; first is the list's row on its
	// top line.
	filter listFilter
	first  int
	// editor edits the flow's params or a step in place of the chart; paramDrafts keep, by flow,
	// the params tables closed with rows not saved.
	editor      inspectEditor
	paramDrafts map[string]*paramsTable
	// editing is what opened the editor, to open it again in a session restored; reopen is the
	// editor a restored session left open, opened once the chart has its blocks.
	editing string
	reopen  *saved.InspectState
	// helpHidden gives an editor the room of the help beside it; origin is where the panel was
	// last drawn and editorArea where the editor was, as the editor takes its clicks.
	helpHidden bool
	origin     image.Point
	editorArea image.Rectangle
}

// chartDrag is the mouse held down on the chart: it pans the chart, or, pressed on a step's card
// with alt or ctrl held, carries the card to drop it between others or into a block.
type chartDrag struct {
	from  image.Point
	pan   image.Point
	moved bool
	card  string
	over  image.Point
}

func (a *App) startInspect(id layout.PaneID, _ image.Rectangle) (view, error) {
	a.reloadScripts()
	a.reloadFlows()
	// It opens on the flow selected last; current falls back to the list's first when it is gone.
	return &inspectPanel{app: a, close: func() { a.detachView(id) }, zoom: 1, centered: true, flowName: a.lastFlow}, nil
}

// openFlowRun shows a flow's chart with how each block went in one of its runs.
func (a *App) openFlowRun(name string, r flow.Result) {
	a.reloadScripts()
	a.reloadFlows()
	a.openPanel(func(id layout.PaneID, _ image.Rectangle) (view, error) {
		return &inspectPanel{
			app: a, close: func() { a.detachView(id) }, zoom: 1, centered: true,
			flowName: name, run: &r, listHidden: true, focusChart: true,
		}, nil
	})
}

// result is the run the chart shows: the one opened from the logs, or the flow's last.
func (p *inspectPanel) result(f flow.Flow) *flow.Result {
	if f.Function {
		return nil // a function's steps run inside the flows that call it
	}
	if p.run != nil {
		return p.run
	}
	if r, ran := flow.LastResult(flow.ResultsDir(), f.Name); ran {
		return &r
	}
	return nil
}

// entries are what the list shows: the flows, then the functions they call.
func (p *inspectPanel) entries() []flow.Flow {
	return append(slices.Clip(p.app.flows), p.app.functions...)
}

// entryKey names an entry of the list apart from a flow and a function of the same name.
func entryKey(f flow.Flow) string {
	if f.Function {
		return "ƒ " + f.Name
	}
	return f.Name
}

// shown are the entries the filter keeps: those whose name or description holds what is typed.
func (p *inspectPanel) shown() []flow.Flow {
	entries := p.entries()
	if p.filter.query() == "" {
		return entries
	}
	return slices.DeleteFunc(entries, func(f flow.Flow) bool {
		kind := "flow"
		if f.Function {
			kind = "function"
		}
		return !p.filter.keeps(f.Name, f.Description, kind)
	})
}

// takesText tells that the keys type in the filter or the editor, as they are pressed.
func (p *inspectPanel) takesText() bool {
	return p.filter.typing || p.editor != nil && p.editor.typing()
}

// filterKey runs the filter's keys: typing in it while it is open, f or / to open it, esc to clear
// it. It tells whether it used the key.
func (p *inspectPanel) filterKey(key uv.KeyPressEvent) bool {
	if p.filter.typing {
		used, changed := p.filter.handleKey(key)
		if changed {
			p.first = 0
			if _, _, ok := p.current(); ok {
				p.selected, p.centered, p.anchor, p.run = "", true, "", nil
			}
		}
		return used
	}
	switch name := key.String(); {
	case isFilterKey(name) && !p.moving && !p.panning:
		p.filter.start()
		p.focusChart, p.listHidden = false, false
		return true
	case name == "esc" && p.filter.on() && !p.focusChart:
		p.filter.clear()
		return true
	}
	return false
}

// current is the selected flow or function, following it by name as the list is read again.
func (p *inspectPanel) current() (flow.Flow, int, bool) {
	flows := p.shown()
	if len(flows) == 0 {
		return flow.Flow{}, 0, false
	}
	i := slices.IndexFunc(flows, func(f flow.Flow) bool { return entryKey(f) == p.flowName })
	if i < 0 {
		i = p.firstShown(flows)
		p.selected, p.centered, p.anchor, p.run = "", true, "", nil
	}
	p.flowName = entryKey(flows[i])
	p.app.lastFlow = p.flowName
	return flows[i], i, true
}

// firstShown is the first of flows the list shows at its top, or the first of all when every
// one is in a closed folder.
func (p *inspectPanel) firstShown(flows []flow.Flow) int {
	for _, row := range p.rows() {
		if row.entry == nil {
			continue
		}
		if i := slices.IndexFunc(flows, func(f flow.Flow) bool { return entryKey(f) == entryKey(*row.entry) }); i >= 0 {
			return i
		}
	}
	return 0
}

// editorKey gives the key to the editor open, but i, which hides its help, while nothing is typed.
func (p *inspectPanel) editorKey(key uv.KeyPressEvent) {
	editor := p.editor
	switch {
	case key.String() == "i" && !editor.typing():
		p.helpHidden = !p.helpHidden
	case editor.handleKey(key):
		p.closeDone(editor)
	default:
		p.copyFromEditor()
	}
}

// copyFromEditor puts on the clipboard what the editor copied, if anything.
func (p *inspectPanel) copyFromEditor() {
	if text := p.editor.takeCopied(); text != "" {
		p.app.copyToClipboard(text)
		p.app.notice = "copied to the clipboard"
	}
}

// editorMouse gives the editor open the event, at its point on the screen.
func (p *inspectPanel) editorMouse(event uv.MouseEvent) {
	m := event.Mouse()
	editor := p.editor
	if editor.mouse(event, image.Pt(m.X, m.Y).Add(p.origin)) {
		p.closeDone(editor)
		return
	}
	p.copyFromEditor()
}

// closeDone closes editor, which told it is done, unless it opened another in its place, as the
// step picker opens the form of the step picked.
func (p *inspectPanel) closeDone(editor inspectEditor) {
	if p.editor == editor {
		p.closeEditor()
	}
}

// panelKey runs the keys of the whole panel, list and chart alike, and tells whether name was
// one.
func (p *inspectPanel) panelKey(name string) bool {
	switch name {
	case "ctrl+d":
		p.close()
	case "tab", "shift+tab":
		p.toggleFold("list")
	case "s":
		p.toggleFold("scope")
	case "d":
		p.toggleFold("details")
	case "?":
		p.app.showContextKeys("flows", "inspect keys",
			"enter or space opens a directory of the list; h closes it, or goes up to the directory it is in",
			"m on a flow or directory asks where it goes: a / puts it in directories, none takes it out; dragging a flow onto a directory moves it there",
			"click selects a block; a double click tells about it",
			"alt+drag  ctrl+drag  carry a card: the dashed outline is where it lands",
			"drag pans the chart; the wheel scrolls it, or the details under it")
	default:
		return false
	}
	return true
}

func (p *inspectPanel) SendKey(key uv.KeyPressEvent) {
	if p.editor != nil {
		p.editorKey(key)
		return
	}
	if run := p.shownRun(); run != nil {
		p.runKey(run, key)
		return
	}
	if p.filterKey(key) {
		return
	}
	name := key.String()
	f, _, ok := p.current()
	if p.panelKey(name) {
		return
	}
	if row, _, selected := p.selectedRow(); selected && row.entry == nil && !p.focusChart {
		p.folderKey(name, row)
		return
	}
	if !ok || !p.focusChart && name == "a" {
		p.listKey(name, f)
		return
	}
	switch {
	case p.flowKey(name, f):
	case p.focusChart:
		p.chartKey(name, f)
	default:
		p.listKey(name, f)
	}
}

// flowKey runs the keys that act on the selected flow, the list's and the chart's alike, and
// tells whether name was one.
func (p *inspectPanel) flowKey(name string, f flow.Flow) bool {
	if f.Function && slices.Contains([]string{"r", "p", "R", "shift+r", "T", "shift+t", "S", "shift+s"}, name) && !(name == "r" && p.paramsSelected()) {
		p.app.notice = "function " + f.Name + " runs when a flow calls it; a call step in a flow does"
		return true
	}
	switch name {
	case "r":
		if p.paramsSelected() && f.Function {
			p.editReturns(f)
			return true
		}
		p.app.runFlow(f)
	case "p":
		p.app.openFlowForm(f, p.app.flowValues(f))
	case "t":
		p.showTerminal(f)
	case "T", "shift+t":
		p.app.flowRunInPane(f.Name)
	case "S", "shift+s":
		p.app.stopFlowRun(f.Name)
	case "v":
		p.openParams(f)
	case "C", "shift+c":
		p.copyChart(f)
	case "E":
		p.app.editFlowFile(f)
	case "R", "shift+r":
		p.app.addTrigger(f)
	case "P", "shift+p":
		p.app.promoteFlow(f)
	default:
		return false
	}
	return true
}

// toggleTriggers turns the flow's triggers on or off on this machine.
func (p *inspectPanel) toggleTriggers(f flow.Flow) {
	if len(f.TriggerLabels()) == 0 {
		p.app.notice = p.app.hint("flows", "flow "+f.Name+" has no triggers; add them to its file ({E})")
		return
	}
	on := !flow.Enabled(flow.TriggersFile())[f.Name]
	if err := flow.SetEnabled(flow.TriggersFile(), f.Name, on); err != nil {
		p.app.statusMessage = err.Error()
		return
	}
	p.app.notice = "triggers of " + f.Name + " " + onOff(on)
}

// triggersText tells a flow's triggers and whether they are on, or "" without any.
func triggersText(f flow.Flow, on bool) string {
	labels := f.TriggerLabels()
	if len(labels) == 0 {
		return ""
	}
	return "triggers " + onOff(on) + ": " + strings.Join(labels, ", ")
}

// listKey runs the list's keys; f is the zero flow when there are none.
func (p *inspectPanel) listKey(name string, f flow.Flow) {
	switch name {
	case "a", "F", "shift+f":
		row, _, _ := p.selectedRow()
		p.newEntry(name != "a", row)
	case "up", "k", "down", "j", "pgup", "pgdown", "home", "end":
		p.listMoveKey(name)
	case "left", "h":
		if row, _, ok := p.selectedRow(); ok {
			p.selectFolderOf(row)
		}
	case "N", "shift+n", "m", "c":
		if row, _, ok := p.selectedRow(); ok {
			p.organizeKey(name, row)
		}
	case "enter":
		p.focusChart, p.listHidden = true, true
	case "right", "l":
		p.focusChart = true
	case "o":
		p.toggleTriggers(f)
	case "delete":
		if f.Name == "" {
			return
		}
		question := "delete flow " + f.Name + "?"
		if f.Function {
			question = "delete function " + f.Name + "?"
			if callers := flow.Callers(p.entries(), f.Name); len(callers) > 0 {
				question = "delete function " + f.Name + ", which " + strings.Join(callers, ", ") + " call?"
			}
		}
		p.app.askToConfirm(question, func() {
			if err := f.Delete(); err != nil {
				p.app.statusMessage = err.Error()
			}
			p.app.reloadFlows()
		})
	}
}

func (p *inspectPanel) chartKey(name string, f flow.Flow) {
	if p.moving {
		p.moveKey(name, f)
		return
	}
	if p.panning {
		p.panKey(name)
		return
	}
	block, selected := p.selectedBlock()
	if selected && block.end && !slices.Contains([]string{"z", "y", "esc"}, name) {
		p.chartViewKey(name) // the end takes no step
		return
	}
	switch name {
	case "z":
		p.app.undoFlow(f, false)
	case "y":
		p.app.undoFlow(f, true)
	case "esc":
		p.escapeChart()
	case "shift+up", "shift+down":
		if selected && !block.isInsertion() {
			p.extendRange(f, block.path, map[string]int{"shift+up": -1, "shift+down": 1}[name])
		}
	case "X", "shift+x":
		p.testSelection(f, block, selected)
	case "enter", "space", "e":
		if selected {
			p.openBlock(name, f, block)
		}
	case "a":
		if selected {
			p.addToBlock(f, block)
		}
	default:
		if p.chartViewKey(name) {
			return
		}
		if selected && !block.isInsertion() && !block.params {
			p.stepKey(name, f, block.path)
		}
	}
}

// openBlock opens the selected block: the variables' table, a step's form with e, or what a step
// did.
func (p *inspectPanel) openBlock(name string, f flow.Flow, block chartBlock) {
	switch {
	case block.params:
		p.openParams(f)
	case block.isInsertion():
	case name == "e":
		p.stepKey(name, f, block.path)
	default:
		p.app.aboutStep(f, block.path, p.result(f))
	}
}

// addToBlock adds a variable on the variables card, and a step anywhere else.
func (p *inspectPanel) addToBlock(f flow.Flow, block chartBlock) {
	if block.params {
		p.openParams(f)
		p.editor.(*paramsTable).addParam()
		return
	}
	p.addStep(f, block)
}

// escapeChart drops the range anchor first, and leaves the chart when there is none.
func (p *inspectPanel) escapeChart() {
	if p.anchor != "" {
		p.anchor = ""
		return
	}
	p.focusChart, p.listHidden = false, false
}

// chartViewKey runs the keys that move the selection or the view, and tells whether name was one.
func (p *inspectPanel) chartViewKey(name string) bool {
	switch name {
	case "up", "k":
		p.moveSelection(-1)
	case "down", "j":
		p.moveSelection(1)
	case "g", "home":
		p.selectStart()
	case "G", "shift+g", "end":
		p.selectLast()
	case "left", "h":
		p.moveAcross(-1)
	case "right", "l":
		p.moveAcross(1)
	case "w":
		p.panning = true
	case "+", "=":
		p.setZoom(p.zoom + 1)
	case "-":
		p.setZoom(p.zoom - 1)
	case "0":
		p.centered = true
	default:
		return false
	}
	return true
}

// stepKey runs the keys that act on the selected step alone, ending a range.
func (p *inspectPanel) stepKey(name string, f flow.Flow, path string) {
	p.anchor = ""
	switch name {
	case "e":
		p.editStep(f, path)
	case "delete":
		p.app.removeStep(f, path)
	case "J", "shift+j":
		p.app.moveStep(f, path, true, p.selectMoved)
	case "K", "shift+k":
		p.app.moveStep(f, path, false, p.selectMoved)
	case "m":
		p.moving = true
	case "x":
		p.exportStep(f, path)
	case "b":
		p.app.toggleDebug(f, path)
	}
}

func (p *inspectPanel) paramsSelected() bool {
	block, ok := p.selectedBlock()
	return ok && block.params
}

func (p *inspectPanel) selectMoved(path string) {
	p.selected = stepKey(path)
}

// moveKey moves the step being moved with the arrows; m, enter or esc puts it down.
func (p *inspectPanel) moveKey(name string, f flow.Flow) {
	block, ok := p.selectedBlock()
	switch name {
	case "up", "k", "K", "shift+k":
		if ok && !block.isInsertion() {
			p.app.moveStep(f, block.path, false, p.selectMoved)
		}
	case "down", "j", "J", "shift+j":
		if ok && !block.isInsertion() {
			p.app.moveStep(f, block.path, true, p.selectMoved)
		}
	case "m", "enter", "esc", "space":
		p.moving = false
	}
}

// panHeadings are the keys that pan the chart in its pan mode.
var panHeadings = map[string]layout.Heading{
	"up": layout.Up, "k": layout.Up, "down": layout.Down, "j": layout.Down,
	"left": layout.Left, "h": layout.Left, "right": layout.Right, "l": layout.Right,
}

// panKey pans the chart with the arrows or hjkl; 0 centers it, and w, enter or esc end.
func (p *inspectPanel) panKey(name string) {
	switch name {
	case "0":
		p.centered = true
	case "w", "enter", "esc", "space":
		p.panning = false
	default:
		if heading, ok := panHeadings[name]; ok {
			p.panBy(heading)
		}
	}
}

func (p *inspectPanel) selectedBlock() (chartBlock, bool) {
	if p.chart == nil {
		return chartBlock{}, false
	}
	return p.chart.block(p.selected)
}

// extendRange moves the selection to the step before or after, in the same list, keeping the
// steps from where the range started selected.
func (p *inspectPanel) extendRange(f flow.Flow, path string, step int) {
	parent, branch, index := flow.SplitPath(path)
	next := flow.Path(parent, branch, index+step)
	if _, ok := f.Step(next); !ok {
		return
	}
	if p.anchor == "" {
		p.anchor = path
	}
	p.selected = stepKey(next)
	if block, ok := p.selectedBlock(); ok {
		p.keepInView(block.rect)
	}
}

// rangeEnds are the first and last steps of the range, in the flow's order, or the step alone.
func (p *inspectPanel) rangeEnds(path string) (string, string) {
	if p.anchor == "" {
		return path, path
	}
	_, _, from := flow.SplitPath(p.anchor)
	_, _, to := flow.SplitPath(path)
	if from > to {
		return path, p.anchor
	}
	return p.anchor, path
}

// ranged are the keys of the steps in the range, for the chart to mark.
func (p *inspectPanel) ranged() map[string]bool {
	block, ok := p.selectedBlock()
	if p.anchor == "" || !ok {
		return nil
	}
	first, last := p.rangeEnds(block.path)
	parent, branch, from := flow.SplitPath(first)
	_, _, to := flow.SplitPath(last)
	keys := map[string]bool{}
	for i := from; i <= to; i++ {
		keys[stepKey(flow.Path(parent, branch, i))] = true
	}
	return keys
}

func (p *inspectPanel) testSelection(f flow.Flow, block chartBlock, selected bool) {
	if !selected || block.isInsertion() {
		p.app.statusMessage = "select a step to test"
		return
	}
	from, to := p.rangeEnds(block.path)
	p.app.testFlowSteps(f, from, to)
}

// moveSelection goes to the block before or after the selected one, top to bottom.
func (p *inspectPanel) moveSelection(step int) {
	p.anchor = ""
	if p.chart == nil || len(p.chart.blocks) == 0 {
		return
	}
	order := slices.Clone(p.chart.blocks)
	slices.SortStableFunc(order, func(a, b chartBlock) int {
		if a.rect.Min.Y != b.rect.Min.Y {
			return a.rect.Min.Y - b.rect.Min.Y
		}
		return a.rect.Min.X - b.rect.Min.X
	})
	i := slices.IndexFunc(order, func(b chartBlock) bool { return b.key == p.selected })
	i = min(max(i+step, 0), len(order)-1)
	p.selected = order[i].key
	p.keepInView(order[i].rect)
}

// selectStart selects the flow's start, as g goes to the top of a log.
func (p *inspectPanel) selectStart() {
	if p.chart == nil {
		return
	}
	if start, ok := p.chart.block(headKey(chartSlot{})); ok {
		p.anchor, p.selected = "", start.key
		p.keepInView(start.rect)
	}
}

// selectLast selects the flow's end, as G goes to the end of a log.
func (p *inspectPanel) selectLast() {
	if p.chart != nil {
		p.moveSelection(len(p.chart.blocks))
	}
}

// moveAcross goes to the nearest block on the left (step -1) or right (step 1) of the selected
// one, preferring blocks on the same rows: from one branch of an if to the other.
func (p *inspectPanel) moveAcross(step int) {
	p.anchor = ""
	from, ok := p.selectedBlock()
	if !ok {
		return
	}
	center := func(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }
	origin := center(from.rect)
	best, bestScore := chartBlock{}, [2]int{-1, -1}
	for _, b := range p.chart.blocks {
		dx := (center(b.rect).X - origin.X) * step
		if dx <= 0 {
			continue
		}
		score := [2]int{abs(center(b.rect).Y - origin.Y), dx}
		if bestScore[0] < 0 || slices.Compare(score[:], bestScore[:]) < 0 {
			best, bestScore = b, score
		}
	}
	if bestScore[0] >= 0 {
		p.selected = best.key
		p.keepInView(best.rect)
	}
}

func (p *inspectPanel) setZoom(zoom int) {
	p.zoom = min(max(zoom, 0), len(boxWidths)-1)
	p.centered = true
}

func (p *inspectPanel) panBy(heading layout.Heading) {
	step := map[layout.Heading]image.Point{
		layout.Left: {-panStep, 0}, layout.Right: {panStep, 0}, layout.Up: {0, -panStep / 2}, layout.Down: {0, panStep / 2},
	}[heading]
	p.pan, p.centered = p.clampPan(p.pan.Add(step)), false
}

// clampPan keeps at least a corner of the chart in view.
func (p *inspectPanel) clampPan(pan image.Point) image.Point {
	if p.chart == nil {
		return pan
	}
	size, view := p.chart.size, p.chartArea.Size()
	pan.X = min(max(pan.X, 4-view.X), size.X-4)
	pan.Y = min(max(pan.Y, 2-view.Y), size.Y-2)
	return pan
}

// keepInView pans the least needed for rect to show whole, when it fits.
func (p *inspectPanel) keepInView(rect image.Rectangle) {
	if p.centered {
		return // the next draw centers on the selection
	}
	view := image.Rectangle{Min: p.pan, Max: p.pan.Add(p.chartArea.Size())}
	switch {
	case rect.Min.Y < view.Min.Y:
		p.pan.Y = rect.Min.Y - 1
	case rect.Max.Y > view.Max.Y:
		p.pan.Y += rect.Max.Y - view.Max.Y + 1
	}
	switch {
	case rect.Min.X < view.Min.X:
		p.pan.X = rect.Min.X - 1
	case rect.Max.X > view.Max.X:
		p.pan.X += rect.Max.X - view.Max.X + 1
	}
}

// centerPan centers the chart across, and down on the selected block when it does not fit.
func (p *inspectPanel) centerPan() {
	size, view := p.chart.size, p.chartArea.Size()
	p.pan = image.Pt((size.X-view.X)/2, min((size.Y-view.Y)/2, 0))
	if block, ok := p.selectedBlock(); ok && size.Y > view.Y {
		p.pan.Y = min(max(block.rect.Min.Y-view.Y/3, 0), size.Y-view.Y)
	}
}

func (p *inspectPanel) Draw(screen uv.Screen, area uv.Rectangle) {
	pal := &p.app.palette
	p.origin = area.Min
	p.folds, p.edges = map[string]image.Rectangle{}, map[string]image.Rectangle{}
	if p.app.flowRunning() {
		p.app.keepFlowing() // the list's spinner turns
	}
	hints := p.hints()
	if p.editor != nil {
		hints = hintsInOneRow(hints, area.Dx()-1)
	}
	rows := drawHints(screen, area, hints, pal.panelMuted)
	if p.focusChart && p.editor == nil {
		rows = max(rows, p.chartHintRows(area.Dx()-1))
	}
	body := image.Rect(area.Min.X, area.Min.Y, area.Max.X, area.Max.Y-rows)
	f, _, ok := p.current()
	if !ok && p.filter.on() {
		p.chart, p.chartArea, p.details = nil, image.Rectangle{}, image.Rectangle{}
		list := body // as the list alone shows: nothing matches, so there is no chart beside it
		if body.Dx() >= p.listCols()+40 {
			list.Max.X = body.Min.X + p.listCols()
		}
		p.list = p.drawFlows(screen, list).Sub(area.Min)
		return
	}
	if !ok {
		p.chart, p.list, p.chartArea = nil, image.Rectangle{}, image.Rectangle{}
		drawCentered(screen, body, body.Min.Y+body.Dy()/2-1, "no flows yet", pal.panelHeading)
		drawCentered(screen, body, body.Min.Y+body.Dy()/2+1, "a creates a flow, and in its chart a adds its steps", pal.panelMuted)
		return
	}
	list, chartArea := image.Rectangle{}, body
	switch {
	case p.listHidden:
	case body.Dx() >= leastListWidth+leastChartWidth:
		width := min(p.listCols(), body.Dx()-leastChartWidth)
		list = image.Rect(body.Min.X, body.Min.Y, body.Min.X+width, body.Max.Y)
		chartArea.Min.X = list.Max.X
	case !p.focusChart:
		list, chartArea = body, image.Rectangle{}
	}
	p.list = image.Rectangle{}
	if !list.Empty() {
		p.list = p.drawFlows(screen, list).Sub(area.Min)
	}
	if chartArea.Empty() {
		p.chart, p.chartArea, p.details = nil, image.Rectangle{}, image.Rectangle{}
		return
	}
	if !list.Empty() {
		drawDivider(screen, chartArea.Min.X, chartArea.Min.Y, chartArea.Max.Y, pal.unfocusedFrame)
		p.edge("list", image.Rect(chartArea.Min.X, chartArea.Min.Y, chartArea.Min.X+1, chartArea.Max.Y))
		chartArea.Min.X++
	}
	p.runArea = image.Rectangle{}
	if run := p.shownRun(); run != nil {
		p.chart, p.chartArea, p.details = nil, image.Rectangle{}, image.Rectangle{}
		p.drawRun(screen, chartArea, f, run)
		p.runArea = p.runArea.Sub(area.Min)
		return
	}
	if floating, ok := p.editor.(floatingEditor); ok {
		p.drawFlowChart(screen, chartArea, f)
		size := floating.boxSize()
		box := centeredRect(p.chartArea, size.X, size.Y)
		fillRect(screen, box, p.app.palette.panelText)
		drawFrame(screen, box, p.editor.title(), p.app.palette.focusedFrame, p.app.palette.focusedTitle)
		p.editor.draw(screen, box.Inset(1), false)
		p.chartArea, p.details, p.editorArea = p.chartArea.Sub(area.Min), p.details.Sub(area.Min), box.Sub(area.Min)
		return
	}
	if p.editor != nil {
		p.chart, p.chartArea, p.details = nil, image.Rectangle{}, image.Rectangle{}
		p.editorArea = chartArea.Sub(area.Min)
		p.drawEditor(screen, chartArea)
		return
	}
	p.drawFlowChart(screen, chartArea, f)
	p.chartArea, p.details = p.chartArea.Sub(area.Min), p.details.Sub(area.Min)
	if p.reopen != nil {
		p.reopenEditor(f)
	}
}

func (p *inspectPanel) hints() string {
	if p.editor != nil {
		return p.app.hint("flow-editor", p.editor.hints())
	}
	if p.shownRun() != nil {
		return p.app.hint("flows", flowRunHints)
	}
	if !p.focusChart {
		return p.app.hint("flows", flowsListHints)
	}
	if p.moving {
		return p.app.hint("flows", flowMoveHints)
	}
	if p.panning {
		return p.app.hint("flows", flowPanHints)
	}
	if block, ok := p.selectedBlock(); ok && block.isInsertion() {
		return p.app.hint("flows", flowGapHints)
	}
	return p.app.hint("flows", flowStepHints)
}

// chartHintRows are the most rows the chart's hints take, whatever block is selected: hints
// that wrap onto more rows for a step than for a gap would move the chart as the selection moves.
func (p *inspectPanel) chartHintRows(width int) int {
	rows := 0
	for _, hints := range []string{flowStepHints, flowGapHints, flowMoveHints, flowPanHints} {
		rows = max(rows, len(wrapHints(p.app.hint("flows", hints), width, maxHintRows)))
	}
	return rows
}

// frameStyles are the styles of the list's or chart's frame: the accent while it has the focus.
func (p *inspectPanel) frameStyles(focused bool) (uv.Style, uv.Style) {
	if focused {
		return p.app.palette.focusedFrame, p.app.palette.focusedTitle
	}
	return p.app.palette.unfocusedFrame, p.app.palette.panelHeading
}

// drawFlows lists the flows in a frame, each with how its last run went, and returns where the
// rows are.
func (p *inspectPanel) drawFlows(screen uv.Screen, area image.Rectangle) image.Rectangle {
	pal := &p.app.palette
	nameStyle := pal.panelHeading
	if !p.focusChart {
		nameStyle = pal.focusedTitle
	}
	name, key := p.drawHeader(screen, area.Min.X, area.Max.X, area.Min.Y, "flows", "tab", nameStyle)
	p.fold("list-title", name)
	p.fold("list", key)
	inner := image.Rect(area.Min.X, area.Min.Y+1, area.Max.X, area.Max.Y)
	if p.filter.on() && inner.Dy() > 2 {
		kept := filterCount(len(p.shown()), len(p.entries()))
		p.filter.draw(screen, inner.Min.X+1, inner.Min.Y, inner.Max.X, kept, pal)
		inner.Min.Y += 2
	}
	row, selected, _ := p.selectedRow()
	rows := p.rows()
	p.first = listFirst(p.first, max(selected, 0), len(rows), inner.Dy())
	enabled := flow.Enabled(flow.TriggersFile())
	active := row.folder // the folder of the row selected, or the folder selected
	for i := p.first; i < len(rows) && i-p.first < inner.Dy(); i++ {
		r := rows[i]
		label, value := p.rowLabel(r, enabled)
		style := p.flowRowStyle(i == selected)
		if r.entry == nil && i != selected {
			style = pal.panelHeading
		}
		parent := r.folder
		if r.entry == nil {
			parent = folderParent(r.folder)
		}
		bar := pal.unfocusedFrame
		if parent != "" && parent == active {
			bar = pal.focusedFrame
		}
		drawTreeRow(screen, inner, inner.Min.Y+i-p.first, r.depth, label, value, style, pal.unfocusedFrame, bar)
	}
	return inner
}

func (p *inspectPanel) flowRowStyle(selected bool) uv.Style {
	pal := &p.app.palette
	if !selected {
		return pal.panelText
	}
	if p.focusChart {
		return pal.focusedTitle
	}
	return pal.selectedRow
}

// flowListMarks tell how a flow's last run went, whether it is a draft and whether a trigger
// starts it; a function is marked ƒ.
func flowListMarks(f flow.Flow, enabled map[string]bool, run *flowRun) string {
	if f.Function {
		return map[bool]string{true: "✗ ", false: "ƒ "}[f.Problem != nil]
	}
	mark := "  "
	switch {
	case run != nil && run.view.waiting:
		mark = "⏸ "
	case run != nil && run.view.running:
		mark = spinnerAt(time.Now()) + " "
	case f.Problem != nil:
		mark = "✗ "
	default:
		if r, ran := flow.LastResult(flow.ResultsDir(), f.Name); ran {
			mark = map[bool]string{true: "✓ ", false: "✗ "}[r.OK]
		}
	}
	if f.Draft {
		mark += "✎ "
	}
	if enabled[f.Name] && len(f.TriggerLabels()) > 0 {
		mark += "⏰ "
	}
	return mark
}

// drawFlowChart draws the flow's chart, under its description and last run.
func (p *inspectPanel) drawFlowChart(screen uv.Screen, area image.Rectangle, f flow.Flow) {
	pal := &p.app.palette
	last := p.result(f)
	p.warnings = nil
	if f.Problem == nil {
		p.warnings = f.Warnings(p.app.scripts.Find)
	}
	if p.showScope && area.Dx() >= leastSideWidth+leastChartWidth {
		width := min(p.scopeCols(), area.Dx()-leastChartWidth)
		scope := image.Rect(area.Max.X-width, area.Min.Y, area.Max.X, area.Max.Y)
		area.Max.X = scope.Min.X
		defer p.drawScope(screen, scope, f, last) // after the chart, which finds the selection
	}
	info := p.chartInfoText(f, last)
	if f.Description != "" {
		info = f.Description + "  " + info
	}
	p.drawChartTop(screen, area, info)
	canvasArea := image.Rect(area.Min.X, area.Min.Y+1, area.Max.X, area.Max.Y)
	if f.Problem != nil {
		drawText(screen, area.Min.X+1, canvasArea.Min.Y, area.Max.X, "✗ "+f.Problem.Error(), pal.status)
		canvasArea.Min.Y += 2
	}
	p.layoutFlowChart(f, last)
	canvasArea = p.drawDetails(screen, canvasArea, f, last)
	p.chartArea = canvasArea
	if p.centered {
		p.centerPan()
	}
	p.chart.blit(screen, canvasArea, p.pan)
}

// chartInfoText is the line above the chart: the run shown, the zoom, the timeout and the
// triggers.
func (p *inspectPanel) chartInfoText(f flow.Flow, last *flow.Result) string {
	info := p.runText(last) + fmt.Sprintf("  zoom %d/%d", p.zoom+1, len(boxWidths))
	run := p.app.flowRuns[f.Name]
	switch _, running := flow.ReadProgress(flow.ResultsDir(), f.Name); {
	case run != nil && !f.Function:
		info = runStateText(run) + fmt.Sprintf("  zoom %d/%d", p.zoom+1, len(boxWidths))
	case running && !f.Function:
		info = "running now ▶" + fmt.Sprintf("  zoom %d/%d", p.zoom+1, len(boxWidths))
	}
	if f.Function {
		info = p.usedByText(f) + fmt.Sprintf("  zoom %d/%d", p.zoom+1, len(boxWidths))
	}
	if f.Timeout != "" {
		info += "  timeout " + f.Timeout
	}
	if triggers := triggersText(f, flow.Enabled(flow.TriggersFile())[f.Name]); triggers != "" {
		info += "  " + triggers
	}
	return info
}

// usedByText tells who calls a function, which a change to it reaches.
func (p *inspectPanel) usedByText(f flow.Flow) string {
	callers := flow.Callers(p.entries(), f.Name)
	if len(callers) == 0 {
		return "function · nothing calls it yet"
	}
	return "function · used by " + strings.Join(callers, ", ")
}

// layoutFlowChart builds the chart, moving a selection that no longer exists to the first step.
func (p *inspectPanel) layoutFlowChart(f flow.Flow, last *flow.Result) {
	progress, running := flow.ReadProgress(flow.ResultsDir(), f.Name)
	if f.Function {
		running = false
	}
	if running {
		last = nil // the marks of the run before would mix with this one's
	}
	if inside := strings.Index(progress.Path, "/call/"); inside >= 0 {
		progress.Path = progress.Path[:inside] // a function's step runs inside its call's card
	}
	style := chartStyle{pal: &p.app.palette, zoom: p.zoom, selected: p.selected, describe: p.app.scriptDescription, result: last, ranged: p.ranged(), moving: p.moving, carried: p.carried(), running: progress.Path}
	style.warned = map[string]bool{}
	for _, w := range p.warnings {
		style.warned[w.Path] = true
	}
	p.chart = buildChart(f, style)
	if _, ok := p.chart.block(p.selected); !ok && len(p.chart.blocks) > 0 {
		p.selected = p.chart.firstStep().key
		style.selected = p.selected
		p.chart = buildChart(f, style)
	}
	if run := p.app.flowRuns[f.Name]; running && (run == nil || !run.view.waiting) {
		p.chart.drawFlowing(&p.app.palette, progress.Path, progress.Since, p.app.now())
		p.app.keepFlowing()
	}
	if gap, ok := p.dropGap(); ok {
		step, _ := f.Step(p.drag.card)
		p.chart.drawGhost(&p.app.palette, gap, step.Label())
	}
}

// runText tells which run the chart shows and how it went.
func (p *inspectPanel) runText(r *flow.Result) string {
	which := "last run"
	if p.run != nil {
		which = "run of"
	}
	switch {
	case r == nil:
		return "never run; r runs it"
	case r.OK:
		return fmt.Sprintf("%s %s ✓ in %s", which, r.Start.Format("Jan 2 15:04"), r.End.Sub(r.Start).Round(time.Millisecond))
	}
	return fmt.Sprintf("%s %s ✗ exit %d", which, r.Start.Format("Jan 2 15:04"), r.Exit)
}

// RowAt is what a click under point works: in an editor, its cell, button, option or item, or
// else the row of the flows' list, which lights under the mouse.
func (p *inspectPanel) RowAt(point image.Point) (image.Rectangle, bool, bool) {
	if name := p.foldAt(point); name != "" {
		return p.folds[name], false, true
	}
	if p.editor != nil {
		rect, focused, ok := p.editor.hitAt(point.Add(p.origin))
		return rect.Sub(p.origin), focused, ok
	}
	if p.chart != nil && point.In(p.chartArea) {
		if block, ok := p.chart.blockAt(point.Sub(p.chartArea.Min).Add(p.pan)); ok {
			rect := block.rect.Sub(p.pan).Add(p.chartArea.Min).Intersect(p.chartArea)
			return rect, block.key == p.selected, true
		}
	}
	_, selected, _ := p.selectedRow()
	return listRowAt(p.list, point, p.first, len(p.rows()), selected)
}

// WantsMouseAt takes the mouse over the list and the chart.
func (p *inspectPanel) WantsMouseAt(point image.Point) bool {
	return p.foldAt(point) != "" || areaAt(p.edges, point) != "" || p.resizing != nil || point.In(p.list) || point.In(p.chartArea) || point.In(p.details) || p.editor != nil && point.In(p.editorArea)
}

// SendMouse selects the flow or the block clicked; a double click on a step tells what it does.
// Dragging the chart moves it, and the wheel scrolls it (with shift, across).
func (p *inspectPanel) SendMouse(event uv.MouseEvent) {
	m := event.Mouse()
	point := image.Pt(m.X, m.Y)
	if p.foldMouse(event, point) {
		return
	}
	if p.editor != nil {
		p.editorMouse(event)
		return
	}
	if p.listMouse(event, point) {
		return
	}
	switch event.(type) {
	case uv.MouseClickEvent:
		if m.Button != uv.MouseLeft {
			return
		}
		if point.In(p.details) {
			p.focusChart = true
			return
		}
		p.drag = &chartDrag{from: point, pan: p.pan, over: point}
		if block, ok := p.blockAt(point); ok && !block.isInsertion() && !block.params && m.Mod&(uv.ModAlt|uv.ModCtrl) != 0 {
			p.drag.card = block.path
		}
	case uv.MouseMotionEvent:
		if p.drag == nil {
			return
		}
		p.drag.moved, p.drag.over = true, point
		if p.drag.card == "" {
			p.pan, p.centered = p.clampPan(p.drag.pan.Sub(point.Sub(p.drag.from))), false
			return
		}
		// The details go while a card is carried: the chart stays put and takes their rows now, so
		// the card can land there before the next draw.
		p.centered = false
		p.chartArea, p.details = p.chartArea.Union(p.details), image.Rectangle{}
		p.panAtEdge(point)
	case uv.MouseReleaseEvent:
		switch {
		case p.drag == nil:
		case !p.drag.moved:
			p.clickChart(point)
		case p.drag.card != "":
			p.dropCard(p.drag.card, point)
		}
		p.drag = nil
	case uv.MouseWheelEvent:
		if point.In(p.details) {
			p.scrollDetails(map[uv.MouseButton]int{uv.MouseWheelUp: -1, uv.MouseWheelDown: 1}[m.Button])
			return
		}
		p.wheel(m)
	}
}

func (p *inspectPanel) wheel(m uv.Mouse) {
	heading := map[uv.MouseButton]layout.Heading{uv.MouseWheelUp: layout.Up, uv.MouseWheelDown: layout.Down}[m.Button]
	if m.Mod&uv.ModShift != 0 {
		heading = map[layout.Heading]layout.Heading{layout.Up: layout.Left, layout.Down: layout.Right}[heading]
	}
	if m.Mod&uv.ModCtrl != 0 {
		p.setZoom(p.zoom + map[layout.Heading]int{layout.Up: 1, layout.Down: -1}[heading])
		return
	}
	p.panBy(heading)
}

// clickFlow selects the row at index, opening or closing it when it is a folder.
func (p *inspectPanel) clickFlow(index int) {
	rows := p.rows()
	if index < 0 || index >= len(rows) {
		return
	}
	row := rows[index]
	p.selectRow(row)
	p.focusChart = false
	if row.entry == nil {
		p.app.setExpanded(row.folder, !p.app.folderOpen(row.folder))
	}
}

// blockAt is the chart's block under point of the panel.
func (p *inspectPanel) blockAt(point image.Point) (chartBlock, bool) {
	if p.chart == nil || !point.In(p.chartArea) {
		return chartBlock{}, false
	}
	return p.chart.blockAt(point.Sub(p.chartArea.Min).Add(p.pan))
}

// edgeReach is how near the chart's edge a carried card pans the chart that way.
const edgeReach = 2

// panAtEdge pans the chart toward the edge a carried card is near, to reach what is past it.
func (p *inspectPanel) panAtEdge(point image.Point) {
	area, step := p.chartArea, image.Point{}
	switch {
	case point.Y < area.Min.Y+edgeReach:
		step.Y = -1
	case point.Y >= area.Max.Y-edgeReach:
		step.Y = 1
	}
	switch {
	case point.X < area.Min.X+edgeReach:
		step.X = -2
	case point.X >= area.Max.X-edgeReach:
		step.X = 2
	}
	if step != (image.Point{}) {
		p.pan, p.centered = p.clampPan(p.pan.Add(step)), false
	}
}

// carried is the path of the step whose card the mouse carries, or "".
func (p *inspectPanel) carried() string {
	if p.drag == nil || !p.drag.moved {
		return ""
	}
	return p.drag.card
}

// dropGap is the place the carried card would drop at, nearest the mouse.
func (p *inspectPanel) dropGap() (chartGap, bool) {
	if p.carried() == "" || p.chart == nil || !p.drag.over.In(p.chartArea) {
		return chartGap{}, false
	}
	return p.chart.dropAt(p.drag.over.Sub(p.chartArea.Min).Add(p.pan), p.drag.card)
}

// dropCard puts the carried step at the place its dashed outline shows; let go elsewhere, it
// stays where it was.
func (p *inspectPanel) dropCard(path string, point image.Point) {
	p.drag.over = point
	f, _, ok := p.current()
	gap, on := p.dropGap()
	if !ok || !on {
		return
	}
	p.app.dropStep(f, path, gap.slot.parent, gap.slot.branch, gap.index, p.selectMoved)
}

func (p *inspectPanel) clickChart(point image.Point) {
	p.focusChart = true
	if p.chart == nil {
		return
	}
	block, ok := p.chart.blockAt(point.Sub(p.chartArea.Min).Add(p.pan))
	if !ok {
		return
	}
	again := block.key == p.clickedKey && time.Since(p.lastClick) < doubleClick
	p.selected, p.clickedKey, p.lastClick, p.anchor = block.key, block.key, time.Now(), ""
	if f, _, ok := p.current(); ok && again && !block.isInsertion() {
		p.app.aboutStep(f, block.path, p.result(f))
		p.clickedKey = ""
	}
}

func (p *inspectPanel) Resize(pty.Size) {}
func (p *inspectPanel) Paste(text string) {
	if run := p.shownRun(); run != nil {
		run.view.Paste(text)
		return
	}
	if p.editor != nil {
		p.editor.paste(text)
	}
}
func (p *inspectPanel) Close() {}

func (p *inspectPanel) Cursor() (uv.Position, bool) {
	if run := p.shownRun(); run != nil {
		if at, ok := run.view.Cursor(); ok {
			return at.Add(p.runArea.Min), true
		}
	}
	return image.Point{}, false
}

// Title names the flow selected, the frame being the inspect's only title.
func (p *inspectPanel) Title() string {
	if f, _, ok := p.current(); ok {
		return f.Name
	}
	return "inspect"
}

// copyChart copies the flow's whole chart, as drawn at the zoom shown, to the clipboard.
func (p *inspectPanel) copyChart(f flow.Flow) {
	if p.chart == nil {
		p.layoutFlowChart(f, p.result(f))
	}
	p.app.copyToClipboard(p.chart.text())
	p.app.notice = "the chart of " + f.Name + " is on the clipboard"
}
