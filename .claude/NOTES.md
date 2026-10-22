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

- [ ] Update from the app (platform-surface §4.3: the status menu's Update, Home's "Show its
  architecture"): it will be built, but not available — switched off. A page that makes archdoc write
  into a repository is a security question before it is a feature. On the platform it stays off until
  a deep security analysis; locally too, until the user decides. See decisions.md, 22 Oct — 2026-10-22
- [x] Ask and the plan check, verified for real on Immich with a working key (22 Oct): one question,
  $0.0077 (estimate shown: about $0.007), and one four-requirement check, $0.0095 (about $0.01);
  both cited, both answered again from memory for nothing — 2026-10-22
- [ ] The system level, after its first cut (engines `7943bda`, Home `2f860c2`, What changed
  `ba7cbf2`): generating from Home ("Show its architecture" for a folder never read) with updating from
  the app; forgetting a place gone from the list; Home on the platform, which needs accounts; links by images,
  calls, contracts and distribution (§4.6); suggestions ("the platform imports the engine; add it?");
  on the platform, systems from connected repositories, which needs accounts. Go's dependencies page
  waits for Go's code to be read — 2026-10-22
- [ ] A run's site follows the model's fingerprint only: when an engine change alters the site but
  not the model (as the diagrams the export gained, 22 Oct), a run is recorded as unchanged and the
  older engine's site keeps being shown. Rebuild the version's site when the engine differs? The
  user's call; it touches the two-hashes decision (step 5) — 2026-10-22
- [ ] The hosted result's old header: the unchanged run is a notice since 22 Oct (engine `3203f69`);
  left are how long the run took, and hosted What changed saying "the first version archdoc
  recorded", knowing only its own clone, while the platform holds the repository's versions — 2026-10-22
- [ ] §4.8, not built yet: a Map link whose selected part is gone selects nothing, silently (only a
  component page says where a part went); "an update running in the terminal" needs `archdoc serve`
  to know of a generate in progress. The AI, GitHub, account and email states wait for those features — 2026-10-22
- [x] Step 3, paused: the commit that named the licensor (`794d1f6`) was removed from the engine's
  `develop` by a force-push on the user's explicit request, with its CI run (22 Oct). The licence
  work — the placeholder `LICENSE`, the README's section, the changelog's `v0.1.0` — waits
  uncommitted in the engine's working copy until the licensor is decided — 2026-10-22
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
