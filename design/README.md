# The app's design — a copy

The design of the one app (`../archdoc/docs/platform-surface.md` §4–§15), copied from the Claude
Design project `d1225a36-cd5e-4833-ab51-186d81524976` on 2026-10-22, after round 6 — the design
counts as done enough to build from. Kept here because standalone Claude Design closes on
14 December 2026, and so that every session can read it without a design login or the tool's
256 KB cap. Private, like everything about the product's direction.

**Round 7 was drawn** from the spec's revision 7 (§16), with the prompt
`../docs/design-round-7-prompt.md`, and the design was redrawn after it (7–16 Nov). That later design,
`Nav F - Sections`, is written down in `../docs/app-design.md` and is the spec's revision 8
(`../archdoc/docs/platform-surface.md` §17); §9.6's S3 builds from it. **Since 17 Nov this copy holds
it**, pulled from the canvas the project moved to on 7 Nov,
`https://claude.ai/artifact/NegMAjEcWMkh7N7X6oRZJQ` (version `1794890919-86e8`).

| File | What it is |
|---|---|
| **`Nav F - Sections.dc.html`** | **The design to build** — the app after round 7: nine sections, C4 apart, the playhead and the highlight (`../docs/app-design.md`). Since 18 Nov its review bar's Place row also shows it private, signed in, deleted, and to someone with no access. Since 28 Nov the menu as built — Overview, Coverage, no Plan — with **Overview** and **Coverage** drawn, the one page header, Reference as built and the Features list as processes (`App Findings.md`, *From the code*). Loads `nav-data.js` and `process-data.js` |
| `nav-data.js` | Nav F's sample content — Immich, its features, scenarios, parts and changes |
| `Accounts.dc.html` | Accounts and private projects (18 Nov, `../docs/design-accounts-prompt.md`, from `../docs/platform-plan.md` §8): sign-in, the signed-in bar, account settings, projects, setup and failed publishes, people and invites, project settings, the organisation's settings and deleting it, the audit log, email settings, the trust page, three emails. Written down in `../docs/accounts-design.md`. Its review bar picks who is signed in, theme and width. Loads `accounts-data.js` and `nav-data.js` |
| `accounts-data.js` | Its screens and sample content — Acme Labs, its four people and three projects, the workflow files, the refusals |
| `Enhance with AI.dc.html` | The one button for everything AI does (24 Nov, `../docs/design-enhance-with-ai-prompt.md`, from `../docs/local-version.md` §14): its faces in the top bar, Home's first-time notice, what it opens, where AI runs, the mark's hint, the page notes, the status pill. Since the second round (24 Nov, `../docs/design-platform-enhance-prompt.md`, §15) also the platform's faces by who is reading, *Explain now* and *Enhance again* for Admins and Owners, and the behind strips in both places. Its review bar picks place, who is reading, the button's or the version's AI state, behind, the failure, what was found, where AI runs, what is open, page, theme and width. Loads `nav-data.js` |
| `Features as processes.dc.html` | Features as processes, scenarios as examples (25 Nov, `../docs/design-features-processes-prompt.md`, from `../docs/local-version.md` §16.4): the Features list as processes with *Supporting* at its foot, a feature's page — the process standing still on a rail, its forks and failures, the background in lanes, data in and out, an example's path lit — Scenarios as examples grouped by feature, a scenario played, the state before AI, the partial process. What it settled: §16.11. Its review bar picks place, AI, page, feature, what is shown, scenario, theme and width. Loads `nav-data.js` and `process-data.js` |
| `process-data.js` | Its sample content — fourteen Immich processes, six supporting entry points, three processes drawn whole, six scenarios |
| `Projects on this machine.dc.html` | The local Projects page (28 Nov, from `../docs/app-design.md` §8.1, 1–2): the hosted card's look, the card's icons, Start over, Share with your team, Remove from the list. Its review bar picks what is open, mouse or touch, theme and width |
| `UI consistency.dc.html` | The code's consistency pass (28 Nov): the six fixes, and the nine questions left for a decision, each as built and as one rule |
| `Banners.dc.html` | The banners' three kinds, one look each (24 Nov): notice, status strip, warning strip — before and after, and in place on Nav F's Home. Applied to Nav F and Enhance with AI |
| `retired/` | Taken off the canvas on 28 Nov, kept here: `Nav A – E`, the navigation explorations Nav F was chosen from (`../docs/app-design-history.md`); the platform round of 19 Oct (`Platform Repository`, `Components`, `Flows`, `Notifications`, `Platform Findings.md`), which App, Nav F and Accounts redrew; `Surface Screens`, the screens before round 3. Not to build. To look at one, copy it up beside `support.js` |
| `App.dc.html` | The app of rounds 3–7: template, state, the shell's behaviour, and a review bar to switch place, visitor, width, screen and the §4.8 states. Round 7 added its views. Still the design for everything Nav F does not redraw (`../docs/app-design.md` §8) |
| `app-views-data.js` | Round 7's sample content for `App.dc.html`'s views — the thesis, features, scenarios, the C4 diagrams, the 21-line script |
| `app-data.js` | All the sample content — Immich, the other repositories, the systems, the notices — split out of `App.dc.html` in round 6 |
| `App Findings.md` | What each round (3–7) decided, broke, moved and guessed — read before building a screen |
| `App Notifications.dc.html` | One change story in three places: the email, the pull-request comment, the agent's message |
| `support.js` | Claude Design's runtime, which the pages load; it fetches React from a CDN |
| `fonts/` | The three families. **Not from the project:** the same faces from the `@fontsource` packages the app bundles, named as `fonts.css` expects |

Every file but `fonts/` is byte for byte the canvas's (checked by SHA-256 on 17 Nov; the accounts round's files on 18 Nov, canvas version `1795043932-c375`; the Enhance with AI and banners rounds' on 24 Nov — `Enhance with AI.dc.html`, `Banners.dc.html`, `Nav F - Sections.dc.html` (its banners) and `App Findings.md` — canvas version `1795542463-4f27`; the platform round's `Enhance with AI.dc.html` and `App Findings.md` the same day, canvas version `1795558156-d766`; the features round's `Features as processes.dc.html`, `process-data.js` and `App Findings.md` on 25 Nov, canvas version `1795640960-d2ec`; the round from the code — `Nav F - Sections.dc.html`, `Enhance with AI.dc.html`, `Accounts.dc.html`, `accounts-data.js`, `Projects on this machine.dc.html`, `UI consistency.dc.html` and `App Findings.md` — on 28 Nov, canvas version `1795893914-73ef`; the same day's layout pass — where every page starts (`App Findings.md`, *From the code* §7), with `Features as processes.dc.html` — canvas version `1795894724-fd81`; the header lockup in every top bar, 2 Dec — `Nav F - Sections`, `Accounts`, `Enhance with AI`, `Features as processes`, `Projects on this machine`, `Banners`, `App` — canvas version `1796195427-d4b6`). `retired/` holds what the canvas no longer has. Not copied: the
canvas's own bookkeeping (`compat.json`, `github.md`).

**To look at it:** serve this folder and open `Nav F - Sections.dc.html` (or `App.dc.html`) — for
example `python3 -m http.server 8090 --directory design`, then
`localhost:8090/Nav%20F%20-%20Sections.dc.html`. It needs the internet once, for React.

**When the design changes,** pull again and commit: git shows exactly what changed. The older files
in the project — `Surface …`, `Platform …`, the branding, the deck, the report covers — are not
copied: the first two are the "before" the app replaced; the rest belong to the academic workstream. The canvas's *Brand Kit* page (2 Dec) is not copied either: its files and their rules are in the engine, `../archdoc/web/brand/` and `../archdoc/docs/brand.md`.
