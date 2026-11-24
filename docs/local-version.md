# The local version — its commands, how it runs, and what moves into the app

> Planned 21–23 Nov 2026 with the user, while preparing the demo. Steps 1–4 of §13 are built (23 Nov):
> the commands, tried by the user; the app's stopped band, Explain the whole system and Remove from
> the list; Projects, Add a project and Share with your team; MCP registered once, and the texts.
> Step 5 stays parked. The user's fixes come after, in one round. It replaces part of the engine's decision of 18 Nov ("The local version is one command") — see §11.
> The demo only mentions the local version; it is not shown live.

## 1. What the local version is for

One developer, on their own machine: try archdoc on your own code, free, offline, nothing leaves the
machine. The team reads the documentation on the platform, without installing anything, so the local
version can expect a terminal: its people are developers.

The rule behind every choice below: **few commands, each always doing the same thing; everything else
is a button in the app.** Some configuration is given up for it (§10).

## 2. The commands

| Command | What it does | State |
|---|---|---|
| `archdoc` | Starts archdoc and opens the projects list — wherever it is run | Changes (§3) |
| `archdoc .` / `archdoc <path>` | Documents that folder and opens it | Changes (§3) |
| `archdoc restart` | Runs the machine's archdoc from this terminal, reading its environment | Built, kept (§5) |
| `archdoc help` | The short help; `archdoc help ci` the CI commands | Shortened (§7) |
| `archdoc version` | Which version this is | Built |
| `archdoc mcp` | Answers a coding agent's questions | Built, improved (§8) |
| `archdoc connect claude` | Sets up MCP and the skill in Claude Code in one step | On hold (§8) |
| Install (brew, `curl \| sh`, winget/scoop, `irm \| iex`) | Puts `archdoc` on the PATH | Parked: needs a release (§9) |
| `archdoc update` | Moves to the newest version | Parked: needs a release (§9) |
| `archdoc uninstall` | Removes archdoc from the machine | Parked (§9) |
| `generate`, `export`, `status`, `diff` | What CI runs | Built, kept, out of the short help (§10) |

A person needs `archdoc` and `archdoc .`, and `restart` for the key. Nineteen commands today become
these; the rest are removed (§10).

## 3. `archdoc` and `archdoc <path>`

**Today** a bare `archdoc` works out what "here" means: the repository around the folder, a folder of
repositories, the home folder, or any other folder. The user judged it too hard to get used to. Now:

- **`archdoc`** always does the same thing: starts archdoc (or opens the one running) on the projects
  list. It documents nothing.
- **`archdoc .`** or **`archdoc <path>`** documents that folder and opens its page. Two rules, each one
  sentence:
  - inside a repository, the project is the whole repository, as git takes it;
  - a folder holding several repositories is read as one system, with its System map.
- Documenting is free and offline, and writes only `.archdoc/`; the Markdown documents in
  `docs/architecture/` are refreshed only where they were written before (the Documents screen writes
  them). A new version is recorded only when the architecture changed. AI never runs as part of it.
- **The first time a project is documented**, archdoc:
  - creates `.archdoc/rules.yaml`, the empty corrections file with its instructions (replaces `init`);
  - says once what `.archdoc/` is: commit it to keep the history and use the docs check, or add it to
    `.gitignore` to keep it to yourself. archdoc never writes `.gitignore` itself — it is the person's
    file.
- **Nothing to document** (no code archdoc reads): it says so, and opens the projects list.

```
$ cd ~/code/photo-app
$ archdoc .

  Reading photo-app … 3 containers, 41 routes, 12 tables (2.1s)
  Wrote .archdoc/ — commit it to keep the history and use the docs check,
  or add it to .gitignore to keep it to yourself.

  archdoc is running — http://localhost:7474/p/photo-app
  Projects: 4 · AI: no key in this terminal

  o  open in the browser
  q  quit (or Ctrl-C)
```

## 4. How it runs — in the terminal, like Expo

Three ways were weighed:

| | Always running (a service) | **In the terminal, Expo style (chosen)** |
|---|---|---|
| Closing the terminal | Nothing happens | archdoc stops |
| The API key | A service has no terminal: the key would have to be stored, which was ruled out (env var only) | From that terminal, as now |
| Extra commands | `stop`, `status`, a service per operating system to install and remove | None |
| Cost | Memory and an open port at all times | Only while in use |

- **The terminal that starts archdoc is its server**, and shows a small live panel: the address, how
  many projects, whether this terminal has an AI key, and two keys — `o` opens the browser, `q` quits
  (as does Ctrl-C). Where no browser can open (SSH, a Dev Container), the address line is the way in.
- **One archdoc per machine** stays: `archdoc .` in a second terminal documents the folder, opens it in
  the archdoc already running and gives the prompt back. If that terminal has an API key the running
  one doesn't, it says so — "To use it: archdoc restart" — instead of the key being ignored silently.
- **A page left open after archdoc stops** shows a band — "archdoc stopped. Run archdoc in a terminal,
  then reload." — and stays readable underneath.
- The port is 7474, or any free one when another program has it; a bookmark works while 7474 is free.

```
$ archdoc .                                   (a second terminal)

  Reading shop … 3 repositories, read together as one system (5.4s)
  Opened in the archdoc already running — http://localhost:7474/p/shop

  This terminal has an API key and the running archdoc doesn't.
  To use it: archdoc restart
```

## 5. `archdoc restart`

Kept: it is the one way a key set in another terminal reaches archdoc. It stops the running archdoc
and starts it in this terminal, on the same port, so open pages go on working after a reload; the old
terminal says "archdoc restarted in another terminal" and gives its prompt back. It says whether this
terminal has the key. With nothing running, it starts one.

To add: while an update or an AI run is in progress in the app, it asks first instead of cutting it
off.

## 6. What moves into the app

- **The projects list** (today the library) is redrawn after the platform's Projects screen, without
  the organisation and people. Each card has: Open, Update, Show in folder, **Remove from the list**
  (new — it takes the project off the list only; its `.archdoc/` stays), and **Share with your team**
  (§6.1).
- **"Add a project"** opens archdoc's own folder picker. A web page cannot learn a folder's path — the
  browser's own picker hands over files, never where they are — so the local archdoc lists folders and
  the app shows them, from the home folder down, marking git repositories, folders holding several
  (added as a system) and what is already on the list. Folder names go to the browser on this machine
  only; the picker sits behind the session token every action already needs, and a test holds that.
- **Enrich with AI** gains a third choice, **Explain the whole system** (what `archdoc interpret` does
  today), beside the descriptions and what each part does. Without it, Scenarios and the review cannot
  be made locally once `interpret` is removed.
- **"Correct something archdoc got wrong"**: the app points to `.archdoc/rules.yaml`, which now always
  exists.

```
┌──────────────────────── Add a project ──────────────────────────┐
│  ~ / code                                              [ Up ]   │
│ ─────────────────────────────────────────────────────────────── │
│  ▸ photo-app            git repository      on the list         │
│  ▸ shop                 3 git repositories  on the list         │
│  ▸ sandbox              git repository                          │
│  ▸ old-scripts          folder                                  │
│                                                                 │
│  Selected: ~/code/sandbox                                       │
│  archdoc reads it here, on this machine — free, offline,        │
│  and writes only .archdoc/ inside it.                           │
│                                    [ Cancel ]  [ Add and open ] │
└─────────────────────────────────────────────────────────────────┘
```

### 6.1 Share with your team — from local to the platform

On a project's page and its card: **Share with your team** takes the person to the platform's setup
for that repository, which writes its CI workflow. It is how someone who likes archdoc on their own
machine reaches the platform; without it, local and the platform are two separate products. Until
anything is published it links to the platform running in the Dev Container.

### 6.2 The same names in both places

Before the redraw, one name for each thing, in both places:

| Thing | Local today | Platform today | Proposed |
|---|---|---|---|
| The list of projects | Library | Projects | **Projects** — settled 23 Nov. Nav F's Home is a project's first page, so "Home" stays free of it |
| Adding one | (a terminal command) | + Create a project | **+ Add a project** locally (it exists already); **+ Create a project** on the platform |
| The AI's explanation | Enrich with AI (a click, your key) | Explaining (automatic) | To settle with the redraw |

## 7. `archdoc help` and `archdoc version`

```
$ archdoc help

archdoc — architecture documentation, read from your code

  archdoc              open archdoc: every project on this machine
  archdoc .            document this folder and open it (or: archdoc <path>)
  archdoc restart      run archdoc from this terminal, e.g. after setting ANTHROPIC_API_KEY
  archdoc mcp          let a coding agent ask about the architecture
  archdoc version

Everything else is in the app. In CI: archdoc help ci
```

`archdoc help <command>` still gives one command's detail. `version` stays as it is; saying whether a
newer version exists waits for `update`, and must never go online without saying so.

## 8. For coding agents: `mcp` and `connect claude`

- **`archdoc mcp`** answers what a part is, what a change touches, what changed and whether the docs
  are current — cited, read from `.archdoc/model.json`, writing and sending nothing. To change:
  - **registered once for every project**: started without a path, it uses the folder the agent starts
    it in, so `claude mcp add --scope user archdoc -- archdoc mcp` works everywhere; the docs say this
    instead of one registration per repository;
  - it finds the repository's top folder, as `archdoc .` does, for an agent started in a subfolder;
  - an undocumented project answers "run archdoc . here first" in the agent's own reply.
  - Later: the explanation (features, scenarios) in its answers.
- **The skill** relies on MCP: its fallback to running `archdoc show` goes with `show`.
- **`archdoc connect claude`** stays on hold. When built, it writes outside the project — Claude
  Code's settings and `~/.claude/skills/` — so it shows what it changes, asks, and `uninstall` undoes it.

## 9. Parked: install, `update`, `uninstall`

All wait for a published release and licence, after the presentation. With no service (§4), there is
nothing to install or remove beyond the binary and two small files.

- **Install** puts `archdoc` on the PATH and prints one next step: "cd into a project and run
  archdoc ." No key, no setup, nothing running in the background. Package managers own their copy:
  `brew upgrade` and `brew uninstall` are the way there, and archdoc's own commands say so.
- **`update`** downloads the newest release, checks its signature, replaces the binary and restarts
  the running archdoc (or says to). It is archdoc's first network call that is not AI: it says it is
  going online and never runs in the background. A newer engine keeps reading old `.archdoc/` folders.
- **`uninstall`** stops archdoc, removes the binary and its machine-wide files (the projects list, the
  running-archdoc record). It never touches a project's `.archdoc/` or `docs/architecture/` — they may
  be committed. Open: whether it lists where those are.

## 10. CI, and what is removed

**Kept for CI, out of the short help:** `generate`, `export --record` / `--site`, `status` (the docs
check), `diff` (the pull request comment). The Action, the GitLab template, the Bitbucket pipe and the
platform's setup screen run them; they do not change.

**Removed:**

| Command | Instead |
|---|---|
| `serve` | `archdoc .` |
| `library` | `archdoc` |
| `init` | `.archdoc/rules.yaml` created the first time |
| `scan` | Not needed: `archdoc .` is free and fast. Check that its `--considered` (why a file was or was not read) is in the app's "What archdoc knows"; if not, add it there |
| `show`, `history`, `runs` | The app: a part's page, Changes, What left this machine |
| `label`, `explain`, `interpret` | Enrich with AI, with Explain the whole system added |
| `stop` | Never added: `q` or Ctrl-C |

**Given up:** answers in the terminal; `serve`'s flags (a chosen port); a preview before writing.

## 11. What else changes with it

- The engine's decision of 18 Nov ("one command: archdoc, in the project") is replaced for the bare
  command and the library; its entry in `../archdoc/docs/decisions.md` points here when this is built.
- Texts that say "run archdoc": `docs/how-to-use.md` (also stale on page names and private
  repositories), the engine's README, the projects list's empty state, the Action's comment ("archdoc
  show follows any of these"), the skill, `archdoc help`.
- Tests: `cmd/archdoc` (the bare command, removed commands, restart), the app's browser tests for the
  projects list and the picker, and the guard on the folder listing.

## 12. Left for later

- **The AI on the person's own key locally**, against free within the allowance on the platform:
  locally there are no Scenarios or review until the person runs it. Signing in locally to use the
  platform's allowance would send the facts to the platform — a change to local's "nothing leaves the
  machine". Open, not decided.
- **A desktop app** (a native folder dialog, no terminal): signing, notarising, an installer and an
  update channel per system. Not now; it could wrap this setup later without changing the commands.
- **Noticing code changes by itself** and offering Update: later.

## 13. Order to build

1. The commands: `archdoc` and `archdoc <path>` (§3), the panel (§4), the key warning, the shorter help,
   the removed commands, `rules.yaml` and the `.archdoc/` line. **Built 23 Nov** (engine decisions,
   23 Nov). Two removed commands stay, hidden from the help: `serve`, which archdoc's own development
   and browser tests use, and `interpret`, until step 2 gives the app its button. `restart` asks first
   when the running archdoc is in the middle of an update or an AI run.
2. The app: the stopped band, Explain the whole system in Enrich with AI, Remove from the list.
   **Built 23 Nov** (engine decisions, 23 Nov): `interpret` is removed with it. The projects list
   reads itself every few seconds, so it shows the band too and a project documented in a terminal
   appears. `scan --considered` needed nothing new: the coverage page lists every file looked at.
3. The projects list redrawn with the shared names (§6.2), Add a project with the picker, Share with
   your team. **Built 23 Nov** (engine decisions, 23 Nov): the user chose **Projects**. Share links
   to the platform's new `/o/new/project`, which picks the organisation and opens Create a project
   filled in; its address is `ARCHDOC_URL`, the Dev Container's until the first release.
4. MCP registered once; the texts of §11. **Built 23 Nov** (engine decisions, 23 Nov): the README,
   the skill, `how-to-use.md`, the CHANGELOG and the Action's comment; the design documents keep the
   commands they were written with.
5. Parked until a release: install, `update`, `uninstall`; on hold: `connect claude`.
