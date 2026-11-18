# How to use archdoc — every way it works today

archdoc reads a repository's code and configuration and writes down its architecture: the
services, the parts inside them, the routes, the database tables, and how a request flows through
the code. Every fact points to the file and line that proves it. It does not guess, and it does not
need AI. AI is optional and only used when you ask.

There are four ways to use it today, plus one we have not built yet:

| # | Way | For | Status |
|---|---|---|---|
| 1 | **On your machine** | You, exploring a repository | Works |
| 2 | **With a coding agent** (Claude Code, Cursor…) | Your AI assistant, while it writes code | Works |
| 3 | **In GitHub** (the Action) | A team: every pull request, automatically | Works |
| 4 | **The website** (paste a public link) | Anyone, no install, no account | Works on your machine only, not online |
| 5 | **Private repositories on the website** | Teams with private code | Not built: waiting for the team's decision |

---

## Before anything: get archdoc

There is no download yet: releases wait until after the presentation. For now you build it from
the source. You need **Go** and **Node** installed.

1. Get the code:
   ```
   git clone https://github.com/cruzambrociogl/archdoc.git
   cd archdoc
   ```
2. Build the web app, then archdoc itself, and install it as a command:
   ```
   (cd web && npm ci && npm run build)
   go install ./cmd/archdoc
   ```
3. Check it works:
   ```
   archdoc version
   ```

If `archdoc` is "not found", Go's folder is not on your PATH: add `export PATH="$PATH:$HOME/go/bin"`
to your `~/.zshrc` and open a new terminal.

---

## 1. On your machine

### Document a repository

1. Go to any repository on your computer, or any folder inside one:
   ```
   cd ~/code/my-project
   ```
2. Run archdoc:
   ```
   archdoc
   ```
   It reads the repository, which takes seconds, works offline and costs nothing, and opens it in
   your browser. It writes only `.archdoc/`, its record, into the repository, and never touches
   anything else. Like Swagger, but for the whole architecture. The pages:
   - **Overview:** what the system is, in a sentence and a picture.
   - **What changed:** between versions.
   - **What it does:** each feature, from its routes.
   - **Map:** the diagram, which you can zoom into.
   - **Reference:** every list.

   Click any part to see what it touches. `Ctrl-C` in the terminal stops it.

3. Optional, to keep the documentation as Markdown in the repository: open **Documents** and
   click **Write the documents**, or run `archdoc generate .`. It writes `docs/architecture/`. From
   then on, every `archdoc` keeps those files current.

**After you change the code**, run `archdoc` again. If the architecture did not change, nothing new
is recorded; if it did, a new version appears in "What changed".

**One archdoc per machine.** Running `archdoc` in a second project opens that project in the
archdoc already running, so you don't get a second server or a port error. `archdoc restart` stops
it and starts it again in the terminal you are in. Use it after setting `ANTHROPIC_API_KEY`.

### Ask questions from the terminal

| You want to know | Run |
|---|---|
| Are the docs still up to date with the code? | `archdoc status .` |
| What is this part, and where is it proven? | `archdoc show . album` |
| What does this route do, step by step? | `archdoc show . "POST /api/albums"` |
| What did my uncommitted change do to the architecture? | `archdoc diff . HEAD` |
| What changed between two commits? | `archdoc diff . <commit> <commit>` |
| Every version recorded | `archdoc history .` |

### Several repositories together

If you keep related repositories in one folder (say `~/code/shop/` with `api/`, `web/`, `worker/`),
run archdoc in that folder:

```
cd ~/code/shop
archdoc
```

It documents each one. Open the folder from the library to see the **System map**: how the
repositories depend on each other, and how far behind each one is.

### The library: everything you have documented

```
archdoc library
```

Opens a page listing every repository and system you have documented on this machine, with what
changed in each since you last looked. It's also the first link at the top of every project's page.

### Share it as a website

```
archdoc export --site .
```

This builds a read-only copy of the app into `.archdoc/site/`, which you can put on any static
host, such as GitHub Pages. To preview it:
`python3 -m http.server 8080 -d .archdoc/site`, then open http://localhost:8080.

### Optional: AI features (these cost money)

These need an Anthropic API key in your terminal (`export ANTHROPIC_API_KEY=...`). If archdoc is
already running, run `archdoc restart` in that terminal so it picks up the key. Each one says
what it will send and roughly what it costs, and asks before sending. It never sends your code:
only names, paths and counts.

- **Enrich with AI:** in the app's status menu; better names and descriptions for the parts.
- **Ask:** a box in the app where you ask a question in plain words.
- **Did it build what I asked?:** in the app; checks a plan or spec against the code.
- `archdoc label .`: better descriptions for the services (about two cents).
- `archdoc explain .`: a sentence on what each part does.

Answers are remembered, so asking the same thing twice is free.

### Correct something archdoc got wrong

```
archdoc init .
```

This creates `.archdoc/rules.yaml`. Write the correction there (the file explains how). It
survives every regeneration.

---

## 2. With a coding agent

Your coding agent can ask archdoc questions while it works: "what touches the users table?", or
"what does this route call?". It gets cited answers instead of guessing from reading files.
Everything stays on your machine and costs nothing.

### Connect it (Claude Code)

1. Document the repository first: `archdoc generate .` (section 1).
2. Connect archdoc to Claude Code, once per repository:
   ```
   claude mcp add archdoc -- archdoc mcp ~/code/my-project
   ```
3. Check it is there: `claude mcp list` should show `archdoc`.

Other agents that support MCP (Cursor, etc.) use the same command, `archdoc mcp <path>`, in their own
MCP settings.

### What the agent can ask

| Tool | Answers |
|---|---|
| `overview` | What is this system? |
| `show` | One part, route, file or class, with its proof |
| `list` | Every route, table, component, job or outside service |
| `impact` | What does changing this affect? |
| `changes` | What did my change do to the architecture? |
| `status` | Are the docs current? |

Try it: ask Claude Code *"using archdoc, what does changing AlbumService affect?"*

### Add the skill (recommended)

The skill teaches the agent **when** to use archdoc: check what something touches before changing
it, and say what a change did afterwards.

1. Copy the `skills/archdoc` folder from the archdoc repository into one of:
   - `.claude/skills/` inside your project, for that project only;
   - `~/.claude/skills/`, for every project.
2. Restart Claude Code.

The skill works even without the MCP connection: it then uses the `archdoc` command directly.

---

## 3. In GitHub: the Action

On every pull request, archdoc comments what the PR changes in the architecture, for example
"+ cache appeared". It can also fail the PR if someone changed the architecture and did not
update the docs. It never uses AI and needs no key.

### Comment on pull requests, and check the docs

1. In your repository, create the file `.github/workflows/architecture.yml`:
   ```yaml
   name: Architecture
   on: pull_request
   permissions: { contents: read, pull-requests: write }
   jobs:
     archdoc:
       runs-on: ubuntu-latest
       steps:
         - uses: actions/checkout@v4
         - uses: cruzambrociogl/archdoc@develop
           with: { comment: "true", check: "true" }
   ```
2. If you use `check: "true"`, commit the docs once: run `archdoc generate .` and commit
   `.archdoc/` and `docs/architecture/`. Leave `check` out if you only want the comment.
3. Open a pull request. After about a minute:
   - the PR gets **one comment** saying what changed in the architecture, updated on every push;
   - a PR that changes no architecture gets no comment;
   - with `check`, the PR **fails** if the docs are out of date, and says to run `archdoc generate`.

Tried for real in a private test repository: `CruzAmbrocio/archdoc-action-test`.

### Publish the docs on GitHub Pages

1. In the repository's settings → Pages, set **Source** to **GitHub Actions**.
2. Create `.github/workflows/architecture-site.yml`:
   ```yaml
   name: Architecture site
   on: { push: { branches: [main] } }
   permissions: { contents: read, pages: write, id-token: write }
   jobs:
     site:
       runs-on: ubuntu-latest
       environment: { name: github-pages, url: "${{ steps.deploy.outputs.page_url }}" }
       steps:
         - uses: actions/checkout@v4
         - id: archdoc
           uses: cruzambrociogl/archdoc@develop
           with: { site: "true" }
         - uses: actions/upload-pages-artifact@v3
           with: { path: "${{ steps.archdoc.outputs.site }}" }
         - id: deploy
           uses: actions/deploy-pages@v4
   ```
3. Push to `main`. The site appears at the repository's Pages address.

**Good to know:** until there is a release, the Action builds archdoc on every run, so a run takes
one to three minutes. On a private repository, that counts against GitHub's free Actions minutes.

---

## 4. The website (paste a public link)

Anyone pastes a public GitHub link and gets the documentation: no install, no account. Today it runs
**only on your machine**, inside the development environment. Nothing is online.

### Start it (once)

You need **Docker** and **VS Code** with the Dev Containers extension.

1. Open the `archdoc-platform` folder in VS Code and choose **Reopen in Container**. The first
   time takes a few minutes; it starts the database, the storage and the worker.
2. After a Mac restart, run `ssh -T git@github.com` (or your alias) in a Mac terminal **before**
   opening the container, so git works inside it. The platform's README has the details.

### Use it

1. In the container's terminal, start the API and the web app, each in its own terminal:
   ```
   task api
   task web
   ```
2. Open http://localhost:5173.
3. Paste a public GitHub link, for example `https://github.com/immich-app/immich`.
4. Watch it work: it says what it is doing and what it has found so far.
5. Read the result. Every repository gets its own address, such as
   `localhost:5173/immich-app/immich`, with every version that has been read.

### A branch, a tag or one commit

By default the website reads the repository's default branch. When you paste a repository's link,
a **Branch** menu appears next to the button, with the default chosen: leave it to read the
default, or pick another. You can also paste the link GitHub shows for a branch, a tag or a commit:

| To read | Paste |
|---|---|
| A branch | `https://github.com/owner/repo/tree/develop` |
| A tag | `https://github.com/owner/repo/tree/v1.2` |
| One exact commit | `https://github.com/owner/repo/commit/<the full hash>` |

Each one gets an address made the same way (`localhost:5173/owner/repo/tree/develop`) and keeps its
own history, so "What changed" never mixes branches. The top bar shows which one you are reading,
such as **⎇ develop**, **tag v1.2** or **commit e4552d3**. Click it to switch to another one that was
already read.

If a branch has nothing archdoc can read (for example, only a README), the page says so and offers
the repository's other branches, one click each.

Only GitHub is supported for now. GitLab and Bitbucket are possible later.

### What it does by itself

- **The same repository at the same commit is not read twice:** the second person gets it
  instantly.
- **Limits:** at most 10 links a minute, repositories up to about 4 GB, 10 minutes per read. A
  failure says why in plain words.
- **A repository its owner makes private, or deletes, leaves:** checked once a day, hidden at once,
  deleted a day later.

---

## 5. Not built yet: private repositories on the website

The direction so far: archdoc never reads private code on our servers. Your own GitHub Action reads
it (section 3) and **sends only the finished docs** to the website. The website shows them only to
the right people. "We never see your code" would be the promise.

**Open questions for the team, before anything is built:**

1. Is this needed for the presentation, or is it later work?
2. Who may see a private repository's docs?
   - (a) the person who published them, plus people they invite;
   - (b) everyone who can read the repository on GitHub, which needs a small GitHub App.
3. Sign-in with GitHub only, or also email?
4. Is "the CI sends the docs" acceptable, or do people expect a one-click "connect your repository"
   like DeepWiki, where we would hold their code?

The full reasoning is in `docs/decisions.md` (23 Oct). The older "we read your code" plan is parked
in `docs/platform-plan.md` §8.

---

## Quick reference

| I want to… | Do |
|---|---|
| Document a repository and look at it | `archdoc`, in its folder |
| Keep the docs as Markdown in the repository | Documents › Write the documents, or `archdoc generate .` |
| See everything I have documented | `archdoc library` |
| Pick up a new API key | `archdoc restart` |
| Know if the docs are current | `archdoc status .` |
| Know what my change did | `archdoc diff . HEAD` |
| Give my AI agent access | `claude mcp add archdoc -- archdoc mcp <path>` |
| Get PR comments | the workflow in section 3 |
| Publish on GitHub Pages | `site: "true"` in the Action, section 3 |
| Try the website | the dev container → `task api` + `task web` → http://localhost:5173 |
| Read a branch, tag or commit on the website | paste its GitHub link: `…/tree/develop`, `…/commit/<hash>` |
