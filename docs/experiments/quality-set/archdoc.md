Draft — correct it, then change this line to "Checked".

# archdoc (the engine and the local app)

## Features

### Documenting a repository
- **Starts with**: a person running `archdoc .` (or `archdoc <path>`) in a terminal, or *Add a project* in the
  app; in CI, `archdoc generate`
- **Ends with**: the architecture read from the code, offline, and kept as a version in `.archdoc/` —
  `rules.yaml` made the first time — and the app open on the project's Home. `archdoc generate` also writes
  `docs/architecture/`; `archdoc .` writes there only if archdoc wrote there before. A run that changes
  nothing makes no new version
- **Fails when**: there is nothing archdoc can read in the folder — it says so and opens the projects list

### The projects on this machine
- **Starts with**: `archdoc` on its own
- **Ends with**: every project documented here, in one list — what changed since it was last opened, and
  whether the code has new commits since its docs — each one to open, update, show in its folder, or
  remove from the list (its files stay)

### Reading the documentation
- **Starts with**: a person opening a project in the app
- **Ends with**: the project explained: Home, the C4 diagrams and the data, Features, Scenarios and Usage,
  the Reference of every part, route and table — each fact linked to its file and line; what stops if one
  part is down; what archdoc read and what it didn't

### Keeping up with the code
- **Starts with**: new commits — the app and the projects list say the code has moved on — and a person
  clicking *Update*
- **Ends with**: the repository read again, free and offline: a new version if the architecture changed,
  and Changes showing what moved, with a count of versions since the person last looked. `archdoc diff`
  says the same between any two commits
- **Fails when**: an update is already running on the repository, from the terminal or the app

### Enhance with AI
- **Starts with**: a person clicking *Enhance with AI* — after choosing where AI runs: Claude with their own
  key, or a model on their own machine (Ollama, LM Studio) — and agreeing to what it would send and roughly
  what it costs
- **Ends with**: the descriptions, what each part does, and the whole system explained (its features and
  scenarios), each marked ◇ as written by AI; every request listed in *What was sent to AI*; what was
  answered before reused for nothing
- **Fails when**: there is no key and no local model; the run would send more, or cost much more, than was
  agreed (it stops before sending); the model fails; the person stops it (what was written is kept)

### Asking about the code
- **Starts with**: a person typing a question in the search box, then follow-ups
- **Ends with**: an answer from what archdoc read, every sentence citing the facts it rests on and marked as
  AI's; a question nothing matches answered at once, for nothing; a question asked before answered from
  memory
- **Fails when**: there is no key and no local model; the person doesn't agree to the cost

### Did it build what I asked?
- **Starts with**: a person naming the plan files — a spec, a task list, an agent's plan — and asking for a
  check
- **Ends with**: the plan, requirement by requirement: looks built (with the code it matched), looks missing
  (with what was looked for), or couldn't check — and what was built that the plan didn't ask for. Marked as
  AI's reading, never a score; remembered until the plan or the code changes

### Correcting what archdoc got wrong
- **Starts with**: a person writing a rule in `.archdoc/rules.yaml` — rename, reclassify, describe or exclude
  a part, or add a relationship the configuration can't show — then updating
- **Ends with**: the correction applied on every regeneration; Corrections shows each rule, what it matched
  and what it changed
- **Fails when**: a rule matches nothing — shown as a finding, not ignored

### Arranging and downloading the diagrams
- **Starts with**: a person dragging boxes on a diagram, saving a named view, or clicking *Download*
- **Ends with**: the arrangement kept in `.archdoc/layout.yaml` and the named views in `views.yaml`, both kept
  on every regeneration (*Reset* forgets an arrangement); or the diagram as SVG, Mermaid, Structurizr or
  PlantUML

### Checking a pull request in CI
- **Starts with**: the GitHub Action, on a pull request or a push
- **Ends with**: what the change does to the architecture — parts, relationships and ways in added, removed,
  renamed or moved — as one comment on the pull request, kept up to date; and, with the check on, pass or
  fail: whether the committed documentation still matches the code
- **Fails when**: the documentation is behind the code — the job fails and says to run `archdoc generate`

### Publishing the docs as a website
- **Starts with**: `archdoc export --site`, or the GitHub Action with `site` on
- **Ends with**: the app as a read-only site in `.archdoc/site`, for GitHub Pages or any static host. archdoc
  builds it; it never deploys it

### Sharing with the team
- **Starts with**: *Share with your team* on a project in the local app
- **Ends with**: the platform's *Create a project* filled in for that repository. Its setup page gives the CI
  workflow — GitHub, GitLab or Bitbucket — whose two jobs read the code offline (`archdoc generate`,
  `archdoc export --record`) and then send the record. The rest happens on the platform (see
  `archdoc-platform.md`)
- **Fails when**: the repository's remote isn't on GitHub, GitLab or Bitbucket

### Several repositories as one system
- **Starts with**: `archdoc <folder>` on a folder holding several repositories
- **Ends with**: each repository documented, and the system shown as one: the links between them that their
  manifests prove — one package requiring another's — cited at both ends, and how far a pinned
  repository has moved on since the commit the other one uses

### Downloading the documentation as a PDF
- **Starts with**: Documentation › Download › PDF
- **Ends with**: the whole arc42 document in one PDF — archdoc's sections and the team's own chapters, which
  archdoc reads only for this

### A coding agent asking archdoc
- **Starts with**: an agent (Claude Code, Cursor) through `archdoc mcp`, registered once
- **Ends with**: the facts it asked for — what a part is, what a change touches, whether the docs are
  current — each cited; nothing written, nothing sent
- **Fails when**: the repository hasn't been documented yet (`archdoc .` first)

## Scenarios

1. **A new developer meets a repository** — Documenting a repository. Priya runs `archdoc .` in a service
   nobody has explained. A few seconds later, offline, archdoc has found 3 containers, 41 routes and 12
   tables, and the app opens on Home. Priya follows one route from the diagram to the line of code it
   rests on.
2. **A teammate's change lands** — Keeping up with the code. After a pull, the app says the code has moved
   on. *Update* reads it again for free; a new version appears, and Changes shows the route that was added
   and the table it writes.
3. **Enhancing without a key** — Enhance with AI. Sam has no API key and picks gpt-oss running in Ollama.
   The preview says the run is free and nothing leaves the machine. Each part gets a description and the
   whole system is explained, all marked ◇.
4. **The docs fall behind in CI** — Checking a pull request in CI. A pull request adds a route, but nobody
   ran `archdoc generate`. The check fails and says what to run, and the comment on the pull request lists
   the new route.
5. **An agent's work checked against its plan** — Did it build what I asked? A coding agent built a feature
   from a spec. Lee names the spec; archdoc says which requirements look built, with the code for each, and
   one that looks missing.

## Not a feature

- `archdoc version`, `archdoc help`
- `archdoc serve` — for developing archdoc itself
- `archdoc restart` — moves the running app to this terminal, for example after setting a key
- the app's own plumbing: the session token, stopping this machine's archdoc or asking whether it is busy
  (`/api/session`, `/api/machine/stop`, `/api/machine/busy`), and the not-found answers under `/api/`
