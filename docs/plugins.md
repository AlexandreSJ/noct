# Plugins

**Status:** decided (ADR-079 in [decisoes.md](decisoes.md)), not built. Scheduled as phase 6 in
[roadmap.md](roadmap.md). Written in English on the maintainer's request, unlike the other design
docs.

**One rule shapes everything here (ADR-062):** noct does not show, recommend or install programs.
You install your tools yourself, however you like. A plugin only connects a tool you already have
to noct.

## In one paragraph

A plugin teaches noct about a terminal program someone else wrote: how to open it, which keys it
should get, what it can do without being opened, and which scripts and flows come with it. noct
never loads the program's code. It runs the program in a pane, as it already does with any
terminal program, and does everything else from the outside. That is why a plugin works the same
for a tool written in Go, Rust, C, Python or anything else, and why you can connect any tool, not
just a list someone prepared.

## Why

1. **Customize keys** of terminal apps (Charm tools, lazygit, anything), even apps that have no
   key config of their own.
2. **Automate** those tools: run their actions from flows, binds, the search and the AI.
3. **Make them easy to reach** from everywhere in noct, without typing commands.
4. **Grow what noct does** without growing noct's own code for each tool.

Today a custom bind (ADR-057) already opens a tool with one key. A plugin is the next step: the
tool's keys, its actions, its flows and its config, kept together and set up from one place.

## The idea that makes it work

noct sits between your keyboard and every program running in a pane:

```
  keyboard ──▶ noct ──▶ terminal (PTY) ──▶ the tool (lazygit, dante, btop…)
                 ▲                              │
                 └──────── screen output ◀──────┘
```

So noct can, without the tool knowing:

- **start** it with the right arguments, folder and environment;
- **change keys** on the way in (you press `ctrl+s`, the tool receives `c`);
- **let keys through** that noct would normally take (like `ctrl+space`);
- **read the screen** and **type into it** (this already exists for the AI: `read_pane`,
  `send_input`).

Everything a plugin does is built on these four things, plus the tool's own command line when it
has one.

## What a plugin is, and what it is not

- A plugin **is** a folder with a description file (`plugin.yaml`) and, optionally, scripts,
  flows, functions, suggested binds and config templates.
- A plugin **is not** code running inside noct. Go has no safe way to load code into a running
  program, and a bad plugin must never be able to crash the daemon that holds your sessions.
  When a plugin needs real code, that code is a separate program that talks to noct (level 3).
- A plugin **does not install** the tool. If the tool is missing, the plugin shows
  `(not found)`, like a script does, and you install it your way.

## The three levels

| Level | What it is | Code? | Tool must change? | Languages |
|---|---|---|---|---|
| 1. Integration | how to open, keys and actions | no | no | any |
| 2. Package | integration + scripts, flows, binds, templates | no | no | any |
| 3. Mod | a program that asks noct to do things | yes | light: no; full: yes | any |

Each level includes the one before it.

### Level 1: Integration

Only a description, no code. It answers "what is this tool and how do I use it from noct?".

```yaml
name: lazygit
description: Git in a terminal UI
bin: lazygit                     # how noct knows the tool is there
version_cmd: lazygit --version
run: lazygit -p $cwd             # $cwd = folder of the focused pane
placement: float                 # float | pane | tab
keys:
  ctrl+s: c                      # pressing ctrl+s sends c (commit)
actions:
  - name: log
    cmd: git log --oneline -20   # an action by command line
  - name: commit-all
    send: "a c"                  # an action by keys, when there is no command line
mcp: ""                          # the tool's own MCP server, if it has one
```

Values are read with `$`, as in flows (ADR-074): `$cwd`, `$file`, `$selection`.

**What noct needs to build:** the plugin file reader, launching with context and placement,
per-tool keys, and actions that appear in four places at once: the search
(`prefix` + `Space`), the binds, flow steps and MCP tools.

**What it reaches:** open any tool you have in the right place and folder, with your keys, and
run its actions without opening it.

#### Keys: native config or translation

Some tools let you change their keys in their own config file (lazygit, yazi, k9s, helix). Most
don't (many Charm tools, btop, a lot of small projects). A plugin handles both:

- **Native config.** When the tool has one, the plugin writes it (level 2 templates). This is
  the most robust option.
- **Translation in noct.** For every other tool. noct swaps the key before the tool sees it, so
  it works with any program.
- **Passthrough.** Keys noct gives to the tool while it has focus, instead of using them itself.
  It is an automatic, per-tool version of the lock that exists today (`prefix` + `b`).

Translation has limits worth knowing:

- It only swaps a key for another key the tool already understands. It can't add a feature.
- Plain letters are risky: if `j` becomes `↓`, you can no longer type `j` in the tool's search
  box, because noct can't tell typing from navigating. Combinations with `ctrl` or `alt` are
  safe.
- The same key can mean different things on different screens of a tool, or in different modes
  of a modal editor (vim, helix). noct doesn't see those states, so a translation applies
  everywhere in the tool.
- noct can only send keys the tool can decode. Tools without the kitty keyboard protocol see
  `ctrl+shift+g` as `ctrl+g`. The key you **press** can be anything, because noct reads it.
- The mouse is not translated.

### Level 2: Package

The integration plus things noct already knows how to use. This is what makes a plugin worth
sharing, because it brings **the way to use the tool**, not just the tool.

```
plugins/dante/
  plugin.yaml          # level 1
  scripts/             # dante/check, dante/review, each with notes.md
  flows/               # review-after-claude.yaml
  functions/           # review-json: runs a review and returns the findings
  binds.toml           # suggested binds, off until the user turns them on
  templates/           # the tool's own config, filled in by noct (keys, theme, paths)
  README.md
```

**What noct needs to build:** add and remove a package as one unit (copy and remove its scripts,
flows and functions), offer its binds, and fill its templates with noct's values (the active
theme's colors, paths).

**What it reaches:** a ready-made workflow. You add the dante package and get a flow that checks
and reviews what an AI changed, already wired to a key.

### Level 3: Mod

The tool talks back to noct: open a pane, run a flow, read a pane, show a notification.

**Light mod: through noct's command line.** Works today with any tool that can run a shell
command, without changing the tool, only its config:

- lazygit: a `customCommands` entry runs `noct flow run deploy` on the selected branch;
- yazi: a Lua plugin sends the selected file to a noct script;
- k9s: a plugin runs a noct flow on the selected pod.

The level 2 package can ship this config. The tool calls noct, but gets no structured answer
back.

**Full mod: through noct's protocol.** The tool sends JSON over a local socket, using the same
operations the MCP server already has (`run`, `list_panes`, `read_pane`, `send_input`), under the
same policy and approvals (`prefix` + `y`). Any language that can open a socket can do it, but
the tool itself has to be written or changed for it. Example with dante: pressing `o` opens the
file in a noct pane instead of an editor inside dante, and a finished review shows a
notification on the tab bar.

**What noct needs to build:** a local client endpoint for the protocol and a permissions list
per mod (what it may ask without approval).

## Does it only work with Go?

No. Levels 1 and 2 never touch the tool's code, and level 3 is a socket with JSON. The language
changes only two practical things:

- **Keyboard protocol.** Each TUI library decodes more or fewer key combinations, which limits
  what a translation can send.
- **Native config.** Some tools have a key and theme file, others don't.

How the tool got installed (`go install`, `cargo install`, `pipx`, a package manager, a binary
you downloaded) doesn't matter to noct: it only needs to find the binary.

## Examples

These are examples of plugins a user could write or import. noct doesn't ship or suggest them.

| Tool | Language | Level | What the plugin does |
|---|---|---|---|
| lazygit | Go | 2 | Opens on the focused pane's folder; writes its `config.yml` with your keys and theme; ships `customCommands` that run noct flows. |
| lazyssh | Go | 1–2 | Opens in a floating pane; a script `ssh $host` with hosts from `~/.ssh/config`. |
| dante | Go | 2, candidate for 3 | See below. |
| k9s | Go | 2 | Writes its hotkeys; actions through `kubectl`. |
| gum, fzf | Go | 2 | Flow input: opens in a pane, and what you pick becomes a flow variable. |
| glow | Go | 1 | Opens the `notes.md` of the selected script. |
| yazi | Rust | 2 | Writes its `keymap.toml`; `--chooser-file` makes it a file picker for flows. |
| helix | Rust | 1 | Opens a file; it is modal, so its own key config beats translation. |
| btop, htop | C++, C | 1 | One key opens it in a floating pane. |
| posting | Python | 2 | HTTP client; scripts and flows around its collections, for API testing. |
| harlequin | Python | 1–2 | SQL client, opened with the environment's connection. |

### Worked example: dante

[dante](https://github.com/aishiteirai/dante) is an AI code reviewer in the terminal, written in
Go with Bubble Tea v1. It shows almost every piece of this design:

- **Installed by you,** with `go install github.com/aishiteirai/dante/cmd/dante@latest` or a
  release binary. The plugin only checks that `dante` is on the PATH.
- **Open with context:** `dante --repo $cwd --modelo $model` skips its first two screens.
- **Actions by command line, with JSON:** `dante review --json`, `dante check`,
  `dante explain file:line`, `dante ask "…"`. The best case: no key simulation, and the output
  becomes flow captures.
- **Its own MCP server:** `dante mcp`. The plugin declares it, and the MCP popup (`prefix` + `y`)
  can show the command that adds it to your AI clients, as it does for noct.
- **A key conflict:** dante uses `ctrl+space` for its command popup, which is noct's default
  prefix, and `alt` + key as direct shortcuts, which is noct's default direct shortcut. Its keys
  are fixed in its code. The plugin solves it from the outside:

```yaml
keys:
  ctrl+alt+space: ctrl+space     # opens dante's popup
passthrough: [alt]               # alt + key goes to dante, not to noct
```

- **A ready flow (level 2):** after an AI finishes a task, run `dante check`, then
  `dante review --json`; an `if` looks at the findings' severity, and only then dante opens in a
  floating pane for you.

## What the user sees

Users never need to edit YAML. Files stay the source of truth (a principle of noct), but every
field has a form in the TUI, the same way the config and the inspect already work.

### Naming

The view is called **Plugins**. It's the word people already know. Each row talks about the tool
("lazygit, a git UI"), so it stays clear that a plugin connects an external program rather than
being one.

### The Plugins view

Opened by a key after the prefix (to be chosen) or from the search. It lists only the plugins
you added; there is no list of tools to pick from.

```
  plugins                                                              + add · import

  > lazygit     0.44.1        git UI                   float · 3 actions
    dante       0.5.0         AI code review           float · 4 actions · mcp
    btop        1.4.0         resource monitor         float
    yazi        (not found)   file manager             pane · 2 actions

  enter open · a add · i import · d remove · / search
```

- Each row shows the tool's version, or `(not found)` when the binary isn't on the PATH.
- **+ add** and **import** are how plugins arrive (next section).

### A plugin's page

`Enter` on a plugin opens its page, with one section per part of the plugin:

```
  dante                                                    overview  open  keys  actions  content

  open
    command     dante --repo $cwd                  edit
    where       float  ▸ pane  tab
    folder      focused pane's folder  ▸ home  fixed…

  keys                                    (key capture, like config → Keys)
    ctrl+alt+space  →  ctrl+space          popup
    alt             →  passthrough
    + add key

  actions                           search  bind        flows  ai
    check         dante check         ✓     prefix d     ✓     ✓
    review        dante review --json ✓     —            ✓     ask
    + add action
```

- **overview:** the tool's version and where the plugin came from.
- **open:** the command, where it opens, which folder, environment.
- **keys:** translations and passthrough, captured by pressing the keys.
- **actions:** for each action, where it shows up: the search, a bind, flow steps, and the AI
  (`✓`, `ask` for approval, or off).
- **content:** the package's scripts, flows and binds, each one on or off.

## Adding a tool

Every plugin is one you chose. There are four ways in, from the easiest to the most manual.

1. **`+ add` in the Plugins view.** A short form:
   1. *Which program?* Type its name (noct completes from the PATH) or a path.
   2. noct fills what it can find: the name, `--version` for the version, `--help` for the
      description.
   3. *How should it open?* Command, where, which folder.
   4. *Keys and actions?* Optional, and can be added later on the plugin's page.

   The result is a level 1 plugin in your plugins folder.
2. **Ask the AI.** Through MCP, an assistant reads the tool's `--help` and drafts the plugin.
   Like flows and scripts drafted by an AI, the draft does nothing until you review and promote
   it.
3. **Import a folder or a git repository.** For plugins shared by a team or by the tool's author.
   noct shows everything the plugin would add and run before anything happens. A tool's author
   can ship a `noct-plugin/` folder in their repository, so importing the repository is enough.
4. **Write the YAML by hand.** Always possible; the files are plain text, documented, and checked
   by `noct check`.

## Where the files live

| What | Path |
|---|---|
| Your plugins | `~/.local/share/noct/plugins/<name>/` |
| A project's plugins | `.noct/plugins/<name>/` in the project (shared through git) |

## Safety

A plugin runs commands, so:

- Every plugin comes from a source the user picked: made in noct, drafted by an AI and promoted,
  or imported. noct ships none.
- Importing shows what the plugin adds and runs before anything is copied.
- Package content that could run by itself (binds, triggers) arrives turned off; triggers stay
  off until enabled, as today.
- Actions exposed to the AI follow the MCP policy and approvals.
- noct installs nothing (ADR-062): the tool and its updates stay with whatever you installed it
  with.

## What noct would build, in order

Cheapest and most useful first. Each step is usable on its own.

1. **Level 1 basics.** `plugin.yaml` reader, version or `(not found)`, `run` with context
   (`$cwd`, `$selection`, `$file`) and placement, and the Plugins view with its forms.
2. **Actions everywhere.** Each action in the search, binds, flows and MCP.
3. **Keys.** Per-tool translation and passthrough.
4. **Level 2.** Packages: content, suggested binds, config templates, theme sync.
5. **Screen steps.** Flow steps `send_keys` and `wait_screen` (wait until the pane shows a
   text), which make key-based actions reliable, and a TUI picker (gum, fzf, yazi) as a flow
   input.
6. **Level 3.** The local protocol endpoint and per-mod permissions.
7. **Sharing.** Importing plugins from folders and git repositories.

## Open questions

- Which key opens the Plugins view.
- Whether the custom binds move from `{{.name}}` to `$name`, so binds, flows and plugins read
  values the same way.
- Whether a plugin may declare the tool versions it was written for, since keys and flags change
  between releases.
- How a full mod is identified to noct (a token given at launch, for example).

## Not part of this

- Installing, updating, listing or recommending tools (ADR-062).
- A list of plugins shipped with noct or downloaded from a community index.
- Running third-party code inside the noct daemon.
- Changing how noct itself is drawn (borders, tab bar) from a plugin.
