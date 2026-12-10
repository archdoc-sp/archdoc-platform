# archdoc — Platform plan: the development environment

> **Moved 2026-10-21** from the engine repository (`archdoc/docs/`), where it was public; from here
> on it is confidential and lives only here. Other documents it names — `product-definition.md`,
> `vision.md`, `platform-surface.md`, `brief.md`, `feature-inventory.md`, `comparison-matrix.md`, and
> `decisions.md` for anything before 2026-10-21 — are the engine's, at `../archdoc/docs/`.
>
> **What this document is:** the plan for the step after the freeze — setting up everything needed
> to develop archdoc as a platform. Not the platform itself: the repositories, the engine's public
> API, the stack, and one request going end to end, so feature work has somewhere to land.
>
> **Why it exists:** `hosted-proposal.md` §8 settled the direction on 2026-10-19 — local and
> hosted, a business as an aim, "verifiable, wherever it runs". This is its first concrete step.
>
> **Status:** planned 2026-10-19, not started. The code is frozen for new features until this plan's
> exit criteria (§5) are met; the work below is allowed under the freeze because it restructures and
> sets up, and adds no capability.

---

## 1. The stack

| Layer | Choice | Why |
|---|---|---|
| Backend | **Go** | Imports the engine directly; one language from engine to API |
| Database | **Postgres** | The platform's own data — users, organisations, repositories, runs, jobs, later billing — is relational and needs joins and transactions |
| Flexible data | **`JSONB` columns** | The engine's output (`model.json`, coverage, history) is a document whose shape belongs to the engine and grows with it. Stored whole, queried into when needed, no migration when a field is added |
| Large files | **Object storage** — S3-compatible; SeaweedFS locally | Generated sites and SVGs are files, not rows |
| Driver, queries | **pgx**, **sqlc** | Plain SQL, type-safe Go generated from it; no ORM |
| Migrations | **goose** | Numbered SQL files. Not knowing the schema yet is answered by making schema changes cheap, not by having no schema |
| Job queue | **River** | Runs inside Postgres — no Redis, no extra service. Postgres + object storage is the whole stack |
| Frontend | **React 19 + TypeScript + Vite** — the same base as today's app | Keeps every screen already built; the mainstream choice |
| Routing | **TanStack Router** | Type-safe URLs, once there are organisations, repositories, runs and settings |
| Server data | **TanStack Query** | Caching, retries and live job status without hand-written fetch code |
| Components | **Radix primitives** (shadcn/ui on top where it helps), styled with archdoc's own design system | Accessible menus, dialogs and forms; the look stays the Claude Design project's |
| Forms | **React Hook Form + Zod** | Sign-up, settings, connecting repositories |
| Diagrams | **React Flow** (`@xyflow/react`) — as today | The standard for this |
| Rendering | **A single-page app served as static files**; Go serves the API | No Node server in production. What search engines must find lives on the website, so the app needs no pre-rendering — search does not decide the stack of the whole app |
| Website | **Astro**, with **Starlight** for the docs — static, on a CDN, at the root domain (§7) | Static HTML and no JavaScript by default; renders the app's React components at build time; takes the design system's tokens from the app package |
| Local dev stack | **A Dev Container** on **Docker Compose** — the workspace, Postgres, SeaweedFS, the worker, an egress proxy (step 4) | Docker and an editor are all anyone installs. The engine's "no services" rule is the engine's; the platform is a service |

**Considered and not chosen.** *MongoDB* — the schema would still exist, but in Go code and
unchecked; accounts, permissions and billing are its weakest fit; and one more service to run.
*Vue* — a rewrite of ~5,700 lines and of the diagram layer, for no gain. *Next.js* — a Node server in
production beside Go, to solve search for a handful of pages.

---

## 2. Repositories

| Repository | Visibility | Licence | Holds |
|---|---|---|---|
| `archdoc` — this one, `github.com/cruzambrociogl/archdoc` | **Public** — licensed and tagged in step 3 | **FSL** — free to read, use, modify and self-host; no competing service; each version becomes Apache 2.0 after two years | The engine, its public API, the CLI, the shared app (local, published and the platform's), the GitHub Action later |
| `archdoc-platform` — `github.com/cruzambrociogl/archdoc-platform` | **Private** | Closed | API server, worker, platform web app, migrations, deployment, **the development environment** (step 4) |
| `archdoc-website` — `github.com/cruzambrociogl/archdoc-website` | **Private** | Closed | The website at the root domain (§7): Astro, the gallery, its own deploy |

- **This repository is the source for the three** — the plan, the direction, cross-repository
  decisions and everything confidential; every repository keeps the same records. The map is
  `WORKSPACE.md`.
- **Private depends on public, never the reverse.** The platform and the website build on the
  public engine — `go get`, the app package, the CLI release and its docs need no credentials,
  locally, in the Dev Container or in CI. Nothing public depends on anything private.
- **Three repositories, side by side.** Cloned as siblings in one folder that holds nothing else —
  `archdoc/`, `archdoc-platform/`, `archdoc-website/` (here, `archdoc-workspace/`). The development environment (step 4) mounts
  that folder, so every repository sees the others at `../`.
- **Local development across them:** a Go workspace (`go.work`) in the platform repository points at
  the sibling engine, so the platform builds against local engine changes without a release per
  change. `go.work` is not committed; CI builds against a tagged engine version.
- **Engine versions:** semantic version tags (`v0.x.y`) on the engine; the platform and the website
  each pin one.
- **The app** (step 2) is published from the engine repository as a package the platform installs,
  with its hosted adapter. The website installs it too, for the design tokens and the diagram
  components the gallery renders.

**What flows between them.** Arrows point one way only, and every one carries a version:

```
            archdoc (public)                          archdoc-platform (private)
  ┌──────────────────────────────┐
  │ Go module @ vX.Y.Z           │──────────────────▶ api, worker   → app.archdoc.dev
  │ @archdoc/app (npm)           │─────────┬────────▶ web           → app.archdoc.dev
  │                              │         │          worker output → generated-sites domain
  │                              │         │
  │                              │         │          archdoc-website (private)
  │                              │         └────────▶ tokens, diagram components
  │ CLI binary (release)         │──────────────────▶ build: runs it on the gallery
  │ docs/user/ @ the same tag    │──────────────────▶ build: renders the docs → archdoc.dev
  └──────────────────────────────┘
```

The website and the platform do not depend on each other: the website's link box and gallery cards
point at the app's URLs, nothing more.

- **One engine version per repository.** The platform's `go.mod` and app package name one engine
  tag; the website's app package, CLI and docs name one tag. CI checks each (step 8).
- **The website never runs ahead of the platform.** A gallery card opens the app; the app must be
  able to show what the card shows. The platform takes a new engine version first, the website
  after.
- **The website, locally:** against its pinned release by default; pointed at the sibling
  `../archdoc` when working on the docs or the gallery's look — as `go.work` does for Go.
- The engine never knows the platform or the website exist: nothing in it names them, their APIs or
  their domains.

---

## 3. Steps

Ordered by dependency. Each says what is done when it is done.

### Step 1 — The engine's public API

Go forbids importing `internal/` from another module, and the pipeline lives in `package main`:
`document()` in `cmd/archdoc/generate.go` is ~370 lines, with more logic in `diff.go`, `status.go`,
`show.go` and `export.go`. Nothing in it can be called from outside.

- A public package — the module root, `import "github.com/cruzambrociogl/archdoc"` — with the
  entry points the CLI and the platform both need: `Generate`, `Diff`, `Status`, `ExportSite`.
- Options and results as plain structs; progress reported through a callback or `io.Writer`, never
  printed by the library.
- The public types the API returns: either type aliases of `internal/archdoc` types or the types
  moved out. Decided in the step; aliases are the smaller change.
- The CLI becomes a client of the API and keeps no pipeline logic.
- **`Diff` takes two models, not only two commits.** Today it checks out two revisions; the
  platform holds stored models and no clone. Comparing commits becomes loading two models and
  comparing those.
- **The history store is optional.** A caller can run `Generate` without `.archdoc/history.db`:
  the worker's clone is thrown away, so a SQLite history written there is wasted work. The
  platform keeps its history in `runs` (step 5).

**Done when:** the CLI calls only the public API; `generate` on Immich and Supabase at the pinned
SHAs is byte-identical to before (AC-7); the network-boundary check passes unchanged; an example
program outside the module generates a repository through the API, with no history store; a diff of
two models given directly equals the diff of the commits they came from.

### Step 2 — The shared app

**One app, not a shared viewer** (`platform-surface.md` §4.1, revision 3). The local app, the platform
and the published site are the same application — one shell, one navigation, one set of pages — and
each place adds or lacks a few features. Two copies would drift; so would a shared set of screens
inside two different shells.

- Move `web/` into an **app** package: the shell and every page, as they are. **The structure only**
  (decided 2026-10-21): the information architecture of `platform-surface.md` §4 — six entries, new
  screens, plain names — is new capability, and is the first feature work once the freeze lifts. The
  router stays the app's own until then; TanStack Router comes with that work.
- The app reads its data and its **capabilities** through an interface: what this place can do —
  generate, write corrections, share, sign in — decides which features appear (§4.5 there). It never
  calls `archdoc serve`'s endpoints directly.
- Three adapters: **local** (`archdoc serve`), **published** (the static JSON of `export --site`) and,
  in the platform repository, **hosted** (the platform API).
- An npm workspace in the engine repository; the app published as a package.
- **The app ships every page** — those only the website signed in has (Connect, Account settings,
  sign-in) and the one only local has (This machine) included — each shown where the place's
  capabilities allow it. The platform's `web/` adds no pages: it starts the app with the hosted
  adapter. Decided after the final design (2026-10-21): hosted features run through every shared
  page — the "you" slot, Share, corrections as pull requests, owner and viewer, the §4.8 states —
  so plugging in private pages would keep two forms closed at the cost of a route-composition
  layer. The app owns its routing (TanStack Router).

**Done when:** the local app runs from the package through the local adapter and works as before;
`export --site` output is unchanged; the app renders a stored model through the published adapter
with no server. **Done 21 Oct** — see `PROGRESS.md`.

### Step 3 — The engine, licensed and tagged

- `LICENSE` with the FSL; the README states what the licence allows.
- **No review before publishing.** The repository has been public since before this plan, so
  everything in it and its history has already been readable. What should not stay public from
  here on — anything naming people or courses — is removed going forward; its history stays.
- First tagged version, `v0.1.0`.

**Done when:** the repository is licensed and tagged, and `go get` of the tag works from a
clean machine.

### Step 4 — The platform repository and the development environment

```
archdoc-platform/
  .devcontainer/
    devcontainer.json   the workspace: joins compose.yaml as one more service
    Dockerfile          the workspace image — pinned Go, Node, sqlc, goose, task, psql, gh
  cmd/api/              HTTP API
  cmd/worker/           runs jobs: clone, generate, export, store
  internal/             platform packages
  db/migrations/        goose
  db/queries/           sqlc
  web/                  the hosted adapter — imports the app
  Dockerfile            api and worker: a development target (hot reload) and production targets
  compose.yaml          Postgres, SeaweedFS, the worker, the egress proxy
  Taskfile.yml
  .env.example
  CLAUDE.md
```

**A Dev Container, not one container.** The workspace is one container — the editor's server, the
tools, the terminal — and the services stay containers of their own beside it, on one Compose
network. Opening the repository in VS Code ("Reopen in Container") starts them all:

```
 VS Code (host) ──attaches──▶ workspace         the container you work in
                              /workspaces/archdoc
                              /workspaces/archdoc-platform
                              /workspaces/archdoc-website
                              you run here: api (with a debugger), web, the website, tests
                                 │
              ─────────────── compose network ───────────────
              │                  │                 │
          postgres           seaweedfs          worker ──▶ egress proxy ──▶ github.com
                                                non-root, read-only, CPU and memory
                                                limits, no direct internet
```

- **Docker and an editor that supports Dev Containers are all anyone installs.** Go, Node and every
  tool come pinned in the workspace image; no versions to match across machines. On Windows, Docker
  runs on WSL2 and the repositories are cloned inside WSL.
- **The workspace mounts the folder holding all three repositories** (§2), so `go.work`'s
  `../archdoc` works inside it as on the host, and the website runs from the same workspace.
- **The API runs in the workspace's terminal**, not a container of its own — breakpoints and the
  debugger work as on the host.
- **The worker runs in its own container, locked down as in production** (step 6): an unprivileged
  user, a read-only filesystem with one scratch volume for clones, CPU and memory limits, and no
  route to the internet except an **egress proxy that allows GitHub** (Smokescreen or similar). The
  lockdown is exercised on every run, not first met in production. It is built from the same
  `Dockerfile` as production, development target, with hot reload over the mounted source.
- **Postgres, SeaweedFS and the proxy are published images** — no Dockerfile of ours.
- **First start runs `task setup`:** migrations, the storage bucket, and the gallery's repositories
  generated as seed data, so the app has something to show at once.
- **Caches in named volumes** — Go modules, the Go build cache, `node_modules` — so rebuilds stay
  fast. File access through Docker is slower on macOS; cloning the repositories into a Docker volume
  instead of the host's disk fixes it, at the cost of not seeing the files in Finder.
- **Tests use the Compose Postgres**, each from a fresh database cloned from a template — isolated
  and quick, and the same way CI runs them.
- **The same `devcontainer.json` works in GitHub Codespaces**, with the engine and the website granted
  as extra repositories — a browser and nothing installed.
- **The task runner is the only interface** — `task setup`, `migrate`, `gen` (sqlc), `test`, `logs`,
  `reset` — so nobody needs Compose's flags.
- **Git inside the workspace** — settled 2026-10-21: the SSH agent, which VS Code forwards, and
  `~/.ssh/config` and `known_hosts` mounted read-only for host aliases; private keys never enter the
  container. Each machine loads its key into the agent once (README, "Setup").
- **The engine has no Dev Container.** It is developed from this workspace, or natively with plain Go
  and Node as today; its CI keeps building on a bare runner, which is what protects "runs with no
  container runtime" (hard rule 7). The website keeps a small one of its own — Node and the archdoc
  CLI, no services — for work on it alone.
- **Configuration per environment, from the start.** Everything that differs between local, staging
  and production — database URL, storage, the sites origin, keys — comes from the environment;
  `.env.example` names every variable; no secret is ever in code or committed. Adding staging or
  production later is then a new set of values, not a refactor.
- **Observability hooks, from the start.** Structured logs (`log/slog`) with a run ID on every line
  of a job; an error-tracking SDK (Sentry) wired in, off when no DSN is set. Cheap now; retrofitting
  a run ID through every log line later is not.

**Done when:** on a machine with only Docker and VS Code, cloning the three repositories and opening
the platform in its Dev Container gives a running API, worker and database with no other step; the
worker cannot reach any host but GitHub; nothing in the repository is a secret. *Seeding moves to
step 6: it needs the pipeline that fills the tables.*

**As built (21 Oct):** the egress proxy is Tinyproxy, deny by default. The worker checks its lockdown
before it starts — GitHub through the proxy; any other host refused; no route around the proxy by
name or by address — and does not start if any check fails. Its `/tmp` allows execution in
development only, where air runs the binary it builds; it builds through `go.work`, against the
engine beside it (step 6 says why).
agent's; after a restart of the host the agent is empty until a git command on the host fills it.

### Step 5 — The data foundation

Only the tables the first slice needs. Accounts, organisations and billing wait for piece D.

- `repositories` — owner, name, URL.
- `runs` — repository, commit, status, timings, the model and coverage as `JSONB`, the model's
  fingerprint, the site's object-storage key.
- River's own tables, through its migrations.

Five rules, set now because each is costly to retrofit:

- **`JSONB` does not keep bytes.** Postgres reorders keys and drops whitespace, so what comes back
  is not the file the engine wrote and AC-7 cannot be checked against it. Two hashes are stored
  beside the `JSONB`, each with one job (amended 21 Oct, `decisions.md`): **`model_sha256`**, of the
  engine's original bytes, proves a stored file is the one written; the **fingerprint** is the
  engine's own (`archdoc.Fingerprint`, F-50) — a hash of the architecture, not the encoding — and
  decides versions. The raw `model.json` also goes to object storage, for the exact file.
- **A run that changes nothing records nothing** — the engine's rule (`decisions.md`, 2026-09-10),
  carried over: a run whose fingerprint is the latest version's records no model or site, only
  which version it is. Versions are compared as the engine's history compares them, so local and
  hosted agree on what a version is.
- **A run and its job are created in one transaction.** Insert the `runs` row and enqueue the River
  job together — never a run with no job, never a job with no run. This is why the queue lives in
  Postgres; it is the pattern for every job from the first one.
- **Public and private, from the first table.** A public repository's result at a commit is a
  cache shared by everyone who pastes it; a private one will belong to an organisation.
  `repositories` carries its visibility now and runs are reached through it, so organisations later
  add a column and a filter, not a re-keying of `runs`.
- **The `JSONB` is the truth; tables derived from it come only when a query needs them.** Impact
  ("who reads this table") and system links (one repository's outside services matched to another's
  declared ones) query inside the model. A GIN index may be enough; if not, projection tables —
  elements, edges, citations — rebuilt from the `JSONB`, never edited directly.

**Done when:** migrations apply up and down cleanly; sqlc generates without diff in CI; a stored
model's `model_sha256` matches the hash of the bytes the engine wrote, and its fingerprint the
engine's.

**As built (21 Oct):** `repositories` and `runs` (`db/migrations/00001`), River's tables generated
by its own CLI into a goose migration (`00002`, River's migration table left out), queries through
sqlc into `internal/queries`. `internal/store` holds the five rules' code: a request writes the run
and its job in one transaction; completing a run hashes the bytes, takes the engine's fingerprint,
and — with the repository locked — records a new version or an unchanged run pointing at the
latest. The runs' states are constraints in the table, not only in code. Tests run each on a fresh
database cloned from a migrated template (`internal/testdb`); each rule was broken on purpose to see
its test fail. `sqlc` without diff is `task gen-check`; CI runs it from step 8. The platform pins
the engine at a commit until `v0.1.0` (step 3).

### Step 6 — One request, end to end

The walking skeleton: proof that every layer connects, not a feature.

1. `POST /runs` with a public GitHub URL.
2. A River job: the worker shallow-clones at the default branch's commit into a throwaway
   directory, calls the engine's `Generate` and `ExportSite`, uploads the site to object storage,
   stores the model, and **deletes the clone, on success or failure**.
3. `GET /runs/{id}` reports status; when done, the app shows the result.
4. A second request for the same `repo@commit` is served from what is stored (AC-7 makes that safe).

**The worker is locked down from the first job.** It clones strangers' repositories, and git itself
is an attack surface:
- shallow clone, no submodules, no LFS (`GIT_LFS_SKIP_SMUDGE=1`), no git hooks or config from the
  repository honoured;
- a maximum repository size, checked before cloning where GitHub reports it and enforced during;
- a time limit per job, and CPU and memory limits on the worker's container;
- runs as an unprivileged user, and reaches only GitHub, through the egress proxy (step 4) — the engine itself needs
  nothing else unless `label`/`explain` are on, which they are not in this phase.

**Done when:** pasting Immich's URL in a local environment shows its documentation, and the clone is
gone afterwards; a repository over the size limit, and one that exceeds the time limit, each fail
with a clear message and leave nothing behind.

**As built (21 Oct):** `POST /runs` and `GET /runs/{id}` in the API; the job in `internal/generate`,
GitHub in `internal/github`, sites in `internal/sites`. Measured on the three seed repositories
— Immich 9 s, Mastodon 6 s, Supabase 39 s; at most 518 MB of memory — and verified: the clone is
gone after every run, failed or not; a run killed at its time limit, during the clone or during the
engine, leaves no clone, no upload and no engine process; a repository over the size limit fails
before cloning, and during it where GitHub reports less; a second request at the same commit records
nothing new. Choices the plan left open (`decisions.md`, 21 Oct):

- **The engine runs as a child process.** It does not stop when cancelled, so the time limit kills
  the child's process group.
- **Two size limits.** GitHub reports the whole history — Supabase 2442 MB, against 1466 MB cloned
  — so the reported size (4096 MB) and the clone on disk (2048 MB) are limited apart.
- **"Served from what is stored" needs a versioned engine.** A worker built against a local checkout
  of the engine reports "devel" and always generates: the checkout may have changed. A second run at
  the same commit is then recorded as unchanged, pointing at the version, so nothing is stored twice.
- **The worker builds through `go.work`.** `BuildSite` needs the engine's web app, which the engine
  fetched as a module does not carry; `task setup` builds it in the container, with Linux's
  `node_modules` in a volume over the host's. How production gets it is §6, question 7.
- **Sites are served by the storage itself** (SeaweedFS on `localhost:8333` locally): another origin
  than the app's, as step 7 requires, with no server of ours in between.
- **A failed run is not retried.** It says why; asking again is a new run. A run whose worker died
  is given back by River after the time limit and two minutes, and recorded as stopped.
- **Seeding** (step 4's "first start") queues Immich, Supabase and Mastodon — the plan's test data
  until the gallery's list is settled — skipping any with a result or a run on the way.

### Step 7 — The platform web app

- Vite + React + TypeScript, TanStack Router and Query, Radix, the design system's tokens.
- Three screens only: **Start** — paste a link, the page the website's link box will open
  (`/new?repo=…`); a run in progress; the result, in the shared app. The website itself is not part
  of this phase (§7).
- **Generated sites are served from a separate origin** — a different registrable domain in
  production (as GitHub serves raw files from `githubusercontent.com`), a different host and port
  locally. A site carries text from a stranger's repository; on the app's own origin a malicious
  repository could reach users' sessions. The app embeds or links the site; it never serves it.
  **Amended 22 Oct** (`decisions.md`): the app renders a run's documentation itself, through a
  hosted adapter, and makes it safe instead — sanitised Markdown, a Content-Security-Policy, the
  data served sandboxed. The sites origin keeps the whole site; the app no longer embeds it.
- **Readable before complete** (`hosted-proposal.md` §8): every screen answers one question in plain
  words first, with the evidence one step behind. This is set from the first screen, not retrofitted.

**Done when:** the step 6 flow works through the browser, not only through the API.

**As built (21 Oct):** `web/` — Vite, React, TypeScript, TanStack Router and Query — on the shared
app's tokens, fonts and base styles (`@archdoc/app/styles/*`, linked from the engine beside it).
Where the screens live was decided against step 2's "the platform adds no pages" (`decisions.md`,
21 Oct): here for now, into the shared app with its redesign after the freeze.

- **Start** (`/`, `/new?repo=…`) answers at once: not a GitHub link; not found or private — the API
  asks GitHub before recording anything; otherwise → the run.
- **The run** (`/runs/{id}`) says what it is doing — waiting, finding the commit, fetching the code,
  reading it, publishing — and, when finished, the result or which designed failure: not found, too
  big, timed out (and what it was doing), interrupted, failed. Runs carry a phase and a failure
  *kind*, so no screen parses a message.
- **The result** embeds the site from its own origin, sandboxed without top navigation, with a link
  to open it in its own tab. An unchanged run says whose commit the documentation is from.
  *Since 22 Oct the result is the shared app itself (`web/src/hosted.ts`), every page, reading
  `/runs/{id}/data/`; verified on Immich, dev and built, with nothing blocked by the policy. What
  the frame's header said — an unchanged run, the commit, the repository — waits for the app's
  notice strip (`platform-surface.md` §4.8).*

*Since 22 Oct, Start and the run are the shared app's pages as well (platform-surface §15): the
website's Source has `runs` — request, follow, open — and `web/` is only that adapter. Generating
names the commit as soon as it is resolved (`SetCommit`). Verified in headless Chromium, dev and
built: Start and its refusals, a read of Immich phase by phase to its documentation, back to Start,
too big (linux), no such run, phone width; nothing blocked, no page errors.*
- Verified in headless Chromium: every state above, and Mastodon end to end, its site rendering in
  the frame; no page errors. Radix is not used yet: nothing here needs it.

Not yet, from `platform-surface.md` §5.1–5.2: "already generated at this commit → straight to the
result" (a reused run is near-instant, but still a run); the live narrative of what the engine has
found (the engine reports no progress, 6.17); "stack not read yet"; sign-in for private
repositories. How production serves the app is step 9's.

### Step 8 — Continuous integration

- **Engine:** as today — gofmt, vet, build, race tests, the network boundary — plus the API example
  and the app build.
- **Platform:** gofmt, vet, tests against a Postgres service, migrations up and down, sqlc diff,
  web typecheck and build, the workspace image and the production images build; **one engine
  version** — `go.mod` and the app package name the same engine tag (§2).
- **Website:** build, links checked; **one engine version** — the app package, the CLI and the docs
  name the same engine tag (§2).

**Done when:** all three are green on `develop` and block a broken pull request.

**As built (21 Oct):** a workflow per repository, on every push and pull request to `develop` and
`main`. The engine's gains its web app's build. The platform's: Go against a Postgres service and the
engine fetched as a module; the generated queries; the web app, built against the engine checked out
at the commit `go.mod` pins, with its link to the app checked — one engine version; and the three
images. The website's checks its records' links and the engine files they name: it has no site to
build yet. §6 question 7 is answered for now (`decisions.md`): the production image builds the
engine's app from its source at the pinned commit, and the worker reports that version, so stored
results are reused — verified locally with both production images. **Blocking** a broken pull
request needs a ruleset on `main` in each repository; on private repositories GitHub offers that only
on a paid plan or in an organisation (README, "CI").

### Step 9 — Project context

- Every repository keeps the same records — `CLAUDE.md`, `PROGRESS.md`, `CHANGELOG.md`,
  `docs/decisions.md`, `docs/testing.md`, `.claude/NOTES.md`, `/checkpoint` (`WORKSPACE.md` §3).
  In place since 2026-10-21. The platform's and the website's are small from the start — neither
  inherits the engine's 4,750 lines of documents.
- The engine's `CLAUDE.md` and `PROGRESS.md` describe the engine as one part of a larger product.
- `product-definition.md` §7 and `vision.md` §2.2 amended, as the 2026-10-19 decision requires.

**Done when:** a new session in any of the three repositories orients itself from its own context
file alone.

**As built (21 Oct):** the records were in place in all three; what changed is what they say. The
engine's `CLAUDE.md` and `PROGRESS.md` now open on the engine as the part of archdoc that runs
everywhere, with the freeze's real exit — §5, not "the environment exists". `product-definition.md`
§7 and `vision.md` §2.2 are amended in place, dated, the original wording kept beside the new:
the zero-service rule binds the engine and the local tool, the hosted place is built on the engine
apart, and the positioning is "verifiable, wherever it runs". The platform's context says where
work runs — the Dev Container — and how to reach it. The report's wording (`../archdoc/docs/brief.md`)
still has the old positioning: the report is its own workstream, and its wording the team's call.

---

## 4. Out of scope for this phase

Accounts and sign-in, organisations, private repositories, the GitHub App, billing, AI on the hosted
path, deployment to a public host, and every S- feature of `hosted-proposal.md` §7. Each needs this
environment first; none of it is needed to have it.

---

## 5. Exit criteria — when the freeze lifts

1. The CLI runs on the engine's public API, with output byte-identical to before.
2. The local app, the published site and the platform are one shared app, each through its adapter.
3. The engine repository is public, FSL-licensed and tagged.
4. On a machine with only Docker and VS Code, the platform's Dev Container runs the whole stack with
   no other step.
5. Pasting a public repository's URL in the local platform shows its documentation, end to end —
   generated by a locked-down worker, served from a separate origin.
6. CI is green and enforcing in all three repositories.
7. Each repository has its own context, and the definition and vision are amended.

---

## 6. Open questions

1. ~~Public types~~ — aliases of the core types, with `internal/archdoc` renamed `internal/core` (step 1, done 21 Oct).
2. **The app package** — published to npm, to GitHub Packages, or consumed from git? Until it is
   decided the platform links it from the sibling checkout, as `go.work` does for Go (step 7).
3. ~~What stays out of the public repository~~ — moot: it is already public (step 3). What to remove
   going forward is decided in step 3.
4. **The product's name and domain** — does the platform stay "archdoc"? Three origins need it: the
   website, the app, and the generated sites on a domain of their own (§7).
5. **Hosting** — Fly.io, Render, Railway, a cloud provider. Not needed until deployment, which is
   outside this phase; worth knowing early because it shapes object storage and Postgres choices.
6. **Authentication** — recommended: sign-in through the GitHub App, WorkOS when companies ask for
   SSO (§7). Outside this phase; confirmed when piece D starts.
7. **The engine's web app, in production** (added 21 Oct; answered for now in step 8) — the worker
   embeds it in every site, and the engine fetched as a module has only a placeholder. A release that carries the built app, or
   the platform's image building it from the tagged engine's source. Locally `go.work` and `task
   setup` answer it (step 6); the production image needs an answer by step 8, which builds it.

---

## 7. Beyond this phase — what the platform needs

> Added 2026-10-19. Not part of the development environment; each is taken up when the piece that
> needs it is built, and gets its own decision then. Listed now so nothing is discovered late.

### Authentication and permissions

**Recommended: sign-in through the GitHub App, sessions in Postgres.** Every user connects GitHub
anyway — private repositories (D) need a GitHub App — and the App can also sign users in. One flow
then answers both questions:

- **who is this** — the GitHub identity;
- **what may they see** — GitHub already knows which repositories each user can read, so archdoc's
  permissions **mirror GitHub's**: read the repository, read its documentation. No permission
  system of our own.

**WorkOS** when companies ask for single sign-on — it exists for exactly that. **Clerk** if sign-up
without GitHub is ever wanted.

*Considered: Firebase Authentication* — a second identity system beside the GitHub App that is
needed regardless; users stored in Google's database rather than ours; enterprise SSO only on the
paid Identity Platform upgrade.

### The website

Added 2026-10-20. A static site at the root domain: what archdoc is, how it works, the gallery, the
docs. It replaces the app's Landing (`platform-surface.md` §5.1) — the app no longer has a public
front page of its own.

**Three origins** (`archdoc.dev` is a placeholder — open question 4):

| Origin | Serves | Built with |
|---|---|---|
| `archdoc.dev` | **The website** — pitch, how it works, gallery, trust, docs, pricing, legal | Astro, static, on a CDN |
| `app.archdoc.dev` | **The app** and its API | Go and the shared app |
| A domain of its own, e.g. `archdoc-sites.dev` | **Generated sites** from strangers' repositories | Object storage behind a CDN (step 7) |

**What it settles:**
- **The app stays a single-page app with no exceptions.** Search engines find the website; nothing
  in the app is pre-rendered.
- **The link box is a plain form** to `app.archdoc.dev/new?repo=…` — the app's Start page (step 7),
  which handles every state: not a GitHub link, private (→ sign in), already generated (→ Overview).
  A signed-out visitor at the app's root is sent to the website.
- **The gallery needs no platform.** The engine is deterministic and has a CLI: the website's build
  runs `archdoc generate` on the gallery's repositories at pinned commits and renders the cards and
  pages from the output. The website can go live before the platform does, as the front door of
  the local tool.

**Pages:**
- **Home** — one sentence, the link box, the gallery, and the three ways to use it: local, the
  GitHub Action, hosted.
- **How it works** — the pipeline in plain words; what proven, interpreted and unresolved mean.
- **Gallery** — a page per repository: the plain summary, the diagram, "open in archdoc".
- **Trust** — what leaves your machine, what the platform keeps, the never-keep-your-code promise
  (`hosted-proposal.md` question 6). For this product a selling page, not a legal one.
- **Pricing** — once decided (`hosted-proposal.md` question 8).
- **Docs** — install, the CLI, `rules.yaml`, the Action, self-hosting.
- **Changelog**; **Terms** and **Privacy** (below, "Legal"); a link to the status page.

**Where it lives:** its own private repository, `archdoc-website` (§2) — it depends on the engine
and on nothing of the platform's, and deploys on its own. **The docs'
text lives in the engine repository** (`docs/user/`), versioned with the code it describes; the
website's build pulls it in from the engine version it pins. Written in the website instead, it
would drift from the engine with every release.

**Readable before complete** (`hosted-proposal.md` §8) holds here too, and this is the one place
allowed to sell — calmly; the gallery does the selling. Designed in Claude Design, in a round of its
own, with the same design system as the app.

### What the final design asks of the backend

Added 2026-10-21, from the last design rounds (`platform-surface.md` §4.8, §13 "After round 5").
Each is taken up where it lands; listed so the data and the API are shaped for them from the start.

| The design shows | The backend needs | Lands in |
|---|---|---|
| Progress cards, "Updating…", a newer push arriving while you look, Ask writing word by word | **A live channel to the browser** — server-sent events from the API: run progress, new versions, streamed answers | Step 6 for run progress; the rest with the features |
| Docs from a commit rewritten off the branch, kept and marked "no longer on main" | `runs` keeps every commit it documented, and knows whether it is still on the tracked branch — never deleted for leaving it | Step 5 schema; D |
| "Pushes stopped arriving", against the repository's own rhythm | The pushes received per repository, and a periodic job comparing the gap since the last with the usual gap | D — a River periodic job |
| A deleted repository read-only for 30 days, then deleted | A deletion date on the repository; a job that deletes it, objects included, when it passes | D — with "delete really deletes" (Legal, below) |
| AI failures cost nothing; the website retries when the provider is down | Failures classified: a refused key or no credit is final and charges nothing; a provider outage is retried with backoff | D, with AI on the hosted path |
| Sign-in asks only for name and email; repository access separately | GitHub sign-in with no repository scopes; repository access only through the GitHub App | D — Authentication, above |

### For C — hosted, public repositories

| Need | What | Notes |
|---|---|---|
| Hosting | dev, staging, production environments; domain; TLS | Shapes the Postgres and object-storage choices — open question 5 |
| A CDN for generated sites | In front of the sites origin | Sites are static and keyed by commit: ideal to cache forever |
| Rate limiting and abuse protection | Per IP on "paste a link"; a cap on queued jobs; a blocklist | From the first public day |
| Uptime alerts | On the API, the worker queue's depth, the sites origin | |
| Backups | Postgres, with a tested restore | An untested backup is not one |
| Storage lifecycle | Expire sites of old commits nobody has opened | Determinism means any can be regenerated |
| Legal | Terms of Service, Privacy Policy | GitHub requires a privacy policy before listing a GitHub App |

### For D — hosted, private repositories

| Need | What | Notes |
|---|---|---|
| The GitHub App | Webhooks on push and pull request, installation tokens, PR comments | Also the sign-in, above |
| Payments | **Stripe** — subscriptions, metering if AI usage is charged | Pricing is still open (`hosted-proposal.md` question 8) |
| Transactional email | **Resend** or **Postmark** — invitations, drift alerts, receipts | |
| AI cost controls | Quotas per organisation, prompt caching, a hard spending cap | `explain` costs per component |
| Secrets management | The GitHub App's private key, Stripe and Anthropic keys | The hosting provider's secret store, or Doppler |
| Data deletion | "Delete my organisation" deletes everything, objects included | Companies ask before connecting private code |
| Encryption at rest | Database and objects | Stored structure is sensitive: hostnames, routes, tables |
| A data processing agreement | For companies | Legal, alongside the terms |

### For E — self-hosted

| Need | What |
|---|---|
| Packaging | A container image and a Helm chart; nothing assuming our infrastructure |
| Licence keys | What a customer is entitled to run |
| An update channel | How a self-hosted install learns of and applies a new version |

### Worth having early, not blocking

| Need | What | Why |
|---|---|---|
| Product analytics | **PostHog** or **Plausible** — what people paste, where they give up | The only way to know whether "readable before complete" works |
| Admin view of jobs | River's own UI | Retry, inspect, cancel without a database console |
| Feature flags | To ship a feature to a few users first | |
| Status page | Public, for incidents | |
| Public docs site | How to use archdoc, what it reads | |
| Support channel | Email or a community space | |

---

## 8. Phase B — accounts and private repositories through CI

> **Rewritten 2026-11-18** (decisions, 18 Nov ×2): private repositories are documented in the
> customer's own CI, which sends the platform only the record (§8.5); people sign in through archdoc's own
> sign-in, and see what archdoc's own roles allow. The plan of 22 Oct for reading private code — the
> GitHub App, the sandbox, webhooks — is the contingency of §9.1 and lives in git history: §8 at
> `ad5f2f5`. For the user's review before any code; all in the Dev Container.

### 8.1 What it is, and is not

**In:** sign-in — GitHub, GitLab and Bitbucket for identity only, email links for everyone else —
and sessions; organisations, projects, roles and invites; the publish endpoint, which takes a model
from CI proven by the provider's OIDC token; binding a repository to a project; private storage and
serving; the CI integrations, GitHub first; the audit log; retention and deletion; the security
analysis.

**Out:** reading private code on the platform (§9.1's contingency); billing; SSO, added later beside this sign-in, never instead of it; share links; project tokens
for CI without OIDC; publishing from a laptop; deployment online.

### 8.2 How a private repository gets documented

1. **Someone signs in** and creates a project in an organisation, naming its repository: provider
   and `owner/name` (Bitbucket: §8.6).
2. **The setup screen writes the workflow** for that provider, the project's id filled in. The id is
   an address, not a secret: it grants nothing.
3. **The customer's CI runs the engine** on its own checkout, offline — `archdoc generate`, then
   `archdoc export --record` — and keeps `.archdoc/record.json` as an artifact of the run (§8.6).
4. **A second job sends the record** with an OIDC token the provider issued for it.
5. **The platform checks** the token, the project, the branch and the record (§8.5), and stores a new
   version.
6. **A job builds the site** from the record with the platform's engine (`BuildSiteFromRecord`) —
   the diagrams drawn from the model by the platform's engine — into the private bucket.
7. **Members open it** in the shared app, as a public repository's is opened today, every read
   passing `authorize` (§8.4).

**Binding.** A project names its repository; the first publish whose token's repository matches that
name binds the project to the repository's **numeric id**, and from then on only the id counts — it
survives renames and transfers. Someone naming a repository they do not own gains nothing: only that
repository's CI can obtain its token, and that CI sends to the project *its* workflow names. One
repository is bound to one project at a time.

**Which commits.** The default branch publishes; other branches only when the project says so, each
a line of its own as on the public path (decisions, 23 Oct). Pull requests do not publish — forks get
no token anyway.

### 8.3 Accounts and sessions

**Our own sign-in, no passwords** (decisions, 18 Nov). Two ways in, both ending in the same session:

- **GitHub, GitLab or Bitbucket**, through `golang.org/x/oauth2`, asking for identity alone —
  never a repository scope: roles are archdoc's own, so no provider token is needed after sign-in, and
  none is kept. A `state` bound to a short-lived cookie; PKCE where the provider offers it; the exact
  callback.
- **An email link**, for the people invited who have none of those accounts. A random 256-bit token,
  kept as its SHA-256, single-use, valid fifteen minutes. The link opens a page whose button signs in
  — a POST — so mail scanners that fetch links do not spend it. The answer is the same whether the
  address is known or not, and requests are limited per address and per IP.

**What archdoc keeps of a person:** our own user id; each identity — provider, the provider's
numeric user id, login, and whether the provider says the email is verified; name, email, avatar.
No password, no provider token.

**Linking accounts.** One person, one account:
- **The same provider twice** cannot make a second account: identities are unique on provider and the
  provider's numeric user id, which survives a renamed login or a changed email.
- **An email link** to an address an account already has signs into that account — the link itself
  proves the address. This is how an invited person lands in the right account.
- **A new provider whose email matches an account** is not merged: the page says an account with that
  email exists, to sign in as usual and add the provider in Account settings. A provider's email
  proves less than it seems, and merging on it hands accounts over.
- **A second way in is added only from inside a session** of the account ("Add GitLab").

**Sessions** as designed on 22 Oct: rows in Postgres; a random 256-bit id in `__Host-archdoc` —
`HttpOnly`, `Secure`, `SameSite=Lax` — kept as its SHA-256; 14 days idle, 30 in all; signing out
deletes the row; every change a POST from the app's own Origin. A session says who someone is,
never what they may do: roles are read on each request (§8.4).

**The app** gains the `account` capability: the hosted Source says who is signed in, and signs in
and out. Local and published places have none.

### 8.4 Organisations, projects, roles

**Organisations hold projects.** Signing up makes a personal organisation; a team makes another.

| Role | Where | May |
|---|---|---|
| **Owner** | organisation | everything, deleting the organisation included; at least one, always; ownership can be handed over |
| **Admin** | organisation | create and delete projects; invite and remove people; change roles below Owner; project and organisation settings, deleting the organisation excepted; export |
| **Member** | organisation | read every project of the organisation |
| **Guest** | one project | read that project only — a client, a manager |

**Invites** by email, from Admins and Owners: a single-use token, kept hashed, valid seven days,
revocable, listed while pending. Accepting needs signing in by any way; the account that accepts may
have another email than the one invited — common, a work address invited and a GitHub account used
— and Admins see who accepted.

**One door.** Every read of private data passes `authorize(session, project)`, and every query for
private rows takes its answer. Asked by someone without access, or by no one, every endpoint answers
**404**, the same as a project that does not exist, so a private project's existence does not leak.
Proven by **outsider tests** on every endpoint. Removing someone takes effect on their next request:
membership is read each time, never cached in the session.

**The audit log:** who invited, removed, changed a role, bound a repository, published, deleted —
with who and when. Admins read it.

### 8.5 The publish endpoint

`POST /api/publish` — the token in `Authorization`, the project id, the engine's version, the record
gzipped. Checked in this order, and refused at the first that fails, with a reason the CI log prints:

1. **Size** before anything is read; then a decompressed limit, against gzip bombs. Both set from the
   largest records measured — Immich's is 2.5 MB, 0.23 MB gzipped.
2. **The token:** an issuer on the allowlist (§8.6); the signature against that issuer's published
   keys (`coreos/go-oidc`); the audience; not expired; its id not seen before.
3. **The project:** exists, and is bound to the token's repository id — or unbound and naming that
   repository, which binds it (§8.2).
4. **The branch:** one the project publishes.
5. **The record:** the engine's `ReadRecord` — its format within the window the platform's engine
   reads (`RecordFormat`, `MinRecordFormat`), then decoded strictly: unknown fields refused, only
   documents archdoc writes, the commit and remote in archdoc's own forms, every excerpt bounded,
   the model validated as generate validates it.

Then the version is stored and the build job queued (River). Rate-limited per project; the same
commit sent twice is one version; publishes to one line coalesce, the latest commit winning.

**What the record carries — said exactly.** The model, the coverage report, the documents archdoc
wrote, what rules.yaml did and which of the person's own sections exist (their names, never their
contents), the commit, the remote, the diagrams' arrangement. Not the extraction facts, which carry
far more of the code's own text (Immich: 13 MB of facts against a 2.5 MB record). Of the code, the
model holds no file contents and no function bodies; it does carry
names (services, routes, tables, packages, hosts), paths and line numbers, and **short fragments as
written**: a docstring's first line, an option's value or expression (`{ name: JobName.AssetDelete
}`), a manifest's description, dependency names and versions, literal values
(`../archdoc/internal/core/types.go`). So the promise is *"your code never leaves your CI; we receive
one file that describes your architecture, with short excerpts it cites — download it from any run
and read exactly what we got"*, never *"no code at all"*. Every string in the record's model is
bounded to 300 characters (`MaxExcerpt`, tested); none of Immich's reaches it. Still to write: the
list of fields that carry the repository's own words, for the trust page.

### 8.6 The CI integrations

**The pattern, on every provider: two jobs.**

- **`generate`** checks out the code with read-only permission, runs the engine — offline — and keeps
  the record as an artifact of the run. It holds no credential that can send anything to us.
- **`publish`** checks out nothing, takes the artifact, asks the provider for an OIDC token, sends.
- **`started`** (since 10 Dec), beside `generate`: checks out nothing, sends no file — a token of its
  own and that the run started, so the setup page shows the run from its start. `publish` runs when
  `generate` failed too, to say the run sent no record (decisions, 10 Dec).
- The artifact stays on the run: the customer can download what we received. Blocking the
  `generate` job's network (StepSecurity's `harden-runner`, or the provider's equivalent) is
  documented for those who want it; the engine needs none.

| Provider | What we ship | OIDC | To confirm at its step |
|---|---|---|---|
| **GitHub** | A publish mode in the existing Action (`../archdoc/action.yml`); pinned by commit SHA | `permissions: id-token: write`; audience ours; issuer `token.actions.githubusercontent.com` | — |
| **GitLab** | A CI/CD component, in the CI/CD Catalog | `id_tokens` with our audience; issuer `gitlab.com` only, self-managed out | the claims: `project_id`, `project_path`, `ref`, `sha` |
| **Bitbucket** | A Pipe: a Docker image and `pipe.yml` | `oidc:` with `audiences` naming ours; an issuer **per workspace** | the token carries UUIDs, not names — so binding by the repository's UUID, its workspace from the issuer. *Answered 18 Nov: a step can name its own audience (up to ten), so the audience check holds as on the others* |

**The engine's builds.** The Action builds the engine from source at the pinned commit, as today.
Prebuilt binaries (GoReleaser), checksums and signed provenance wait for release tags, which wait
for after the presentation; the Bitbucket Pipe needs an image of the engine either way.

### 8.6b What AI on private projects may cost archdoc (decisions, 18 Nov)

archdoc pays for the AI on private projects until there is a subscription. A question on Sonnet costs
about 1¢ (at most 40 facts, an answer of a few hundred tokens; asked again, it is remembered and free);
an explanation on Haiku about 1¢ for a large repository's first read, paid only when its architecture
changes. The limits:

| Limit | Value | When reached |
|---|---|---|
| Per organisation, a calendar month | **$3** of AI on its private projects — explanations and questions together | Explanations are skipped ("not explained: Acme Labs' AI for November is used up"); questions say when they come back, as a date; remembered answers are still served |
| Per person, a day | **50 questions**, across their organisations | "You've asked 50 questions today; more tomorrow" |
| Per question | refused when its estimate is above **3¢** | "This question would read too much; ask about one part" |
| The whole platform, a day | **$10** | AI pauses everywhere until the next day; nothing else stops |

**24 Nov: the platform writes all three** — descriptions, what each part does, the whole system — so a
version reads the same locally and here (`docs/local-version.md` §15.4). The figures above are for the
whole system alone. **Measured with all three on Haiku** (`experiments/2026-11-24-haiku-labels-parts/`,
the engine's default since 24 Nov): a large repository's first read about **5¢** — 4.2¢ for Immich's
descriptions and 155 parts, about 1¢ for the whole system — and a later version pays only for the parts
whose facts changed. The limits above stand; they are looked at again once the worker writes all three.

**24 Nov, the quality round** (`docs/local-version.md` §16): a large repository's first read may come to
about 10¢ once the model reads code and the work is split; the limits are looked at again with each step's
measured cost.

Nothing else depends on them: a version is published, stored and read whatever the AI allowance.
Spending is counted from what each request cost (the runs' `ai_cost`, and the same for questions),
never from estimates. Admins and Owners see the month's spending in the organisation's Settings
(drawn: `accounts-design.md` §3). Revisited with billing.

**A version not explained is caught up** (decisions, 18 Nov). It reads without AI, never with an older
version's explanation, since a version is explained only when its architecture changed. When the AI
is back — the new month, or the next day after the pause — the newest version of each line is
explained, the default branch first; older skipped versions are not, being superseded. It counts
against the new month or day; if that runs out too, the version stays without AI. **Every counter is
in UTC**: the month starts on the 1st at 00:00 UTC, the day at 00:00 UTC. Where "tomorrow" could
mislead, the screens give the time in the reader's own zone ("It comes back at 18:00").

### 8.7 Data — what is kept, how long, and how it is protected

| What | Kept | Then |
|---|---|---|
| A project's versions | while the project exists | — |
| A project deleted | read-only for 30 days (the design's deleted repository) | deleted, objects included, by a River periodic job |
| An organisation deleted | — | at once, after its name is typed; everything in it, as for a project |
| An account deleted | — | at once: sessions, identities, memberships; refused while it is an organisation's last Owner |
| Email-link and invite tokens | until used or expired | pruned daily |
| Sessions | until they expire | deleted |
| The audit log | 12 months | deleted |
| Seen token ids | until the token would have expired | pruned |
| Logs | never a token, a record, a request body | — |

**Encryption:** at rest by the host (§7); **private models and sites sealed per organisation** —
a data key per organisation, sealed by the master key (AES-256-GCM, Go's standard library);
deleting the organisation deletes its key, and every copy, backups included, becomes unreadable.
The cost: a private model is not JSONB Postgres can query into; the API opens it to serve it.
Private sites go to a **private bucket**, served only through the API after `authorize`.

**Export:** an Owner or an Admin downloads every version's record and site (decisions, 18 Nov).

**No line references on a private project** (decisions, 18 Nov): its documentation names files, never
lines, since archdoc never has the code to open.

### 8.8 The security analysis

**Worth protecting:** the private models and sites; sessions; the email-link and invite tokens; the
OAuth client secrets; the master key.

**Who might attack:** a visitor with no account; a signed-in person after another organisation's
project; someone who publishes a crafted record; someone with a stolen or replayed token; a person
removed from an organisation; a dependency gone bad.

What went away with cloning: a hostile repository breaking the engine on our servers (22 Oct's #6),
the sandbox, the App's private key, installation tokens, webhooks.

| # | Threat | Control | Built in |
|---|---|---|---|
| 1 | Reading another's private documentation by changing an id or an address | One `authorize`; 404 for no access as for nothing; outsider tests on every endpoint | B3 |
| 2 | Keeping access after being removed | Membership read on every request; sessions carry identity only | B3 |
| 3 | A session stolen or ridden | `HttpOnly` cookie, hashed at rest, expiring; POST and Origin for every change; the app's CSP | B2 |
| 4 | A forged sign-in — login CSRF, a stolen code | `state` bound to a cookie; PKCE where offered; the exact callback | B2 |
| 5 | Email links — spent by a scanner, intercepted, used to learn who has an account | A POST to sign in; single-use, fifteen minutes, hashed; the same answer for any address; rate limits | B2 |
| 6 | An account taken over through linking | Linking only from inside a session; never by email | B2 |
| 7 | An invite forwarded or stolen | Single-use, seven days, revocable; only Admins invite; who accepted is shown | B3 |
| 8 | A forged or replayed publish | Issuer allowlist; signature against the issuer's keys; audience; expiry; each token id once | B4 |
| 9 | Publishing into someone else's project, or the docs of a repository one does not own | Binding to the repository id (§8.2); the project id grants nothing | B4 |
| 10 | **A crafted record** — huge, deeply nested, a path for a document name, a script for a remote, or text meant for a viewer | Size limits before reading; `ReadRecord`'s strict checks; every string shown as text, never markup (but for the four bare tags archdoc writes itself, which can only fold or shrink text — engine decisions, 25 Nov) — the app's rendering, the site builder's escaping, the CSP | B4 |
| 11 | A leaked database, bucket or backup | The host's encryption; private output sealed per organisation; the private bucket | B4 |
| 12 | A token or a model in a log, or in an error shown to a person | Tokens only in headers; nothing from a request body logged | B4 |
| 13 | Too many publishes | Rate limit per project; one line's publishes coalesced | B4 |
| 14 | A dependency gone bad | Versions pinned; `govulncheck` and a secret scan in CI | B9 |

**Not ours to control, and said on the trust page:** a publish is as trustworthy as push access to
the repository — anyone who can change its workflow can publish to its project. The customer's runner
is the customer's.

### 8.9 Development

- **Development OAuth apps** on GitHub, GitLab and Bitbucket, registered by the user on their own
  accounts; secrets in `.env`, named empty in `.env.example`. The API refuses to start
  half-configured.
- **Mailpit** in Compose: every email, invites and sign-in links, caught and readable locally.
- **A fake OIDC issuer in the tests:** a key made in the test, served with `httptest` — forged,
  expired, replayed and wrong-audience tokens all tested without a provider.
- **A tunnel for real CI runs** — a Cloudflare quick tunnel, under a Compose profile, started only to
  test: a run on GitHub must reach the API in the Dev Container and read its answer, which smee
  (one-way) cannot carry. Only test repositories publish to it, private and throwaway, and a
  development audience keeps their tokens useless anywhere else.

### 8.10 Steps

The screens for each step are designed: `accounts-design.md` §3.

| Step | What | Done when |
|---|---|---|
| B1 | The schema — users, identities, sessions, email-link tokens, organisations, memberships, projects, invites, versions of private projects, seen token ids, the audit log — and sealing | migrations up and down, sqlc; a sealed value round-trips and a tampered one fails |
| B2 | Sign-in: GitHub, email links through Mailpit, sessions, linking from Account settings; the `account` capability | signing in both ways on localhost shows the person; a forged callback, a cross-origin POST and a fetched-but-not-posted link all fail |
| B3 | Organisations, projects, roles, invites, `authorize`, the audit log; their screens | outsider tests answer 404 on every endpoint; a removed member's next request fails |
| B4 | The publish endpoint with GitHub's issuer; binding; `ReadRecord`; the private bucket; the build job (`BuildSiteFromRecord`), which also explains the version from the record's model — the worker's Explaining phase, as for a pasted link: reused by architecture, never failing the build | a record from the fake issuer becomes a private version, explained; every refusal in §8.5 tested |
| B4b | The AI allowance (§8.6b): every AI request on a private project counted against its organisation's month, a person's day, the question's estimate and the platform's day, in UTC; reaching one stops only the AI; a skipped version caught up when the AI is back, the newest of each line first; the month's AI in the organisation's Settings | each limit tested against a clock; a used-up month publishes and reads, unexplained, and is explained on the 1st; amounts only for Admins and Owners |
| B5 | The Action's publish mode, two jobs; the setup screen that writes the workflow | a private test repository publishes through the tunnel and is read in the app |
| B6 | GitLab: sign-in, the component, its issuer | a private test project on gitlab.com publishes |
| B7 | Bitbucket: sign-in, the Pipe and its image, its issuer; the binding and audience questions of §8.6 answered | a private test repository on Bitbucket publishes |
| B8 | Retention, deletion, export, stale-docs notices | each job tested against a clock; a deleted organisation leaves nothing readable |
| B9 | The review: §8.8 row by row, each with its test; `govulncheck` and a secret scan in CI; the trust page's text | every row checked off in `decisions.md` |

**Built, 18 Nov:** B1, B2 and B3 (`PROGRESS.md`, "accounts"); B4 and B4b; B5–B7 but for runs on the
providers themselves, which wait for the user's test repositories (`PROGRESS.md`, "private
repositories through CI"); B8 and B9 (`PROGRESS.md`, "running it for real").

### 8.11 For the user to decide

> **Accepted 18 Nov, all eight as recommended** ("you have my yes").

1. **The Action sends the record** (§9.5 Q2) — one file to inspect and check. *Changed the same day
   from "the model alone", when the engine work showed a site also needs the coverage report, the
   documents and two answers that read the repository; the record holds them, with no code.*
2. **Roles:** Owner, Admin, Member in the organisation; Guest on one project.
3. **Linking** only from inside a session, never by email.
4. **A deleted project** read-only for 30 days; an organisation or an account at once.
5. **Branches:** the default publishes; others when the project says so.
6. **Private output sealed per organisation** — private models no longer queryable in Postgres.
7. **Bitbucket:** binding by UUID; its audience accepted as it is, if it cannot be ours.
8. **The promise** says "short excerpts it cites", not "no code" — and the engine bounds them.

---

## 9. What we will build — four ways archdoc is offered (planning, from 1 Nov)

> Started 2026-11-01, after phase 0d stopped (`diagrams-proposal.md` §4.20). The user: "we are just planning
> now, we need to have a clear view of what we will build". Planning only: nothing here is built, and
> §9.5 is the user's to answer. **2 Nov:** the first to build is chosen, hosted public in the Dev
> Container, and broken into a slice of four steps (§9.6). Nothing is built yet.

### 9.1 The four offerings

> **18 Nov (decisions):** three offerings — local, hosted public, hosted private **through CI**
> (GitHub, GitLab, Bitbucket; the model only, proven by OIDC; archdoc's own roles and invites).
> Offering 4, hosted private by cloning, stays only in case CI fails for a major reason and is almost
> certainly dropped. Self-hosting is out.
>
> **23 Nov (planned):** the local version's commands, how it runs and what moves into its app —
> including *Share with your team*, the way from local to the platform — are `docs/local-version.md`.
> Its steps 1–4 — the commands, the app's part of them, Projects with Add a project and Share with
> your team, MCP registered once and the texts — are built the same day; step 5 stays parked.

The user's list, 1 Nov:

1. **Local:** the CLI, the web app and MCP, as now. MCP may change a bit; locally it keeps working.
2. **CI:** the Action generates what is needed, sends it to the platform, and the platform makes the
   documentation.
3. **Hosted, public:** paste a public repository's link.
4. **Hosted, private, fully:** an organisation connects its private repositories, and the platform
   reads them.

| | Local | CI | Hosted public | Hosted private |
|---|---|---|---|---|
| **Who** | One developer, on their machine | A team, from their repository's CI | Anyone, from a link | An organisation's members |
| **Where the code is read** | Their machine | Their CI runner | Our worker: a clone, deleted after | Our worker: a clone of private code, deleted after |
| **What reaches the platform** | Nothing | The facts: the model the engine wrote. Never the code | The clone, for the run | The clone, for the run |
| **Where the documentation is made** | Their machine | The platform, from the facts | The platform | The platform |
| **The interpretation (AI)** | Their machine, their key | The platform, from the facts | The platform | The platform |
| **Who sees it** | Them | Whoever the repository's owner allows | Everyone | The organisation |
| **Today** | Built, without the interpretation | The Action is built (PR comment, docs check, site); sending to the platform is not | Built in development, without AI; nothing online | Parked 23 Oct; nothing built |

**Two of these change recorded decisions:**

- **Hosted private, fully, comes back.** On 23 Oct "connect and we read it" was parked: private
  repositories were to be *published* from the owner's CI, so no stranger's code is held here. The CI
  offering keeps that path; offering 4 adds the other one back. *18 Nov: reversed — offering 4 is a
  contingency only; its plan (the GitHub App, sandboxing) is §8 at `ad5f2f5`, and §8 is now CI.*
- **The CI path makes the documentation on the platform,** not in CI: the Action sends the facts. The
  interpretation therefore runs here, over facts only. That fits round 4: the facts-only read reached
  the pipeline view without code (`diagrams-proposal.md` §4.19).

### 9.2 One engine, one app, one platform pipeline

The four differ in where the code is read and who sees the result. Everything else is built once.

- **The engine** reads the facts and runs the interpretation, in every offering.
  - Locally it runs on a checkout, with the user's key.
  - On the platform it runs on a checkout (offerings 3 and 4) or on an uploaded model (offering 2),
    with our key.
  - So the interpretation is the engine's (`internal/semantic`, public under the FSL, beside explain),
    and it must work from a model alone, not only inside `Generate`.
- **The shared app** shows the result everywhere, through its adapters: local, published and hosted.
  The new views (§9.3) are built there once.
- **The platform has one pipeline for offerings 2, 3 and 4:** a model in, then the interpretation,
  then the documents and the site, then storage. Only the way in differs (an upload or a clone) and the
  access rule (an owner's setting, everyone, or an organisation).

### 9.3 What we will build

**The engine** (`archdoc`, public), needed by all four:

| What | Why | State |
|---|---|---|
| Facts: commands, page calls, the job chain | The interpretation's inputs | Done (`b47360b`, `b1ecca4`) |
| The interpretation as a paid step: seeds by rule; Haiku names and merges; Sonnet writes the thesis, scenarios and review; a dry run and consent; the claims in the model; the four marks | The explanation itself (`diagrams-proposal.md` §4.16–§4.20) | Designed and measured; not built |
| Memory: the previous version's claims taken in, new facts placed among them | Stable concepts between versions; an update under a cent | Designed; not built or measured |
| Entry points that work on a model alone: interpret, write the documents, build the site | Offering 2: the platform has the facts, not the repository. `BuildSite` today reads a repository folder | The site: built 18 Nov, from the record (`BuildSiteFromRecord`). Interpreting from a model: with the AI explanations |
| The new views in the shared app: the thesis, areas, systems and their map, key scenarios, the review, the marks | What the reader sees (`diagrams-proposal.md` §6.2) | Designed; not built |
| MCP answers in concepts and scenarios ("what is *People and faces*, and what does a change to it touch?") | Offering 1: coding agents ask in the reader's terms | Not built |
| The Action sends its model to the platform | Offering 2 | Not built |

**The platform** (`archdoc-platform`, closed):

| What | For | Notes |
|---|---|---|
| The interpretation step in the worker: our key handed to the engine, the egress proxy opened to Anthropic's API only while the step runs, progress ("Explaining…"); a failed model call never fails the run | 2, 3, 4 | `internal/egress` checks the lockdown today and refuses to start otherwise |
| Memory per line: the latest claims kept and handed to the next run | 2, 3, 4 | Without it, every update pays a first read and concepts drift |
| Spending: usage recorded per run (one migration); a hard daily budget; a public repository's interpretation paid once per commit and shared; failures classified (§7) | 2, 3, 4 | Who pays in 2 and 4 is pricing (§9.5) |
| The upload: an authenticated endpoint the Action posts its model to, checked as untrusted input (shape, size), then the shared pipeline | 2 | GitHub Actions' OIDC token can prove which repository is sending |
| Accounts: sign-in, organisations, who may see | 2, 4 | §8.3–§8.4: our own sign-in — GitHub, GitLab, Bitbucket, email links — and archdoc's own roles |
| The GitHub App, private clones in a sandbox | 4 | A contingency (18 Nov); its plan is §8 at `ad5f2f5` |
| Billing | 2, 4 | §7 (Stripe); pricing open |

### 9.4 How the pieces depend on each other

- **The engine's interpretation and its views** come first: every offering needs them, and locally
  they need nothing from the platform.
- **The platform's interpretation step** needs the engine's, and is the first platform piece. It is
  common to 2, 3 and 4, and on its own it already serves offering 3.
- **The upload (offering 2)** needs entry points that work on a model alone, and accounts.
- **Hosted private (offering 4)** needs accounts, the GitHub App and the security analysis: the
  largest piece, and the one holding strangers' code.

### 9.5 Decisions — the user's

1. **Hosted private, fully:** confirm that it comes back, which reverses part of 23 Oct. Also confirm
   that "fully" means the platform reads the private repository (the GitHub App), beside CI publishing
   for those who prefer it. *Answered 18 Nov: no — private is through CI; cloning stays a contingency,
   almost certainly dropped (decisions).*
2. **What the Action sends:** the model alone (the engine then needs model-only entry points), or the
   engine's whole output folder (the platform builds from that, as it does today). *Leaning the
   model:* smaller, one shape to check, and documents always made by the platform's engine version.
   *Answered 18 Nov: the record — the model with what a site needs beside it (§8.5).*
3. **AI on the hosted public path:** every public repository under a daily budget; facts only; or a
   gallery first. *Leaning every repository under a budget:* about 5¢ for a large first read.
4. **Who pays for the AI** on CI and hosted private: in the plan's price, or the customer's key held
   as a secret. This is part of pricing (hosted-proposal question 8). *Answered 18 Nov: archdoc pays.
   Private projects get the interpretation like public ones; a subscription comes later, with billing.*
5. **Code on the hosted path:** *leaning facts only on the platform.* The code variant stays local, by
   consent. *2 Nov: the first slice is facts only (§9.6); whether code is ever sent on the hosted
   path stays open.*
6. **The order of the four.** A proposal, following §9.4: local, then hosted public, then CI, then
   hosted private. *Answered 2 Nov: hosted public first, in the Dev Container (§9.6). The next is
   chosen after its validation.*
7. **What changes in MCP:** concepts and scenarios in its answers. Also, whether a hosted MCP is wanted
   for repositories on the platform.

### 9.6 The first to build: hosted public, in the Dev Container (decided 2 Nov)

**How it was chosen.** The user, 2 Nov: "lets choose one first to focus on, as mentioned before the
platform will have almost the same features online or local so we can work like that, even tho we will
have several ways of usage".

- **Proposed first: local.** Everything it needs is shared by the other three: the interpretation in
  the engine, the new views in the shared app, memory, MCP in concepts. It needs nothing from the
  platform and runs on the user's own key. A wrong explanation is seen only by whoever paid for it. And
  it upgrades something that already works.
- **The user turned it around:** "lets do that the other way around, what if we start with the hosted
  public version, i want to validate first the generation capabilities without getting into complex
  cli, ci, mcps. i would say we work on the private version but im not sure yet how we will work with
  private repos code, so thats why im proposing starting the implementation on the public version".
  Agreed; the user said yes.

**Why it holds:**

- **The path already runs end to end in the Dev Container:** a pasted link, the clone, the engine, the
  site in storage, the shared app through its hosted adapter. The interpretation has one place to go:
  after the engine reads and before the run is stored (`internal/generate`). That code calls the
  engine as a library, so no CLI flag, consent prompt or MCP stands in the way.
- **It is the platform's pipeline,** the one CI and hosted private reuse (§9.2). Local reuses the
  engine's step and the views.
- **Nothing goes online.** The platform stays in the Dev Container, as directed 22 Oct.
- **How private code is handled can wait** for the user to decide, without blocking anything here.

**What it adds that local would not:**

1. **Our key in the worker.** In development it is the user's key, from the container's environment.
   It is never committed, and `.env.example` names it.
2. **The lockdown opened to Anthropic.** The proxy allows GitHub alone (`deploy/proxy/allowed`), and
   the worker refuses to start unless that holds (`internal/egress`). Both change: Anthropic's API is
   allowed, and everything else is still refused.
3. **A cap per run instead of consent.** Nobody is there to agree to a cost. A run whose estimate is
   above the cap is not sent, and what each run cost is recorded. A daily budget waits until the
   platform is online.
4. **A failed model call never fails the run.** The documentation from facts is still made, and the
   run says the explanation is missing and why.

**Three rules for the step, so the other offerings reuse it unchanged:**

1. **It reads the model only, never the clone.** The CI upload (offering 2) hands it a model. Facts
   only is also all that CI and hosted private allow.
2. **Its result is a file beside the model,** stored as the model is. Memory, later, is that file
   handed back to the next run.
3. **It reports what it cost:** by model, and by input and output. The platform's budget and billing
   read that.

**The slice, in four steps:**

| # | Step | Where | What it is | Done when |
|---|---|---|---|---|
| S1 | The interpretation, in the engine | `archdoc`: `internal/semantic` and the public API | Phase 0d's pipeline as round 4 left it (run S), rewritten in Go beside explain, reusing its client, recorder and prices. Seeds by rule; stage 1, Haiku names and merges; stage 2, Sonnet writes the thesis, the key scenarios and the review, from facts only. Every claim is checked against the facts and an unresolved one dropped (bare job names resolved to ids); the four marks; an estimate before anything is sent. A public function takes a model and returns the interpretation and its cost. No CLI flag yet | Tests run on recorded answers, without the network. The same answers give byte-identical output. On Immich's model the answer has round 4's shape *18 Nov: built, and both requests run on Haiku — measured as good as Sonnet's writing at a twentieth of the cost (decisions).* |
| S2 | The Explaining phase, in the worker | `archdoc-platform` | After Generating, before Storing: the step on the model the engine wrote. The key; the proxy and the egress check; the phase in the run's progress ("Explaining…", one migration: the phase is a database enum); the cap; usage recorded per run (one migration); a failure kept apart from the run's. The result stored beside the model. A version whose architecture another run already read reuses that interpretation, unpaid. The engine pin in `go.mod` moves to S1's commit | A pasted public link shows an explained run in the Dev Container. A run with no key, or over the cap, still documents *18 Nov: built (decisions). The proxy allows Anthropic's API always, not only while the step runs; the child runs without the key.* |
| S3 | The new views, in the shared app | `archdoc`: `web/app` | The thesis, areas, systems and their map, the key scenarios, the review and the marks (`diagrams-proposal.md` §6.2). Placed in the app's information architecture (`../archdoc/docs/platform-surface.md` §4) and read through the Source: the hosted adapter first, the local and published adapters later | An explained run reads in the browser through the hosted adapter, every claim linked to its facts, the marks shown |
| S4 | Validation | the Dev Container | A few public repositories: Immich, whose target picture is the answer key, and others unlike it (petclinic's microservices, the small script, …). Each run is paid on the user's key and asked first; a large first read is about 5¢ | The user judges the thesis, systems and scenarios. No claim without its facts. Each run within the cap. The results are written down |

S1 comes first. S2 and S3 can follow in either order once S1's output is fixed. S4 needs all three.

**17 Nov: S3 is built from the design after round 7** (`docs/app-design.md`, `Nav F - Sections`), and
its detail is `docs/app-build-plan.md`. The views that rest on facts alone (S3.1–S3.8 there) do not
wait for S1 and are built first, beside it; the views that explain (S3.9–S3.10) wait for S1's output,
built against a recorded answer before S2.

**Open, to settle while building:**

- **Which process holds the key.** Today one child process reads the clone, runs the engine and builds
  the site. The key can go to that child. Or the parent can run the step on the model alone, so the
  key never enters the process that parses a stranger's code. *Leaning the parent,* since the step reads
  only the model anyway. The site, which the child builds from the folder, then gets the
  interpretation another way: written into the folder before a second build, or read by the app
  through the API. Decided in S2.
- **What a repository can say to the model.** Names, descriptions and comments in the model are the
  repository's own words, and they reach the prompt. A repository could try to steer its own
  explanation. The design already limits this: a claim must cite facts, an uncited one is dropped, the
  app escapes what it shows, and the marks say what is interpreted. The security analysis looks at it
  again.
- ~~**The views' design.**~~ Drawn and settled: `docs/app-design.md` (16 Nov), its open points
  settled 17 Nov; the build order is `docs/app-build-plan.md`.
- **Names:** the public function's, and the result file's. `.archdoc/interpretations.json` is already
  explain's. Chosen in S1. *18 Nov: the function is `archdoc.Interpret`, returning `Interpretation` (features, concepts, areas, scenarios, review, calls and cost); the file is named when something first stores it (S2).*

**After the slice:**

1. Memory between versions, so an update costs under a cent.
2. The daily budget, with a public repository's interpretation paid once and shared.
3. The next offering, chosen then (§9.5 item 6).

§9.5 now stands as follows:

- **Item 6 is answered.**
- **Item 5:** the slice is facts only.
- **Item 3** waits until the platform goes online.
- **Items 1, 2, 4 and 7** wait for their offerings.
