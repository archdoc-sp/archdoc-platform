# How to use archdoc — every way it works today

archdoc reads a repository's code and configuration and writes down its architecture: the
services, the parts inside them, the routes, the database tables, and how a request flows through
the code. Every fact points to the file and line that proves it. It does not guess, and it does not
need AI. AI is optional and only used when you ask.

There are five ways to use it today:

| # | Way | For | Status |
|---|---|---|---|
| 1 | **On your machine** | You, exploring your own code | Works |
| 2 | **With a coding agent** (Claude Code, Cursor…) | Your AI assistant, while it writes code | Works |
| 3 | **In GitHub** (the Action) | A team: every pull request, automatically | Works |
| 4 | **The website** (paste a public link) | Anyone, no install, no account | Works in the development environment, not online |
| 5 | **Private repositories on the website**, published by your CI | Teams with private code | Works in the development environment, not online |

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

Three commands: `archdoc .`, `archdoc`, and `archdoc restart`. Everything else is a button in the app.

### Document a project

1. Go to a repository on your computer, or any folder inside one:
   ```
   cd ~/code/my-project
   ```
2. Run:
   ```
   archdoc .
   ```
   It reads the repository — seconds, offline, free — and opens it in your browser. It writes only
   `.archdoc/` into the repository, and never touches anything else. The first time, it creates
   `.archdoc/rules.yaml`, where corrections go, and says once that you can commit `.archdoc/` (to keep
   the documentation with the code) or add it to `.gitignore` (to keep it to yourself).

   You can also name the folder: `archdoc ~/code/my-project`.

3. archdoc keeps running in that terminal and shows a small panel:
   ```
     archdoc is running — http://localhost:7474/at/5ea0793913/
     1 project · AI: no key in this terminal

     o  open in the browser
     q  quit (or Ctrl-C)
   ```
   Closing the terminal stops it too. A page left open then says "archdoc stopped", and comes back by
   itself when you run archdoc again.

The pages, in the menu on the left:
- **Home:** what the system is, in a sentence and a picture.
- **Architecture:** the diagrams, from the whole system down to the parts; click any box to see
  what proves it and what it touches.
- **Data:** what it stores — the databases, their tables and keys.
- **Features** and **Scenarios:** what it does, from its routes; scenarios once it is explained
  with AI.
- **Usage:** how it is used — screens, API, command line.
- **Changes:** every version, and what changed in each.
- **Reference:** every list — entry points, components, dependencies.
- **Coverage:** what archdoc knows, in three tabs on the same diagram — what was read, what the AI
  wrote, and what wasn't: code in a language archdoc doesn't read or outside the applications it
  reads, files read only in part, calls it couldn't follow, what the AI didn't write or wrote and was
  taken out, and what was left out on purpose, like tests.
- **Documentation:** the Markdown documents. **Write the documents** puts them in
  `docs/architecture/`; from then on, every update keeps them current.

**After you change the code**, run `archdoc .` again, or click **Update** in the app's status menu
(top bar). If the architecture did not change, nothing new is recorded; if it did, a new version
appears in Changes.

**Several repositories together.** If related repositories live in one folder (say `~/code/shop/` with
`api/`, `web/`, `worker/`), run `archdoc .` in that folder. It documents each one, and the
**System map** shows how they depend on each other and how far behind each one is.

### Projects: everything you have documented

```
archdoc
```

On its own, `archdoc` opens **Projects**, wherever you run it: every repository and system you have
documented on this machine, with what changed in each since you last looked. It is also the first
link at the top of every project's page. From there:
- **+ Add a project** opens archdoc's own folder picker, starting at your home folder: choose a
  repository, or a folder holding several, and archdoc reads it and opens it. No terminal needed.
- On each card: **Open**, **Update**, **Show in folder** (opens Finder), **Share with your team**
  (section 5), **Start over…** and **Remove from the list** (the list only — the folder's `.archdoc/`
  stays).
- **Start over…** shows a project as on its first day. It says what archdoc wrote there — `.archdoc/`
  with its history and AI explanations, the generated documents and diagrams, the chapters nobody has
  written in — moves it to the Trash, in one folder named after the project, which you can put back,
  then reads the project again and opens it: version 1, no AI. Nothing is deleted. What you wrote
  (chapters written in, corrections in `rules.yaml`, a saved layout) stays unless you tick it, and your
  own files are never touched. No need to stop archdoc first; it waits only while an update is running.

**One archdoc per machine.** Running `archdoc .` in a second terminal opens that project in the
archdoc already running and gives you your prompt back — no second server, no port error.

### Optional: AI (costs money, your own key)

AI is never automatic. It needs an API key — Anthropic's, OpenAI's or Gemini's — in the terminal archdoc
runs in, or a model on this machine. archdoc reads the key from the terminal, never from a file:

1. `export ANTHROPIC_API_KEY=...` (or `OPENAI_API_KEY`, or `GEMINI_API_KEY`)
2. `archdoc restart`, in that same terminal. It moves archdoc there, so it can use the key. (If you run
   `archdoc .` in a terminal with a key while archdoc runs without one, it names the key and tells you to
   do this.)

Then, in the app:
- **Enhance with AI**, the one button for AI, last in the top bar: descriptions for the parts, what
  each part does, and the whole system — what it is, its features, a few key scenarios and a review,
  about a cent for a large repository online. It shows what each would send, where, and what it would
  cost and take, and sends nothing until you press Enhance. **Where AI runs** chooses online — Claude,
  recommended, or OpenAI or Gemini, not yet measured against it, each on your key — or a model on this
  machine (Ollama or LM Studio, free, rougher). It shows which keys it found, never a key itself. Afterwards it says
  which model wrote what, and offers to write about parts added since, or to enhance again.
- **On the platform** a version is read free, and its AI waits for the same button: **Enhance with AI**.
  On a public repository anyone can press it, and archdoc pays, within its day of AI; on a private
  project an Admin or Owner presses it, and it counts against the organisation's month. Afterwards the
  button says what the AI did with each version: enhanced, being written, or not enhanced and why — the
  month's AI used up, or paused for the day. Admins and Owners also see the month's spending, and can
  **Explain now** a version the AI skipped or failed on. While the first publish is built, its Setup page
  shows a moving bar; before one has arrived, it says so and what to do — no bar, since nothing is
  happening that archdoc can see. A project whose CI's
  last publish was refused says so on its page — the cause, with *Check its setup*, for Admins and Owners.
- **Show the AI's work**, a switch in Enhance with AI once a project is enhanced: off, every page reads
  as from the code alone and the button says *AI hidden*; on, the AI's work is back at once. Nothing is
  removed or asked again, so it is free; kept per project in this browser; locally and on the platform.
- **On the platform**, an enhanced version's box says, as locally, the model, when and what it cost,
  what it wrote, and **What was sent to AI**, stage by stage. Admins and Owners of a private project
  can **Enhance again**: everything asked anew, counted against the month. Not for public visitors.
- **Remove the AI's work…**, in Enhance with AI once a project is enhanced: back to the facts alone.
  What the AI wrote — descriptions, what each part does, the whole system, the answers Ask remembers —
  goes, and archdoc reads the project again without it. The facts and every version stay; the next
  version has no AI in it. Free, nothing is sent, and it works without a key. What was sent to AI keeps
  its record of every request and its cost. Enhancing again asks, and pays, anew.
- **Ask:** the search box answers a question in plain words, each sentence cited.
- **Did it build what I asked?:** checks a plan or spec against the code.

It never sends your code: only names, paths and the code's own one-line summaries. Answers are
remembered, so asking the same thing twice is free. A follow-up, typed under the answer, carries the
questions before it. **What was sent to AI** (in the app, and linked from Enhance with AI) lists every
request ever sent to a model, byte for byte, and what it cost.

### Correct something archdoc got wrong

Write the correction in `.archdoc/rules.yaml` (the file explains how). It survives every update.

### Share it as a website

To share with your team on the platform, use **Share with your team** on the project's card
(section 5). Or build a static copy yourself:

```
archdoc export --site .
```

This builds a read-only copy of the app into `.archdoc/site/`, which you can put on any static host,
such as GitHub Pages. To preview it: `python3 -m http.server 8080 -d .archdoc/site`, then open
http://localhost:8080.

---

## 2. With a coding agent

Your coding agent can ask archdoc questions while it works: "what touches the users table?", or
"what does this route call?". It gets cited answers instead of guessing from reading files.
Everything stays on your machine and costs nothing.

### Connect it (Claude Code)

1. Document the repository first: `archdoc .` (section 1).
2. Connect archdoc to Claude Code — **once, for every project**:
   ```
   claude mcp add --scope user archdoc -- archdoc mcp
   ```
   Claude Code starts it in the folder it works in, and archdoc finds the repository around it.
3. Check it is there: `claude mcp list` should show `archdoc`.

Other agents that support MCP (Cursor, etc.) run the same command, `archdoc mcp`, from their own MCP
settings.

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

The skill relies on the MCP connection. Without it, the agent can still run `archdoc status .` and
`archdoc diff . HEAD`, and it asks you to connect archdoc. It never runs `archdoc .` itself: that
keeps running in the terminal, and it is yours to run.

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

Anyone pastes a link to a public repository on GitHub, GitLab or Bitbucket and gets the
documentation: no install, no account. Today it runs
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
3. Paste a link to a public repository, for example `https://github.com/immich-app/immich`,
   `https://gitlab.com/gitlab-org/project-templates/express` or
   `https://bitbucket.org/atlassian/atlassian-event`.
4. Watch it work: it says what it is doing and what it has found so far.
5. Read the result. Every repository gets its own address, with every version that has been read:
   its host's link without `https://` — and, for GitHub, without `github.com` too:
   `localhost:5173/immich-app/immich`, `localhost:5173/gitlab.com/gitlab-org/project-templates/express`,
   `localhost:5173/bitbucket.org/atlassian/atlassian-event`.

### A branch, a tag or one commit

By default the website reads the repository's default branch. When you paste a repository's link,
a **Branch** menu appears next to the button, with the default chosen: leave it to read the
default, or pick another. You can also paste the link the host shows for a branch, a tag or a commit:

| To read | GitHub | GitLab | Bitbucket |
|---|---|---|---|
| A branch or a tag | `…/owner/repo/tree/develop` | `…/group/repo/-/tree/develop` | `…/workspace/repo/src/develop` |
| One exact commit | `…/owner/repo/commit/<hash>` | `…/group/repo/-/commit/<hash>` | `…/workspace/repo/commits/<hash>` |

The commit's hash is the full one, all 40 characters. On GitLab a group may hold subgroups
(`gitlab.com/group/sub/repo`); on Bitbucket a file's link with `?at=<branch>` reads that branch.

Each one gets an address made the same way (`localhost:5173/owner/repo/tree/develop`,
`localhost:5173/gitlab.com/group/repo/-/tree/develop`) and keeps its own history, so Changes never mixes branches. The top bar shows which one you are reading,
such as **⎇ develop**, **tag v1.2** or **commit e4552d3**. Click it to switch to another one that was
already read.

If a branch has nothing archdoc can read (for example, only a README), the page says so and offers
the repository's other branches, one click each.

GitHub, GitLab and Bitbucket are supported, on their own sites — github.com, gitlab.com and
bitbucket.org; a self-managed GitLab or Bitbucket is not. Once a day archdoc asks each host whether
the repository is still public: on GitLab and Bitbucket, whether anyone can still fetch its code.
GitLab doesn't tell visitors a repository's size, so there the limit is checked while cloning.

### What it does by itself

- **The same repository at the same commit is not read twice:** the second person gets it
  instantly.
- **Limits:** at most 10 links a minute, repositories up to about 4 GB, 10 minutes per read. A
  failure says why in plain words.
- **A repository its owner makes private, or deletes, leaves:** checked once a day, hidden at once,
  deleted a day later.

---

## 5. Private repositories on the website, published by your CI

archdoc never reads private code on our servers. Your own CI reads it and **sends only the finished
documentation** to the website, which shows it only to the people you let in. Like the website, it runs
in the development environment for now; nothing is online.

1. **Sign in** at http://localhost:5173/signin (GitHub, GitLab, Bitbucket or an email link; in the
   development environment the emails land in Mailpit, at http://localhost:8025).
2. **Create a project** in your personal space or an organisation, naming its repository — or, from a
   local archdoc, click **Share with your team** on the project's card: it opens this step with the
   repository filled in.
3. **Add the workflow** the project's **Setup** page writes for your provider, and push. Your CI runs
   archdoc on its own checkout and publishes; the first publish binds the project to that repository.
4. **Invite your team** under **People**. Each person reads the documentation at the project's
   address, after signing in.

Every publish is a new version, with Changes between them as on your machine. An organisation's
**Audit log** says who did what; its **Settings** show the month's AI.

---

## Quick reference

| I want to… | Do |
|---|---|
| Document a project and look at it | `archdoc .`, in its folder — or **+ Add a project** in Projects |
| See everything I have documented | `archdoc` |
| Update after changing the code | `archdoc .` again, or **Update** in the app |
| Keep the docs as Markdown in the repository | Documentation › **Write the documents** |
| Use AI | `export ANTHROPIC_API_KEY=…` (or `OPENAI_API_KEY`, `GEMINI_API_KEY`), `archdoc restart` — or a model on this machine — then **Enhance with AI** in the app |
| Correct something | `.archdoc/rules.yaml` |
| Give my AI agent access | `claude mcp add --scope user archdoc -- archdoc mcp`, once |
| Know if the docs are current (CI) | `archdoc status .` |
| Know what my change did | `archdoc diff . HEAD` |
| Get PR comments | the workflow in section 3 |
| Publish on GitHub Pages | `site: "true"` in the Action, section 3 |
| Share a private repository with my team | **Share with your team** on its card, or section 5 |
| Try the website | the dev container → `task api` + `task web` → http://localhost:5173 |
| Read a branch, tag or commit on the website | paste the link its host shows for it: `…/tree/develop`, `…/-/tree/develop`, `…/src/develop` |
| Every command CI runs | `archdoc help ci` |
