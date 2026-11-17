# The app's design — a copy

The design of the one app (`../archdoc/docs/platform-surface.md` §4–§15), copied from the Claude
Design project `d1225a36-cd5e-4833-ab51-186d81524976` on 2026-10-22, after round 6 — the design
counts as done enough to build from. Kept here because standalone Claude Design closes on
14 December 2026, and so that every session can read it without a design login or the tool's
256 KB cap. Private, like everything about the product's direction.

**Round 7 was drawn** from the spec's revision 7 (§16), with the prompt
`../docs/design-round-7-prompt.md`, and the design was redrawn after it (7–16 Nov). That later design,
`Nav F - Sections` on the canvas, is written down in `../docs/app-design.md`; §9.6's S3 builds from it.
This copy is still round 6: the canvas's pages are not copied here yet.

| File | What it is |
|---|---|
| `App.dc.html` | The app: template, state, the shell's behaviour, and a review bar to switch place, visitor, width, screen and the §4.8 states |
| `app-data.js` | All the sample content — Immich, the other repositories, the systems, the notices — split out of `App.dc.html` in round 6 |
| `App Findings.md` | What each round (3–6) decided, broke, moved and guessed — read before building a screen |
| `App Notifications.dc.html` | One change story in three places: the email, the pull-request comment, the agent's message |
| `support.js` | Claude Design's runtime, which the pages load; it fetches React from a CDN |
| `fonts/` | The three families. **Not from the project:** the same faces from the `@fontsource` packages the app bundles, named as `fonts.css` expects |

The two `.dc.html` pages, `app-data.js` and `support.js` are byte for byte the project's (sizes
checked against round 6's table). `App Findings.md` was copied from the tool's text.

**To look at it:** serve this folder and open `App.dc.html` — for example
`python3 -m http.server 8090 --directory design`, then `localhost:8090/App.dc.html`. It needs the
internet once, for React.

**When the design changes,** pull again and commit: git shows exactly what changed. The older files
in the project — `Surface …`, `Platform …`, the branding, the deck, the report covers — are not
copied: the first two are the "before" the app replaced; the rest belong to the academic workstream.
