# archdoc-platform

The hosted side of [archdoc](https://github.com/cruzambrociogl/archdoc): the API, the worker that
generates documentation for a repository, and the development environment for all three archdoc
repositories. Private and closed.

It is also **the source for the three**: the product's direction, the plan, cross-repository
decisions and everything confidential. Start with `WORKSPACE.md`.

**Status:** `PROGRESS.md`.

## Setup

Install Docker and VS Code (with the Dev Containers extension). Nothing else.

1. **The three repositories, side by side.** Clone this one, then let it clone the other two beside
   it:

   ```
   scripts/workspace.sh
   ```

2. **Git inside the container — once per machine.** The container uses your SSH agent, which VS Code
   forwards, and your `~/.ssh/config` read-only for its host aliases; your private keys never enter
   it. So the key you push with must be in the agent. On macOS, add to the top of `~/.ssh/config`:

   ```
   IgnoreUnknown UseKeychain
   Host *
     AddKeysToAgent yes
     UseKeychain yes
   ```

   and load the key once into the agent and the keychain:

   ```
   ssh-add --apple-use-keychain ~/.ssh/<your key>
   ```

   `IgnoreUnknown` matters: the container's ssh is Linux's, which does not know `UseKeychain` and
   would otherwise refuse the whole file. Check from inside the container with `ssh-add -l` (your
   key is listed) and `ssh -T git@github.com` (or your alias).

   **After every restart of the Mac**, the agent starts empty, and the container cannot fill it: the
   key file is not inside. Before opening the container, run once in a Mac terminal:

   ```
   ssh -T git@github.com        # or your alias; loads the key from the keychain
   ```

3. **Open this repository in VS Code → "Reopen in Container".** That builds the workspace, starts
   Postgres, SeaweedFS, the egress proxy and the worker, and runs `task setup`.

## Working

**Where.** The container does not hold a copy: it mounts the folder of all three repositories
(`/workspaces/` inside). A file saved in the container window or in a window on the Mac is the same
file, and git sees one repository either way. What differs is where commands run: the pinned tools
and the services — Postgres, storage, the worker — are only inside. So edit anywhere, but run, test
and use `task` in the container's terminal. Closing the container window stops the stack; its data
stays for next time.

**Without opening the container.** From the Mac's own terminal, in this repository:

```
scripts/platform up        start the stack, the API and the web app, and open http://localhost:5173
scripts/platform down      stop it all; the data stays
scripts/platform status    what is running
scripts/platform logs api|web|worker
```

It starts the same containers (never recreating one, so the worker keeps the `ANTHROPIC_API_KEY` it
was created with) and makes the app (:5173), the sites' storage (:8333) and Mailpit (:8025) reachable
on the Mac through one small container, `archdoc-ports` — what VS Code's port forwarding does when the
window is open. With the window open it leaves running things alone; a `task web` started in the
container's terminal listens for the container only, so stop it before `up`.

Inside the container's terminal:

```
task api       the API on :8080, in the terminal — breakpoints work
task health    is the API up, and does it reach Postgres
task test      gofmt, vet, the tests
task psql      a Postgres prompt
task migrate   apply new migrations — task migrate-down undoes the latest
task gen       regenerate internal/queries after changing db/queries

task web       the web app on :5173 — open http://localhost:5173 (with task api beside it)
task run -- https://github.com/owner/name    document a repository from the terminal (the API must be running)
task status -- 15                             a run: status, commit, error, and its site once done
task status                                   the latest run
task seed      queue the gallery's repositories again, skipping any documented or on the way
task engine-app  rebuild the engine's web app, after changing ../archdoc/web
```

**The web app** (`web/`): paste a link at `localhost:5173`, follow the run, and read the result at
the repository's address, `localhost:5173/{owner}/{name}`, with every version it has —
all of it the shared app (`@archdoc/app`, from the engine beside this repository): `web/` is only
the website's Source, `web/src/hosted.ts`, which asks for runs and reads their documentation through
the API (`docs/decisions.md`, 22 Oct). The website's link box will open `/new?repo=<link>`. A change
to `../archdoc/web/app` shows on reload. `task web-check` typechecks and builds it.

**A run, end to end.** `task run` asks the API; the worker resolves the default branch's commit,
clones exactly that commit, runs the engine, uploads the site and stores the model — and deletes the
clone either way. `task status` gives the site's address when it is done: open it in your browser.
Sites are served by the storage, on `localhost:8333` — another origin than the app's. The web app
reads the same files through the API (`/runs/{id}/data/`), served sandboxed, never as a page. A run that finds nothing changed points at the version
before it and keeps nothing of its own. A failed run says why, in plain words; asking again is a new
run.

**The explanation.** With `ANTHROPIC_API_KEY` set in the shell that starts the container (it reaches the
worker through `compose.yaml`), each run is also explained once the engine has read it: Haiku groups
and writes, from the model alone, in the worker — the engine's child never gets the key — at about 1¢
for a large repository, under `EXPLAIN_CAP` (5¢) a run. An architecture already explained is not paid
for again. The API serves it at `/runs/{id}/interpretation`, with the facts each claim cites; a run with
no key, over the cap, or whose explaining failed is documented as before, and says why it has none.

**Signing in.** `localhost:5173/signin`: an email link works out of the box — every email the
platform sends is caught by Mailpit, never delivered; read it at `localhost:8025` and open the link
there. Signed in, you land in your personal space (`/o/{you}`); create an organisation from the
switcher, then projects, people and invites under it. Signing in with GitHub needs an OAuth app of your
own (GitHub → Settings → Developer settings → OAuth Apps, callback
`http://localhost:5173/api/auth/github/callback`): put `GITHUB_CLIENT_ID` and `GITHUB_CLIENT_SECRET` in
`.env` (named in `.env.example`, never committed) and restart `task api`. Without them, GitHub is not
offered. The API refuses to start with one and not the other. `web/test/accounts.browser.mjs` drives
two people through it all in Chrome.

**Private projects, published from CI.** Create a project under an organisation; its Setup tab writes
the workflow for GitHub, GitLab or Bitbucket and waits for the first publish. The publish lands on
`/api/publish`; the worker builds the version from the record, sealed with the organisation's key
into the `private` bucket (`MASTER_KEY` seals every organisation's key — compose.yaml has a
development one), and the documentation opens at `/o/{organisation}/{project}`. To try it without a
CI: run `go run ./cmd/fakeci` (a fake token issuer on :9900), start the API with
`PUBLISH_TEST_ISSUERS=github=http://localhost:9900/github task api`, make a record anywhere
(`archdoc generate . && archdoc export . --record`), mint a token
(`curl 'localhost:9900/mint?provider=github&repo=owner/name&id=1&branch=main&sha=<commit>&aud=http://localhost:5173'`)
and send it with the engine's `ci/publish.sh`. `web/test/private.browser.mjs` does all of it in
Chrome. **A version is read free; the worker asks a model only when someone presses Enhance with AI**
— anyone, on a public repository, within archdoc's day; an Admin or Owner, on a private one, within the
month — and only when it has `ANTHROPIC_API_KEY`. What was answered before, and an explanation of the
same architecture, are applied free on every read. The AI allowance is set by `AI_*` in `.env.example`.

**A publish from a real CI** — not tried yet; the user's call (decisions, 19 Nov: "we are not
publishing yet"). The setup page's workflow is right for the project it was written for, and four
things decide whether a run on GitHub gets through:
- **The project is one repository's.** The token proves which repository sent the record; a project
  set to another is refused. Each repository has its own project, and its own workflow.
- **The branch.** A project takes its repository's default branch, and others only when its Settings
  name them; the workflow's `on: push: branches:` must name the same. Here, work is pushed to
  `develop` and `main` waits for the release.
- **The address.** GitHub's runners cannot reach `localhost`: the platform needs a public address — a
  tunnel to this machine — set as `PUBLISH_URL` and `PUBLISH_AUDIENCE` before the setup page is
  opened, so the workflow it writes names it.
- **What it shows and costs.** A workflow committed to a public repository shows itself and its runs
  to anyone; each new version is explained on the worker's key, about half a cent for a repository
  this size.

**What is kept, and how long.** The API runs a daily sweep (`internal/retention`), on start too: expired
sessions, sign-in links and invites, the audit log past 12 months, a deleted project after its
read-only month with its files, and the 40-day notice of a project that stopped updating — its
emails in Mailpit. `task security` runs the vulnerability scan CI runs; the secret scan runs from the
Mac (`.gitleaks.toml` says how).

**Limits on a run** (`compose.yaml`, the worker's environment): 4096 MB as GitHub reports the
repository — its whole history — checked before cloning; 2048 MB on disk, enforced while cloning;
10 minutes for the whole run. The engine runs as a child process, killed at the limit.

**Limits on asking** (`.env.example`): at most `RUNS_PER_MINUTE` (10) links pasted a minute from one
address, and none while `RUNS_WAITING` (50) runs already wait for a worker. Behind the development
server every request comes from one address, so there the first is a limit for everyone.

`task setup` writes `go.work`, linking this module to the engine beside it; it is not committed. The
API, the tests and the worker build through it: the worker embeds the engine's web app in every
site, and the engine fetched as a module has none. `task setup` builds that app in the container,
with Linux's `node_modules` in a volume over your Mac's, which it never touches.

The worker is already running, rebuilt on every change to this repository — not to the engine's:
after changing `../archdoc`, save any file here, or restart the worker. From your Mac,
`docker compose logs worker` shows its lockdown check — GitHub through the proxy, everything else
refused, and no route around the proxy, neither by name nor by address; if any of the four does not
hold, the worker does not start — and then one line per run and per phase.

### When something goes wrong

| You see | Means | Fix |
|---|---|---|
| `Bad configuration option: usekeychain`, inside | `IgnoreUnknown UseKeychain` is missing or below it | Move it to the top of `~/.ssh/config` |
| `Permission denied (publickey)`, inside | The key is not in the Mac's agent — usually after a restart | On the Mac: `ssh -T git@github.com` (or your alias), then reopen the container |
| `ssh-add -l` inside: "Could not open a connection to your authentication agent" | VS Code did not forward the agent | "Dev Containers: Rebuild Container" |
| `no such identity: /home/dev/.ssh/…` | Your SSH config names a key file, which never enters the container | Harmless: ssh goes on to the agent's keys |
| The worker's log ends in `Process Exit with Code` | Its build failed; the lines above say why | Fix, and save — it rebuilds |
| The worker's log says `waiting for task setup (go.work)` | `task setup` has not finished, or failed | Run `task setup` in the container |
| A run fails with "this archdoc was built without its web app" | The engine's app is not built | `task engine-app`, then restart the worker |
| A run fails with "the worker was stopped partway through" | The worker restarted mid-run — a save, with hot reload | Ask again |
| `task: Task "15" does not exist` | Task reads words after a task's name as more tasks | Put arguments after `--`: `task status -- 15` |
| `localhost:8333` does not open | The container predates the port forward | "Dev Containers: Rebuild Container" |
| `localhost:8025` does not open, or `task api` says `MAIL_SMTP is not set` | The container predates Mailpit | "Dev Containers: Rebuild Container" (`task api` gives the development values meanwhile) |
| `MASTER_KEY is not set`, from the API or the worker | The container predates private projects | `task api` gives the development key meanwhile; recreate the worker (`docker compose up -d worker`), or rebuild the container |
| `bind: address already in use` from `task api` | An earlier API still runs — Go names its binary `…-d/api` | Stop it by its process id, then start again |
| A sign-in link never arrives during checks | Twenty links an hour from one network address — and behind the development server everyone is one | Restart `task api` |
| Signing in seems to work, but the next page is signed out | The browser refused the `__Host-` cookie: it needs `localhost` or HTTPS | Open the app as `http://localhost:5173`, not by an IP address |
| The build fails partway, or Docker stops answering | Usually a full disk | Free space; restart Docker Desktop from its menu |

## What runs

| Container | What | Network |
|---|---|---|
| workspace | Your tools and terminal; the API while you run it | services + internet |
| postgres | Postgres 18 | services only |
| seaweedfs | S3-compatible storage for generated sites | services only |
| mailpit | Catches every email the platform sends; read them on :8025 | services only |
| proxy | The worker's only way out: GitHub, GitLab, Bitbucket and Anthropic's API, nothing else | services + internet |
| worker | Runs — locked down: non-root, read-only, CPU and memory limits, the engine as a child it can kill | services only |

`services` is an internal network: nothing on it reaches the internet. The plan behind all of this is
`docs/platform-plan.md` steps 4–6.

## CI

`.github/workflows/ci.yml`, on every push and pull request: Go and its tests against a Postgres
service, the generated queries, the web app against the engine `go.mod` pins, and the workspace, API
and worker images. Green on `develop` is the bar for a pull request to `main`.

**Making it block.** A ruleset on `main` — *Settings → Rules → Rulesets → New branch ruleset*: target
`main`, require a pull request, require status checks `Go`, `Web app` and the three `Images`, and
block force pushes. On a private repository GitHub offers rulesets only on a paid plan (Pro, Team) or
in an organisation; without one, the checks still run and show on every pull request, but nothing
stops a merge.

Work happens on `develop`; `main` advances only by pull request.
