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
  a deep security analysis; locally too, until the user decides. See decisions.md, 22 Oct. Built and
  switched off (engine `de7b4f2`): the capability `update` is false everywhere, and the action answers
  403 — what is left is the security analysis (Phase B) — 2026-10-22. **Locally on, 23 Oct**
  (decisions): Update, Update with AI, Out of date in the top bar and on Home. Still open: the
  platform's analysis; Home's "Show its architecture" for a folder never documented; cancel, and a
  progress drawer with stages
- [x] Ask and the plan check, verified for real on Immich with a working key (22 Oct): one question,
  $0.0077 (estimate shown: about $0.007), and one four-requirement check, $0.0095 (about $0.01);
  both cited, both answered again from memory for nothing — 2026-10-22
- [ ] The system level, after its first cut (engines `7943bda`, Home `2f860c2`, What changed
  `ba7cbf2`): generating from Home ("Show its architecture" for a folder never read) with updating from
  the app; forgetting a place gone from the list; Home on the platform, which needs accounts; links by images,
  calls, contracts and distribution (§4.6); suggestions ("the platform imports the engine; add it?");
  on the platform, systems from connected repositories, which needs accounts. Go's dependencies page
  waits for Go's code to be read — 2026-10-22
- [x] A version's site kept past an engine upgrade: an unchanged run by another engine now
  refreshes it (decisions.md, 22 Oct; the user's call) — 2026-10-22
- [x] The hosted result's old header: the unchanged run is a notice, hosted What changed reads the
  repository's versions, and the status menu says how long reading the version took (22 Oct) — 2026-10-22
- [ ] §4.8: a Map link to a gone part now says where it went, and the app says when an update is
  running in the terminal — generate holds `.archdoc/updating.json` (engine `de7b4f2`). Left: the GitHub,
  account and email states, which wait for those features — 2026-10-22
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
- [ ] Design ideas parked while drawing Nav F (the canvas, `Nav F - Sections`), the user's call, "for
  now just what I said": from Archify's types, the job chain in lanes (workflow), lifecycles, data flow
  redone around what leaves and what is personal, and the architecture's history as a timeline; our
  own, the plan shown on the diagram, a feature-by-part grid, and a present mode. Skipped outright:
  tree, class, waterfall. Drawn: the one-part view (touches, depends, breaks) and the honesty map —
  2026-11-14
- [ ] Five ideas held for later, the user's call ("really good ideas we might implement later"):
  evidence one click away (any box, arrow or sentence opens the lines that prove it; Nav F shows
  citations as text only); "hand it to my agent" (a missing plan item, a review point or a gap copied
  as a ready task with its files and lines); unseen-since-it-changed marks on features, scenarios and
  parts; every question landing on a view, not a list; correcting AI-written text in place. Drawn in
  Nav F the same day: keys for the scenario player, a link to the exact view and step, finding a part
  by name on any diagram — 2026-11-16
- [x] Draw the AI allowance's states (platform-plan §8.6b): the month's spending in the organisation's
  Settings, "used up" on explanations and questions, the per-person and per-question refusals — next
  design round — 2026-11-18
- [ ] Trust page: "Anthropic's API doesn't train on the data" — check against the provider's terms;
  pending, nothing is published yet — 2026-11-18

- [ ] Platform, held while the local version is the focus (24 Nov): see Enhance with AI's platform states in a
  browser — the button's faces, Explain now, the refused-publish and moved-on strips (`web/test/private.browser.mjs`
  against the running stack) — 2026-11-24
- [ ] A public repository's version is charged twice against the platform's day (descriptions and parts, then the
  whole system); private versions are one charge (`internal/generate/enhance.go`, `explain.go`) — 2026-11-24
- [ ] A private project's Markdown documents lack the AI descriptions: CI's engine writes them without AI; the
  app's pages have them — 2026-11-24
- [ ] The PDF of the documentation on the platform: a private project's has none of the team's chapters, since a
      record carries only archdoc's (`local-version.md` §17, left for later — changes what CI sends, the
      user's call); and the platform shows the PDF only once its engine pin moves past it — 2026-11-24
- [ ] Enhance with AI on a phone stays in the bar, its sign alone, where the design put it in the drawer — 2026-11-24
- [ ] The real CI publish on GitHub, then GitLab and Bitbucket — waits for the user's private test repository
  and a tunnel — 2026-11-24
- [ ] Asking questions on the website: the limits are built, the feature is not — 2026-11-24
- [ ] Wire Sentry; make the hand-run checks (the worker's limits, the browser walk-through) CI jobs; rulesets on
  `main` — 2026-11-24
- [ ] After the presentation: the licence, the first tag, `develop` into `main` — 2026-11-24
- [→ docs/decisions.md] The website reads pasted public repositories from GitHub, GitLab and Bitbucket — built
  (decisions.md, 13 Dec); the proxy's image and the API wait for a restart to carry it — 2026-12-13

---

## Recently resolved

Staging, not an archive. An item lands here when it is resolved, and is deleted at the **next**
checkpoint after that.
