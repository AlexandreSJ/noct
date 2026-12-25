package app

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/AlexandreSJ/noct/internal/pty"
	"github.com/AlexandreSJ/noct/internal/script"
	"github.com/AlexandreSJ/noct/internal/tree"
)

// minDetailsWidth is the narrowest panel that shows the selected script's details beside the list.
const minDetailsWidth = 70

const scriptsHints = "{enter} run  {e} edit  {a} new  {N} directory  {m} move  {f} filter  {?} all keys  {ctrl+d} close"

// scriptsPanel lists the saved scripts, with the selected one's details and notes beside them.
// Folders come first, closed until opened, each followed by its scripts behind a bar. It is where the
// multiplexer ends and noct's own features begin; flows join it in phase 2.
type scriptsPanel struct {
	app      *App
	close    func()
	selected int
	// selectedKey and seenLoad keep the selection on the same row when the list is read again,
	// sorted in another order or a folder collapses.
	selectedKey string
	seenLoad    int

	// list is where the list was last drawn, relative to the panel, and first the row on its
	// top line: what a click lands on. height is how many rows it showed, a page for pgup, and
	// rowCount how many it had.
	list     image.Rectangle
	first    int
	height   int
	rowCount int

	// notes caches the notes of script notesOf, read again when the selection or library changes.
	notesOf     string
	notesLoaded int
	notes       string
	// images are the pictures the notes show, read again when their files change.
	images noteImages
	// filter narrows the list to the scripts that hold what is typed, their folders open.
	filter listFilter
	// drag is a script pressed in the list, to drop on a directory.
	drag *scriptDrag
}

// panelRow is a line of the list: a folder (script nil), or a script, inside folder when set,
// depth folders deep. count is how many scripts a folder shows, in its folders too.
type panelRow struct {
	folder *script.Folder
	script *script.Script
	depth  int
	count  int
}

func (r panelRow) key() string {
	if r.script != nil {
		return r.script.Dir
	}
	return "folder:" + r.folder.Dir
}

// rows are the lines of the list: each folder with its folders and scripts below it unless
// collapsed, then the scripts outside folders.
// While the filter narrows it, a folder shows open with the scripts it keeps, and whole when its
// own name matches; folders it keeps nothing of are left out.
func (p *scriptsPanel) rows() []panelRow {
	lib := &p.app.scripts
	byDir := map[string]*script.Folder{}
	var folders []treeFolder
	var scripts []*script.Script
	var in []string
	for i := range lib.Folders {
		f := &lib.Folders[i]
		byDir[f.Dir] = f
		folders = append(folders, treeFolder{id: f.Dir, parent: f.Parent, name: f.Name})
		for j := range f.Scripts {
			scripts, in = append(scripts, &f.Scripts[j]), append(in, f.Dir)
		}
	}
	for j := range lib.Scripts {
		scripts, in = append(scripts, &lib.Scripts[j]), append(in, "")
	}
	list := treeList{
		folders: folders, in: in, filtering: p.filter.query() != "",
		open:       func(id string) bool { return p.app.expanded[id] },
		keepItem:   func(i int) bool { return p.keepsScript(scripts[i]) },
		keepFolder: func(id string) bool { return p.filter.keeps(byDir[id].Name) },
	}
	var rows []panelRow
	for _, r := range list.rows() {
		row := panelRow{folder: byDir[r.folder], depth: r.depth, count: r.count}
		if !r.isFolder() {
			row.script = scripts[r.item]
		}
		rows = append(rows, row)
	}
	return rows
}

// keepsScript tells whether the filter keeps a script: by its name, description, folder or what
// it runs.
func (p *scriptsPanel) keepsScript(s *script.Script) bool {
	return p.filter.keeps(s.Name, s.Description, s.Folder, s.Run)
}

// reselect keeps the selection on its row when the filter still shows it, or moves it to the
// first script shown.
func (p *scriptsPanel) reselect() {
	rows := p.rows()
	p.first = 0
	if i := slices.IndexFunc(rows, func(r panelRow) bool { return r.key() == p.selectedKey }); i >= 0 {
		p.selected = i
		return
	}
	p.selected = max(slices.IndexFunc(rows, func(r panelRow) bool { return r.script != nil }), 0)
}

// takesText tells that the keys type in the filter, as they are pressed.
func (p *scriptsPanel) takesText() bool { return p.filter.typing }

// filterKey runs the filter's keys: typing in it while it is open, f or / to open it, esc to clear
// it. It tells whether it used the key.
func (p *scriptsPanel) filterKey(key uv.KeyPressEvent) bool {
	if p.filter.typing {
		used, changed := p.filter.handleKey(key)
		if changed {
			p.reselect()
		}
		return used
	}
	switch name := key.String(); {
	case isFilterKey(name):
		p.filter.start()
		return true
	case name == "esc" && p.filter.on():
		p.filter.clear()
		p.reselect()
		return true
	case name == "?":
		p.app.showContextKeys("scripts", "scripts keys", "click selects a script, or opens or closes a directory; drag a script onto a directory to move it there")
		return true
	}
	return false
}

// current is the selected row, kept in range as the list changes.
func (p *scriptsPanel) current() (panelRow, bool) {
	rows := p.rows()
	if len(rows) == 0 {
		return panelRow{}, false
	}
	if p.seenLoad != p.app.scriptsLoaded {
		p.seenLoad = p.app.scriptsLoaded
		if i := slices.IndexFunc(rows, func(r panelRow) bool { return r.key() == p.selectedKey }); i >= 0 {
			p.selected = i
		}
	}
	p.selected = min(max(p.selected, 0), len(rows)-1)
	p.selectedKey = rows[p.selected].key()
	return rows[p.selected], true
}

func (p *scriptsPanel) SendKey(key uv.KeyPressEvent) {
	p.current() // the list may have changed since the last key: find the selection first
	if p.filterKey(key) {
		return
	}
	name := key.String()
	switch name {
	case "ctrl+d":
		p.close()
		return
	case "L", "shift+l":
		p.app.linkFolder()
		return
	}
	if to, ok := listMove(name, p.selected, len(p.rows()), p.height); ok {
		p.selected = to
	}
	row, ok := p.current()
	switch {
	case p.organizeKey(name, row, ok):
	case name == "ctrl+o":
		dir := p.app.scriptsDir()
		if row.folder != nil {
			dir = row.folder.Dir
		}
		p.app.openFolder(dir)
	case ok && row.script == nil:
		p.folderKey(name, row)
	case ok:
		p.scriptKey(name, row)
	}
}

func (p *scriptsPanel) folderKey(name string, row panelRow) {
	expanded := p.app.expanded[row.folder.Dir]
	switch name {
	case "enter", "space":
		p.app.setExpanded(row.folder.Dir, !expanded)
	case "left", "h":
		if !expanded && row.folder.Parent != "" { // closed already: up to the folder it is in
			p.selectKey("folder:" + row.folder.Parent)
			return
		}
		p.app.setExpanded(row.folder.Dir, false)
	case "right", "l":
		p.app.setExpanded(row.folder.Dir, true)
	case "delete":
		p.app.removeFolder(*row.folder)
	}
}

func (p *scriptsPanel) scriptKey(name string, row panelRow) {
	s := *row.script
	switch name {
	case "enter":
		p.app.runScript(s)
	case "e":
		if s.Problem != nil {
			p.app.editScriptFiles(s) // the form needs a script that loads
			return
		}
		p.app.openScriptForm(&s, row.folder)
	case "delete":
		p.app.deleteScript(s)
	case "P", "shift+p":
		p.app.promoteScript(s)
	case "left", "h":
		if row.folder != nil {
			p.selectKey(panelRow{folder: row.folder}.key())
		}
	}
}

func (p *scriptsPanel) selectKey(key string) {
	if i := slices.IndexFunc(p.rows(), func(r panelRow) bool { return r.key() == key }); i >= 0 {
		p.selected, p.selectedKey = i, key
	}
}

func (p *scriptsPanel) Draw(screen uv.Screen, area uv.Rectangle) {
	pal := &p.app.palette
	rows := drawHints(screen, area, p.app.footer("scripts", scriptsHints), pal.panelMuted)
	body := image.Rect(area.Min.X, area.Min.Y, area.Max.X, area.Max.Y-rows)
	body = p.drawProblems(screen, body)
	if p.filter.on() && body.Dy() > 3 {
		kept, total := 0, len(p.app.scripts.Scripts)
		for _, r := range p.rows() {
			if r.script != nil {
				kept++
			}
		}
		for _, f := range p.app.scripts.Folders {
			total += len(f.Scripts)
		}
		if p.filter.query() == "" {
			kept = total // nothing typed keeps them all, closed folders too
		}
		p.filter.draw(screen, body.Min.X+1, body.Min.Y, body.Max.X, filterCount(kept, total), pal)
		body.Min.Y += 2
	}
	row, ok := p.current()
	if !ok && p.filter.on() {
		drawCentered(screen, body, body.Min.Y+body.Dy()/2, "no script matches", pal.panelMuted)
		p.list = image.Rectangle{}
		return
	}
	if !ok {
		drawCentered(screen, body, body.Min.Y+body.Dy()/2-1, "no scripts yet", pal.panelHeading)
		drawCentered(screen, body, body.Min.Y+body.Dy()/2+1, p.app.hint("scripts", "{a} creates a script, {N} a directory, {L} links one from anywhere"), pal.panelMuted)
		return
	}
	list := body
	if body.Dx() >= minDetailsWidth {
		list.Max.X = body.Min.X + max(body.Dx()*2/5, 30)
		details := image.Rect(list.Max.X+2, body.Min.Y, body.Max.X, body.Max.Y)
		if row.script != nil {
			p.drawDetails(screen, details, *row.script)
		} else {
			p.drawFolder(screen, details, *row.folder)
		}
	}
	p.drawList(screen, list)
	p.list = list.Sub(area.Min)
}

// RowAt is the list's row under point, which a click selects.
func (p *scriptsPanel) RowAt(point image.Point) (image.Rectangle, bool, bool) {
	return listRowAt(p.list, point, p.first, p.rowCount, p.selected)
}

// WantsMouseAt takes clicks on the list; the details and notes stay selectable.
func (p *scriptsPanel) WantsMouseAt(point image.Point) bool {
	return point.In(p.list)
}

// SendMouse selects the row clicked, opening or closing a folder; the wheel moves the selection.
func (p *scriptsPanel) SendMouse(event uv.MouseEvent) {
	p.current() // the list may have changed since the last click: find the selection first
	m := event.Mouse()
	if p.listMouse(event, image.Pt(m.X, m.Y)) {
		return
	}
	rows := p.rows()
	switch event.(type) {
	case uv.MouseWheelEvent:
		switch m.Button {
		case uv.MouseWheelUp:
			p.selected = max(p.selected-1, 0)
		case uv.MouseWheelDown:
			p.selected = min(p.selected+1, len(rows)-1)
		}
	}
}

// clickRow selects the row at index, opening or closing it when it is a folder.
func (p *scriptsPanel) clickRow(rows []panelRow, index int) {
	if index >= len(rows) {
		return
	}
	p.selected, p.selectedKey = index, rows[index].key()
	if row := rows[index]; row.script == nil {
		p.app.setExpanded(row.folder.Dir, !p.app.expanded[row.folder.Dir])
	}
}

// drawProblems lists the folders that could not be read at the bottom of area and returns the rest.
func (p *scriptsPanel) drawProblems(screen uv.Screen, area image.Rectangle) image.Rectangle {
	problems := p.app.scripts.Problems
	shown := min(len(problems), 3, max(area.Dy()-3, 0))
	for i := range shown {
		drawText(screen, area.Min.X+1, area.Max.Y-shown+i, area.Max.X, "! "+problems[i].Error(), p.app.palette.status)
	}
	if shown > 0 {
		area.Max.Y -= shown + 1
	}
	return area
}

// drawList shows one row per line, scrolled to keep the selection visible. The scripts of a folder
// hang from it behind a bar; the folder being browsed, and its bar, are in the accent color.
func (p *scriptsPanel) drawList(screen uv.Screen, area image.Rectangle) {
	pal := &p.app.palette
	rows := p.rows()
	active := rows[p.selected].folder
	first := listFirst(p.first, p.selected, len(rows), area.Dy())
	p.first, p.height, p.rowCount = first, area.Dy(), len(rows)
	for i := first; i < len(rows) && i-first < area.Dy(); i++ {
		row, y := rows[i], area.Min.Y+i-first
		label, value := p.rowText(row)
		inActive := row.folder != nil && row.folder == active
		bar := pal.unfocusedFrame
		if active != nil && rowParent(row) == active.Dir {
			bar = pal.focusedFrame
		}
		drawTreeRow(screen, area, y, row.depth, label, value, p.rowStyle(row, i == p.selected, inActive), pal.unfocusedFrame, bar)
	}
}

// rowParent is the Dir of the folder a row hangs from: a script's folder, or the one a folder is in.
func rowParent(row panelRow) string {
	switch {
	case row.folder == nil:
		return ""
	case row.script != nil:
		return row.folder.Dir
	}
	return row.folder.Parent
}

// rowStyle colors the selected row, folders as headings, and the folder being browsed in the accent.
func (p *scriptsPanel) rowStyle(row panelRow, selected, inActive bool) uv.Style {
	pal := &p.app.palette
	switch {
	case selected:
		return pal.selectedRow
	case row.script == nil && inActive:
		return pal.focusedTitle
	case row.script == nil:
		return pal.panelHeading
	}
	return pal.panelText
}

// folderKinds say where a folder comes from, beside its number of scripts.
var folderKinds = map[script.FolderKind]string{script.GroupFolder: "", script.LinkedFolder: "linked · ", script.ProjectFolder: "project · "}

// rowText is a row's name and what shows on its right. A folder shows + while closed and - while
// open; the bar before the scripts of a folder is drawn apart.
func (p *scriptsPanel) rowText(row panelRow) (label, value string) {
	if row.script == nil {
		open := p.app.expanded[row.folder.Dir] || p.filter.query() != "" // the filter opens the folders it keeps
		name := row.folder.Name
		if row.folder.Parent != "" {
			name = tree.Base(name)
		}
		return folderSign(open) + name, fmt.Sprintf("%s%d", folderKinds[row.folder.Kind], row.count)
	}
	s := row.script
	if s.Problem != nil {
		return "✗ " + s.Name, "broken"
	}
	if s.Draft {
		return "✎ " + s.Name, "draft"
	}
	if row.folder != nil && row.folder.Kind == script.ProjectFolder {
		return s.Name, "" // asking its program for a version would run a cloned project's code
	}
	return s.Name, p.version(*s)
}

func (p *scriptsPanel) version(s script.Script) string {
	version, known := p.app.versions.Lookup(s)
	if !known {
		return "…"
	}
	return version
}

type styledLine struct {
	text  string
	style uv.Style
}

func (p *scriptsPanel) drawDetails(screen uv.Screen, area image.Rectangle, s script.Script) {
	pal := &p.app.palette
	if s.Problem != nil {
		p.drawBroken(screen, area, s)
		return
	}
	lines := []styledLine{
		{s.ID(), pal.panelHeading},
		{s.Description, pal.panelText},
		{"", pal.panelText},
		{"$ " + strings.Join(strings.Fields(s.Run), " "), pal.panelMuted},
		{s.Dir, pal.panelMuted},
	}
	if s.Program != "" {
		lines = append(lines, styledLine{s.Program + " " + p.version(s), pal.panelMuted})
	}
	y := drawLines(screen, area, area.Min.Y, lines) + 1
	for _, line := range strings.Split(p.notesFor(s), "\n") {
		if y >= area.Max.Y {
			return
		}
		if path, alt, ok := imageIn(line, s.Dir); ok {
			y += p.drawNoteImage(screen, image.Rect(area.Min.X, y, area.Max.X, area.Max.Y), path, alt)
			continue
		}
		for _, wrapped := range strings.Split(ansi.Wrap(line, area.Dx(), ""), "\n") {
			if y >= area.Max.Y {
				return
			}
			drawText(screen, area.Min.X, y, area.Max.X, wrapped, pal.panelText)
			y++
		}
	}
}

// drawNoteImage draws the image of a notes line in area, or a line saying why it cannot show,
// and returns the rows it took.
func (p *scriptsPanel) drawNoteImage(screen uv.Screen, area image.Rectangle, path, alt string) int {
	if p.images == nil {
		p.images = noteImages{}
	}
	maxRows := min(maxNoteImageRows, area.Dy())
	if p.app.imagesEnabled && p.app.screen != nil {
		rows, err := p.app.drawKittyImage(screen, area, p.images, path, maxRows)
		if err == nil {
			return rows
		}
	}
	rows, err := p.images.blocks(path, area.Dx(), maxRows)
	if err != nil {
		drawText(screen, area.Min.X, area.Min.Y, area.Max.X, "▣ "+cmpOr(alt, filepath.Base(path))+": "+err.Error(), p.app.palette.panelMuted)
		return 1
	}
	return drawBlocks(screen, area, rows)
}

// drawFolder shows where a folder is and what can be done with it.
func (p *scriptsPanel) drawFolder(screen uv.Screen, area image.Rectangle, f script.Folder) {
	pal := &p.app.palette
	about := map[script.FolderKind]string{
		script.GroupFolder:   "A directory of your scripts. del deletes it with its scripts.",
		script.LinkedFolder:  "A directory added by its path. del stops showing it; its files stay.",
		script.ProjectFolder: "The scripts of the project noct was opened in (.noct/scripts).",
	}[f.Kind]
	drawLines(screen, area, area.Min.Y, []styledLine{
		{f.Name, pal.panelHeading},
		{fmt.Sprintf("%d scripts", len(f.Scripts)), pal.panelText},
		{"", pal.panelText},
		{f.Dir, pal.panelMuted},
		{"", pal.panelText},
		{about, pal.panelMuted},
		{"enter or space opens and closes it; n creates a script in it.", pal.panelMuted},
	})
}

// drawLines writes lines from row y, returning the row after the last one written.
func drawLines(screen uv.Screen, area image.Rectangle, y int, lines []styledLine) int {
	for _, line := range lines {
		if y >= area.Max.Y {
			break
		}
		drawText(screen, area.Min.X, y, area.Max.X, line.text, line.style)
		y++
	}
	return y
}

// drawBroken shows why a script cannot be loaded and how to fix it.
func (p *scriptsPanel) drawBroken(screen uv.Screen, area image.Rectangle, s script.Script) {
	pal := &p.app.palette
	text := "✗ " + s.ID() + "\n\n" + s.Problem.Error() + "\n\ne opens it in the editor to fix it."
	if _, err := os.Stat(s.BackupFile()); err == nil {
		text += "\nThe last working version is in " + s.BackupFile() + "."
	}
	for i, line := range strings.Split(ansi.Wrap(text, area.Dx(), ""), "\n") {
		if area.Min.Y+i >= area.Max.Y {
			return
		}
		style := pal.panelText
		if i == 0 {
			style = pal.status
		}
		drawText(screen, area.Min.X, area.Min.Y+i, area.Max.X, line, style)
	}
}

func (p *scriptsPanel) notesFor(s script.Script) string {
	if p.notesOf != s.Dir || p.notesLoaded != p.app.scriptsLoaded {
		p.notesOf, p.notesLoaded, p.notes = s.Dir, p.app.scriptsLoaded, strings.TrimSpace(s.Notes())
	}
	return p.notes
}

func (p *scriptsPanel) Resize(pty.Size) {}
func (p *scriptsPanel) Paste(string)    {}
func (p *scriptsPanel) Close()          {}

func (p *scriptsPanel) Cursor() (uv.Position, bool) {
	return image.Point{}, false
}

func (p *scriptsPanel) Title() string {
	return "scripts"
}
