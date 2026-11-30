# AGENTS.md

## Read before changing anything

1. `CONTRIBUTING.md`: code rules, scope rules, self-review checklist.
2. `docs/roadmap.md`: only work from the current phase is in scope.
3. `docs/decisoes.md`: ADRs; changing a decision means updating its ADR in the same change.
4. The design doc for the area you touch (below).

## Key conventions

- Design docs are in Portuguese; code, comments, commits and all UI text are in English.
- User-facing docs (`README.md`, `CONTRIBUTING.md`) have a `.pt-br.md` twin; update both.
- A new `go.mod` dependency needs a justification in an ADR.
- Keep `docs/codemap.md` current when adding a file or moving a responsibility.
- A change users notice adds its entry under `## Unreleased` in `CHANGELOG.md` in the same commit, following CONTRIBUTING.md §5: Keep a Changelog groups, written for users, keys as `prefix` + `x` / `shortcut` + `x`.
- Before any push, `make check` must pass on the commit being pushed; `make hooks` turns on the pre-push hook that enforces it. Never push with `--no-verify` unless the user asks.
- Releasing: push `main`, wait for its `ci` run on GitHub to pass, then tag that commit (CONTRIBUTING.md §5). A local pass is not enough: the e2e tests have failed only on GitHub's 2-CPU runner. Never move a pushed tag without the user's go-ahead.
- Tests that start processes use `sh -c`/`printf`, never the user's shell config.
- App tests replace `App.launch` with fake views instead of starting real programs.
- `third_party/` holds patched copies of two Charm libraries; change them only as `third_party/README.md` says.
- Inspect editing happens in the panel (`inspectEditor`), never in a chain of prompts; a new step kind gets its form in `internal/app/flow_step_kinds.go` (ADR-071).
- Editor hints fit one row (`hintsInOneRow`); what does not fit goes to `?`.
- A noct command (`prefix` + key) is one action in `keyContexts`' `commands` (`internal/app/keymap.go`): the direct shortcut, the search and the popup click take it from there through `actionKeys`, never a list of their own. It still needs its row in `commandShortcuts` and its case in `runAction`; `TestEveryCommandIsWiredEverywhere` fails until both exist. A command that moves around instead of acting goes in `nonActingCommands`.
- Inspect editors are `editGrid`s: navigate first, `enter` or a click edits; new editor keys go in the `flow-editor` context, never `alt` (noct's direct shortcut).
- List a flow's params with `f.ParamNames()`, never by sorting `f.Params`: their order is the user's.
- Flow conditions (`if`, `until`, `switch`, `each`) are expressions with bare names (`build.ok and not done`); texts read `$name`; `{{ }}` is never a flow template; `<id>.…` only where `flow.Readable` keeps it (ADR-074).
- Flow YAML says `variables:`, never `params:` (a script's `params` stays).

## Commands

| Task | Command |
|---|---|
| One package's tests | `go test -race ./internal/<pkg>/` |
| One test | `go test -race ./internal/app/ -run TestName` |
| End-to-end (builds the binary, own daemon per test) | `go test ./cmd/noct/` |
| Build / run | `make build` / `make dev` |
| Done gate: gofmt + vet + race tests | `make check` |

## External references

| Need | File |
|---|---|
| Where each file's code lives | `docs/codemap.md` |
| Problem, principles, non-goals | `docs/visao.md` |
| Daemon, packages, storage, errors, tests | `docs/arquitetura.md` |
| Views, tabs, panes, keys, look and feel | `docs/tui.md` |
| Scripts: format, panel, CLI (phase 1) | `docs/scripts.md` |
| Flows, editor, calendar (phase 2) | `docs/fluxos.md` |
| Writing a flow or script YAML by hand | `docs/writing-flows.md` |
| MCP and AI policy (phase 3) | `docs/mcp.md` |
| Setup, custom binds and the demo | `docs/instalador.md` |
| Plugins for the user's tools (phase 6) | `docs/plugins.md` |
| Library bugs and workarounds | ADR-011 in `docs/decisoes.md` |
| Images from pane programs | ADR-014 in `docs/decisoes.md` |
