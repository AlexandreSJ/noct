package app

import (
	"errors"
	"fmt"
	"image"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	uv "github.com/AlexandreSJ/noct/third_party/ultraviolet"
	"go.yaml.in/yaml/v3"

	"github.com/AlexandreSJ/noct/internal/expr"
	"github.com/AlexandreSJ/noct/internal/flow"
	"github.com/AlexandreSJ/noct/internal/layout"
	"github.com/AlexandreSJ/noct/internal/script"
	"github.com/AlexandreSJ/noct/internal/secret"
)

// stepHints heads the file a step is edited in.
const stepHints = `# One step: script (with, capture, expect, on_fail, retry, timeout), run (capture, expect,
# on_fail, retry, timeout), if (then, else), switch (cases: - is: value, steps; else), repeat
# (times, each with as, or until with max; every; steps), wait (5s, 1m) or print ('"total:", count').
# timeout stops a script or run step that runs longer: 30s, 10m, 1h30m. retry: 3 runs a failed
# step again up to 3 times; retry: {max: 3, every: 10s} waits between tries.
# Templates read $output, $exit, $ok and captures by name, $build.output an earlier step's;
# in run, each $name is one shell word, and ${name} or $$name is the shell's. See docs/fluxos.md.
`

// reloadFlows reads the flows again, checking their scripts against the library.
func (a *App) reloadFlows() {
	a.flowsSignature = dirSignature([]string{flow.Dir(), flow.FunctionsDir()}, flowsDepth) // before reading: a change meanwhile shows next time
	flows, functions, err := flow.LoadWithFunctions(flow.Dir(), flow.FunctionsDir(), a.scripts.Find)
	if err != nil {
		a.statusMessage = err.Error()
	}
	a.flows, a.functions = flows, functions
	a.flowFolders, a.functionFolders = flow.Folders(flow.Dir()), flow.Folders(flow.FunctionsDir())
}

// scriptDescription is what a script does, for the boxes of the steps that run it.
func (a *App) scriptDescription(id string) string {
	s, ok := a.scripts.Find(id)
	if !ok {
		return "✗ not found"
	}
	return s.Description
}

// newFlow asks for a name, starting with folder, and creates an empty flow, telling created its
// name; a / in the name puts it in a folder, which it makes.
func (a *App) newFlow(folder string, created func(name string)) {
	a.openPrompt("new flow", folder, "{enter} create  esc cancel  letters, digits, . - _  / for directories", func(name string) {
		f, err := flow.Create(flow.Dir(), name)
		if err != nil {
			a.statusMessage = err.Error()
			return
		}
		a.reloadFlows()
		created(f.Name)
	})
}

// runFlow runs the flow with noct flow run in a run view beside the focused pane, so it shows
// as it goes and stays in the runs and logs like a script's run.
// runFlow runs the flow in its terminal, asking first for the values its variables need.
func (a *App) runFlow(f flow.Flow) {
	if f.Problem != nil {
		a.statusMessage = f.Problem.Error()
		return
	}
	if err := f.DraftError(); err != nil {
		a.statusMessage = err.Error()
		return
	}
	values := a.flowValues(f)
	if f.CheckParams(values) != nil {
		a.openFlowForm(f, values)
		return
	}
	a.startFlow(f, values)
}

// runFlowNamed runs the flow of that name as it is on disk now; false when there is none.
func (a *App) runFlowNamed(name string) bool {
	a.reloadFlows()
	for _, f := range a.flows {
		if f.Name == name {
			a.runFlow(f)
			return true
		}
	}
	return false
}

// flowValues are the flow's parameters from the environment for env parameters whose variable is
// set, else as its last run from here gave them, or their defaults.
func (a *App) flowValues(f flow.Flow) map[string]string {
	values := f.Defaults()
	for name, value := range a.memory.FlowValues(f.Name) {
		if p, still := f.Params[name]; still && remembered(p) {
			values[name] = value
		}
	}
	for name, p := range f.Params {
		if env, ok := p.EnvName(); ok && a.getenv(env) != "" {
			values[name] = a.getenv(env)
		}
	}
	return values
}

// remembered tells whether a flow's parameter is kept for its next run: not a secret, nor read from
// the environment.
func remembered(p flow.Param) bool {
	return !p.Secret && p.From == ""
}

// fromEnvironment tells whether a parameter's value is its variable's, which is set.
func (a *App) fromEnvironment(p flow.Param) bool {
	env, ok := p.EnvName()
	return ok && a.getenv(env) != ""
}

// openFlowForm asks for the flow's parameters (p in the inspect); enter checks them, remembers
// them and runs the flow.
func (a *App) openFlowForm(f flow.Flow, values map[string]string) {
	if len(f.Params) == 0 {
		a.statusMessage = "flow " + f.Name + " has no variables"
		return
	}
	var fields []script.Param
	for _, name := range f.ParamNames() {
		p := f.Params[name]
		if a.fromEnvironment(p) {
			continue
		}
		label := p.Label(name)
		if p.Type == flow.NumberParam {
			label += " (number)"
		}
		fields = append(fields, script.Param{Name: name, Prompt: label, Secret: p.Secret, Choices: p.Values(), Path: p.Type == flow.PathParam})
	}
	if len(fields) == 0 {
		a.startFlow(f, values)
		return
	}
	a.form = paramsForm{
		title: "run " + f.Name, fields: fields, values: maps.Clone(values),
		preview: func(values map[string]string) string {
			if err := f.CheckParams(values); err != nil {
				return "⚠ " + err.Error()
			}
			args, _ := a.flowArgs(f, values)
			return "$ noct flow run " + f.Name + " " + strings.Join(args, " ")
		},
		submit: func(values map[string]string) error {
			if err := f.CheckParams(values); err != nil {
				return err
			}
			a.startFlow(f, values)
			return nil
		},
	}
	a.mode = formMode
}

// startFlow runs the flow with noct flow run and the values, which it remembers for the next run.
func (a *App) startFlow(f flow.Flow, values map[string]string) {
	kept := maps.Clone(values)
	// A value at its default is not kept, so a default changed in the flow is the one it runs with.
	maps.DeleteFunc(kept, func(name, value string) bool { return !remembered(f.Params[name]) || value == f.Params[name].Default })
	if len(kept) > 0 || len(a.memory.FlowValues(f.Name)) > 0 { // what it kept before goes too
		if err := a.memory.RememberFlow(f.Name, kept); err != nil {
			a.statusMessage = err.Error() // the run goes on; only the memory is lost
		}
	}
	args, env := a.flowArgs(f, values)
	argv := append([]string{orDefault(a.binary.path, "noct"), "flow", "run", f.Name}, args...)
	a.startFlowRun(f.Name, script.Run{Flow: f.Name}, program{argv: argv, dir: a.workDir, env: env, views: true})
}

// flowArgs are the values as noct flow run takes them: name=value arguments, but an env
// parameter's value as its variable, which the run reads, and none when the environment has it
// or the value is the default.
func (a *App) flowArgs(f flow.Flow, values map[string]string) (args, env []string) {
	given := maps.Clone(values)
	for name, p := range f.Params {
		if given[name] == p.Default {
			delete(given, name) // the run takes it, and renders it when it is a template
		}
		if variable, ok := p.EnvName(); ok {
			if value := given[name]; value != "" && value != a.getenv(variable) {
				env = append(env, variable+"="+value)
			}
			delete(given, name)
		}
	}
	return paramArgs(given), env
}

func paramArgs(values map[string]string) []string {
	var args []string
	for _, name := range slices.Sorted(maps.Keys(values)) {
		args = append(args, name+"="+values[name])
	}
	return args
}

// testFlowSteps tests the steps first..last of the flow (first alone when last is "") with noct
// flow run --steps, in a run view like a whole run.
func (a *App) testFlowSteps(f flow.Flow, first, last string) {
	if f.Problem != nil {
		a.statusMessage = f.Problem.Error()
		return
	}
	if err := f.DraftError(); err != nil {
		a.statusMessage = err.Error()
		return
	}
	steps := first
	if last != "" && last != first {
		steps += ".." + last
	}
	binary := orDefault(a.binary.path, "noct")
	run := program{argv: []string{binary, "flow", "run", f.Name, "--steps", steps}, dir: a.workDir, views: true}
	a.openTrackedRun("test "+f.Name+" "+steps, script.Run{Flow: f.Name}, run)
}

// promoteFlow lets a draft flow run, after asking: the user has reviewed what an AI wrote.
func (a *App) promoteFlow(f flow.Flow) {
	what, after := "flow", "it can run and trigger afterwards"
	if f.Function {
		what, after = "function", "the flows that call it run it afterwards"
		if callers := flow.Callers(append(slices.Clip(a.flows), a.functions...), f.Name); len(callers) > 0 {
			after = "it runs in " + strings.Join(callers, ", ") + " afterwards"
		}
	}
	if !f.Draft {
		a.notice = what + " " + f.Name + " is not a draft"
		return
	}
	a.askToConfirm("promote draft "+what+" "+f.Name+"? "+after, func() {
		if err := a.changeFlow(f, func(f *flow.Flow) error { f.Draft = false; return nil }); err != nil {
			a.statusMessage = err.Error()
			return
		}
		a.notice = what + " " + f.Name + " promoted"
	})
}

// promoteScript lets a draft script run, after asking.
func (a *App) promoteScript(s script.Script) {
	if !s.Draft {
		a.notice = "script " + s.ID() + " is not a draft"
		return
	}
	a.askToConfirm("promote draft script "+s.ID()+"? it can run afterwards", func() {
		if err := script.Promote(s); err != nil {
			a.statusMessage = err.Error()
			return
		}
		a.reloadScripts()
		a.notice = "script " + s.ID() + " promoted"
	})
}

// editFlowFile opens the flow's file in the editor; when the editor exits, the flows are read
// again and a problem the edit made is shown.
func (a *App) editFlowFile(f flow.Flow) {
	a.openEditor(f.File, "edit-flow-"+f.Name, func() {
		a.reloadFlows()
		if edited, ok := flow.Find(a.flows, f.Name); ok && edited.Problem != nil {
			a.statusMessage = edited.Problem.Error()
		}
	})
}

// openEditor edits a file in a pane beside the focused one and calls done when the editor exits.
func (a *App) openEditor(file, logName string, done func()) {
	argv, ok := commandArgv(a.config.Editor, file)
	if !ok {
		a.statusMessage = "editor " + a.config.Editor + " not found; choose another in the config"
		return
	}
	a.openPanel(func(id layout.PaneID, frame image.Rectangle) (view, error) {
		return a.launch(program{
			argv:    argv,
			dir:     filepath.Dir(file),
			logName: logName,
			onExit: func(int) {
				a.detachView(id)
				done()
			},
		}, contentSize(frame))
	})
}

// editFlowStep opens one step, with the steps inside it, alone in the editor as YAML. When the
// editor exits, the step takes what was saved, unless it makes the flow invalid.
func (a *App) editFlowStep(f flow.Flow, path string) {
	step, ok := f.Step(path)
	if !ok {
		return
	}
	content, err := yaml.Marshal(step)
	if err != nil {
		a.statusMessage = err.Error()
		return
	}
	file, err := writeTempFile(fmt.Sprintf("noct-%s-step-%s-*.yaml", f.Name, strings.ReplaceAll(path, "/", "-")), append([]byte(stepHints), content...))
	if err != nil {
		a.statusMessage = err.Error()
		return
	}
	a.openEditor(file, "edit-step", func() {
		content, err := os.ReadFile(file)
		var edited flow.Step
		if err == nil {
			err = yaml.Unmarshal(content, &edited)
		}
		if err == nil {
			err = a.changeFlow(f, func(f *flow.Flow) error { return f.Replace(path, edited) })
		}
		if err != nil {
			a.statusMessage = "step not saved: " + err.Error() + "; the edit is in " + file
			return
		}
		_ = os.Remove(file) // saved; a leftover in the temp folder harms nothing
	})
}

// writeTempFile writes content to a new file of its own in the temp folder, named after pattern,
// so another user cannot take the name first.
func writeTempFile(pattern string, content []byte) (string, error) {
	file, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	_, err = file.Write(content)
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

// changeFlow changes the flow as it is on disk and saves it, unless the change brings a problem
// the flow did not have.
func (a *App) changeFlow(f flow.Flow, change func(*flow.Flow) error) error {
	fresh, err := flow.Load(f.File)
	if err != nil {
		return err
	}
	fresh.Name = f.Name // with its folders, which the file alone does not tell
	before := fresh.Validate(a.scripts.Find)
	if err := change(&fresh); err != nil {
		return err
	}
	if after := fresh.Validate(a.scripts.Find); after != nil && (before == nil || after.Error() != before.Error()) {
		return after
	}
	a.rememberFlow(f)
	if err := fresh.Save(); err != nil {
		return err
	}
	a.reloadFlows()
	if f.Function {
		a.notice = a.changedFunctionNotice(f)
	}
	return nil
}

// insertStep adds step to f at the slot, naming a script, command, call or agent step that has
// no id, and gives its path.
func (a *App) insertStep(f flow.Flow, parent, branch string, index int, step flow.Step) (string, error) {
	var path string
	err := a.changeFlow(f, func(f *flow.Flow) error {
		if step.ID == "" && (step.Script != "" || step.Run != "" || step.Call != "" || step.Agent != nil) {
			step.ID = f.UniqueID(orDefault(step.Script, orDefault(step.Call, map[bool]string{true: "agent", false: "step"}[step.Agent != nil])))
		}
		var err error
		path, err = f.Insert(parent, branch, index, step)
		return err
	})
	return path, err
}

// reportError shows err in the status line, when there is one.
func (a *App) reportError(err error) {
	if err != nil {
		a.statusMessage = err.Error()
	}
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func (a *App) scriptStepItems(picked func(flow.Step)) []finderItem {
	var items []finderItem
	for _, s := range a.scripts.All() {
		if s.Problem == nil {
			items = append(items, finderItem{label: s.ID(), kind: s.Description, open: func() { picked(flow.Step{Script: s.ID()}) }})
		}
	}
	if len(items) == 0 {
		a.statusMessage = "no scripts yet: create one in the scripts panel (prefix+s)"
	}
	return items
}

func (a *App) removeStep(f flow.Flow, path string) {
	step, _ := f.Step(path)
	question := "remove step " + step.Label() + "?"
	if inner := countSteps(step) - 1; inner > 0 {
		question = fmt.Sprintf("remove step %s and the %d steps inside it?", step.Label(), inner)
	}
	a.askToConfirm(question, func() {
		if err := a.changeFlow(f, func(f *flow.Flow) error { return f.Remove(path) }); err != nil {
			a.statusMessage = err.Error()
		}
	})
}

// countSteps is how many steps there are in steps, with the ones inside them.
func countSteps(steps ...flow.Step) int {
	n := len(steps)
	for _, s := range steps {
		for _, inner := range s.Branches() {
			n += countSteps(inner.Steps...)
		}
	}
	return n
}

// moveStep moves the step at path a place down or up the flow, into and out of blocks as a line
// of code moves.
func (a *App) moveStep(f flow.Flow, path string, down bool, moved func(path string)) {
	var to string
	err := a.changeFlow(f, func(f *flow.Flow) error {
		to = f.Shift(path, down)
		return nil
	})
	if err != nil {
		a.statusMessage = err.Error()
		return
	}
	moved(to)
}

// dropStep moves the step at path to index of the list at parent's branch, as the flow is before
// the step leaves its place.
func (a *App) dropStep(f flow.Flow, path, parent, branch string, index int, moved func(path string)) {
	var to string
	err := a.changeFlow(f, func(f *flow.Flow) error {
		var err error
		to, err = f.MoveTo(path, parent, branch, index)
		return err
	})
	if err != nil {
		a.statusMessage = err.Error()
		return
	}
	moved(to)
}

// aboutStep tells what a step does: what it runs, with which values, what it captures, and how
// it went in the flow's last run.
func (a *App) aboutStep(f flow.Flow, path string, result *flow.Result) {
	step, ok := f.Step(path)
	if !ok {
		return
	}
	pal := &a.palette
	lines := a.stepLines(step)
	if result != nil {
		lines = append(lines, styledLine{"", pal.panelText}, styledLine{"run of " + result.Start.Format("Jan 2 15:04"), pal.panelHeading})
		lines = append(lines, stepResultLines(*result, path, pal)...)
	}
	a.openInfo(step.Label(), lines)
}

func (a *App) stepLines(step flow.Step) []styledLine {
	lines := a.stepKindLines(step)
	return append(lines, a.stepResultLines(step)...)
}

// stepKindLines tell what the step's kind makes it do.
func (a *App) stepKindLines(step flow.Step) []styledLine {
	pal := &a.palette
	var lines []styledLine
	add := func(text string, style uv.Style) { lines = append(lines, styledLine{text, style}) }
	switch step.Kind() {
	case flow.ScriptStep:
		lines = append(lines, a.scriptLines(step.Script)...)
	case flow.CommandStep:
		add("Runs a command line:", pal.panelHeading)
		add("$ "+step.Run, pal.panelText)
	case flow.IfStep:
		add("Chooses a branch: then when this is true, else when false.", pal.panelHeading)
		lines = append(lines, conditionLines(step.If, pal)...)
		add(fmt.Sprintf("then: %d steps · else: %d steps", countSteps(step.Then...), countSteps(step.Else...)), pal.panelMuted)
		lines = append(lines, exportLines(step, pal)...)
	case flow.SwitchStep:
		add("Runs the first case that holds this value, else the else:", pal.panelHeading)
		lines = append(lines, conditionLines(step.Switch, pal)...)
		labels := branchLabels(step)
		for i, branch := range step.Branches() {
			add(fmt.Sprintf("%s: %d steps", labels[i], countSteps(branch.Steps...)), pal.panelMuted)
		}
		lines = append(lines, exportLines(step, pal)...)
	case flow.RepeatStep:
		if step.Repeat.Each != "" {
			add("Runs the steps inside it once for each line of:", pal.panelHeading)
		} else {
			add("Repeats the steps inside it.", pal.panelHeading)
		}
		add(repeatText(step.Repeat), pal.panelText)
		if until := conditionLines(step.Repeat.Until, pal); len(until) > 1 {
			add("until:", pal.panelMuted)
			lines = append(lines, until...)
		}
		if step.Repeat.Parallel > 0 {
			add(fmt.Sprintf("Runs %d passes at a time, each beside the others.", step.Repeat.Parallel), pal.panelText)
		}
		add("Each pass forgets the results of the pass before.", pal.panelMuted)
		lines = append(lines, exportLines(step, pal)...)
	case flow.AgentStep:
		lines = append(lines, a.agentStepLines(step)...)
	case flow.CallStep:
		lines = append(lines, a.callStepLines(step)...)
	case flow.WaitStep:
		add("Waits "+step.Wait+" before the next step.", pal.panelHeading)
	case flow.PromptStep:
		lines = append(lines, a.promptStepLines(step)...)
	case flow.SetStep:
		add("Sets variables for the steps after it:", pal.panelHeading)
		for _, text := range withText(step.Set) {
			add(text, pal.panelText)
		}
	case flow.UnsetStep:
		add("Clears variables and steps' results; they read as empty after it:", pal.panelHeading)
		add(strings.Join(step.Unset, ", "), pal.panelText)
	case flow.ParallelStep:
		add("Runs its lanes at once and waits for them all; one that stops the flow stops the others.", pal.panelHeading)
		labels := branchLabels(step)
		for i, branch := range step.Branches() {
			add(fmt.Sprintf("%s: %d steps", labels[i], countSteps(branch.Steps...)), pal.panelMuted)
		}
		add("Each lane writes its lines after its name; what it changes comes back when they end.", pal.panelMuted)
		lines = append(lines, exportLines(step, pal)...)
	case flow.AwaitStep:
		add("Waits for these async steps, and gives what they made to the steps after it:", pal.panelHeading)
		add(strings.Join(step.Await, ", "), pal.panelText)
	case flow.PrintStep:
		add("Writes these values on a line of the run's output:", pal.panelHeading)
		add(step.Print, pal.panelText)
		for _, rule := range printRules {
			add(rule, pal.panelMuted)
		}
	}
	if step.Async {
		add("Async: the flow goes on beside it; an await, or the flow's end, waits for it.", pal.panelText)
	}
	return lines
}

// exportLines tell what an if, a switch or a repeat keeps for the steps after it.
func exportLines(step flow.Step, pal *palette) []styledLine {
	var lines []styledLine
	for _, text := range exportText(step.Export) {
		lines = append(lines, styledLine{text, pal.panelText}, styledLine{"what the block makes goes when it ends, but these stay", pal.panelMuted})
	}
	return lines
}

// agentStepLines tell what an agent step asks, which agent, and where its answer goes.
func (a *App) agentStepLines(step flow.Step) []styledLine {
	pal := &a.palette
	lines := []styledLine{{"Asks an AI agent, one already on this machine, and keeps its answer:", pal.panelHeading}}
	for _, line := range strings.Split(strings.TrimRight(step.Agent.Ask, "\n"), "\n") {
		lines = append(lines, styledLine{line, pal.panelText})
	}
	agent := "the default agent (" + a.config.Agent + "; noct agents default <name> changes it)"
	if use := strings.TrimSpace(step.Agent.Use); use != "" && use != flow.DefaultAgent {
		agent = use
	}
	lines = append(lines, styledLine{"asks " + agent, pal.panelText})
	if len(step.Agent.Choices) > 0 {
		lines = append(lines, styledLine{"the answer must be one of " + strings.Join(step.Agent.Choices, ", ") + "; one that says none fails the step", pal.panelMuted})
	}
	return append(lines, styledLine{"later steps read it as $answer, until another agent answers", pal.panelMuted})
}

// callStepLines tell which function a call step runs and what comes back from it.
func (a *App) callStepLines(step flow.Step) []styledLine {
	pal := &a.palette
	lines := []styledLine{{"Calls function " + step.Call + ": runs its steps with the values below.", pal.panelHeading}}
	if fn, ok := flow.Find(a.functions, step.Call); ok {
		if fn.Description != "" {
			lines = append(lines, styledLine{fn.Description, pal.panelText})
		}
		if len(fn.Returns) > 0 {
			lines = append(lines, styledLine{"gives back " + strings.Join(slices.Sorted(maps.Keys(fn.Returns)), ", ") + " as variables", pal.panelMuted})
		}
	}
	return lines
}

func (a *App) promptStepLines(step flow.Step) []styledLine {
	pal := &a.palette
	lines := []styledLine{
		{"Asks the user, and waits for the answer:", pal.panelHeading},
		{step.Prompt, pal.panelText},
		{"the answer goes to $" + step.Var, pal.panelText},
	}
	if step.Default != "" {
		lines = append(lines, styledLine{"an empty answer keeps " + secret.Show(step.Default, step.Secret), pal.panelMuted})
	}
	if step.Type == flow.NumberParam {
		lines = append(lines, styledLine{"asks again until the answer is a number", pal.panelMuted})
	}
	if step.Secret {
		lines = append(lines, styledLine{"secret: typed as •, never shown by the run", pal.panelMuted})
	}
	return append(lines, styledLine{"a run nobody watches (a trigger) fails here", pal.panelMuted})
}

// stepResultLines tell what any step takes in and leaves for the steps after it.
func (a *App) stepResultLines(step flow.Step) []styledLine {
	pal := &a.palette
	var lines []styledLine
	add := func(text string, style uv.Style) { lines = append(lines, styledLine{text, style}) }
	for _, text := range withText(step.With) {
		add("with "+text, pal.panelText)
	}
	for _, name := range slices.Sorted(maps.Keys(step.Capture)) {
		add(fmt.Sprintf("captures %s from %s", name, step.Capture[name]), pal.panelText)
	}
	if step.ID != "" && (step.Kind() == flow.ScriptStep || step.Kind() == flow.CommandStep) {
		add("later steps read $output, $exit, $ok and the captures, until another step gives its own; $"+step.ID+".output reads this one's after that", pal.panelMuted)
	}
	if step.Timeout != "" {
		add("stopped, and failed, after "+step.Timeout+" (timeout)", pal.panelMuted)
	}
	if step.Retry != nil {
		add(retryText(step.Retry)+": a failure runs it again, before on_fail", pal.panelMuted)
	}
	if step.OnFail == flow.OnFailContinue {
		add("a failure does not stop the flow", pal.panelMuted)
	}
	return lines
}

// retryText tells how many times a failed step runs again.
func retryText(r *flow.Retry) string {
	text := fmt.Sprintf("retry %d×", r.Max)
	if r.Every != "" {
		text += " every " + r.Every
	}
	return text
}

// scriptLines tell what a script does: its description, command line and notes.
func (a *App) scriptLines(id string) []styledLine {
	pal := &a.palette
	s, ok := a.scripts.Find(id)
	if !ok {
		return []styledLine{{"Runs script " + id + ", which is not found.", pal.status}}
	}
	lines := []styledLine{{"Runs script " + s.ID(), pal.panelHeading}}
	if s.Description != "" {
		lines = append(lines, styledLine{s.Description, pal.panelText})
	}
	for _, line := range strings.Split(strings.TrimRight(s.Run, "\n"), "\n") {
		lines = append(lines, styledLine{"$ " + line, pal.panelMuted})
	}
	if notes := strings.TrimSpace(s.Notes()); notes != "" {
		lines = append(lines, styledLine{"", pal.panelText})
		for _, line := range strings.Split(notes, "\n") {
			lines = append(lines, styledLine{line, pal.panelText})
		}
	}
	return lines
}

func repeatText(r *flow.Repeat) string {
	text := fmt.Sprintf("%d times", r.Times)
	switch {
	case r.Each != "":
		text = r.Each + ", each line in $" + r.EachVar()
		if r.Until != "" {
			text += ", until " + r.Until
		}
		if r.Max > 0 {
			text += fmt.Sprintf(", at most %d lines", r.Max)
		}
	case r.Until != "":
		text = fmt.Sprintf("until %s, at most %d times", r.Until, mostPasses(r.Times, r.Max))
	}
	if r.Every != "" {
		text += ", every " + r.Every
	}
	return text
}

// mostPasses is times when set, else max: the most passes a repeat runs.
func mostPasses(times, most int) int {
	if times > 0 {
		return times
	}
	return most
}

func stepResultLines(r flow.Result, path string, pal *palette) []styledLine {
	step, ran := r.Steps[path]
	if !ran {
		return []styledLine{{"did not run (" + r.Start.Format("Jan 2 15:04") + ")", pal.panelMuted}}
	}
	style, text := pal.panelText, "✓ ok"
	if step.Status == flow.StatusFailed {
		style, text = pal.status, "✗ failed"
	}
	text += fmt.Sprintf(" · exit %d · %s · %s", step.Exit, step.Duration.Round(1e6), r.Start.Format("Jan 2 15:04"))
	if step.Tried {
		text += " · tried alone"
	}
	lines := []styledLine{{text, style}}
	if step.Message != "" {
		lines = append(lines, styledLine{step.Message, style})
	}
	for _, name := range slices.Sorted(maps.Keys(step.Captures)) {
		lines = append(lines, styledLine{name + " = " + step.Captures[name], pal.panelText})
	}
	if step.Output != "" {
		lines = append(lines, styledLine{"", pal.panelText}, styledLine{"output", pal.panelHeading})
		for _, line := range strings.Split(step.Output, "\n") {
			lines = append(lines, styledLine{line, pal.panelMuted})
		}
	}
	return lines
}

const conditionShades = 4

func conditionLines(text string, pal *palette) []styledLine {
	outline := expr.Outline(text)
	if len(outline) == 1 {
		return []styledLine{{text, pal.panelText}}
	}
	lines := make([]styledLine, len(outline))
	for i, part := range outline {
		style := shadeStyle(pal, part.Depth)
		if part.Operator {
			style = primaryStyle(pal)
		}
		lines[i] = styledLine{strings.Repeat("  ", part.Depth) + strings.Join(strings.Fields(part.Text), " "), style}
	}
	return lines
}

func primaryStyle(pal *palette) uv.Style {
	style := pal.panelText
	style.Fg, style.Attrs = orColor(pal.selectedRow.Bg, pal.panelHeading.Fg), uv.AttrBold
	return style
}

// shadeStyle is a level's shade of the primary color, from it toward the dim text and back to it
// every conditionShades levels.
func shadeStyle(pal *palette, depth int) uv.Style {
	style, primary := pal.panelText, orColor(pal.selectedRow.Bg, pal.panelHeading.Fg)
	if primary != nil {
		style.Fg = mix(primary, orColor(pal.panelMuted.Fg, primary), float64(depth%conditionShades)/(conditionShades-1))
	}
	return style
}
