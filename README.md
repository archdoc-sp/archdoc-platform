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

Inside the container's terminal:

```
task api       the API on :8080, in the terminal — breakpoints work
task health    is the API up, and does it reach Postgres
task test      gofmt, vet, the tests
task psql      a Postgres prompt
task migrate   apply new migrations — task migrate-down undoes the latest
task gen       regenerate internal/queries after changing db/queries
```

`task setup` writes `go.work`, linking this module to the engine beside it; it is not committed. The
API and the tests use it; the worker ignores it and builds this module alone, as production does.

The worker is already running, rebuilt on every change. From your Mac, `docker compose logs worker`
shows its lockdown check: GitHub through the proxy, everything else refused, and no route around the
proxy, neither by name nor by address. If any of the four does not hold, the worker does not start.

### When something goes wrong

| You see | Means | Fix |
|---|---|---|
| `Bad configuration option: usekeychain`, inside | `IgnoreUnknown UseKeychain` is missing or below it | Move it to the top of `~/.ssh/config` |
| `Permission denied (publickey)`, inside | The key is not in the Mac's agent — usually after a restart | On the Mac: `ssh -T git@github.com` (or your alias), then reopen the container |
| `ssh-add -l` inside: "Could not open a connection to your authentication agent" | VS Code did not forward the agent | "Dev Containers: Rebuild Container" |
| `no such identity: /home/dev/.ssh/…` | Your SSH config names a key file, which never enters the container | Harmless: ssh goes on to the agent's keys |
| The worker's log ends in `Process Exit with Code` | Its build failed; the lines above say why | Fix, and save — it rebuilds |
| The build fails partway, or Docker stops answering | Usually a full disk | Free space; restart Docker Desktop from its menu |

## What runs

| Container | What | Network |
|---|---|---|
| workspace | Your tools and terminal; the API while you run it | services + internet |
| postgres | Postgres 18 | services only |
| seaweedfs | S3-compatible storage for generated sites | services only |
| proxy | The worker's only way out: GitHub, nothing else | services + internet |
| worker | Jobs — locked down: non-root, read-only, CPU and memory limits | services only |

`services` is an internal network: nothing on it reaches the internet. The plan behind all of this is
`docs/platform-plan.md` step 4.

Work happens on `develop`; `main` advances only by pull request.
