# archdoc-platform

The hosted side of archdoc — API, worker, hosted app, the development environment — and **the
source for the three repositories**: the product's direction, the plan across all three, decisions
that span them, and everything confidential. Private and closed.

**Phase:** steps 4–9 are built, and the app's redesign and the views that explain since; the licence
and tag (step 3) and CI enforcing are open. Phase B (`docs/platform-plan.md` §8): accounts are built —
sign-in, organisations, roles, invites, the audit log, and private repositories published from CI
with the AI allowance (B1–B7, but for runs on the providers themselves). **Next:** retention,
deletion, export and notices (B8), then the security review (B9). Nothing is pushed until the user asks.

**Where work runs: the Dev Container** (`README.md`, "Working"). Postgres, storage, the worker and
the pinned tools exist only inside it; from the Mac, run commands there —
`docker exec -u dev archdoc-workspace-1 bash -lc 'cd /workspaces/archdoc-platform && task …'` — which
needs the user's container window open. `task` is the only interface: `task test`, `task gen-check`,
`task web-check`, `task migrate`, `task run -- <link>`.

---

## New here?

1. **`WORKSPACE.md`** — the three repositories, which is the source of what, where every record goes.
2. **`PROGRESS.md`** — where the plan stands, step by step.
3. **`README.md`** — the setup, the daily commands, what runs where, and what to do when it breaks.
4. **`docs/hosted-proposal.md` §8** — the settled direction: who it is for, "readable before complete".
5. **`docs/platform-plan.md` §1–§3** — the stack, the repositories, the steps.
6. **`../archdoc/docs/platform-surface.md` §0, §4** — the app every place shares, from the design.

The engine is `../archdoc`, the website `../archdoc-website` — always siblings (`WORKSPACE.md` §1).

**Token discipline.** Load the section a task needs, never a document whole.

| Load this | When |
|---|---|
| `docs/platform-plan.md` §1 | Choosing or using a technology |
| `docs/platform-plan.md` §2 | Anything crossing repositories — dependencies, versions, layout |
| `docs/platform-plan.md` step N | Working on that step |
| `docs/platform-plan.md` §7 | A need beyond the development environment — the website, D, E |
| `docs/platform-plan.md` §8 | Phase B — sign-in, organisations and roles, private repositories published from CI (OIDC), retention, the security analysis. Its screens: `docs/accounts-design.md` |
| `docs/platform-plan.md` §9 | What we will build: the four offerings, and the first slice (§9.6) |
| `docs/diagrams-proposal.md` §4.16–§4.20 | The interpretation: its pipeline, its cost, what was measured |
| `docs/app-design.md` | The app's design as it stands: its nine sections, C4 apart from archdoc's own views, what changed from the spec, what is drawn. One screen: `docs/app-design-screens.md`, its section. Before proposing a view or a menu change: `docs/app-design-history.md` |
| `docs/app-build-plan.md` | Building the app's design: the order, each step's done-when, what the app needs from S1 |
| `docs/views-design.md` | The views' names and C4 at standard. Its menu and placement are superseded by `docs/app-design.md` §7 |
| `docs/hosted-proposal.md` | Direction, business, pricing, positioning |
| `docs/decisions.md` | Before revisiting anything that looks settled |
| `docs/testing.md` | Writing or running tests |
| `../archdoc/docs/platform-surface.md` | What a screen shows, in any place |
| `../archdoc/CLAUDE.md` | Working in the engine |

---

## Hard rules

1. **Confidential is written here, and only here** (`WORKSPACE.md` §2) — business, pricing, the
   platform's infrastructure and security, its plan. Never in the engine, which is public; a public
   commit cannot be taken back.
2. **Private depends on public, never the reverse.** Nothing in the engine may name, import or need
   anything of this repository.
3. **No secret is ever committed.** Everything that differs per environment comes from the
   environment; `.env.example` names every variable.
4. **Branches:** work on `develop`; `main` advances only by pull request; never force-push.

---

## Vocabulary

Always announce the file before writing to it, in the form `-> path — [what]`.

| Say | Means |
|---|---|
| "add a note" / "add a TODO" / "remember this" / "we'll do this later" | `.claude/NOTES.md` — the inbox, one line |
| "log this decision" | `docs/decisions.md`, dated entry, 3–6 lines |
| "mark this done" | `PROGRESS.md` — the step or the exit criterion |
| "this is confidential" | here — `docs/`, whichever file owns it |
| "update the plan" | `docs/platform-plan.md` |
| "update the context" | this file — and remove something stale in the same edit |
| "checkpoint" | `/checkpoint` — sweep the session, route everything, prune |

There is no `TODO.md`; "TODO" means `.claude/NOTES.md`.

---

## Maintenance

`/checkpoint` routes new material and prunes stale material. This file grows only when something
is also removed.
