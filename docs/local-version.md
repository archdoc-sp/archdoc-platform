# The local version — its commands, how it runs, and what moves into the app

> Planned 21–23 Nov 2026 with the user, while preparing the demo. Steps 1–4 of §13 are built (23 Nov):
> the commands, tried by the user; the app's stopped band, Explain the whole system and Remove from
> the list; Projects, Add a project and Share with your team; MCP registered once, and the texts.
> Step 5 stays parked. The user's fixes come after, in one round; the first, decided 24 Nov, is
> **Enhance with AI** — one button for everything AI does (§14, step 6), built 24 Nov; then **one
> behaviour in both places** (§15, step 7), built 24 Nov; the next is **the quality of what AI writes**
> (§16, step 8). Asked between them and built 24 Nov: **the documentation as a PDF** (§17, step 9). Asked 26 Nov: **OpenAI and Gemini online beside Claude** (§18, step 12) — the engine and the app built; the real check and the measurement wait, paid. It replaces part of the engine's decision of 18 Nov ("The local version is one command") — see §11.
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
  (new — it takes the project off the list only; its `.archdoc/` stays), **Start over…** (archdoc's
  own files to the Trash — a person's only when ticked — then the project read again and opened as on
  its first day; engine decisions, 27 Nov), and **Share with your team** (§6.1). In the project,
  Enhance with AI's **Remove the AI's work…** keeps the facts and the versions and drops what AI wrote.
- **"Add a project"** opens archdoc's own folder picker. A web page cannot learn a folder's path — the
  browser's own picker hands over files, never where they are — so the local archdoc lists folders and
  the app shows them, from the home folder down, marking git repositories, folders holding several
  (added as a system) and what is already on the list. Folder names go to the browser on this machine
  only; the picker sits behind the session token every action already needs, and a test holds that.
- **Enrich with AI** gains a third choice, **Explain the whole system** (what `archdoc interpret` does
  today), beside the descriptions and what each part does. Without it, Scenarios and the review cannot
  be made locally once `interpret` is removed. (24 Nov: renamed **Enhance with AI** and given a button
  of its own — §14.)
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
| The AI's explanation | Enrich with AI (a click, your key) | Explaining (automatic) | **Enhance with AI** — settled 24 Nov: the action locally; on the platform the same place shows **Enhanced with AI**, with nothing to do (§14.6) |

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
  machine". Open, not decided. A local model (§14.4) answers part of it since 24 Nov: free, and nothing
  leaves the machine, at lower quality.
- **A desktop app** (a native folder dialog, no terminal): signing, notarising, an installer and an
  update channel per system. Not now; it could wrap this setup later without changing the commands.
- **Noticing code changes by itself** and offering Update: done 24 Nov, as the behind strip (§15.2) — offered, never run on its own.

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
6. **Enhance with AI** (§14) — the first of the user's fixes: one design round on the button, then the
   engine, the app and the texts (§14.8). **Built 24 Nov.**
7. **One behaviour in both places** (§15) — the local behind strip, then the measurement of Haiku for
   labels and what each part does (paid, asked first), a design round for the platform's faces, the
   platform writing all three, and its Enhance with AI. Decided 24 Nov. **Built 24 Nov.**
8. **The quality of what AI writes** (§16) — the documents improved where no model is needed, a test set,
   then the evidence the model reads, features as processes and scenarios as examples (the feature page
   redesigned in a design round), depth by splitting the work, and the documents carrying what it writes,
   each kept only if it measures better. Decided 24 Nov; features and scenarios redefined 25 Nov.
9. **The documentation as a PDF** (§17) — asked and decided 24 Nov, built before step 8 the same day.
10. **Ask as a conversation** — asked 25 Nov, built the same day (engine decisions, 25 Nov): a
    progress indicator while an answer is written; follow-ups as a chat in the rail, each confirmed,
    each carrying the questions before it; *What left this machine* renamed **What was sent to AI**,
    linked from the Enhance with AI box only.
11. **The documents show archdoc's own tags** — from the engine's notes for the round of fixes, built
    25 Nov (engine decisions, 25 Nov): on the Documentation page each diagram's Mermaid is folded under
    it and the notes of where a value was found are set small, as on paper, instead of showing as
    text. Any other HTML in a document is still shown as text.
12. **OpenAI and Gemini online beside Claude** (§18) — asked 26 Nov: the card, the engine against fake
    servers (**built 26 Nov**, engine `a714fd5`), the app and the texts (**built 26 Nov**, engine `674bbed`),
    the real check (a few cents, asked first), then the measurement (paid, asked first).

## 14. Enhance with AI — one button for everything AI does

> Decided with the user, 24 Nov 2026: the five points below, the name, and one button. The first of the
> user's fixes. The measurements behind §14.4: `experiments/2026-11-24-local-models/`.

**Why.** Everything AI does in the app worked and was hard to find. Its only way in was the commit chip
in the top bar ("From a1b2c3d · 24 Nov ▾"), whose popover asks *Is this up to date?* and held Update,
*Enrich with AI…* and *Every version →* — freshness, AI and history in one place. A page without AI said
so in a grey line that is easy to read past. Which model answered, and whether a key or a local model was
there at all, could not be seen or changed in the app. And the button and the line used two names. The
design never drew any of it: the AI was added in the build, inside that popover.

### 14.1 One button

- **Enhance with AI** sits in the top bar, apart from the commit chip. Everything AI does starts there:
  writing, writing again, choosing where AI runs, and seeing what was written and by which model.
- **Nothing else on a page is a button for AI.** Where something is missing — a page not explained, a
  part with no description — the note says so and names the button ("Enhance with AI, at the top,
  writes it"). The notes' own link, *Explain it with AI…*, goes.
- **The commit chip answers one question again**, *Is this up to date?*: Update and *Every version*.
- **Its sign** (settled 24 Nov, §14.9): a line-drawn sparkle ✦ on the button, in the button's colour —
  not the colour emoji ✨. Everything AI wrote keeps ◇, *Written by AI*.

### 14.2 The first time

After the first `archdoc .`, nothing on the page is written by AI. Until the first enhancement:

- the button is **accented** — the one filled button in the top bar;
- **Home opens with a notice**: these docs come from the code alone, and AI adds what the code cannot
  say — what the system is for, its features, key scenarios, a review — with Enhance with AI, at the top.

Once enhanced, the notice goes and the button turns quiet, saying what it holds: **◇ Enhanced · Haiku**.

### 14.3 What it opens

```
┌──────────────────────── Enhance with AI ────────────────────────┐
│  Writes what the code can't say. Nothing is sent until you      │
│  press Enhance.                                                 │
│                                                                 │
│  ☑ Descriptions            ☑ What each part does                │
│  ☑ The whole system: what it's for, features, scenarios, review │
│                                                                 │
│  Sends names, paths and the code's own summaries — no code —    │
│  to Anthropic, on your key.  About 1¢ · under a minute.         │
│                                                                 │
│  Where AI runs:  ● Online — Claude   ○ On this machine   ▾      │
│                                         [ Cancel ]  [ Enhance ] │
└─────────────────────────────────────────────────────────────────┘
```

Its states, each the design round's to draw:

1. **Never enhanced, AI ready** — what it will write, what it sends and where, what it should cost and
   take; *Enhance*.
2. **AI not ready** — no key and no local model: where AI runs (§14.4), with the steps for each.
3. **Running** — what it is doing; the band follows it, as an update's does.
4. **Enhanced** — by which model, when, for what it cost; what is missing since (parts added since the
   last enhancement); *Enhance again…*, with the model chosen now.
5. **Failed** — what happened, and what it cost: nothing, or what was spent before it stopped.

### 14.4 Where AI runs: online, or on this machine

Two choices, not a list of models:

| | Online — Claude | On this machine |
|---|---|---|
| Cost | about 1¢ for a large project; less for a small one | free |
| What leaves | names, paths and the code's own summaries, to Anthropic | nothing |
| Quality | the best measured | rougher: plainer, more claims the facts don't support, weak on a large project |
| Time | seconds | 1–7 minutes |
| Needs | `ANTHROPIC_API_KEY` | Ollama or LM Studio, and a model |

**Online is recommended**; the local choice says its trade-off where it is chosen, so nobody picks it
expecting Claude.

**The app checks both and shows what it found**, with the next step for what is missing:

```
Where AI runs
 ● Online — Claude        ✓ key found
 ○ On this machine        ✓ Ollama running · gpt-oss:20b ✓ recommended
                          ✗ nothing found → install Ollama, then: ollama pull gpt-oss:20b
```

- **The key stays in the terminal.** archdoc never asks for, stores or shows a key: the app says to set
  `ANTHROPIC_API_KEY` and run `archdoc restart` there, as today.
- **A local model is chosen with a click** — it needs no secret — and remembered in archdoc's settings
  folder, beside the Projects list: for the machine, not in the repository. `ARCHDOC_MODEL_URL` and
  `ARCHDOC_MODEL` (engine, 24 Nov) stay, and win, for CI and scripts.
- **Looking**: Ollama at `localhost:11434` and LM Studio at `localhost:1234`, and the models each has.
  Recommended: **gpt-oss:20b** (13 GB) for a 24 GB machine, **qwen3:14b** (9 GB) for less. A look
  carries nothing from the repository: it is not a run, and the run log does not list it.
- **archdoc sets the context window itself** when the server is Ollama, through Ollama's own API,
  which takes one per request: no one should have to restart Ollama with `OLLAMA_CONTEXT_LENGTH`. The
  engine's adapter today speaks only the OpenAI-style API, which cannot.
- **The run log** lists a local run like any other, and says it stayed on this machine.

### 14.5 Enhancing again, with another model

- **One current enhancement per version.** Enhancing again replaces it. Every piece says which model
  wrote it — the ◇ mark's hint: "Written by AI · gpt-oss:20b, on this machine".
- **Nothing is lost**: the earlier answers stay in the run log, exactly as they came back. The sentence
  says "stay in the run log": a local model's answers never left the machine.
- **Only what's missing, first.** When parts were added since, the main action is *Write about the 4
  new parts* — a part with a remembered answer isn't asked again, so it costs a fraction of a cent;
  *Enhance again* comes second (settled 24 Nov, §14.9).
- **The engine asks again when told to.** Today the whole system is not offered again for the same
  architecture, and a part with a remembered answer is not asked again. *Enhance again* asks anew and
  replaces what was remembered — offered when the chosen model differs from the one that wrote it, and
  on request.
- Two models' answers side by side: later, if wanted.

### 14.6 On the platform

archdoc pays and explains automatically: no key, no setup, no choice. The same place in the top bar
shows the state — **◇ Enhanced · Haiku** — and opens what was written and when, with nothing to do.
The names, in both places: the action **Enhance with AI**; the state **Enhanced with AI**; on what it
wrote, the mark **Written by AI**.

### 14.7 What changes

- **The app**: the button and its five states; the first-time accent and Home's notice; the notes lose
  their link and name the button; the commit chip keeps Update and *Every version*; the platform's
  state-only button.
- **The engine**: the settings file, read under the environment, and saying when the environment
  decides; the check for a key and for local servers and their models; Ollama's own API with the
  context window; enhancing again, and writing only what's missing; stopping a run, keeping what was
  written; the model, where and when on each piece's mark; what the last enhancement wrote, by whom,
  when and for what, for the button to show.
- **"Enrich" becomes "Enhance"** in every text: the app, the engine's messages, the README, the
  CHANGELOG, `how-to-use.md`.
- **Tests**: the button's states in the browser tests; in the engine, the settings, the check against
  fake servers, and enhancing again.

### 14.8 Order

1. **One design round, on this button alone** — its five states, where AI runs, its sign, the
   first-time accent and Home's notice — in the Claude Design project, from the copy in `design/`,
   with the prompt `docs/design-enhance-with-ai-prompt.md`. The rest of the app is not redrawn.
   **Drawn 24 Nov** (two rounds: this one and the banners'); settled with the user the same day (§14.9).
2. **The engine**: settings, the check, Ollama's context window, enhancing again, stopping.
   **Built 24 Nov** (engine `84dba71`, `409df55`, `da24b17`, `753a51f`): Ollama through its own API with
   the window each request needs; where AI runs remembered in `settings.json`, the environment over it,
   and `GET /api/ai` with what this machine has; `Again` and `/api/update/stop`; `.archdoc/enhanced.json`
   and `GET /api/ai/enhanced` for the button. Found on the way: a remembered answer took the model set
   now — each now keeps its own, and when.
3. **The app**: the button from the design; the status pill beside the branch; the notes adjusted; the
   banners; the rename. **Built 24 Nov** (engine `2573237`): checked end to end on the user's machine
   with `gpt-oss:20b` on petclinic — enhanced in 8 minutes, free; Stop part-way; *Write about the part
   left*. Not as drawn: on a phone the button keeps its place in the bar, its sign alone, and opens a
   sheet; the platform's *being written* face waits for the hosted pipeline to say so.
4. **The texts.** **Done 24 Nov** with step 3: the README (a model chosen in the app), `how-it-works.md`,
   the skill, the CHANGELOG, the engine's messages, and `docs/how-to-use.md` here.

### 14.9 What the design settled (24 Nov)

Drawn in `design/Enhance with AI.dc.html`, with the banners' round (`design/Banners.dc.html`); both
written down in `design/App Findings.md`. The user, the same day: the line-drawn sparkle, and yes to
everything else.

- **The button** is the last thing in the bar, after Copy link and Share, behind a thin rule. Not
  enhanced, it is the bar's one filled button, in ink — not magenta. Its faces: *✦ Enhance with AI*;
  *◇ Enhanced · Haiku*; *Enhancing… 12 of 40*, with a thin bar along its foot; *Enhanced · Haiku* with
  *4 new*; *Enhancing failed*, with an ink border and a triangle.
- **The sign**: ✦, line-drawn in the button's colour, on the button and its popover's title only.
  Everything AI wrote keeps ◇.
- **The status pill sits beside the branch**, where Nav F had "read 2 h ago": it is about the version.
  Its popover: "This is main at 9c3e7d1, read today at 14:02. Your working copy has changed since: 3
  files", Update, *Every version*. On the platform, no Update: "published by CI on 24 Nov at 14:02".
- **On the phone**, the drawer holds the button at its top, then the branch and the pill; a dot beside
  the repository's name until the first enhancement; what the button opens is a sheet from the bottom.
  The notes say "in the menu" there, not "at the top".
- **Running** lists the three jobs in order — descriptions, what each part does, the whole system —
  with the time so far and the estimate, and **Stop**, which keeps what was written.
- **Where AI runs** shows each local model with its size ("recommended · 13 GB", "9 GB · for less
  memory"), commands with a Copy button (none for the key line, whose value is a placeholder), and
  *Look again*. **When `ARCHDOC_MODEL_URL` or `ARCHDOC_MODEL` is set**, it says so — "Set in the terminal
  by ARCHDOC_MODEL" — and the choice can't change it.
- **The run log keeps its name**, *What left this machine*; a local run in it says it stayed on this
  machine.
- **Two fixes the design missed:** after a run that failed part-way, Home says what was written and
  what wasn't, not "from the code alone"; a part's own note appears only when the version is enhanced
  and that part isn't (added since) — otherwise the strip under the bar says it once.
- **Banners, three kinds**: a *notice* in the page (pale panel, ink rule, one at a time, something to
  do before something to learn); a *status strip* under the bar (a darker neutral ground, `--st`); a
  *warning strip* (ochre). No magenta on any but its link. Ochre now marks warnings as well as
  *Couldn't be resolved*. The marks notice lists only the marks on the page. Locally, a first visit
  shows "These docs come from the code alone" first, and the marks after the first enhancement.
- **Not drawn, left as they are:** a private project out of its AI allowance or paused (the accounts
  round); the run log's page; two models side by side.

**Built since, not drawn (27 Nov):** *Remove the AI's work*, a link under *Where AI runs* and on the
popover without AI set up, with its confirmation — `app-design.md` §8.1, for the next design round.

## 15. One behaviour in both places — a version, "behind", and Enhance with AI on the platform

> Decided with the user, 24 Nov 2026, after Enhance with AI was built: the local app and the platform
> should work alike, and the platform writes all three — descriptions, what each part does, the whole
> system. The next round of the user's fixes.

**Why.** The user, 24 Nov: locally every commit is like an update, so when a new commit is in the
project the app should say the documentation is out of date and needs updating; on the platform the
updates come as versions CI publishes, but the behaviour should be the same — more noticeable there;
and the platform should have Enhance with AI too, so a reader has a clue of what was generated for
what CI published. Scenarios and what else comes from the explanation stay hidden until enhanced.

Today the two already share one idea — a version is the documentation of one commit — and show it
differently: locally only the status pill turns to "Out of date", read when the page loads; the
platform has the newer-version notice and the 40-day stale banner, and its button (since §14) only
says what was written. And they write different things: locally Enhance writes three, the platform
only the whole system — so on the platform a part reads "No description" in an enhanced version.

### 15.1 One model

| | On this machine | On the platform |
|---|---|---|
| A new commit | you commit | CI publishes after a push |
| It becomes a version | **Update** — free, offline, seconds | CI made it already |
| "These docs are behind" | the commit checked out is past the one documented | CI hasn't published since, or its last publish failed |
| AI on top | **Enhance with AI**, when you choose | automatic, archdoc pays, within the allowance |
| What AI writes | descriptions, what each part does, the whole system | **the same three** (§15.4) |
| Scenarios, the review, Home's tour | hidden until enhanced | hidden until enhanced — normally seconds after publishing |

### 15.2 On this machine: behind, said as a status strip

- **The app watches the commit checked out**, as it already watches a running update (every few
  seconds, while the page is visible). When it moves past the commit the latest version documents, a
  **status strip** (the banners' look, §14.9): "The code moved on: you're on a1b2c3d; these docs are
  from 9c3e7d1. **Update** — free, a few seconds." Changes not yet committed don't count, as today.
- **Never on its own.** Update is free, and still it is the person's click: the page never changes on
  its own, and AI never runs unasked locally (§12). After the update, parts added since show on the
  button as **N left** (§14.9) — writing about them is a second, separate choice.

### 15.3 On the platform: behind is CI's silence, said where it can be fixed

- **A newer version** keeps its notice ("archdoc recorded a new version… Show it").
- **Behind** on the platform means CI stopped publishing, or failed: a **status strip** to everyone —
  "main as of 9c3e7d1, published 3 days ago" stays the pill's — and, for Admins and Owners, a
  **warning strip** when the line's last publish failed, with the cause in the publish refusals' words
  (§8 of `platform-plan.md`: the token is from another repository, the record too old…) and *Check its
  setup →*. The 40-day stale banner stays as it is.
- **A public repository pasted on the website** is documented when someone asks; when its branch has
  moved on since, the strip says so, and that asking documents the latest. (Whether the platform reads
  the remote's newest commit for this — one call to the provider — is a detail of the build.)

### 15.4 The platform writes all three

- **Descriptions, what each part does, and the whole system**, for every version it explains — so a
  version reads the same wherever it is read. Until now the worker ran the whole system alone
  (`internal/build/build.go`, `internal/generate/explain.go`).
- **On Haiku, if it measures well.** The 18 Nov switch moved only the whole system to Haiku: labels and
  what each part does still ask Sonnet (`semantic.Model`, `semantic.ExplainModel`), at about twenty
  times the price — on Immich a first read of every part was estimated at about $0.69. First a
  measurement, as for the writing request (`experiments/2026-11-18-cheaper-writing/`): Haiku for
  labels and for what each part does on the same three repositories — **a paid run, asked first**.
  If it holds, both places move to Haiku; Sonnet stays a choice.
- **Paid once per part.** Locally, each part's answer is remembered against its facts
  (`.archdoc/interpretations.json`) and labels against theirs (`.archdoc/labels.json`), so a later
  version pays only for what changed. A record from CI does not carry them: the platform keeps both
  memories per project, beside its versions.
- **The allowance counts them**, with the whole system's request, from what each cost. §8.6b's figures
  are measured again with all three before anything changes there.
- **Locally too, the figures follow**: Where AI runs says "About 1¢" for online, true of the whole
  system on Haiku alone; it says the measured figure once all three are on Haiku.

### 15.5 Enhance with AI on the platform

The button of §14, in the same place, says what AI did with the version on screen:

- **◇ Enhanced · Haiku** — what it wrote (the three), by which model, when.
- **Being written** — published, the explanation running.
- **Not enhanced** — with the reason the platform already has (`internal/allowance`): the
  organisation's month is used up ("back on 1 December"), or AI is paused for the day.
- **Enhancing failed** — what happened, in one sentence.

**Admins and Owners** also see the month's spending in one line, and **Explain now** — for a version
skipped or failed — or **Enhance again**, each counted against the allowance and saying its estimate
first, as locally. **Members, Guests and readers of a public project** see the state alone. There is
no *Where AI runs* on the platform: archdoc chooses the model, and says which.

### 15.6 What changes

- **The engine (the app)**: the commit watched, and the local behind strip; the button's platform
  faces and *Explain now* through the hosted Source; the "About 1¢" figure.
- **The engine (models)**: after the measurement, labels and what each part does on Haiku.
- **The platform**: the worker runs all three, with both memories per project; the allowance counts
  them; endpoints for the button's state per version and for *Explain now*, with the roles; the
  behind strips' data — the line's last publish and its refusal.
- **One design round**: the button's platform faces, *Explain now* for Admins and Owners, the behind
  strips in both places, and the allowance's states — the round the notes had parked ("draw the AI
  allowance's states").

### 15.7 Order

1. **The local behind strip** — the banners' status strip is drawn already; no design round needed. **Built 24 Nov** (engine `784ee38`): checked live — an empty commit showed within seconds,
   and Update cleared it.
2. **The measurement**: Haiku for labels and what each part does, on the three repositories — paid,
   asked first. **Measured 24 Nov** (`experiments/2026-11-24-haiku-labels-parts/`, 13.1¢): Haiku reads
   like Sonnet at about a twentieth of the price — Immich's 155 parts for 4.2¢; it left the user
   undescribed. **Switched 24 Nov** at the user's word (engine `e5f66fb`): both default to Haiku,
   Sonnet a choice; the label prompt now asks for every actor.
3. **The design round** for the platform's faces, *Explain now*, the behind strips and the allowance —
   the prompt `docs/design-platform-enhance-prompt.md`. **Drawn 24 Nov**, settled with the user the same day (§15.8).
4. **The platform's worker**: all three, the memories, the allowance — then its endpoints and the
   hosted Source. **The worker built 24 Nov**: engine `EnhanceModel` (`00eeed7`, `3f485ab`, `1c8549d`);
   both paths write descriptions and parts before the site is built — the private one on the record's
   model, keeping CI's fingerprint for the version; the public one in-process, the site rebuilt by a child
   without credentials — with one memory per repository (`ai_memory`, sealed for a private project), and
   one charge per version. Remembered answers apply even when the allowance says no, for nothing.
   **The rest built 24 Nov**: the engine pinned at `1c8549d`; `GET …/runs/{id}/ai` for a private version
   (its state; the month and *can explain* for Admins and Owners) and `GET /runs/{id}/ai` for a public
   one, state only; `POST …/runs/{id}/explain` — *Explain now*, Admins and Owners, as the month allows —
   queued (`jobs.Explain`), the version *being written* until done (`runs.ai_queued_at`); `Builder.Again`
   writes a version's three again, its site sealed anew, for *Explain now* and for catching up, which now
   writes all three too. The hosted Sources read `/api/ai/version` and send `/api/ai/explain`.
5. **The app's platform faces**, from the design. **Built 24 Nov** (engine `ffd8bbc`): the button's
   states off this machine, its popover with the month and *Explain now* for Admins and Owners; the "Not
   enhanced" strip on every page; "main has moved on…" with *Document the latest* on a public
   repository (`GET /repos/{owner}/{name}/head`, asked of GitHub, kept ten minutes); the refused-publish
   strip on a project's page — why for Admins and Owners, that it didn't go through for Members
   (`last_publish`); the local strip one line. Not checked in a browser on the platform yet: its
   browser test (`web/test/private.browser.mjs`) runs against the running stack.
6. **The texts**: how-to-use, the README, §8.6b. **Done 24 Nov**: the engine's CHANGELOG and README,
   `docs/how-to-use.md` here, §8.6b's figures (with the measurement).

### 15.8 What the design settled (24 Nov)

Drawn in `design/Enhance with AI.dc.html` (Place › The platform, with Reading, AI and Behind), written
down in `design/App Findings.md`, "Enhance with AI on the platform". The user: yes to all five below.

- **The platform's faces**: *◇ Enhanced · Haiku*; *Enhancing…* with a moving bar; *Not enhanced* (the
  hollow square) for a month used up and the pause alike, the reason inside; *Enhancing failed* (ink
  border, triangle) — **for Admins and Owners only**. The rule: ochre and the triangle go only to whoever
  can act; for everyone else a failure is a state, in the neutral panel, "An Admin or Owner can explain
  it now".
- **What it opens**: everyone — what was written, by which model and when, or why not, nothing to press;
  Admins and Owners — "This month: $1.20 of Acme Labs' $3 · $1.80 left · Settings →", and **✦ Explain
  now** on a version skipped or failed, its estimate first ("about 1¢ · counted against Acme Labs'
  month"). Absent when the month is used up or AI is paused. No *Where AI runs*: "archdoc chooses the
  model".
- **No *Enhance again* on the platform** (the user, 24 Nov): archdoc chooses the model, so it would ask
  the same model again — Explain now covers what is missing. The design's drawing of it is not built.
- **A version without AI** has a status strip on every page ("Not enhanced: …", *Details* opens the
  button), which replaces a part's own "No description" there.
- **Behind on the platform is a refused publish**, not a quiet line: the platform cannot see a commit
  never sent. Admins and Owners get the warning strip with the refusal's words and *Check its setup →*;
  Members a status strip with no cause. A quiet line is said by the pill's date and the 40-day banner.
- **A public repository** whose branch moved on: "main has moved on: these docs are from 9c3e7d1, and
  main is at e4f5a6b now", **Document the latest** — free, about a minute — for anyone, as public
  repositories are documented when someone asks.
- **Behind on this machine** is one line: "The code moved on: you're on a1b2c3d; these docs are from
  9c3e7d1." with *Update* and "free · a few seconds" at its right — the built strip is brought to it.
- **The worker retries before a version fails**: a provider outage is retried with backoff
  (`platform-plan.md` §8, "AI failures cost nothing"); *Enhancing failed* shows only after.
- **Words**: Nav F's banners' *Not explained* becomes *Not enhanced*; the pause ends at the reader's
  time of day ("back at 18:00"); the button's *4 left* in both places. At most two strips at once,
  behind first.

## 16. The quality of what AI writes

> Decided with the user, 24 Nov 2026: yes to all — a test set first; archdoc reads code and the project's
> own README and docs to explain them (read, never written); a run may take up to about 10¢ and a few
> minutes online for a large repository, as long as it needs locally. Both places: the local app and the
> platform run the same explanation.
>
> Redefined with the user, 25 Nov 2026, "yes to all": **a feature is a process, followed end to end** —
> exact and complete; **a scenario is an example of a feature** — chosen, a few, never claimed complete
> (§16.4). One level first; a second level, capabilities grouping processes, only if one level behaves
> badly. The feature page is redesigned in a design round (§16.11) — drawn 25 Nov; its forks and failures
> are read from the code, a fact, and a scenario makes up only its person and moment. The documents: archdoc's drafts go in
> files of its own beside the person's chapters, four chapters drafted, the improvements that need no
> model first, components kept to one line (§16.9).

**Why.** The user, 24 Nov: what AI writes is low in quality, mainly in *What it does* — Features don't
capture the real features, Scenarios miss better ones, and every subsection could say more; some diagrams'
notes are fine, others not. A better model is the obvious answer, and a loop: it would write better-sounding
guesses from the same evidence. "We can sacrifice time but gain quality."

### 16.1 Why it is weak

Read in the engine (`internal/semantic/interpret*.go`), not guessed:

1. **The model never sees a line of code.** It gets names, routes, tables, each flow's calls, and a route's
   own one-line summary cut to 60 characters (`interpret_input.go`: "never a line of code"). From `POST
   /orgs/{org}/handover` it has to guess what the feature is for; a person would open the handler.
2. **Features can only be merges of groups archdoc made by rule.** The grouping request "never splits a
   seed": where the rule grouped routes by controller or container, the features follow the code's layout,
   not what its users do. And every entry point must land in exactly one feature. archdoc-platform's eleven
   read as a list of services — *Organization Service*, *Run Service*, *Publish Service* — with *Health
   Check* a feature only because its route had to go somewhere, and *Background Worker*, a container. Its
   main process, publishing the docs from CI, is cut in five by where its code sits.
3. **Scenarios are chosen from four flows** — the widest flow of each of the four largest features
   (`stepped = 4`). A better scenario is never offered.
4. **One request writes everything** — thesis, scenarios, review, notes — in about 3,000 tokens: a sentence
   or two each.
5. **The models**: Haiku online; locally gpt-oss, weaker again.

### 16.2 A test set first

So a change is measured, not hoped for — the loop the user named is what this stops.

- **Subjects the user knows**: archdoc and archdoc-platform, and Immich. For each, the user writes the
  processes (five to fifteen, §16.4), each with what starts it and what it ends in, and three to five
  example stories worth telling, in plain words: about fifteen minutes a repository. Kept in
  `docs/experiments/quality-set/`.
- **A judge scores each run against them**: processes found, features that are code layout or services
  rather than processes, entry points wrongly called supporting, stories that match, specificity, and
  claims the facts don't support — a model as the judge, with the user's own read beside it. Scored the
  same way every time, so two runs compare. It reads the documents too (§16.9).
- **The baseline first**: today's explanation on each subject, Haiku and gpt-oss:20b. Every later step must
  beat it, or is not kept.
- A judge or an online run is a paid run: asked first, with its estimate, every time.

**The baseline, measured 25 Nov.** The user's keys were checked; the runner and the judge
(`quality-set/tool/`) were built; each subject was enhanced once with Haiku 5.5 online and once with
gpt-oss:20b on this machine, then judged by Sonnet 5.5. Runs are in `quality-set/runs/`.

| | Features found | Shaped by the code | Stories found | Wrong claims |
|---|---|---|---|---|
| Haiku: archdoc · platform · Immich | 33% · 58% · 70% | 40% · 12% · 26% | 30% · 20% · 20% | 3 · 3 · 2 |
| gpt-oss: archdoc · platform · Immich | 33% · 54% · 40% | 100% · 58% · 55% | 0% · 0% · 0% | 2 · 6 · 3 |

"Shaped by the code" is the share of the output's features the judge called code layout (lower is
better). What the judge found, in every run:

- **Features follow the code's layout, not processes.** Both models name services and route buckets
  ("AssetManagementService", "AdminAndConfigService"). gpt-oss does it everywhere, with all eight of
  archdoc's features. This is what §16.4 is for.
- **Plumbing gets called a feature**: fakeci, the health check, ML predict, CLI login. That is the
  supporting group (§16.4).
- **Stories rarely match.** gpt-oss wrote one scenario for archdoc and one for Immich, and no story
  matched. Haiku's scenarios are concrete but mostly not the telling ones.
- **archdoc is the weakest subject**: Enhance with AI, Corrections, CI checks, export, sharing and the PDF
  are all missed. Every feature hangs on the same CLI entry points.
- **The wrong claims are about purpose**: the platform publishes "to a Git repository" (Haiku), or is
  "a generic CI/CD runner" (gpt-oss).

Cost: the Haiku runs were about 7¢, and the six judgements 23¢ (about 4¢ each). gpt-oss is free but slow:
Immich took 72 minutes on this machine, against 7 minutes online. One run per subject, so model noise is
not yet known; a change that moves a score by a few points is not yet a result. Haiku's Immich run
collapsed same-named parts (112 of 155). That is fixed in the runner, and it touches only the parts sample.

### 16.3 Evidence: what the model reads

The biggest lever. Beside the facts, the model reads, each piece cited at its file and line like any other
fact — so every sentence still rests on something archdoc can show:

- **The handler's first lines** of each entry point, and its docstring.
- **Test names** — `it("uploads an asset and queues thumbnails")`, `func TestExplainNow` — which are
  scenarios and behaviours written by the people who know.
- **What users see** — page titles, button labels, menu text, the strings a web or mobile app shows.
- **The project's own README and docs**: what its people say it is for. **The engine's rule changes**: it
  never writes a person's own file, and now reads these to explain them — as it reads the plan files a
  person names today (engine `CLAUDE.md`, rule 2, changed when this is built).

Each piece is bounded, so a large repository's request stays a size a run can afford. Where it goes:

- **Locally**: read by the engine on the machine; sent to the model chosen — free and private with a local
  model; with Claude, *Enhance with AI* says before sending that code excerpts leave the machine.
- **On the platform**: the engine's child, without the key, collects the excerpts into what the worker
  explains from — for a public repository from its clone; for a private project in the record CI sends,
  within its promise of "short excerpts it cites" (§8.5 of `platform-plan.md`), which the trust page then
  says plainly.

**Built 25 Nov** (engine decisions, "The evidence an explanation reads"). Beside the facts, the
explanation now reads:

- the README's paragraphs, under their headings;
- each document's title and opening, from the documentation folders — never `docs/architecture`, never
  archdoc's own files;
- tests' names: describe and it, a Go test's doc comment, a Python test in words — up to six from each
  file, 400 in all;
- the words each page shows: titles, headings, buttons and labels, with translation keys given their
  English words from the locale file;
- the doc comments of each flow's handler and of the method it calls first.

It also reads how each flow forks: a system's line says how it fails, and a flow given step by step
carries its conditions and early stops. Each excerpt is cited at its line and citable by its ID
(`readme:N`, `test:N`, `ui:N`…), so a sentence resting on one shows where; the app's chips name them.

**One departure from the plan above:** the handler's first lines are not sent. The forks now carry a
process's conditions and failures as facts, and a handler's body is mostly a call to the next class.

On Immich the two requests grew from about 43,000 to 81,000 tokens, under a cent with Haiku. On the
platform they grew from about 12,000 to 38,000. What the explanation sends is a new egress mode, and
Enhance with AI now says so before sending.

**On the platform:** the evidence is in the model, so a record carries it (records are format 3), and a
private project is explained from the same evidence with no platform code. The platform's engine pin
moves before a CI run of the new engine publishes. The trust page has to say plainly that a private
record carries these short excerpts — the promise in §8.5 of `platform-plan.md`.

**Measured** — the baseline's commits, judged by Sonnet 5.5 (`docs/experiments/quality-set/README.md`, Runs).
First, the noise: the baseline's Haiku outputs for archdoc and Immich were judged a second time, unchanged —
features found 33 → 23% and 70 → 67%, shaped by the code 40 → 40% and 26 → 21%, stories the same. **The judge
alone moves a score by up to ten points**, so only a larger change counts.

| Haiku 5.5: archdoc · platform · Immich | Features found | Shaped by the code | Stories found | Wrong claims |
|---|---|---|---|---|
| Baseline (second judgement where there is one) | 23 · 58 · 67% | 40 · 12 · 21% | 30 · 20 · 20% | 2 · 3 · 3 |
| With evidence | 63 · 62 · 60% | 11 · 0 · 8% | 0 · 10 · 0% | 2 · 0 · 2 |

| gpt-oss:20b: archdoc · platform · Immich | Features found | Shaped by the code | Stories found | Wrong claims |
|---|---|---|---|---|
| Baseline | 33 · 54 · 40% | 100 · 58 · 55% | 0 · 0 · 0% | 2 · 6 · 3 |
| With evidence | 43 · 58 · — | 65 · 67 · — | 20 · 10 · — | 4 · 5 · — |

- **Haiku: kept.** Features are named in their users' words and no longer follow the folders: the share shaped
  by the code fell from 12–40% to 0–11%, archdoc's features found nearly tripled, and the platform's output had
  no wrong claim. Its scenarios were judged more concrete and more accurate (4.0 / 5.0 on the platform). Immich's
  features found moved within the noise; it names fewer, broader features (12, was 19), folding a few of the key's
  together, and still misses trash, external libraries and memories.
- **Stories fell**, to 0–10%. Scenarios are still chosen the old way, from the widest flow of the largest groups,
  and fewer are written (2–3); what they tell are internal walks, not the key's stories. Choosing scenarios from
  the features is the next step's work (§16.4), so evidence alone could not move it.
- **gpt-oss: better on the two it finished, but Immich failed.** On archdoc and the platform, features found and
  stories rose and the layout's share fell on archdoc, with wrong claims about the same. On Immich the grouping
  answer ran past its 16,000-token cap, and the explanation failed after 66 minutes (every part was still
  described). The evidence doubled that request; whether the model then answered at length or looped is not
  known, since a run keeps no answer that failed. **Open, for the local version:** the largest subject must finish
  on the local model — a smaller grouping input for a local model, or a cap sized to the seeds, measured.

### 16.4 Features as processes, scenarios as examples

Redefined with the user, 25 Nov: "features have to be exact … this should more like explain processes,
data flows"; scenarios "we cannot get all of them … just to show usage examples".

- **A feature is one process, followed end to end**: what starts it — a person, CI, a schedule; what
  happens, step by step, across the parts; the data it writes and reads; what it sets off in the background;
  what comes out, and how it fails. **Exact and complete**: every real process found, every step resting on
  a fact.
- **A scenario is an example of a feature**: one walk through it, told with a person and a moment — "a
  team's CI publishes a private repository's docs for the first time". Chosen because it is telling, a few,
  never claimed complete; each belongs to a feature. The feature is the process with all its branches; the
  scenario is one path through it, played. The design already called them "the chosen stories".
- **Built from how data moves, not from addresses.** archdoc knows what each entry point calls, which
  tables it writes and reads, which jobs it queues, which page calls which route. Chained, they are the
  processes: a route that queues a job joins it; a page joins the routes it calls; what writes something
  joins what later reads it. Tables and parts nearly everything touches — users, organisations — are set
  aside, as shared code is today (the engine's `sharedMin`). The chains replace the rule-made groups; the
  model names each process and tells its steps, splits or merges only along those links, and says which
  chain is no process. archdoc checks every assignment (each entry point exists; each feature has at least
  one) and marks the features *Written by AI*.
- **One level.** Small actions on the same thing are one feature: "Organisations and people — create,
  invite, change roles, hand over, delete". Capabilities — a second level grouping processes — come only if
  one level behaves badly on the test set, a large repository above all: the user's call then.
- **Supporting, not features.** Entry points that are no process of the system's users — health checks,
  development tools, seeding — are named *supporting* and listed apart, not forced into a feature. What
  "covered" means changes with it: every entry point is in a feature or named supporting.
- **Partial, said so.** A process that starts outside what archdoc read — a CI workflow, an outside
  webhook — says where it starts and that archdoc did not see that part.

For archdoc-platform, roughly: signing in; organisations and people; projects; publishing from CI;
reading the docs; Enhance with AI and its allowance; the emails; retention.

**Built 25 Nov** (engine decisions, "Features as processes") — the chains, the grouping into processes, the
scenarios as examples, and the pages as drawn in §16.11:

- **Chains, as facts.** Entry points joined by how data moves. Each is keyed by the first table its members
  write (the one the path names, when a flow writes several), leaving out the tables a quarter of the entry
  points touch and those the schema hangs from, which a fifth of the tables reference. What writes nothing joins the first such table it reads; a page joins the chain most of its
  routes are in; a job queued from one place joins it when it writes no table of its own or its chain is
  background work alone, and a place that queues four jobs or more dispatches them and joins none. Two
  keyed chains never join through a reader or a page: chaining joins made one chain of 144 on Immich.
  Immich has 202 chains, the platform 39, archdoc 56 — about as many as the rule-made seeds they replace,
  so the request is the same size. The platform's `POST /publish` is one chain with its build and explain;
  Immich's albums, people, memories, tags, shared links, API keys and libraries each one. A chain whose
  members call nothing at all is *alone* — one call archdoc does not follow is not enough, since a ping and
  sending mail look alike. Records are format 4.
- **Processes, from chains.** The grouping request merges the chains into 5 to 15 processes, each with what
  starts it and what it ends in, and names the *supporting* chains with what each is and who uses it; every
  chain is in one process or supporting, the process kept when it is in both.
- **Scenarios as examples.** One flow is given for each of the five largest features — a person's or a
  schedule's, a job's own when there is no other — and each scenario is told as an example of its feature,
  with a person and a moment, the only things it makes up.
- **The pages.** Features lists the processes, supporting at its foot; before AI, the chains, those alone
  at its foot. A feature's page is its main chain's flow on a rail: what starts it, from the facts (the
  pages and apps that call it, its schedule, what queues it, or *a request*), each step with its condition
  and data, where it ends early, the background in lanes, its other ways in to put on the rail instead.
  Scenarios are grouped as examples of their feature; a scenario's page shows its path through the feature,
  and the feature can light it.
- **Departures.** The model may merge any chains, not only linked ones: archdoc's own routes, for one, are
  linked by no table. The rail's steps carry the calls in mono, no sentence: one request per feature is
  depth's work (§16.5). The rail is the main chain's flow, not a process composed across actions as the
  design's Albums is.

**Measured** — the baseline's commits, judged by Sonnet 5.5; the judge moves a score by up to ten points
alone (§16.3).

| Haiku 5.5: archdoc · platform · Immich | Features found | Shaped by the code | Stories found | Wrong claims |
|---|---|---|---|---|
| Evidence (§16.3) | 63 · 62 · 60% | 11 · 0 · 8% | 0 · 10 · 0% | 2 · 0 · 2 |
| Processes | 60 · 71 · 70% | 17 · 11 · 42% | 10 · 10 · 20% | 2 · 2 · 2 |
| Processes, the schema's hubs left out | — · — · 63% | — · — · 20% | — · — · 10% | — · — · 3 |

| gpt-oss:20b: archdoc · platform · Immich | Features found | Shaped by the code | Stories found | Wrong claims |
|---|---|---|---|---|
| Evidence (§16.3) | 43 · 58 · — | 65 · 67 · — | 20 · 10 · — | 4 · 5 · — |
| Processes (before the hubs' fix) | 47 · 50 · 57% | 13 · 45 · 4% | 20 · 20 · 0% | 4 · 5 · 5 |
| Chains left out joined, the hubs left out | 43 · 46 · 60% | 29 · 20 · 9% | 10 · 0 · 0% | 4 · 5 · 3 |
| The same, rerun with the scenarios' fix | 43 · 50 · 77% | 63 · 42 · 7% | 10 · 20 · 0% | 4 · 4 · 6 |

- **Haiku: about level on the numbers, better in shape.** Features found moved within the noise (62% to 65%
  on average). Each feature is now a process with what starts it and what it ends in, in its users' words —
  "Publish a version from CI", "Choose which emails to get", "Stop showing a repository GitHub hides" — and
  the supporting lists are right: the platform's health check and fake CI, Immich's pings, versions and
  configuration. Scenarios have a person and a moment.
- **Immich's catch-alls.** The first run made "Sign in and manage your account" of 92 entry points, from a
  chain of 40 joined only by writing the users table, which 14% of the entry points touch. Tables the schema
  hangs from — a fifth of the tables reference them — now join nothing either: the share shaped by the code
  fell from 42% to 20%. Two catch-alls remain, "Administer the server" (62) and "Sign in and manage your
  devices" (56), merged by the model from single-entry chains, which the chains cannot prevent.
- **Stories are still few.** Haiku wrote one to three scenarios of the five flows given, one of them filed
  under the wrong feature. Choosing them, one request each, is depth's work (§16.5).
- **The grouping request was cut off** on Immich — gpt-oss's in §16.3, Haiku's here. A rerun through a relay
  that kept the local model's answers showed why: it thought for about 12,500 tokens before an answer of
  1,700, and thinking counts against the cap. The cap is now 32,000, the request streamed; Immich finished
  on both. The same rerun's writing answer cited bare numbers, so nothing resolved: the instruction now
  shows what an ID looks like.
- **gpt-oss leaves chains out.** On Immich it placed about 50 of 181 chains; the other 128 became features of
  their own by the rule, 134 in all. On archdoc, 17 of its 30. **Built:** a chain left out joins the process
  it shares most with — a job or a page's route both hold, a table few others touch — or, when that says
  nothing, the process holding most of the part that handles it; otherwise it stays alone (the engine's
  decisions). Rerun: Immich 134 features to 67, archdoc 30 to 17, the platform 11 to 10. Features found
  about level (51% to 50% on average, within the noise); the share shaped by the code fell on the platform
  (45% to 20%) and rose a little on the other two. Immich took 73 minutes.
- **Its scenarios were dropped.** That rerun wrote 1, 1 and 0 scenarios, so stories fell to 10 · 0 · 0%. A
  second archdoc run through the relay showed gpt-oss naming each scenario's flow by the feature it is an
  example of ("feature:1"), the ID beside the flow's in its heading: all were dropped as flows not given.
  The feature's ID now stands for its flow — one is given per feature.
- **Rerun with that fix, every answer kept** (relay): still 2, 1 and 0 scenarios. gpt-oss named flows in
  other ways too: the platform's five scenarios named real routes, four of them not among the flows given;
  Immich's one named feature:12, no feature given a flow. Asking a model to name the flow it means is the
  weak point, so depth (§16.5) chooses each scenario's flow by rule and never asks. The same rerun shows
  how much gpt-oss varies from run to run: Immich 81 features and 77% found, archdoc's share shaped by the
  code 29% to 63%, on the same engine but for the scenario fix.

Spent: about 55¢ — Haiku's runs 21¢ (the cut-off one about 6¢), the Immich rerun 7¢, seven judgements 34¢,
against the 32¢ asked; the rerun was asked for apart. The left-out rerun's judgement and the one after it:
about 17¢ each, each asked for apart.

### 16.5 Depth: the work split, then checked

Where time buys quality:

- **One request per feature**: its process — what starts it, its steps and branches, the data in and out,
  what it sets off in the background, how it fails — cited, instead of a line.
- **Scenarios chosen from the features**: from fifteen to twenty flows, ranked — the ones a person starts,
  that reach the most (tables written, jobs queued), that tests cover — one or two for the features that
  matter most; each told in its own request, as one walk through its feature.
- **A review pass**: a request that reads each sentence against the facts it cites and rewrites what is
  vague or unsupported, or drops it.
- A first read of a large repository: a few minutes and a few cents online, longer locally. A later version
  asks only about what changed, as the memories already do.

**Built** (the engine's decisions, "Depth") — not yet measured:

- **Order of the requests**: the grouping; one per feature; the writing (thesis, review, notes), given each
  feature's account; one per scenario; the check.
- **A feature's request**: for each feature whose main flow — its largest chain's, the one its rail draws
  — has three steps or sets something off. It is given the process, its entry points and what they reach,
  that flow step by step with its forks and exits, and the doc comments, page words and tests' names of
  its entry points. It answers what the process does, the flow in runs of steps numbered as the flow's,
  how it fails and what it sets off. The rail shows each sentence on the step its run starts at; the
  overview sits under the feature's line, how it fails beside the failures read from the code.
- **Scenarios chosen by rule**: one for each of the eight largest features told, walked along that
  feature's flow in its own request. The model never names the flow, so the "feature:1" slip cannot
  happen. *Departures*: one each, not one or two; not ranked by the tests that cover a flow; the
  feature's own flow, so every example lights on its rail.
- **The check**: every sentence that cites — the thesis, each feature's overview, the review, the notes —
  beside the facts it cites, forty to a request: keep, rewrite or drop; the thesis is rewritten at most.
  What is told from the flow — a process's steps, how it fails, what it sets off, a scenario's walk — is
  not checked: the check is not shown the flow, and in the trial it cut true sentences about failures.
- **Cost and time**: online, four requests of a kind at once; locally one at a time. Estimated online with
  Haiku, before judging: archdoc 2.3¢, the platform 2.4¢, Immich 3.6¢ for the explanation (27 requests
  each, sized by the fifteen largest chains). Locally, a request per feature: gpt-oss's 67 features on
  Immich would add about an hour.
- When the platform's pin moves to this engine, the allowance's figures (§8.6b) are measured again
  (§16.8).
- **A trial first** (archdoc, gpt-oss, free, every answer kept): 32 of 44 features told, 7 scenarios where
  the reruns had 0 to 2, 35 minutes against 10; the feature page checked with its answers. It found five
  faults, fixed before any measurement: scenarios copying the instruction's example ("Maya backs up a
  photo", for archdoc); "Step 1:" labels; "None" written for an empty sentence; component IDs invented
  because none were shown — now listed; and 11 of 32 accounts numbering their sentences 1, 2, 3 instead of
  the flow's lines, which would put each on the wrong step — the instruction now says which numbers, and
  such steps are set aside.

**Measured — Haiku only** (the user: each step on Haiku, the local model once at the end of the round).
archdoc first, its answers read before the rest: titles were run-on sentences and four of seven people
were Maya, so a title is now short and each request has its own first name. Then all three, on the
engine with the other session's facts merged (development servers, proxies, Go libraries, Dockerfiles,
ports), judged by Sonnet 5.5:

| Haiku 5.5: archdoc · platform · Immich | Features found | Shaped by the code | Stories found | Scenarios (concrete / accurate) | Wrong claims |
|---|---|---|---|---|---|
| Processes (§16.4; Immich with the hubs' fix) | 60 · 71 · 63% | 17 · 11 · 20% | 10 · 10 · 10% | 2 · 3 · 1, 3.0/4.0 · 3.0/3.7 · 2.0/2.0 | 2 · 2 · 3 |
| Depth | 47 · 75 · 73% | 20 · 0 · 27% | 30 · 20 · 20% | 7 · 6 · 8, 2.6/3.3 · 3.2/3.8 · 3.6/3.6 | 3 · 3 · 3 |

- **Kept.** Features found level (65% on average both times; archdoc's fall within the judge's ten points),
  the share shaped by the code level, stories found up (10% to 23% on average), three times the scenarios,
  as concrete and accurate. Every feature told: 10, 11 and 15. The judge: "accurate step-by-step flows",
  names from the code.
- **What it still misses.** The scenarios walk each feature's main flow, its happy path: the key's stories
  that turn on a fork — a duplicate upload, a fork's CI refused, the allowance running out — are not
  chosen. Some accounts read as code walks ("opens the store, reads the latest version"). Features the
  code has no single entry for (retention's sweep, the emails themselves) are still missed.
- **Cost and time**: the three runs 13.7¢ against 9.1¢ (Immich 8.1¢), 97, 146 and 497 seconds online.
  Spent on this step: the runs 16¢ with archdoc's first, three judgements about 15¢.

### 16.6 Later: a deep mode

The model explores the code with tools — open a file, follow a call, read a test — before writing, as a
person reading the repository does. The highest quality, and the slowest; online first, since local models
are still weak at using tools. Not in this round.

### 16.7 The small levers

- **Worked examples** in the instructions: one good feature, one good scenario — for every model, not only
  a local one. (An Ollama Modelfile would bake a prompt, a temperature and a context size into a local
  model; archdoc already sends its instructions and sets the context window, so only the examples and the
  temperature carry over, and both go in archdoc's own requests.)
- **A lower temperature** for a local model: steadier answers.
- **Sonnet for the writing** stays a setting, measured against the test set like everything else.

### 16.8 Cost and time

Up to about 10¢ and a few minutes online for a large repository's first read; as long as it needs locally.
On the platform the allowance's figures (§8.6b) are measured again once a step changes what a version
costs.

### 16.9 The documents and the Reference

The user, 24 Nov: the Reference section and the arc42 documents are poor too, and belong in this round.
Read in archdoc-platform's own `docs/architecture/`:

- **Seven of the twelve sections are the person's own** — introduction and goals, constraints, solution
  strategy, cross-cutting concepts, decisions, quality requirements, risks: archdoc writes each once as a
  page of questions and never writes it again (the engine's rule 2, `OUT-02`/`OUT-03`; since §17 it reads
  them for the PDF alone). They read as empty because they are.
- **The five generated ones are facts without explanation.** The runtime view is the eight widest flows as
  bare sequence diagrams; the glossary lists tables and components with no meaning; the building blocks
  carry the descriptions' one line, generic where the model was.
- **Nothing the explanation writes reaches the documents.** The thesis, features, concepts, scenarios and
  review stay in the app — though they are what those sections ask for: the thesis is the introduction
  and the solution strategy, the review the risks, the concepts the glossary, the areas the cross-cutting
  concepts, the scenarios the runtime view.
- **The Reference pages** are facts with their proof; what AI writes there is the descriptions and what each
  part does, which §16.3 improves.

So, in this round — decided with the user, 25 Nov, "yes to all four":

- **First, what needs no model.** Most runs are never enhanced — AI never runs on its own — so the
  documents improve without it too, free, deterministic and always true: the runtime view chosen by what
  people start and how far it reaches (tables written, jobs queued), not by width; the glossary built from
  the tables and what uses them; the deployment view told in sentences from its facts.
- **The generated sections carry the explanation**, marked *Written by AI* and cited as in the app: the
  context with the thesis and what each outside system is for; the building blocks with what each part
  does and the areas; the runtime view with the scenarios told in prose above their diagrams; the glossary
  with the concepts and what each table holds. Written from what is remembered, so a run that does not
  enhance writes the same bytes (AC-7); a new enhancement shows as a change in the repository.
- **The person's chapters get a draft beside them, never in them.** archdoc writes its draft into a file
  of its own next to the chapter — a `.generated.md`, inside the write set its rule 2 already names —
  rewritten on every run, always marked *Written by AI*. The Documentation page shows the person's chapter
  and archdoc's draft side by side, with Copy. The person's file is neither read nor written; the rule is
  unchanged. Not into an untouched chapter: every chapter archdoc created says in writing that archdoc will
  never overwrite it; archdoc tells an untouched one only by its size and time — on a fresh checkout, in CI
  and on the platform, by size alone — so it could overwrite a person's writing; and AI text in a chapter
  someone then edits would freeze there, theirs, never refreshed.
- **Four chapters drafted, the ones the code can show**: introduction and goals — what it does and who
  uses it, from the thesis and features, not its quality goals; solution strategy, from the thesis and
  areas; cross-cutting concepts, from the areas; risks, from the review. Constraints, decisions and quality
  requirements stay questions: code shows what was built, not what the team intended, and a draft there
  would be the model inventing intent.
- **Components keep one line** — better through the evidence (§16.3). A *what it does* for each component
  is not this round: a large repository has hundreds.
- **The test set covers the documents**: the judge reads the sections too.

**Built 25 Nov — the documents without a model.** Checked on archdoc-platform and Immich, byte-identical
across two runs:

- **The runtime view tells a flow whole**: what it does while the caller waits, then each job it sets off,
  in the order they run, and what each writes and queues. A job another flow queues is no start of its own.
  Immich's upload now reads as the process the design drew — metadata, the storage move, thumbnails, faces
  and recognition, OCR, smart search, duplicates, video, the album email, workflows.
- **Chosen by a stated rule**, not by width: each next flow adds the most the ones before did not show (a
  table written or a job set off twice, a table read once); a flow that writes itself before one that only
  sets off jobs — an admin's "run every queue" no longer comes first; a person's before a request's. Up to
  ten told in full; every flow a line at the end; each job's sequence drawn once.
- **Tables nearly every flow writes, or reads, are said once** and left out of the lines — the platform's
  `sessions` and `audit` written, `users`, `organisations`, `projects` read — written and read kept apart,
  so `runs` still shows where it is written.
- **The glossary is grouped**: what it keeps (columns, key, what it points to, the flows that write and
  read it), the jobs (who starts each, what it does), the parts (what each handles), outside (who reaches
  what).
- **The deployment view opens in sentences**: built and pulled, what the outside reaches, what an internal
  network cuts off, what waits for what, what the environment points at.

**Found on the way, for the forks step (§16.10, step 4)** — facts the flows miss, which a process needs:

- **A flow cut at forty steps hides what comes after.** The platform's `POST /publish` queues its build
  past the cut, so the runtime view says it sets off nothing and the build looks started by nobody. Reads
  fill the budget; the forks step revisits it (a separate budget for what leads somewhere, or reads
  collapsed per table).
- **River's periodic jobs are not read as schedules** (`river.NewPeriodicJob`): retention, catch-up and
  recheck say "a schedule or another program starts it". Schedules are read only where a decorator
  declares them (`@Cron`, `@Interval`).
- **The web app's own calls** are linked to routes only through a generated client: Immich's upload page
  uses its own request, so uploading is started by "a request", not "a person, from the page".

All three were resolved in the forks step, 25 Nov (§16.10, step 4).

**Built 26 Nov — the documents carry the explanation** (the engine's decisions, 26 Nov), with the small
levers (§16.7) in the same step, as the user asked:

- **The generated sections**: the context opens with the thesis; the building blocks list the areas; the
  runtime view puts each process told along a flow above that flow's diagram, its example after it, and
  the processes it does not tell in full in a section of their own; the glossary opens with the concepts.
  Each block marked *Written by AI*, each sentence with what it rests on — and only when the kept
  explanation is of this architecture: a plain run writes the same bytes, a changed one shows none.
- **Drafts beside the person's chapters**: introduction and goals, solution strategy (only where there are
  areas: without them it repeated the introduction), cross-cutting concepts, risks — each
  `NN-slug.draft.generated.md`, archdoc's file, never the person's; the index says where each is. The
  Documentation page shows the chapter's card and its draft side by side, with *Copy the draft*; drafts
  are no chapters of their own and stay out of the PDF.
- **The levers**: a worked example in the feature's and the scenario's instructions, from a made-up
  book-lending library, said to be the form only; a local model asked at temperature 0.3, a provider
  never told one. Sonnet for the writing stays a setting, not measured.
- **The judge reads the drafts**: usable and accurate, 1–5 each.

**Measured — Haiku**, archdoc first and its documents, drafts and page read (two faults: the app did not
list the drafts; the strategy draft repeated the thesis). Then all three, judged by Sonnet 5.5:

| Haiku 5.5: archdoc · platform · Immich | Features found | Shaped by the code | Stories found | Scenarios (concrete / accurate) | Wrong claims | Drafts (usable / accurate) |
|---|---|---|---|---|---|---|
| Depth (§16.5) | 47 · 75 · 73% | 20 · 0 · 27% | 30 · 20 · 20% | 2.6/3.3 · 3.2/3.8 · 3.6/3.6 | 3 · 3 · 3 | — |
| Documents and levers | 57 · 67 · 77% | 20 · 0 · 20% | 40 · 20 · 10% | 3.1/3.4 · 3.5/3.8 · 3.0/3.8 | 4 · 3 · 5 | 3.0/3.0 · 3.0/4.0 · 2.8/4.0 |

- **The documents: kept.** The drafts score about 3 of 5 usable — a start a team member edits, not text to
  keep — and 3 to 4 of 5 accurate. On archdoc the introduction lists the ten processes in their words and
  the risks are real and cited (state-changing routes with no protection shown, one store under all of it).
- **The worked examples: level.** Every difference is within the judge's noise; features found 65% to 67%
  on average, stories 23% both times. Kept: they cost nothing, and the copying they guard against is the
  local model's, measured at the end. The temperature shows only there.
- **A slip on the way**: Haiku's grouping answer on archdoc once named its chains by IDs the engine did not
  know — 52 dropped, 56 features by rule. Rerun with its answers kept, it did not recur; an entry point
  named for its chain, or a chain's ID with its line after it, is now read as that chain.
- **Spent**: runs about 21¢ (the trial, the slip and its rerun among them), five judgements about 23¢:
  about 44¢ against the 41¢ agreed.


### 16.10 Order

1. **The documents without a model** (§16.9): the runtime view, the glossary, the deployment view —
   free; no test set needed. **Built 25 Nov** (engine decisions, 25 Nov) — see below.
2. **The test set**: the user writes the processes and example stories of archdoc, archdoc-platform and
   Immich; the judge and the runner are built; the baseline measured (paid: asked first). **Done 25 Nov**
   — the baseline is in §16.2.
3. **The feature page's design round** (§16.11), alongside — drawn 25 Nov.
4. **Forks and failures read from the code** (§16.11): checks around calls, early returns, thrown errors,
   in the handler and the methods flows follow — TypeScript and Go first; with the gaps the documents step
   found (§16.9): the forty-step cut, River's schedules, a page's own requests. Facts, so tested, not
   measured. **Built 25 Nov** (engine decisions, "Forks and failures read from the code") — see below.
5. **Evidence** (§16.3), measured. **Built and measured 25 Nov: kept** — see §16.3. Open: Immich must finish on gpt-oss.
6. **Features as processes, scenarios as examples** (§16.4), measured; built to the design. **Built and measured 25 Nov** — see §16.4: level on the numbers, better in shape. gpt-oss's chains left out now join their nearest process (Immich 134 features to 67); its scenarios, dropped for naming flows it was not given, are chosen by rule from depth on.
7. **Depth** (§16.5), measured. **Built and measured 26 Nov, kept** — see §16.5: stories up, three times the scenarios, features level. gpt-oss measured once at the end of the round.
8. **The documents carry the explanation** (§16.9), and the drafts beside the person's chapters. **Built and measured 26 Nov, kept** — see §16.9: drafts about 3 of 5 usable, 3–4 accurate.
9. **The small levers** (§16.7), alongside, each measured. **Built 26 Nov with step 8**, measured together on Haiku: level; the local model's temperature waits for its measurement at the end of the round.

**Built 25 Nov — forks and failures read from the code.** A flow now carries how it forks. Each step
carries the conditions it is made under, as written. These come from the ifs, elses, switch cases, catches
and named functions around it; an else is negated (`a <= 1`), and nested conditions are joined with `&&`.
Each method the flow follows adds the places where it stops early: a throw, or a return under a branch,
each cited at its line. A stop **fails** only where the code shows it:

- a throw or a panic;
- an error the function makes;
- an HTTP status of 400 or more, given or carried in a value made in place;
- an error made in place for a call.

An error only handed on is no fork of its own: under `err != nil`, returning it, or giving it to every
call. A helper that leads nowhere is no step, but its failures stay as the caller's. The gaps above:

- **The cut.** A Go flow goes on past forty steps and keeps up to twenty more that lead somewhere: a table
  changed, a job queued, a request out. `POST /publish` now ends in "queues `build`".
- **River's schedules.** `NewPeriodicJob` is read as a schedule, in the call or through a helper like the
  platform's `every(…)`: retention every 24 hours, catch-up and recheck every hour.
- **A web app's own calls.** These are callers of the route they reach: a client's function in a file
  that isn't a page, and a request sent to a path. The method is the one a helper sends unasked
  (`options.method || 'POST'`). On Immich, uploading is now "a person, in `web` — `uploadRequest`", and
  152 of its 304 routes have callers, against 49 reached from pages before.

The runtime view draws a condition as an `opt` box and a stop as a note (✕ where it fails), and lists both
under each flow it tells. On Immich, upload reads as the process:

- refused when access fails or the quota is exceeded;
- ending as a duplicate when the checksum is already there, read from
  `catch (error) && isAssetChecksumConstraint(error)`;
- removing the file when anything else fails.

Across the three subjects: Immich 496 failures and 342 early ends over 408 flows; the platform 189 and
228 over 59; archdoc 143 and 142 over 49. Two runs are byte-identical.

Not yet:

- Python, Java and C# (a straight flow);
- a TypeScript flow's steps past its cut (its handler's own exits and hand-offs are kept);
- requests where no API document says the app calls the server. The platform's own app is one, so its
  routes still say "a request".

**Records are now format 2.** They carry the conditions and stops as short code excerpts, up to 80
characters. A platform pinned to an older engine refuses a format-2 record as too new. Its pin moves to
this engine before a CI run of it publishes.

Each step is kept only if it beats the one before on the test set. The deep mode (§16.6) and capabilities,
the second level (§16.4), are later rounds.

### 16.11 The feature page's design round

The user, 25 Nov: "it is worth doing a redesign of that page in a design round". A feature's page changes
what it is for — from what a feature is for and where it sits, to how a process works — so it is drawn
before it is built, in the Claude Design project, both places and the phone. The round covers:

- **The Features list**: processes, one level; each with what starts it and what it ends in; the
  supporting entry points apart, at its foot or in Reference.
- **A feature's page**: what starts it; its steps across the parts, with their branches and how it fails;
  the data in and out — tables written and read, files stored; what it sets off in the background; its parts
  on the map; its example scenarios; *partial* where it starts outside what archdoc read; the ◇ marks and the
  citations.
- **A feature and a scenario are not the same story twice** — round 7's finding for a scenario's page. The
  feature shows the process with every branch, still; the scenario plays one path through it.
- **The Scenarios list** says what it is: examples of the features, each naming its feature, never all.

**Drawn 25 Nov** — `design/Features as processes.dc.html` with `design/process-data.js` (the prompt:
`docs/design-features-processes-prompt.md`; the designer's account: `design/App Findings.md`, "Features as
processes"). Checked in every state; the user, "yes to all":

- **What it draws, to build as drawn**:
  - *The Features list*: one row per process — its name and ◇ one line, what starts it (each start with
    its icon: a person, a schedule, another process, outside what archdoc read), what it ends in, its steps
    (how many, how many in the background, how many examples). A partial process carries the hatched chip.
  - *A feature's page*: the band; a notice when partial; four facts — what starts it, what it ends in, how
    it fails, its steps; then the process **standing still on a rail** — the starts as cards, numbered
    steps with ◇ one sentence, the part and a mono line of what it writes, reads, stores and queues; forks
    as diamonds with their exits, a failing exit ending in ✕; the background dashed, jobs side by side in
    lanes; how the background fails; how it ends. Selecting a step opens *Proven from the code* and lights
    its parts. Beside it: its parts on the map, data in and out, what it sets off, examples, one step away.
  - *An example's path*: *Show* lights one example's path on the rail and dims the rest — the highlight,
    with *Play this example*.
  - *Scenarios*: grouped by feature as "Examples of" it; each card the person and the moment, a strip of
    the feature's steps filled where the walk goes, *Play it*, *Its path in the feature*; at the foot how
    many features have no example. Titles are sentences with a person ("Maya backs up a photo from her
    phone"); "What happens when…?" stays the section's question.
  - *A scenario's page*: *One path through* its feature, as a strip, with *Every branch, with this path
    lit*; then the playhead, *Played on the parts*, *As steps*.
  - *Before AI*: the status strip; the chains named by their entry point (`POST /assets, and the 10 jobs it
    sets off`), each with its last step; the rail's calls and conditions in mono, no sentences; examples
    and scenarios come with Enhance with AI.
  - The platform the same but for the bar and the mark; the phone one column; dark from the Enhance with
    AI tokens.
- **The forks and failures are read from the code — a fact, not AI's.** The engine follows calls in order
  and never read an `if`; the design's forks ("Is it already in the library? → ends as a duplicate", "over
  quota") and its state before AI assume it does. archdoc learns to read them: a check around a call, an
  early return or a thrown error, in the handler and in the methods its flows follow, each cited at its
  line and shown without AI — TypeScript and Go first (Immich, archdoc, the platform), the other languages
  after. Where a language is not read for them, the rail is straight and says so. A fork is a fact about
  the code, and how a process fails is its most important part: written by the model, it would be its
  least proven (the engine's rule 4).
- **Fewer facts, never wrong ones.** Other things the page draws archdoc does not read today: the phone
  app as a start (Dart is read for its imports alone), a job's retries, where files are stored, emails
  sent; schedules only where the code declares them. A process missing them shows less, and a start
  archdoc cannot link is *a request*.
- **A scenario makes up the person and the moment, nothing else.** The sample's Maya "has used 31 of her
  100 GB", her photo "found by 'harbour'", "4.2 MB": made-up values read as facts. The model is told to
  keep every value that sounds like data general — "she has room in her quota".
- **Supporting at the foot of Features**, with *Every entry point, in Reference →* — the coverage sentence
  stays beside the list it covers.
- **Before AI, the ones on their own go to the foot.** A chain that answers and calls nothing — a health
  check, the version, metrics, the API's description, two development tools — is set at the foot as *on its
  own*: a fact. Only AI calls them *supporting*, with their names. The two states look alike, and no rule
  makes a judgment.
- **A rail, not lanes by part**: a straight line reads well in lanes, but upload's four jobs side by side
  would bounce between immich-server and machine-learning; the rail keeps the part on each step and lights
  it on the map.
- **Home, Usage and Changes** still name Nav F's old features; they follow when this is built — Home's
  five become five processes, a change lands in a process, a Usage entry belongs to one. Not redrawn now.
- **Left for a later touch of the design**: a process where no fork is known (a language not read for
  them) — the straight rail and its sentence; and one numbering on a scenario's page — today the walk's
  steps (1–10) and the feature's in its strip (1–17) show together.

## 17. The documentation as a PDF

> The user, 24 Nov 2026: "it would be nice to be able to download arc42 documentation as pdf". Three
> choices, each as suggested: the team's chapters go in it; the browser makes the PDF; built straight
> away, without a design round. Built 24 Nov (engine `1491af8`, engine decisions, 24 Nov).

**What it is.** On the Documentation page, *Download ▾ › PDF* — beside the diagrams' Download, in its
look — opens the whole documentation as one sheet over the app, paper-white in both themes:

- **A cover**: the project; the commit the chapters were written from, read from archdoc's stamp in them;
  the date that version was documented; the PDF's own date; the build; and "A snapshot. The code may have
  moved on since commit cbf5d83…" — the product definition's condition for a PDF (§8: stamped with commit
  and date, so nobody reads a stale architecture with confidence).
- **The contents**, each chapter with who wrote it: *Written by archdoc from the code*, *Written by the
  team*, *… · may be out of date*, *Not written yet · its questions*, *… · not in this PDF*, *Missing*.
- **The twelve chapters** in arc42's order, each on its own page, then *What archdoc could not see*.

The print window opens by itself once every diagram has loaded; *Save as PDF* opens it again, *Close* or
Escape leaves. The file is named from the page's title: "immich — architecture documentation (arc42)
cbf5d83". Download also gives the chapter on screen as its Markdown.

**The team's chapters.** On this machine they are read when the PDF is made — the one read of them, of the
seven files archdoc created, never through a link, up to 1 MB, never written — and printed as written; one
written before the architecture last changed says so. A chapter nobody started shows its questions, as the
page does. A published site and the platform carry none of the team's writing (their export never asks for
it — tested), so there each chapter says where it is, with a link on the repository host when the place
knows it.

**On paper.** The diagrams are the committed SVGs, drawn rather than pictured; the Mermaid source and
archdoc's stamp are left out (the cover carries the stamp); a link to another chapter goes to it in the
PDF, one to a file the PDF doesn't carry keeps its words; a team's picture that isn't an SVG beside the
documents is named instead of left broken; tables keep words whole, repeat their heads on each page, and
the notes of where a value was found are set small.

**Why the browser makes it.** A PDF library in the binary would have to draw the SVG diagrams itself, worse
than a browser does, for a file the browser already makes; this way the text can be selected, the diagrams
stay sharp, and the same page works on this machine, on a published site and on the platform.

**Left for later.**

- **A private project's PDF on the platform with the team's chapters**: a record would carry them — CI
  sending the seven files with the record, the platform sealing them with the rest. It changes what a
  customer's CI sends, so it waits for the user. Until then the platform's PDF says where each one is.
- On the platform, the PDF arrives when its engine pin moves past this.
- `archdoc export --pdf` for CI: not built; the browser makes the PDF.
- Not in the PDF: the team's pictures other than SVGs beside the documents, and the pages the chapters link
  to beyond the twelve (`components.generated.md`, `features.generated.md`).

**Checked.** The engine's Go tests (the read: only the seven, no link followed, the file unchanged, gone and
too long refused; no published site carries a team chapter); the app's tests (`pdf.test.ts`); the platform's
web type check; and in Chrome on a copy of Immich's documentation — light, dark, a phone's width, and a
published site: 50 pages, every diagram drawn.

## 18. More providers online — OpenAI and Gemini beside Claude

> Asked by the user, 26 Nov 2026: support other providers' keys beside Anthropic's — OpenAI, Gemini,
> DeepSeek, xAI — narrowed the same day to **Anthropic, OpenAI and Gemini**. Written up; not built.

**Why.** Online today means Claude, on `ANTHROPIC_API_KEY`. Someone with an OpenAI or a Gemini key and no
Anthropic one can only run a local model, which is slower and rougher (§14.4).

**How the key is found today, and stays found.** archdoc reads the key from the environment of the
terminal it was started from — the variable, as the Anthropic SDK reads it — and never from a file. It
reads no `.env` of its own. It reads the documented repository's `.env` only to fill Compose's variables,
and never uses a key it finds there: that is the project's own secret, often for the project's own AI. A
key set after archdoc started needs `archdoc restart` in that terminal. The new providers follow the same
rule.

**What is already there.** The local model's adapter (engine decisions, 24 Nov) already speaks OpenAI's
chat-completions API. It sends the answer's schema as `response_format` `json_schema`, a key as a bearer
token (`ARCHDOC_MODEL_KEY`), and every byte through the Recorder. OpenAI's API and Gemini's
OpenAI-compatible endpoint take the same format. archdoc's answer schemas already meet OpenAI's strict
mode: every field required, `additionalProperties: false`, enums for the fixed words. Everything above the
`Completer` — prompts, retries, citation checks, the validator — stays as it is. Setting `ARCHDOC_MODEL_URL`
to OpenAI's address would mostly work today, but the app would then say what isn't true: "on this
machine", "Free", "the local model … at api.openai.com". Most of this section is about making it say the
truth.

### 18.1 Three providers, one adapter for the two new ones

| | Key | Asked through | The schema | Effort |
|---|---|---|---|---|
| **Anthropic** | `ANTHROPIC_API_KEY` | the SDK, as today | structured outputs | `effort`; fallbacks on refusal |
| **OpenAI** | `OPENAI_API_KEY` | `https://api.openai.com/v1`, chat completions | `json_schema`, `strict` | `reasoning_effort` |
| **Gemini** | `GEMINI_API_KEY` | `https://generativelanguage.googleapis.com/v1beta/openai`, its OpenAI-compatible chat completions | `json_schema` | `reasoning_effort`, which it maps to its thinking level |

- **One adapter, not their SDKs and not a gateway**: the 24 Nov decision (an adapter, not LiteLLM)
  holds. The chat-completions client gets a second kind of address — a provider — beside a local server.
- **Not `GOOGLE_API_KEY`**: it often holds a key for other Google services, and sending it to Gemini
  would spend a key the person never meant for AI.
- **DeepSeek and xAI are left for later** (§18.8). The same adapter would carry them, but DeepSeek's
  support for a strict schema isn't confirmed.

### 18.2 What the adapter does differently for a provider

- **No look at the server.** A local server is asked once whether it is Ollama (`/api/version`); a
  provider is not, since that would send a request outside any run's log.
- **The key from the provider's own variable**, as a bearer token. It is never stored, logged or shown.
  A run's log keeps each request's address and body, never its headers, so a key in a header never
  reaches it. Gemini's own API takes the key in the address; its OpenAI-compatible one takes a bearer
  token, which is one more reason to ask through it.
- **The answer's cap in the field each takes**: `max_completion_tokens` for OpenAI, whose newer models
  refuse `max_tokens`, and Gemini's as its compatibility page says, checked in step 3.
- **Effort sent, as archdoc states it to Claude**: low, medium, high. Gemini is reported to refuse some
  values on some models; step 3 checks each default model with each value archdoc sends.
- **Refusals**: OpenAI's `refusal` is read already. A `content_filter` stop counts as one. There is no
  server-side fallback outside Anthropic, so a refusal is reported, as a local model's is.
- **The schema in the instructions**: written there today because a local server constrains the answer
  without showing the model the schema. For a provider that shows the model the schema itself, it isn't
  repeated. Step 3 checks which do.
- **Errors in the provider's name**: "OpenAI refused the key — check `OPENAI_API_KEY`, then run archdoc
  restart where it is set. This try cost nothing"; rate limits and outages likewise.
- **The cut-prompt check stays a local server's**: a provider refuses a prompt longer than its window
  instead of cutting it.

### 18.3 Where AI runs, and what the app shows it found

The choice gains a provider: online with Claude, OpenAI or Gemini, or on this machine.

```
Where AI runs
 ● Online — Claude       ✓ ANTHROPIC_API_KEY found                 recommended
 ○ Online — OpenAI       ✓ OPENAI_API_KEY found · <model> · not yet measured
 ○ Online — Gemini       ✗ no key → export GEMINI_API_KEY=…, then archdoc restart
 ○ On this machine       ✓ Ollama running · gpt-oss:20b ✓ recommended
```

- **What was found is shown, never a key**: for each provider, whether its variable is set where archdoc
  started, or the line to set it (no Copy, as today); the local servers and their models as today; *Look
  again*.
- **The terminal says it too**: the panel's line becomes "AI: keys for Claude and OpenAI in this
  terminal". The running archdoc records which keys it started with, not one yes or no, so a terminal
  holding a key the running one lacks says which: "This terminal has `OPENAI_API_KEY` and the running
  archdoc doesn't. To use it: archdoc restart".
- **Nothing chosen yet**: online, with the first provider whose key is found, in the order Claude, OpenAI,
  Gemini. Nothing is sent until *Enhance* is pressed, and the box names the provider before then, so a
  key that turns out to be someone else's — a work project's, exported by a shell tool — is seen first.
- **Remembered** in `settings.json` as today: where, and for online the provider and model. Never a key.
- **For CI and scripts**: `ARCHDOC_PROVIDER` (`anthropic`, `openai`, `gemini`) decides, as
  `ARCHDOC_MODEL_URL` decides a local model, and the app says so: "Set in the terminal by
  ARCHDOC_PROVIDER". `ARCHDOC_MODEL_URL` still wins over both.
- **A model for each**: one default and one setting, as Haiku and Sonnet are. They come from each
  provider's smaller models, never its largest, as with Claude. The names are taken from each
  provider's model list when built, since names move, and chosen by step 5's measurement. Read on
  26 Nov, the cheaper of each pair the default until then: OpenAI **gpt-5.4-mini** ($0.75 / $4.50 a million
  tokens in / out) and **gpt-6.1-terra** ($1 / $5); Gemini **gemini-3.5-flash-lite** ($0.30 / $2.50) and
  **gemini-3.8-flash** ($0.75 / $3.75 until 31 Dec, then $1.50 / $7.50). A request for Haiku goes to the
  default and one for Sonnet to the other; a model chosen in the app answers both.
- **Prices**: each listed model's published price, read from the provider's page when built, with the date
  read. A model not listed shows its tokens and "cost unknown", as today: a wrong figure is worse than
  none (NFR-6).

### 18.4 Said, not assumed

- **The provider is recorded**, not guessed from the model's name. Each enhancement's entry
  (`.archdoc/enhanced.json`) and each run in the log gains `provider`. The app's two guesses from a
  `claude-` prefix go: where a model ran, and whether enhancing again replaces another's answers. An
  older entry, online with no provider, is Anthropic.
- **Every sentence that says Anthropic says the provider instead**: the consent line, "Sends … to OpenAI,
  on your key" (`semantic.Destination`) — the card beside it names the variable the key was found in; the ◇ hint, "Written by AI · <model>, online
  with OpenAI"; *What was sent to AI*, "Online, that is what went to OpenAI"; Ask's and the plan check's
  key errors; the box's line under each choice.
- **What each provider does with what it is sent**, one line under its choice. It is checked against
  each provider's API terms when built, as the trust page's line about Anthropic waits to be (decisions,
  18 Nov). Gemini's free tier, for one, has terms that differ from its paid tier on using what is sent.
- **Enhancing again with another provider** says whose answers it replaces, by provider and model, and the
  earlier ones stay in the run log (§14.5).

### 18.5 Measured before it is recommended

As the local models were (§14.4): each provider's default model writes the whole system on the quality
test set (§16.2) — the three repositories Haiku is measured on — and is judged the same way. That is paid,
on the user's OpenAI and Gemini keys, and asked first with its estimate. Until then the box says "not
yet measured" beside it, and Claude stays recommended unless the measurement says otherwise.

### 18.6 On the platform

Unchanged: archdoc pays, and Claude answers. The shared app takes the provider from what the place says.
On the platform that is always Anthropic, so its texts read as today.

### 18.7 What changes

- **The engine** (`internal/semantic`, still the only package that reaches out): the providers' table;
  the adapter's provider mode (§18.2); `Current`, `Choose` and `Look` with a provider and
  `ARCHDOC_PROVIDER`; `Ready` true when the chosen provider's key is set; `New`, `Answering`,
  `Destination` and `Cost` by provider; the provider in `enhanced.json` and the run log; the running
  archdoc's record of its keys; the no-key message in `serve/update.go`; the CLI's panel, restart hint and
  help.
- **The app**: the *Where AI runs* card (§18.3); the consent line, the marks' hints and *What was sent to
  AI* by provider; the `claude-` guesses removed (`whereOf`, *replacing*); Ask's key error.
- **The texts**: the README's keys, `how-it-works.md`, the skill, the CHANGELOG, `docs/how-to-use.md` here.
- **Tests**: against fake servers — each provider's request (its address, the key as a bearer token, the
  cap's field, effort, the schema, no look), its errors in its name, a refusal; the choice, its default and
  `ARCHDOC_PROVIDER`; the provider recorded and read back, an older entry as Anthropic. The app's tests for
  the card. The egress test still holds: only `internal/semantic` reaches out.

### 18.8 Order

1. **The card**, to the sketch in §18.3 — a design round only if the user asks for one. **Built 26 Nov**
   with step 4, from the blocks the box already had; no design round.
2. **The engine**: the providers, the adapter's provider mode, the choice, the records; tested against
   fake servers. **Built 26 Nov** (engine `a714fd5`, engine decisions, "OpenAI and Gemini online"): every
   request through `semantic.New` goes to the provider chosen, so labels, explanations, the whole system,
   Ask and the plan check all follow. Found on the way: Gemini's compatible endpoint leaves its thinking
   out of `completion_tokens` and bills it, so output is counted as the total beyond the prompt; Gemini
   answers a key it doesn't know with 400, not 401; OpenAI's refusal of a key repeats part of it, so that
   message is never shown. A chosen provider whose key goes stays chosen and says it isn't ready, rather
   than another provider sending. Cached input is priced as input, so a figure is at most what was
   billed. The app still shows *Online — Claude* until step 4; it already gets each provider's key
   found or not (`GET /api/ai`) and can choose one (`/api/ai/where`, `provider`).
3. **The real check**: each of archdoc's schemas sent once to OpenAI and to Gemini — labels, an
   explanation, the interpretation's requests, Ask, the plan check — with each effort sent. A few cents,
   asked first. Whatever they refuse is fixed here.
4. **The app and the texts.** **Built 26 Nov** (engine `674bbed`, engine decisions, "Where AI runs, in the
   app"): the card as sketched, each key said found by its variable and never more; OpenAI's and Gemini's
   two models, *not yet measured*; Gemini's free-tier line, from its terms read the same day — no
   sentence about training for Claude or OpenAI until the trust page decides it. Who answered comes from
   the records, never the model's name alone: `gpt-oss:20b`, recommended locally, starts like OpenAI's.
   Claude stays "online"; another provider is "online with OpenAI". The consent line, the marks, the
   running line, a refused key, Ask and the run log name the provider; enhancing again compares the model
   each ask goes to now, so Haiku to Sonnet says it replaces. The README, the CHANGELOG, `how-it-works.md`
   and `docs/how-to-use.md` here. Checked in Chrome on a fixture with only a fake `OPENAI_API_KEY`: OpenAI
   chosen by default, the estimate at its price, Gemini's steps when chosen without a key, OpenAI's
   stronger model remembered; nothing sent. Done before step 3 so the app could be tried with a key
   before anything is paid for.
5. **The measurement** (§18.5) — paid, asked first; the defaults and their notes chosen from it.

**Left for later**: DeepSeek and xAI, once DeepSeek's support for a strict schema is confirmed; Azure
OpenAI, Bedrock and Vertex, a provider's cloud with its own sign-in; a model list fetched from each
provider; OpenAI's Responses API, if chat completions is retired. Never: a key read from a file, or typed
into the app.
