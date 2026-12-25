package app

import (
	"slices"
	"strings"
	"unicode/utf8"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
)

// keyAction is something a key does in a context. Its keys do the same thing everywhere in the
// context; the handler understands the first of them, the one a changed key stands for.
type keyAction struct {
	id       string // its name in the config file
	label    string
	defaults []string
}

// keyContext is a screen whose keys can change: noct's mode after the prefix, a panel, a popup.
// Where typing marks it, characters without ctrl or alt type text: they can be neither taken
// for an action nor blocked. Esc always cancels and is never part of a context.
type keyContext struct {
	id      string // its section in the config file
	label   string
	typing  bool
	actions []keyAction
}

// keyContexts are the contexts in the order the binds list them. Keys a handler knows but no
// action names (tab numbers, a choice's letters, what programs in panes get) do not change.
var keyContexts = []keyContext{
	{id: "commands", label: "commands (after the prefix)", actions: []keyAction{
		{"focus-left", "focus left, or the previous tab", []string{"left", "h"}},
		{"focus-down", "focus down", []string{"down", "j"}},
		{"focus-up", "focus up", []string{"up", "k"}},
		{"focus-right", "focus right, or the next tab", []string{"right", "l"}},
		{"next-tab", "next tab", []string{"tab"}},
		{"previous-tab", "previous tab", []string{"shift+tab"}},
		{"new-tab", "new tab", []string{"t"}},
		{"templates", "open a template", []string{"T", "shift+t"}},
		{"new-panel", "new panel", []string{"p"}},
		{"scripts", "scripts panel", []string{"s"}},
		{"flows", "inspect flows", []string{"i"}},
		{"logs", "logs and calendar", []string{"v"}},
		{"floating", "floating panel", []string{"u"}},
		{"duplicate", "duplicate the terminal", []string{"D", "shift+d"}},
		{"search", "search", []string{"space", "'"}},
		{"mcp", "MCP", []string{"y"}},
		{"sessions", "sessions", []string{"o"}},
		{"program-help", "program help", []string{"?"}},
		{"move", "move", []string{"a"}},
		{"move-tab", "move the tab", []string{"m"}},
		{"resize", "resize", []string{"n"}},
		{"stack", "stacked or split", []string{"w"}},
		{"fullscreen", "fullscreen", []string{"f"}},
		{"rename-tab", "rename tab", []string{"r"}},
		{"rename-panel", "rename panel", []string{"e"}},
		{"colors", "colors of the panel and tab", []string{"P", "shift+p"}},
		{"save-template", "save the tab as a template", []string{"R", "shift+r"}},
		{"scroll", "scroll history", []string{"g"}},
		{"close", "close", []string{"x"}},
		{"config", "config", []string{","}},
		{"updates", "updates and changelog", []string{"c"}},
		{"detach", "detach", []string{"d"}},
		{"quit", "quit", []string{"q"}},
		{"lock", "lock or unlock the shortcuts", []string{"b"}},
	}},
	{id: "move", label: "move", actions: []keyAction{
		{"left", "move left", []string{"left", "h"}},
		{"down", "move down", []string{"down", "j"}},
		{"up", "move up", []string{"up", "k"}},
		{"right", "move right", []string{"right", "l"}},
		{"done", "done", []string{"enter"}},
	}},
	{id: "move-tab", label: "move tab", actions: []keyAction{
		{"left", "move the tab left", []string{"left", "h"}},
		{"right", "move the tab right", []string{"right", "l"}},
		{"done", "done", []string{"enter"}},
	}},
	{id: "resize", label: "resize", actions: []keyAction{
		{"narrower", "narrower", []string{"left", "h"}},
		{"wider", "wider", []string{"right", "l"}},
		{"shorter", "shorter", []string{"up", "k"}},
		{"taller", "taller", []string{"down", "j"}},
		{"done", "done", []string{"enter"}},
	}},
	{id: "scroll", label: "scroll history", actions: []keyAction{
		{"line-up", "a line up", []string{"up", "k", "ctrl+y"}},
		{"line-down", "a line down", []string{"down", "j", "ctrl+e"}},
		{"half-page-up", "half a page up", []string{"ctrl+u"}},
		{"half-page-down", "half a page down", []string{"ctrl+d"}},
		{"page-up", "a page up", []string{"pgup", "ctrl+b"}},
		{"page-down", "a page down", []string{"pgdown", "ctrl+f"}},
		{"top", "the oldest line", []string{"home", "g"}},
		{"bottom", "back to live", []string{"end", "G", "shift+g"}},
		{"filter", "show only the lines matching a pattern, as the program goes on", []string{"f"}},
		{"done", "done (any other key too)", []string{"q", "enter"}},
	}},
	{id: "scripts", label: "scripts panel", actions: []keyAction{
		{"up", "previous", []string{"up", "k"}},
		{"down", "next", []string{"down", "j"}},
		{"first", "first", []string{"home", "g"}},
		{"last", "last", []string{"end", "G", "shift+g"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"enter", "run the script, open or close the directory", []string{"enter"}},
		{"toggle", "open or close the directory", []string{"space"}},
		{"left", "close the directory, or go to it", []string{"left", "h"}},
		{"right", "open the directory", []string{"right", "l"}},
		{"edit", "edit", []string{"e"}},
		{"new", "new script, in the directory selected", []string{"a", "n", "ctrl+n"}},
		{"new-folder", "new directory, in the directory selected", []string{"N", "shift+n"}},
		{"move", "move or rename the script or directory", []string{"m"}},
		{"copy", "copy the script under a new name", []string{"c"}},
		{"add-folder", "link a directory of scripts from anywhere", []string{"L", "shift+l"}},
		{"open-folder", "open the directory", []string{"ctrl+o"}},
		{"promote", "promote a draft", []string{"P", "shift+p"}},
		{"delete", "delete", []string{"delete"}},
		{"filter", "filter the scripts by name, description or directory", []string{"f", "/"}},
		{"keys", "these keys", []string{"?"}},
		{"close", "close the panel", []string{"ctrl+d"}},
	}},
	{id: "flows", label: "inspect flows", actions: []keyAction{
		{"up", "previous flow, or the step above", []string{"up", "k"}},
		{"down", "next flow, or the step below", []string{"down", "j"}},
		{"start", "the flow's start, in the chart", []string{"g"}},
		{"end", "the flow's end, in the chart", []string{"G", "shift+g"}},
		{"first", "the first flow, or the flow's start in the chart", []string{"home"}},
		{"last", "the last flow, or the flow's end in the chart", []string{"end"}},
		{"page-up", "a page up of flows", []string{"pgup"}},
		{"page-down", "a page down of flows", []string{"pgdown"}},

		{"left", "the block to the left", []string{"left", "h"}},
		{"right", "open the chart, or the block to the right", []string{"right", "l"}},
		{"enter", "open the chart, or about the step", []string{"enter"}},
		{"about", "about the step", []string{"space"}},
		{"switch", "list or chart", []string{"tab", "shift+tab"}},
		{"add", "new flow, or add a step", []string{"a"}},
		{"new-function", "new function", []string{"F", "shift+f"}},
		{"new-folder", "new directory, in the directory selected", []string{"N", "shift+n"}},
		{"copy", "copy the flow or function under a new name, or center the chart on the step", []string{"c"}},
		{"run", "run the flow in its terminal", []string{"r"}},
		{"params", "run with variables", []string{"p"}},
		{"test", "test the step", []string{"X", "shift+x"}},
		{"terminal", "show the flow's terminal in place of the chart", []string{"t"}},
		{"terminal-pane", "mirror the flow's terminal in a pane: the same run, answered from either", []string{"T", "shift+t"}},
		{"stop", "stop the flow's run", []string{"S", "shift+s"}},
		{"breakpoint", "add or remove a breakpoint: the run pauses before the step until enter", []string{"b"}},
		{"async", "run the step async, beside the flow until an await, or in turn again", []string{"A", "shift+a"}},
		{"variables", "edit the flow's variables", []string{"v"}},
		{"copy-chart", "copy the chart, as drawn at this zoom", []string{"C", "shift+c"}},
		{"edit", "edit the step", []string{"e"}},
		{"edit-file", "edit the file", []string{"E"}},
		{"move-down", "move the step down", []string{"J", "shift+j", "shift+down"}},
		{"move-up", "move the step up", []string{"K", "shift+k", "shift+up"}},
		{"move-left", "move the step to the branch on the left", []string{"H", "shift+h", "shift+left"}},
		{"move-right", "move the step to the branch on the right", []string{"L", "shift+l", "shift+right"}},
		{"move-mode", "move the step with the arrows; in the list, move or rename the flow or directory", []string{"m"}},
		{"export", "keep a variable an if, a switch or a repeat makes after it", []string{"x"}},
		{"undo", "undo the last change", []string{"z"}},
		{"redo", "redo what was undone", []string{"y"}},
		{"scope", "show the scope", []string{"s"}},
		{"details", "hide or show the description under the chart", []string{"d"}},
		{"triggers", "triggers on or off", []string{"o"}},
		{"add-trigger", "add a trigger", []string{"R", "shift+r"}},
		{"promote", "promote a draft", []string{"P", "shift+p"}},
		{"zoom-in", "zoom in", []string{"+", "="}},
		{"zoom-out", "zoom out", []string{"-"}},
		{"center", "center", []string{"0"}},
		{"pan", "pan the chart with the arrows or hjkl, until w, enter or esc", []string{"w"}},
		{"keys", "these keys", []string{"?"}},
		{"filter", "filter the flows by name or description", []string{"f", "/"}},
		{"delete", "delete the flow or directory, or remove the step", []string{"delete"}},
		{"close", "close the panel", []string{"ctrl+d"}},
	}},
	{id: "logs", label: "logs", actions: []keyAction{
		{"up", "a week back, the previous log, or a line up the log", []string{"up", "k"}},
		{"down", "a week on, the next log, or a line down the log", []string{"down", "j"}},
		{"left", "a day back, back to the calendar, or back to the list", []string{"left", "h"}},
		{"right", "a day on", []string{"right", "l"}},
		{"enter", "the day's logs, the log, or back to the list", []string{"enter"}},
		{"toggle-log", "the day's logs, the log, or back to the list", []string{"space"}},
		{"scroll-log", "the log, a page up", []string{"u"}},
		{"today", "today, or when each line of the log started", []string{"t"}},
		{"home", "today, the first log, or the top of the log", []string{"home"}},
		{"first", "the first log, or the top of the log", []string{"g"}},
		{"last", "the last log, or the live end of the log", []string{"end", "G", "shift+g"}},
		{"previous-month", "previous month", []string{"["}},
		{"next-month", "next month", []string{"]"}},
		{"page-up", "previous month, or a page up the list or the log", []string{"pgup"}},
		{"page-down", "next month, or a page down the list or the log", []string{"pgdown"}},
		{"switch", "calendar or list", []string{"tab", "shift+tab"}},
		{"filter", "filter the logs, or the log's lines", []string{"f"}},
		{"search", "search up the log", []string{"/"}},
		{"next-match", "the next match up the log", []string{"n"}},
		{"previous-match", "the match before, down the log", []string{"N", "shift+n"}},
		{"sort", "sort", []string{"s"}},
		{"all-days", "all days", []string{"a"}},
		{"inspect", "the flow's run", []string{"i"}},
		{"log-alone", "the log alone, or everything", []string{"z"}},
		{"hide-log", "hide or show the log", []string{"v"}},
		{"move-log", "the log on another side", []string{"p"}},
		{"bigger-log", "a bigger log", []string{"+", "="}},
		{"smaller-log", "a smaller log", []string{"-"}},
		{"clear", "clear", []string{"delete"}},
		{"keys", "these keys", []string{"?"}},
		{"close", "close the panel", []string{"ctrl+d"}},
	}},
	{id: "rerun", label: "run again after reopening", actions: []keyAction{
		{"run", "run again", []string{"enter"}},
	}},
	{id: "run", label: "finished run", actions: []keyAction{
		{"restart", "run again", []string{"r"}},
		{"close", "close", []string{"enter", "q", "ctrl+d"}},
	}},
	{id: "sessions", label: "sessions", actions: []keyAction{
		{"up", "previous", []string{"up", "k"}},
		{"down", "next", []string{"down", "j"}},
		{"first", "first", []string{"home"}},
		{"last", "last", []string{"end"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"open", "open", []string{"enter", "o"}},
		{"new", "new", []string{"n"}},
		{"rename", "rename", []string{"r"}},
		{"close-session", "close the session", []string{"x"}},
		{"delete", "delete", []string{"d", "delete"}},
		{"filter", "filter by name", []string{"f"}},
		{"close", "close", []string{"q"}},
	}},
	{id: "updates", label: "updates", actions: []keyAction{
		{"up", "scroll up", []string{"up", "k"}},
		{"down", "scroll down", []string{"down", "j"}},
		{"first", "the top", []string{"home"}},
		{"last", "the end", []string{"end"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"check", "check for new versions", []string{"c"}},
		{"update", "install the newest", []string{"u"}},
		{"restart", "restart into the version installed", []string{"r"}},
		{"copy", "copy the command that updates", []string{"y"}},
		{"close", "close", []string{"q"}},
	}},
	{id: "mcp", label: "MCP", actions: []keyAction{
		{"up", "previous", []string{"up", "k"}},
		{"down", "next", []string{"down", "j"}},
		{"first", "first", []string{"home"}},
		{"last", "last", []string{"end"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"enter", "approve, or copy the setup", []string{"enter"}},
		{"approve", "approve", []string{"y"}},
		{"deny", "deny", []string{"n", "delete"}},
		{"copy", "copy the setup", []string{"c"}},
		{"close", "close", []string{"q"}},
	}},
	{id: "confirm", label: "questions", actions: []keyAction{
		{"yes", "yes", []string{"enter", "y"}},
		{"no", "no", []string{"n"}},
	}},
	{id: "info", label: "about popups", actions: []keyAction{
		{"up", "scroll up", []string{"up", "k"}},
		{"down", "scroll down", []string{"down", "j"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"top", "the top", []string{"home"}},
		{"bottom", "the end", []string{"end"}},
	}},
	{id: "choice", label: "choices", typing: true, actions: []keyAction{
		{"previous", "previous", []string{"up", "k", "shift+tab"}},
		{"next", "next", []string{"down", "j", "tab"}},
		{"first", "first", []string{"home", "pgup"}},
		{"last", "last", []string{"end", "pgdown"}},
		{"choose", "choose", []string{"enter"}},
	}},
	{id: "search", label: "search", typing: true, actions: []keyAction{
		{"up", "previous", []string{"up", "ctrl+p"}},
		{"down", "next", []string{"down", "ctrl+n"}},
		{"first", "first", []string{"home"}},
		{"last", "last", []string{"end"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"open", "open", []string{"enter"}},
		{"erase", "erase a character", []string{"backspace"}},
	}},
	{id: "prompt", label: "text prompts", typing: true, actions: []keyAction{
		{"submit", "submit", []string{"enter"}},
		{"erase", "erase a character", []string{"backspace"}},
		{"clear", "erase to the start", []string{"ctrl+u"}},
	}},
	{id: "flow-editor", label: "flow variables and step forms", actions: []keyAction{
		{"enter", "edit the cell, pick, or press the button", []string{"enter"}},
		{"up", "the row above", []string{"up", "k"}},
		{"down", "the row below", []string{"down", "j"}},
		{"left", "the cell to the left", []string{"left", "h"}},
		{"right", "the cell to the right", []string{"right", "l"}},
		{"first-row", "the first row", []string{"ctrl+up", "ctrl+k"}},
		{"last-row", "the last row", []string{"ctrl+down", "ctrl+j"}},
		{"first-cell", "the row's first cell", []string{"ctrl+left", "ctrl+h"}},
		{"last-cell", "the row's last cell", []string{"ctrl+right", "ctrl+l"}},
		{"next", "the next cell", []string{"tab"}},
		{"previous", "the cell before", []string{"shift+tab"}},
		{"move-up", "move the row up", []string{"K", "shift+k"}},
		{"move-down", "move the row down", []string{"J", "shift+j"}},
		{"mark-up", "mark rows up; ctrl+click marks one, esc lets the marks go", []string{"shift+up"}},
		{"mark-down", "mark rows down", []string{"shift+down"}},
		{"remove", "remove the rows", []string{"delete", "ctrl+delete"}},
		{"double", "double the rows", []string{"d"}},
		{"cut", "cut the rows", []string{"x"}},
		{"copy", "copy the rows, or what is marked in a cell typed in", []string{"c", "ctrl+c"}},
		{"paste", "paste the rows", []string{"v"}},
		{"undo", "undo", []string{"z", "ctrl+z"}},
		{"redo", "redo", []string{"y", "ctrl+y"}},
		{"space", "flip, open the options, or mark the value in a list", []string{"space"}},
		{"filter", "filter a list", []string{"f", "/"}},
		{"save", "save the step", []string{"ctrl+s"}},
		{"help", "hide or show the help", []string{"i"}},
		{"keys", "these keys", []string{"?"}},
	}},
	{id: "form", label: "variables form", typing: true, actions: []keyAction{
		{"run", "run", []string{"enter"}},
		{"next", "next field", []string{"tab", "down"}},
		{"previous", "previous field", []string{"shift+tab", "up"}},
		{"choice-back", "previous choice", []string{"left"}},
		{"choice-on", "next choice", []string{"right"}},
		{"erase", "erase a character", []string{"backspace"}},
		{"clear", "erase to the start", []string{"ctrl+u"}},
	}},
	{id: "script-form", label: "script form", typing: true, actions: []keyAction{
		{"enter", "edit the part, or the next field", []string{"enter"}},
		{"save", "save", []string{"ctrl+s"}},
		{"next", "next field", []string{"tab"}},
		{"previous", "previous field", []string{"shift+tab"}},
		{"up", "field above", []string{"up"}},
		{"down", "field below", []string{"down"}},
		{"left", "field to the left", []string{"left"}},
		{"right", "field to the right", []string{"right"}},
		{"erase", "erase a character", []string{"backspace"}},
		{"clear", "erase to the start", []string{"ctrl+u"}},
	}},
	{id: "config", label: "config", typing: true, actions: []keyAction{
		{"up", "previous setting", []string{"up", "k"}},
		{"down", "next setting", []string{"down", "j"}},
		{"first", "the first setting", []string{"home", "g"}},
		{"last", "the last setting", []string{"end", "G", "shift+g"}},
		{"page-up", "a page up", []string{"pgup"}},
		{"page-down", "a page down", []string{"pgdown"}},
		{"back", "change back", []string{"left", "h"}},
		{"on", "change", []string{"right", "l", "space"}},
		{"enter", "change, or save the text", []string{"enter"}},
		{"copy", "copy the location", []string{"ctrl+c"}},
		{"erase", "erase a character", []string{"backspace"}},
		{"clear", "erase to the start", []string{"ctrl+u"}},
	}},
}

// nonActingCommands are the commands of the "commands" context that move around instead of
// acting: they keep noct mode on, and navigate runs them, never runAction. Every other command
// acts, and is in the search and on the direct shortcut, but the lock, which the direct shortcut
// leaves to the program (alt+b is the shell's word back).
var nonActingCommands = map[string]bool{
	"focus-left": true, "focus-down": true, "focus-up": true, "focus-right": true,
	"next-tab": true, "previous-tab": true,
}

// actionKeys are the default keys of the commands that act, which runAction runs. They come
// from keyContexts, so a command added there is a command everywhere: after the prefix, with
// the direct shortcut, in the search and on its popup row (TestEveryCommandIsWiredEverywhere).
var actionKeys = commandActionKeys()

func commandActionKeys() []string {
	c, _ := keyContextNamed("commands")
	var keys []string
	for _, action := range c.actions {
		if !nonActingCommands[action.id] {
			keys = append(keys, action.defaults...)
		}
	}
	return keys
}

func keyContextNamed(id string) (keyContext, bool) {
	i := slices.IndexFunc(keyContexts, func(c keyContext) bool { return c.id == id })
	if i < 0 {
		return keyContext{}, false
	}
	return keyContexts[i], true
}

// keymap is the keys of every context once the config's changes are in: which default key each
// key stands for, and the default keys an action no longer has. A key in neither passes as it is.
type keymap struct {
	// keys are each action's keys, by context and action.
	keys map[string]map[string][]string
	// stands maps a key to the default key the handler understands, by context.
	stands  map[string]map[string]string
	blocked map[string]map[string]bool
}

// newKeymap puts the config's keys over the defaults. An action set to no keys has none; one
// the config does not name keeps its defaults. Names noct does not know are left out.
func newKeymap(changed map[string]map[string][]string) keymap {
	k := keymap{keys: map[string]map[string][]string{}, stands: map[string]map[string]string{}, blocked: map[string]map[string]bool{}}
	for _, c := range keyContexts {
		k.addContext(c, changed[c.id])
	}
	return k
}

func (k keymap) addContext(c keyContext, changed map[string][]string) {
	keys, stands, blocked := map[string][]string{}, map[string]string{}, map[string]bool{}
	k.keys[c.id], k.stands[c.id], k.blocked[c.id] = keys, stands, blocked
	for _, action := range c.actions {
		keys[action.id] = action.defaults
		if changedKeys, ok := changed[action.id]; ok {
			keys[action.id] = validKeys(changedKeys)
		}
	}
	// unchanged keys stand for themselves, as before any change; they go first, so a key
	// the config gives to another action goes to that one
	for _, action := range c.actions {
		if _, ok := changed[action.id]; !ok {
			for _, key := range action.defaults {
				stands[key] = key
			}
		}
	}
	for _, action := range c.actions {
		if _, ok := changed[action.id]; ok {
			addChangedAction(action, keys[action.id], stands, blocked)
		}
	}
}

// addChangedAction makes an action's new keys stand for its first default, and blocks its
// defaults that no other action took.
func addChangedAction(action keyAction, newKeys []string, stands map[string]string, blocked map[string]bool) {
	for _, key := range newKeys {
		stands[key] = action.defaults[0]
	}
	for _, key := range action.defaults {
		if _, taken := stands[key]; !taken {
			blocked[key] = true
		}
	}
}

// validKeys keeps the keys noct can read back.
func validKeys(keys []string) []string {
	valid := []string{}
	for _, key := range keys {
		if _, ok := keyEvent(key); ok && key != "esc" {
			valid = append(valid, key)
		}
	}
	return valid
}

// resolve turns a key pressed in a context into the key its handler understands, or reports
// that the key no longer does anything there.
func (k keymap) resolve(context string, key uv.KeyPressEvent) (uv.KeyPressEvent, bool) {
	name := key.String()
	c, known := keyContextNamed(context)
	if !known || name == "esc" || c.typing && isPlainText(key) {
		return key, true
	}
	if standsFor, ok := k.stands[context][name]; ok {
		if standsFor == name {
			return key, true
		}
		return keyEvent(standsFor)
	}
	return key, !k.blocked[context][name]
}

// keysOf are an action's keys, by the default key it is known by in the handler.
func (k keymap) keysOf(context, defaultKey string) []string {
	c, ok := keyContextNamed(context)
	if !ok {
		return []string{defaultKey}
	}
	for _, action := range c.actions {
		if slices.Contains(action.defaults, defaultKey) {
			if keys, ok := k.keys[context][action.id]; ok {
				return keys
			}
			return action.defaults
		}
	}
	return []string{defaultKey}
}

// namedKeys are the keys without modifiers that have a name, such as enter or f2, by name.
var namedKeys = func() map[string]rune {
	codes := []rune{
		uv.KeyEnter, uv.KeyTab, uv.KeySpace, uv.KeyBackspace, uv.KeyDelete, uv.KeyInsert, uv.KeyEscape,
		uv.KeyUp, uv.KeyDown, uv.KeyLeft, uv.KeyRight, uv.KeyHome, uv.KeyEnd, uv.KeyPgUp, uv.KeyPgDown,
	}
	for code := uv.KeyF1; code <= uv.KeyF12; code++ {
		codes = append(codes, code)
	}
	names := map[string]rune{}
	for _, code := range codes {
		names[uv.Key{Code: code}.Keystroke()] = code
	}
	return names
}()

// keyEvent is the key press a name stands for, as key.String() writes it: "enter", "ctrl+x",
// "shift+tab", "G" or "?".
func keyEvent(name string) (uv.KeyPressEvent, bool) {
	parts := strings.Split(name, "+")
	last := parts[len(parts)-1]
	if last == "" && (name == "+" || strings.HasSuffix(name, "++")) { // the + key, maybe with modifiers
		parts, last = parts[:len(parts)-2], "+"
	} else {
		parts = parts[:len(parts)-1]
	}
	mod, ok := parseKeyMods(parts)
	if !ok {
		return uv.KeyPressEvent{}, false
	}
	if code, ok := namedKeys[last]; ok {
		return uv.KeyPressEvent{Code: code, Mod: mod}, true
	}
	r, size := utf8.DecodeRuneInString(last)
	if size != len(last) || r == utf8.RuneError {
		return uv.KeyPressEvent{}, false
	}
	key := uv.KeyPressEvent{Code: r, Mod: mod}
	if lower := strings.ToLower(last); lower != last { // G is shift+g
		key.Code, key.Mod = []rune(lower)[0], mod|uv.ModShift
	}
	if key.Mod&(uv.ModCtrl|uv.ModAlt) == 0 { // a character typed, as the terminal sends it
		key.Text = string(key.Code)
		if key.Mod&uv.ModShift != 0 {
			key.Text = strings.ToUpper(key.Text)
		}
	}
	return key, true
}

func parseKeyMods(parts []string) (uv.KeyMod, bool) {
	var mod uv.KeyMod
	for _, part := range parts {
		switch part {
		case "ctrl":
			mod |= uv.ModCtrl
		case "alt":
			mod |= uv.ModAlt
		case "shift":
			mod |= uv.ModShift
		default:
			return 0, false
		}
	}
	return mod, true
}

// modeKeyContexts are the contexts of noct's modes; normal mode's is the focused panel's.
var modeKeyContexts = map[mode]string{
	commandMode: "commands", moveMode: "move", tabMoveMode: "move-tab", resizeMode: "resize", scrollMode: "scroll",
	confirmMode: "confirm", infoMode: "info", choiceMode: "choice", finderMode: "search",
	promptMode: "prompt", formMode: "form", scriptFormMode: "script-form", configMode: "config",
	mcpMode: "mcp", sessionsMode: "sessions", updatesMode: "updates",
	colorsMode: "config", // the popup moves and picks as the theme editor does
}

// modeKeyContext is the context of the mode on, or none while a combination is being taken,
// which must get the keys as they are pressed.
func (a *App) modeKeyContext() string {
	if a.mode == configMode && (a.configPanel.capture.active || a.configPanel.bindCapture.active) {
		return ""
	}
	return modeKeyContexts[a.mode]
}

// viewKeyContext is the context of a panel of noct; programs in panes get their keys as they are.
func viewKeyContext(v view) string {
	if t, ok := v.(interface{ takesText() bool }); ok && t.takesText() {
		return "" // its filter is being typed: every key types as it is
	}
	switch v := v.(type) {
	case *scriptsPanel:
		return "scripts"
	case *inspectPanel:
		if v.editor != nil {
			return "flow-editor"
		}
		return "flows"
	case *logsPanel:
		return "logs"
	case *runView:
		if !v.running {
			return "run"
		}
	case *terminalMirror:
		if !v.running {
			return "run"
		}
	}
	return ""
}

// commandKey is the noct mode key a key after the prefix stands for, as the direct shortcuts
// need it, or false when that key no longer does anything.
func (a *App) commandKey(name string) (string, bool) {
	key, ok := keyEvent(name)
	if !ok {
		return name, true
	}
	resolved, ok := a.keymap.resolve("commands", key)
	return resolved.String(), ok
}

// actionKeys are an action's keys now: the config's, or its defaults.
func (k keymap) actionKeys(context string, action keyAction) []string {
	if keys, ok := k.keys[context][action.id]; ok {
		return keys
	}
	return action.defaults
}

// hint writes a line of hints with the keys as they are now. A default key in braces, as in
// "{enter} run", becomes the key in the same place among its action's keys, or nothing when the
// action has fewer; braces next to each other make a group, as in "{up}{down} select".
func (a *App) hint(context, text string) string {
	return a.hintText(context, text, false)
}

// footer is hint for a footer, whose keys a click presses: each key is marked, as markKey does.
func (a *App) footer(context, text string) string {
	return markEsc(a.hintText(context, text, true))
}

func (a *App) hintText(context, text string, marked bool) string {
	c, _ := keyContextNamed(context)
	var out strings.Builder
	var group []string
	flush := func() {
		if marked {
			out.WriteString(joinMarkedKeys(group))
		} else {
			out.WriteString(joinKeys(group))
		}
		group = nil
	}
	for text != "" {
		open := strings.IndexByte(text, '{')
		end := strings.IndexByte(text, '}')
		if open != 0 || end < 0 {
			flush()
			if open < 0 || end < 0 {
				open = len(text)
			}
			out.WriteString(text[:max(open, 1)])
			text = text[max(open, 1):]
			continue
		}
		if _, ok := keyEvent(text[1:end]); !ok {
			flush()
			out.WriteString(text[:end+1]) // no key, as {prompt}: it stays as written
			text = text[end+1:]
			continue
		}
		group = append(group, a.keyAt(c, text[1:end]))
		text = text[end+1:]
	}
	flush()
	return out.String()
}

// keyAt is the key now in the place a default key has among its action's keys.
func (a *App) keyAt(c keyContext, defaultKey string) string {
	for _, action := range c.actions {
		if i := slices.Index(action.defaults, defaultKey); i >= 0 {
			if keys := a.keymap.actionKeys(c.id, action); i < len(keys) {
				return prettyKey(keys[i])
			}
			return ""
		}
	}
	return prettyKey(defaultKey)
}

// joinKeys writes a group of keys: together when each is one character or they share their
// modifiers (shift+↑↓), and apart with / otherwise.
func joinKeys(keys []string) string {
	return stripMarks(joinMarkedKeys(keys))
}

// joinMarkedKeys is joinKeys with each key marked; in a group written together, as shift+↑↓,
// the first mark holds the shared modifiers and the next ones only their key.
func joinMarkedKeys(keys []string) string {
	keys = slices.DeleteFunc(keys, func(key string) bool { return key == "" })
	if len(keys) < 2 {
		return strings.Join(markEach(keys), "")
	}
	shared := keyModifiers(keys[0])
	bare := []string{keys[0]}
	for _, key := range keys[1:] {
		rest := strings.TrimPrefix(key, shared)
		if keyModifiers(key) != shared || utf8.RuneCountInString(rest) != 1 || utf8.RuneCountInString(strings.TrimPrefix(keys[0], shared)) != 1 {
			return strings.Join(markEach(keys), "/")
		}
		bare = append(bare, rest)
	}
	return strings.Join(markEach(bare), "")
}

// keyModifiers are the modifiers a key name starts with, as ctrl+shift+.
func keyModifiers(key string) string {
	if len(key) > 1 && strings.HasSuffix(key, "+") { // the + key itself
		key = key[:len(key)-1]
	}
	return key[:strings.LastIndexByte(key, '+')+1]
}

func prettyKey(key string) string {
	for name, arrow := range map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→", "delete": "del"} {
		if key == name || strings.HasSuffix(key, "+"+name) {
			return strings.TrimSuffix(key, name) + arrow
		}
	}
	return key
}
