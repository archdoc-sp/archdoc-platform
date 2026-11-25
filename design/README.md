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
| **`Nav F - Sections.dc.html`** | **The design to build** — the app after round 7: nine sections, C4 apart, the playhead and the highlight (`../docs/app-design.md`). Since 18 Nov its review bar's Place row also shows it private, signed in, deleted, and to someone with no access. Loads `nav-data.js` |
| `nav-data.js` | Nav F's sample content — Immich, its features, scenarios, parts and changes |
| `Accounts.dc.html` | Accounts and private projects (18 Nov, `../docs/design-accounts-prompt.md`, from `../docs/platform-plan.md` §8): sign-in, the signed-in bar, account settings, projects, setup and failed publishes, people and invites, project settings, the organisation's settings and deleting it, the audit log, email settings, the trust page, three emails. Written down in `../docs/accounts-design.md`. Its review bar picks who is signed in, theme and width. Loads `accounts-data.js` and `nav-data.js` |
| `accounts-data.js` | Its screens and sample content — Acme Labs, its four people and three projects, the workflow files, the refusals |
| `Enhance with AI.dc.html` | The one button for everything AI does (24 Nov, `../docs/design-enhance-with-ai-prompt.md`, from `../docs/local-version.md` §14): its faces in the top bar, Home's first-time notice, what it opens, where AI runs, the mark's hint, the page notes, the status pill. Since the second round (24 Nov, `../docs/design-platform-enhance-prompt.md`, §15) also the platform's faces by who is reading, *Explain now* and *Enhance again* for Admins and Owners, and the behind strips in both places. Its review bar picks place, who is reading, the button's or the version's AI state, behind, the failure, what was found, where AI runs, what is open, page, theme and width. Loads `nav-data.js` |
| `Features as processes.dc.html` | A feature as one process, a scenario as one example (25 Nov, `../docs/design-features-processes-prompt.md`, from `../docs/local-version.md` §16.4, §16.11): the Features list with what starts each and what it ends in, the supporting entry points at its foot; a feature's page — the process as a still rail with its forks, failures and background, its parts on the map, data in and out, what it sets off, its examples, partial where it starts outside what archdoc read; the Scenarios list as examples of the features; a scenario's page, one path played, with the feature's steps above. Built on Nav F's shell. Its review bar picks place, AI, page, feature, the example shown, scenario, theme and width. Loads `nav-data.js` and `process-data.js` |
| `process-data.js` | Its sample content — Immich's fourteen processes, six supporting entry points, three processes drawn whole (uploading, albums, importing from a folder) and six scenarios |
| `Banners.dc.html` | The banners' three kinds, one look each (24 Nov): notice, status strip, warning strip — before and after, and in place on Nav F's Home. Applied to Nav F and Enhance with AI |
| `Nav A – E` (`.dc.html`) | The navigation explorations Nav F was chosen from — Index, Map first, Moments, Overview first, Story and map (`../docs/app-design-history.md`). Not to build |
| `App.dc.html` | The app of rounds 3–7: template, state, the shell's behaviour, and a review bar to switch place, visitor, width, screen and the §4.8 states. Round 7 added its views. Still the design for everything Nav F does not redraw (`../docs/app-design.md` §8) |
| `app-views-data.js` | Round 7's sample content for `App.dc.html`'s views — the thesis, features, scenarios, the C4 diagrams, the 21-line script |
| `app-data.js` | All the sample content — Immich, the other repositories, the systems, the notices — split out of `App.dc.html` in round 6 |
| `App Findings.md` | What each round (3–7) decided, broke, moved and guessed — read before building a screen |
| `App Notifications.dc.html` | One change story in three places: the email, the pull-request comment, the agent's message |
| `support.js` | Claude Design's runtime, which the pages load; it fetches React from a CDN |
| `fonts/` | The three families. **Not from the project:** the same faces from the `@fontsource` packages the app bundles, named as `fonts.css` expects |

Every file but `fonts/` is byte for byte the canvas's (checked by SHA-256 on 17 Nov; the accounts round's files on 18 Nov, canvas version `1795043932-c375`; the Enhance with AI and banners rounds' on 24 Nov — `Enhance with AI.dc.html`, `Banners.dc.html`, `Nav F - Sections.dc.html` (its banners) and `App Findings.md` — canvas version `1795542463-4f27`; the platform round's `Enhance with AI.dc.html` and `App Findings.md` the same day, canvas version `1795558156-d766`). The features round's `Features as processes.dc.html` and `process-data.js`, and its section of `App Findings.md`, on 25 Nov, canvas version `1795640960-d2ec`. Not copied: the
canvas's own bookkeeping (`compat.json`, `github.md`).

**To look at it:** serve this folder and open `Nav F - Sections.dc.html` (or `App.dc.html`) — for
example `python3 -m http.server 8090 --directory design`, then
`localhost:8090/Nav%20F%20-%20Sections.dc.html`. It needs the internet once, for React.

**When the design changes,** pull again and commit: git shows exactly what changed. The older files
in the project — `Surface …`, `Platform …`, the branding, the deck, the report covers — are not
copied: the first two are the "before" the app replaced; the rest belong to the academic workstream.
