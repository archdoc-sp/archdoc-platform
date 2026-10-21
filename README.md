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
   would otherwise refuse the whole file. Check from inside the container with `ssh -T git@github.com`
   (or your alias).

3. **Open this repository in VS Code → "Reopen in Container".** That builds the workspace, starts
   Postgres, SeaweedFS, the egress proxy and the worker, and runs `task setup`.

## Working

Inside the container's terminal:

```
task api       the API on :8080, in the terminal — breakpoints work
task health    is the API up, and does it reach Postgres
task test      gofmt, vet, the tests
task psql      a Postgres prompt
```

The worker is already running, rebuilt on every change. From your Mac, `docker compose logs worker`
shows its lockdown check: GitHub through the proxy, everything else refused, no route around the
proxy. If any of the three does not hold, the worker does not start.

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
