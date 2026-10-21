# Decisions — platform, product and anything confidential

Dated entries, newest last: what was chosen over what, and why. 3–6 lines each, with a `→` pointer
to where the result is written. A reversed decision is edited to point at its reversal, never
deleted — the reasoning is the record.

This log holds the platform's decisions, the product's, those that touch more than one repository,
and everything confidential (`WORKSPACE.md` §2). The engine's own decisions stay in
`../archdoc/docs/decisions.md`.

---

## Before this log

Until 2026-10-21 these were logged in the engine's `docs/decisions.md`, which is public. They stay
there; this list points at them.

- 2026-10-19 — After the current work: a platform, verifiable wherever it runs
- 2026-10-19 — Code frozen; the platform's stack
- 2026-10-19 — One app, and systems of several repositories
- 2026-10-19 — The platform's data: fingerprints, one transaction, models in the API
- 2026-10-20 — A static website at the root domain; the Landing leaves the app
- 2026-10-20 — SeaweedFS for local object storage, not MinIO
- 2026-10-20 — The website in a repository of its own
- 2026-10-20 — The development environment: a Dev Container on Docker Compose
- 2026-10-21 — Visibility: the engine public, the platform and the website private

---

**2026-10-21 — Confidential records live here; the platform's documents moved from the engine**
`platform-plan.md` and `hosted-proposal.md` moved here from the public engine. Pricing, business
risks, the platform's infrastructure and security would otherwise land in public with every edit.
What they held until now stays in the engine's history — it was public, and a force-push would
neither recall copies nor fit the branch rules. `platform-surface.md` stays in the engine: it
specifies the public app, and Claude Design syncs from the engine.
→ `WORKSPACE.md` §2; `docs/platform-plan.md`, `docs/hosted-proposal.md`

**2026-10-21 — One record system in all three repositories; this one is the source**
Each repository keeps the same files — `CLAUDE.md`, `PROGRESS.md`, `CHANGELOG.md`,
`docs/decisions.md`, `docs/testing.md`, `.claude/NOTES.md`, `/checkpoint` — so a session anywhere
knows where to read and write. This repository holds what spans them: the map (`WORKSPACE.md`), the
plan, the direction, cross-repository decisions. The three are always siblings in one folder;
`scripts/workspace.sh` makes it so on a new machine.
→ `WORKSPACE.md`

**2026-10-21 — The app ships every page**
After the final design: only Connect, Account settings and sign-in are pages the website alone has,
while hosted features run through every shared page — the "you" slot, Share, corrections as pull
requests, owner and viewer, the §4.8 states. Keeping those few pages in this repository would cost
a route-composition layer to keep two forms closed. The app owns every page and its routing; each
place's capabilities decide what appears; this repository's `web/` only starts it with the hosted
adapter.
→ `docs/platform-plan.md` step 2; `../archdoc/docs/platform-surface.md` §15

**2026-10-21 — The development environment as built: internal networks, a worker that fails closed**
In Docker any container on an ordinary network reaches the internet, so the lockdown is drawn in
the networks: Postgres, SeaweedFS and the worker sit on an internal one; only the proxy and the
workspace also reach out. The proxy is Tinyproxy — a filter file and a default deny — rather than
Smokescreen, which is more than one allowed domain needs. The worker checks the lockdown at start,
by name and by address, and refuses to run if it does not hold: proven by running it on the open
network, where it exited. Git inside uses the forwarded SSH agent; keys never enter the container.
→ `compose.yaml`; `internal/egress`; `docs/platform-plan.md` step 4
