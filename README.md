<p align="center">
  <img src="docs/assets/logo.svg" alt="noct" width="260">
</p>

<p align="center">
  <strong>A terminal workspace for people who test.</strong><br>
  noct runs your shells, your AI agent and your repetitive test routines side by side, in one lightweight binary.
</p>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.24+"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue" alt="License: Apache 2.0"></a>
  <img src="https://img.shields.io/badge/platform-linux%20%7C%20macos-lightgrey" alt="Linux | macOS">
</p>

<p align="center">
  <strong>English</strong> · <a href="README.pt-br.md">Português</a>
</p>

<p align="center">
  <a href="#why-noct">Why noct</a> · <a href="#install">Install</a> · <a href="#getting-started">Getting started</a> · <a href="#make-it-yours">Make it yours</a> · <a href="#scripts">Scripts</a> · <a href="#flows">Flows</a> · <a href="#ai">AI</a> · <a href="#sessions">Sessions</a> · <a href="#updates">Updates</a> · <a href="#documentation">Docs</a>
</p>

<p align="center">
  <img src="docs/assets/hero.gif" alt="noct: a terminal tab, a script run from the scripts panel and a flow running" width="880">
</p>

> [!NOTE]
> **Beta.** v0.1.0 is the first beta: terminals, scripts, flows and the AI integration work today; expect changes before v1.0.0.

## Why noct

Testing is repetitive, but never exactly the same: the environment changes, the user changes, the input changes. A fixed script doesn't fit, and retyping commands is slow and error-prone. The knowledge of *how* to test ends up scattered across shell history, loose files and memory.

noct keeps it all in one place:

- **Real terminals, your setup.** Every pane runs your own shell with your own config. Plugins, prompts and completions work as they always do.
- **Unlimited tabs and panes.** Keep a server running, follow a log, talk to an AI agent and still have a free shell, all in the same window.
- **Scripts with notes.** Save the command lines you use, with notes on how and when to run them, their version, and help one key away.
- **Flows without scripts.** Chain scripts in a visual editor with conditions, loops, delays, variables and prompts that ask you for a value mid-run; typed params are filled in a form (`p` in the inspect). Every run is kept, and a calendar shows when it ran and its full log.
- **AI that works with you.** Through MCP, an AI agent can read your scripts, draft flows, run them and analyze the results, and nothing new runs without your approval.
- **Lightweight.** A single Go binary with no runtime to install.

## Install

On Linux or macOS, download the archive for your system (`linux` or `darwin`, `amd64` or `arm64`) from the [latest release](https://github.com/AlexandreSJ/noct/releases/latest) and put `noct` on your `PATH`. A directory you own, like `~/.local/bin`, lets noct update itself without `sudo`:

```sh
tar -xzf noct_v0.1.1_linux_amd64.tar.gz noct
install -m 755 noct ~/.local/bin/noct
```

With Go 1.24 or later:

```sh
go install github.com/AlexandreSJ/noct/cmd/noct@latest
```

Or build from source:

```sh
git clone https://github.com/AlexandreSJ/noct
cd noct
go build -o noct ./cmd/noct
```

## Getting started

Run `noct`. The first time, **noct setup** asks for the keys, themes and animations, can install a demo of flows, add noct to the AI clients you have and create shortcuts of your own; `noct setup` opens it again at any time (`make install` runs it too). Then noct opens on an empty home screen; press any key to see the prefix key that opens the commands.

Press the prefix key, `Ctrl+Space`, to enter **noct mode**. In noct mode, moving around keeps the mode on, so you can hop across panes and tabs with a single prefix:

| Key | Action |
|---|---|
| Arrows or `hjkl` | Move between panes; past the edge, into the next or previous tab |
| `Tab` / `Shift+Tab` | Change tab |
| `t` | New tab right after the current one, with a terminal or the panel chosen in the config |
| `p` | New terminal panel: splits the current pane, or opens a tab on the home screen |
| `s` | New scripts panel: your saved scripts, to run, edit and create |
| `i` | Inspect: your flows as flowcharts, to build step by step, run and review |
| `v` | Logs by day on a calendar colored by activity, with when each was started and last written, its session, size, lines and how its run ended |
| `Space` or `'` | Search scripts, actions, tabs and your binds |
| `?` | Help for the program running in the terminal |
| `o` | Sessions: open, create, rename, close and delete them, and `f` filters them by name |
| `y` | MCP: approve what an AI asks to run, and add noct to an AI client |
| `a` | Move the pane with the arrows, even into another tab |
| `m` | Move the tab along the tab bar with `←`/`→` or `h`/`l`; `Enter` or `Esc` ends |
| `n` | Resize the pane with the arrows |
| `w` | Stack the panes of the focused group, as in zellij: the focused one takes the height, the others show as a title row each; again to split them |
| `f` | Fullscreen: show only the focused pane, or the layout again |
| `u` | New floating panel with a terminal, over the others; drag its border with the left button to move it, with the right one to resize it |
| `D` | Duplicate the focused terminal: a new one beside it, in the same directory, offering to run the same program |
| `r` | Rename the tab |
| `e` | Rename the pane; an empty name gives back the program's |
| `g` | Scroll the terminal's history with vim's keys and the arrows; any other key goes back to live |
| `d` | Detach; programs keep running |
| `x` | Close the pane; a tab closes with its last pane, unless the config keeps empty tabs |
| `c` | Updates: what is new in each version and, when a newer one is out, installing it |
| `,` | Config: prefix key, the keys of every screen, direct shortcuts, theme, dark or light mode, background, mouse, your own binds, what a new tab opens and whether it closes when empty, editor, file manager, scripts directory, how long and how much of the logs to keep, how much step output flows keep |
| `q` | Quit, after asking: `Enter` or `q` again |
| `b` | Lock the shortcuts, so programs get them; moving around still works. Again to unlock |
| `Esc` | Cancel |

A popup lists these keys while noct mode is on. Wherever noct moves something and you are not typing, `hjkl` work like the arrows, and in every list `PgUp`/`PgDn` move a page and `Home`/`End` go to the ends.

Outside noct mode, every key goes straight to the program in the pane, except the **direct shortcuts**: `Alt` with a noct mode key runs that command without the prefix (`Alt+→` moves the focus, `Alt+T` opens a tab, `Alt+A` moves the pane), and `Alt+Shift` with the arrows moves the pane directly. This takes `Alt+F` and `Alt+D` from the shell's word editing; the modifier can be switched to `Ctrl+Alt` or turned off in the config. Every key of noct's modes, panels and popups can also be changed there, under **Keys → binds of every screen**.

Panes tile like i3 with autotiling: a new pane opens beside the focused one when it is wider than tall, below it otherwise. Moving a pane (`a`, or `Alt+Shift` with the arrows) thinks in columns: sideways it leaves its column for the same place in the next one (or its bottom, when it was alone); up and down it moves along its column and, past the first or last place, takes the width above or below, as in i3. `prefix` + `w` stacks the focused pane with the panes below it.

The mouse works too: click a tab or a pane to select it, click a command in the prefix popup or a setting in the config to run or change it, drag the line between two panes to resize them, scroll a terminal's history with the wheel, and drag over text to select it; releasing copies it to the clipboard. Programs that use the mouse, like vim and htop, get the clicks.

## Make it yours

<p align="center">
  <img src="docs/assets/tour.gif" alt="noct: search, the logs calendar colored by activity, a second session, the config and the keys of every screen" width="880">
</p>

`prefix` + `,` (or `Alt+,`) opens the config, saved as readable TOML in `~/.config/noct/config.toml`; every change applies at once. `f` filters it: type any part of a setting (`agent`, `logs size`) and only the rows that have it stay. The keys of every screen, the scripts panel and the inspect's list of flows filter the same way.

- **Keys.** Set the prefix by pressing it: any modifiers with a key, shown as your terminal sends it, with a warning when it would take a key from noct or from programs (`ctrl+c`, `ctrl+r`, tmux's `ctrl+b`). **Binds of every screen** lists each action of noct's modes, panels and popups with its keys: `Enter` changes one (with several, `←→` choose which first), `a` adds another, `Delete` gives the default back, `?` lists the page's keys. Hints, popups and labels follow your keys, and wrap rather than get cut on a narrow terminal.
- **Tabs.** Choose what a new tab opens (empty, a terminal, scripts, flows or logs) and whether a tab closes with its last pane. `prefix` + `R` saves a tab as a template (layout, names, colors and each terminal's command) and `prefix` + `T` opens one as a new tab.
- **Looks.** Eighteen themes, each in a dark and a light version (**mode** switches them), with the terminal's background or the theme's; the logs calendar colors each day by how much ran on it. **New theme** and **edit theme** make your own: every part (tab names, borders, titles, lists, messages) gets a color from the terminal's 256 or a `#rrggbb`, with a small workspace beside the list showing the result. Themes are files in `~/.config/noct/themes/`, so they can also be written by hand (see `docs/temas.md` for the keys). Each session keeps its own theme, and choosing a session shows it in its colors first. `prefix` + `P` gives the focused pane and its tab colors of their own. **Fullscreen hint** dashes, in fullscreen, the sides with other panes beyond them, or not. **Animations** sets an effect (`01`, `fade`, `jitter`, `dissolve`, `wipe`, `grow`, `slide-left`, `slide-right`, `shine` or none) and a time for each moment: panes and tabs opening, focus, popups and more.
- **Flows.** **Default agent** is the AI agent a flow's agent step asks with `use: default`. `Enter` opens a list of `auto` (the first one this machine has), the agents installed here, each with its model, and **custom agent**, which asks for a name and a command and adds it. `m` picks an agent's model from the ones it lists, such as the models ollama has, and `e` changes its command.
- **Reset.** The last row of the config, and of the binds, puts everything back to its default, after a second `Enter`.

## Scripts

A script is a command line with parameters, saved in `~/.local/share/noct/scripts/<name>/script.yaml` (or in a project's `.noct/scripts/`) with a `notes.md` beside it:

```yaml
description: Log in to the API
program: curl
run: ./login.sh {{.env}} {{.user}}
params:
  - name: env
    choices: [dev, staging, prod]
  - name: user
    remember: true
```

Scripts can be grouped in directories inside the scripts directory, at any depth, and any other directory of scripts can be linked by its path (`L` in the scripts panel); directories come first in the list, closed (`+`) until `Enter` opens them (`-`). A script in a directory is `directory/name`, as `ops/db/backup`. The scripts panel organizes them as the inspect does flows: `a` creates a script and `N` a directory, both starting in the directory selected, where a `/` in the name makes directories; `m` moves or renames a script or a directory, `c` copies a script, `Delete` removes one, and dragging a script onto a directory moves it there. Flows that run a moved script, and its remembered values, follow it.

In the scripts panel, `Enter` asks for the parameters and runs the script in a terminal beside it, which stays open with the exit code; `r` in the run pane runs it again. In the list, `e` opens a script's form, where `Enter` edits each part (command line, description, parameters, notes) alone in your editor (vim by default) and `Ctrl+S` saves; `a` creates one, `Ctrl+O` opens the scripts directory, `f` filters the list and `?` shows every key. The scripts directory, the editor and the file manager are set in the config. The full format is in [docs/scripts.md](docs/scripts.md) (Portuguese).

## Flows

A flow chains scripts into a test routine, saved in `~/.local/share/noct/flows/<name>.yaml`. `Ctrl+Space` `i` opens the inspect, where each flow is a flowchart you build step by step: run a script, `if`/`else`, `switch` on a value, `repeat` until a condition or for each line, `retry` a failing step, wait, set a variable, or prompt for a value mid-run. Lanes run side by side with `parallel`, a `for each` runs several passes at once, and an `async` step goes on beside the flow until an `await`. `r` runs a flow in its own terminal, out of sight, and `t` shows that terminal when it needs you; `b` puts a breakpoint on a step, to pause the run before it. Every run is kept with each step's output, and `Ctrl+Space` `v` shows them on a calendar.

Triggers start a flow on their own while the workspace runs: on a cron schedule, when files change, or after another flow ends. `noct enable <flow>` turns them on. Writing a flow by hand is covered in [docs/writing-flows.md](docs/writing-flows.md).

## AI

`noct mcp` serves noct to an AI client as an MCP server, giving it your scripts, flows, runs and panes. For Claude Code:

```sh
claude mcp add noct -- noct mcp
```

`Ctrl+Space` `y` shows the command for other clients (Codex, Gemini CLI, VS Code, opencode, Cursor) and the clients connected now. What an AI writes is a **draft** that doesn't run until you review it and promote it (`P` in the inspect or scripts panel, or `noct promote <name>`), and commands it asks to run, or scripts it runs with values of its own, wait for your approval in the same popup. See [docs/mcp.md](docs/mcp.md) (Portuguese).

## Command line

| Command | What it does |
|---|---|
| `noct` | Attach to the session used last, starting noct if needed |
| `noct attach [session]` (or `a`, `att`, `-a`) | Attach to a session by name; without one, list the sessions |
| `noct new [session] [--template name]` | Start a session, named or numbered, and attach to it; with a tab template, it opens with that tab |
| `noct setup` | Choose the keys, themes and animations, install the demo, add noct to AI clients and create shortcuts of your own |
| `noct sessions` | List the sessions: open or closed, tabs, last use |
| `noct kill <session>` | Delete a session: its programs stop and its layout is forgotten |
| `noct run <script> [name=value ...]` (or `-s`) | Run a script in this terminal |
| `noct ls` | List the scripts, their program version and directory |
| `noct flow run <flow> [name=value ...]` | Run a flow in this terminal, step by step |
| `noct flow ls` | List the flows, with their triggers on or off |
| `noct enable <flow>` / `disable <flow>` | Turn a flow's triggers on or off |
| `noct promote <flow or script>` | Let a draft an AI wrote run, once reviewed |
| `noct mcp` | Serve noct to an AI client over stdin and stdout |
| `noct check` | Report the scripts and flows that cannot be loaded |
| `noct agents` | List the AI agents a flow can ask, the ones this machine has and the default |
| `noct agents default <name>` | Make that agent the one steps with `use: default` ask |
| `noct export theme [name]`, `config`, `keys` | Print a theme, the settings you changed, or your keys and binds as one `noct import …` line, with a QR code of it, to run on another machine |
| `noct import <code>` | Bring in what `noct export` printed, showing what changes and asking first |
| `noct import theme <file>` | Turn a kitty, Ghostty or base16 theme into a noct theme, with its 16 colors |
| `noct quit` | Close every pane and stop the workspace; sessions open again as they were |
| `noct update` | Show what is new in the releases after this one and, if you agree, install the newest |
| `noct version` | Print noct's version |

`noct -h` shows every option.

## Sessions

Your programs keep running when you close the terminal or detach with `Ctrl+Space` `d`: run `noct` again to get back to them.

Keep separate workspaces as named sessions: `noct new dev` starts one, `noct attach dev` comes back to it, and `Ctrl+Space` `o` lists them all with when each was last used, to switch, create, rename, close or delete them. Plain `noct` returns to the session you used last.

A closed session, or every session after `noct quit`, keeps its tabs and panes: opening it again starts its shells in the directories they were in and its noct panels where they were. A program that was running in a shell, such as `claude` or `ssh`, does not come back by itself: the pane says what it was, and `Enter` runs the same command again (`Esc` leaves the shell alone). With terminal logs on (`[logs] terminals`), each shell also shows the end of what it printed before and goes on writing the same log. Script runs do not come back.

The daemon keeps running the version it started with. After rebuilding noct, quit it (`Ctrl+Space` `q`) and run `noct` again; noct reminds you in the tab bar when it notices a newer binary.

## Updates

The tab bar shows noct's version before the session's name, and once a day noct checks GitHub for a new release: when one is out, it shows next to the version (`noct v0.1.0 ↑ v0.2.0`). `Ctrl+Space` `c` opens the updates: the changelog of every version, `u` to install the newest and, once installed, `r` to restart into it; your sessions open again as they were, and programs in panes can be run again with `Enter`. Nothing is installed or restarted until you press a key. When noct lives in a directory you cannot write, like `/usr/local/bin`, the popup shows the command that installs it with `sudo`, and `y` copies it to paste in a terminal. The daily check can be turned off in the config (**Updates → check for new versions**). From the shell, `noct update` does the same. What changed in each version is in [CHANGELOG.md](CHANGELOG.md).

## Documentation

The design docs are in Portuguese; [docs/README.md](docs/README.md) indexes them.

| Doc | About |
|---|---|
| [writing-flows.md](docs/writing-flows.md) | Writing flows and scripts in YAML by hand (English) |
| [scripts.md](docs/scripts.md) | Script format, parameters, notes and the CLI |
| [fluxos.md](docs/fluxos.md) | Flows, triggers and the calendar |
| [mcp.md](docs/mcp.md) | The tools given to an AI and the approval policy |
| [tui.md](docs/tui.md) | Tabs, panes, keys and look |
| [roadmap.md](docs/roadmap.md) | Phases and what is done |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Code and scope rules for people and AI agents |

## License

[Apache 2.0](LICENSE) © [AlexandreSJ](https://github.com/AlexandreSJ)

noct's terminal emulation and rendering are built on [Ultraviolet](https://github.com/charmbracelet/ultraviolet) and [x/vt](https://github.com/charmbracelet/x/tree/main/vt) by [Charm](https://charm.land). Patched copies live in [third_party/](third_party/README.md) under their original MIT licenses; see [NOTICE](NOTICE).
