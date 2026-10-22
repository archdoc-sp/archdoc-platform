# Notes

The capture inbox. Anything that does not have a home yet — an idea, a reminder, a question,
something noticed in passing, a thing to try later.

**Add without thinking about where it goes.** That is the whole point: a note that costs effort to
file does not get written down. Routing happens later, at `/checkpoint`.

`PROGRESS.md` tracks work that was *planned*. This file holds everything that was not.

---

## How it drains

`/checkpoint` sweeps this file and gives every open item one of four outcomes. Nothing is meant to
sit here indefinitely.

| Marker | Meaning |
|---|---|
| `[ ]` | Open — still an inbox item |
| `[→ path]` | **Promoted.** Its real home now holds it; the line stays one cycle, then goes |
| `[x]` | Done, and nothing further was needed |
| `[-]` | Dropped — keep the reason on the line |

---

## Open

- [ ] Step 3, paused: the engine's `develop` has `794d1f6`, whose `LICENSE` and commit message name a
  licensor; it was pushed before the pause. The user's call: a commit back to a placeholder, a
  history rewrite (force-push — only on their explicit say-so), or leave it. The engine's working
  copy holds the placeholder `LICENSE`, uncommitted. The changelog there already says `v0.1.0` —
  untrue until the tag — 2026-10-21
- [ ] The engine is public, and its `main` — the branch GitHub shows visitors — is still the
  "Initial commit", 230 commits behind `develop`. A pull request `develop` → `main` publishes it;
  with step 3 (licence, tag) or before — the user's call — 2026-10-21
- [ ] CI: the Compose checks done by hand — the worker's limits, the browser walk-through — become
  jobs running the stack (`docs/testing.md`), when CI time allows — 2026-10-21
- [ ] Rulesets on `main` in all three repositories (README, "CI"): the engine's is free, being
  public; the platform's and the website's need a paid plan or an organisation — the user's call —
  2026-10-21
- [ ] After the freeze: Start and the run screen move into `@archdoc/app` with the §4 redesign
  (`decisions.md`, 21 Oct) — and with them, Start's "already generated at this commit" shortcut and
  the live narrative of what the engine finds, which needs progress from the engine (6.17) —
  2026-10-21
- [ ] The run screen shows "Fetching the code" without the commit: the commit is recorded only when
  the run completes. Recording it when resolved would let the screen name it — 2026-10-21
- [ ] The platform pins the engine at a commit (`v0.0.0-20261021100957-788ed5b137b1`); move to
  `v0.1.0` when step 3 tags it — 2026-10-21
- [ ] Sentry is not wired yet — the plan's step 4 asks for it from the start, off with no DSN. Found
  in step 6: the worker cannot reach Sentry — its only way out is GitHub. Either the proxy allows the
  Sentry ingest host (a second allowed destination), or the worker's errors reach Sentry through the
  API (the run's error is already in Postgres). Decide before wiring it — 2026-10-21
- [x] A link to a repository that does not exist no longer creates its row: the API asks GitHub first
  (step 7) — 2026-10-21
- [x] The production worker image has its `/clones` and the engine's app (step 8) — 2026-10-21
- [ ] The workspace's `psql` is Debian's 15 against Postgres 18: it connects, but a matching client
  needs the PGDG package repository — 2026-10-21

---

## Recently resolved

Staging, not an archive. An item lands here when it is resolved, and is deleted at the **next**
checkpoint after that.
