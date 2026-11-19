# Progress — the platform, and the plan across the three repositories

Tracked against `docs/platform-plan.md`: its steps (§3) and its exit criteria (§5), which lift the
engine's feature freeze. Steps 1–3 are done in the engine repository; this file tracks all nine,
because the plan spans all three.

**Status key:** `·` not started · `~` in progress · `✓` done

Last updated: 2026-11-18

---

## Where this stands — 18 Nov 2026, running it for real

**Retention, deletion, export, notices and the security review are done** (`docs/platform-plan.md`
§8.10, the last two steps). Checked by the Go tests and in Chrome (`web/test/private.browser.mjs`, now
31 checks).

| Step | What | State |
|---|---|---|
| B8 | Retention, deletion, export, stale notices, emails | `✓` A daily sweep keeps each thing as long as §8.7 says — sessions, sign-in links, invites, the audit log's 12 months, spent token ids — and purges a deleted project after its read-only month, files included; files of a deleted organisation go at once, and any left behind with the sweep. A project with no new version for 40 days is told once to its Admins and Owners, and its documentation says so on every screen. Export downloads every version's record and documentation. Email settings: two switches and Stop per project for Admins and Owners; sign-in links, invites and changes to an account always come. Each rule tested against a clock |
| B9 | The security review | `✓` §8.8 row by row, each with its tests, checked off in `docs/decisions.md`. `govulncheck` and a secret scan in both repositories' CI; the image library and the Go toolchain updated for the advisories they found. The trust page, public, every claim one the code holds to |

**Not yet:** the runs on GitHub, GitLab and Bitbucket themselves (they wait for the user's test
repositories); asking questions on the website; the trust page's line on the AI provider's training,
until checked against its terms.

## Where this stands — 18 Nov 2026, private repositories through CI

**Private repositories publish from their own CI** (`docs/platform-plan.md` §8.10, the publishing
steps): a customer's CI sends the record archdoc made of its checkout, with a token its provider made
for archdoc; the platform builds the version from the record alone, sealed with the organisation's
key, and its people read it in the shared app. Checked by the Go tests and in Chrome
(`web/test/private.browser.mjs`, 22 checks, with the real publish script and a local fake CI).

| Step | What | State |
|---|---|---|
| B4 | The publish endpoint, binding, the private bucket, the build | `✓` `POST /api/publish`: size, then the token (issuer, signature against its published keys, audience, expiry, once), the project and its binding, the branch, then the record read as strictly as the engine reads one — each refusal with what to do, tied to its project when the token proves it, the first in a row emailed to Admins and Owners. One repository, one project. The build job opens the record, builds the site from it with the platform's engine, seals every file into the private bucket, explains it, and makes no version when the architecture is the line's latest. Same commit twice is one; a later publish of a line wins. Every endpoint of the private reads answers outsiders with the 404 of nothing there |
| B4b | The AI allowance | `✓` $3 an organisation's month, 50 questions a person's day, 3¢ a question, $10 the platform's day (pasted public repositories count toward it), in UTC, counted from what each request cost. Reaching one stops only the AI, and says why; the hourly catch-up explains each line's newest skipped version when the AI is back, the default branch first. The month's AI under Settings, and a quiet line on Projects near the limit, for Admins and Owners. The question limits are built and tested; asking a question on the website is not built yet |
| B5 | The Action's publish mode, and the setup screen | `~` `mode: generate` and `mode: publish` in the engine's Action, over one script every CI shares (`ci/publish.sh`); the setup screen writes the workflow, waits for the first publish, live, and shows the binding. Tried here with the real script and a fake CI (`cmd/fakeci`); **a run on GitHub itself waits for the user** — a private test repository and a tunnel |
| B6 | GitLab | `~` Sign-in (OpenID, PKCE), its tokens taken and bound by project id, the template `ci/gitlab/archdoc.yml` included by its address. A run on gitlab.com waits for the user's OAuth application and a test project |
| B7 | Bitbucket | `~` Sign-in (the consumer's scopes, the secret in the header), its tokens taken — bound by UUID, the workspace from the issuer, known by their hash when they carry no id — and the pipe (`ci/bitbucket/`), its image built here. Bitbucket lets a step name its own audience, so the audience is archdoc's (§8.6's question). A run waits for the user's consumer, a test repository, and the pipe's image published |

**Not yet:** a private project's Versions page shows no export, and the stale and refused-publish
email settings wait for retention; asking a question on the website; the trust page.

## Where this stands — 18 Nov 2026, accounts

**Accounts are built** (`docs/platform-plan.md` §8.10, the first three steps): people sign in with
GitHub or an email link, belong to organisations with archdoc's own roles, invite others, and see what
their role allows — every endpoint behind one door, `authorize`, which answers 404 to anyone without
access. Checked by the Go tests and in Chrome (`web/test/accounts.browser.mjs`, 24 checks).

| Step | What | State |
|---|---|---|
| B1 | The schema and sealing | `✓` Migration 00010: people, ways in, sessions, sign-in links, organisations and every address they have had, memberships, projects, Guests, invites, the audit log, spent token ids; a private repository belongs to its project. `internal/seal`: a key per organisation sealed by the master key, AES-256-GCM, each value bound to its purpose. Migrations up, down, up; a sealed value round-trips, and any changed byte, other key or other purpose fails |
| B2 | Sign-in | `✓` GitHub (state cookie, PKCE, identity only) and email links through Mailpit (hashed, fifteen minutes, once, a POST to spend, the same answer for any address, limits per address and per network address); sessions in `__Host-archdoc`, 14 days idle and 30 in all; linking only from inside a session; Sign out everywhere; removing a way in, never the last; deleting the account, refused while an organisation's only Owner. The shared app's bar shows Sign in or the person (`account` on the Source). GitHub needs the user's own OAuth app in `.env` to try for real; the tests use a fake GitHub |
| B3 | Organisations, people, roles, invites, the audit log | `✓` Owner, Admin, Member, Guest as §8.4 has them; invites by email, seven days, resent with a new link, revocable, accepted with any account; ownership handed over, never left without an Owner; a renamed organisation's old address still opens it; projects created, renamed, deleted read-only for 30 days. Outsider tests on every endpoint: signed in elsewhere or not at all, each answers exactly what an organisation that does not exist answers. The screens: sign-in, the link's page, Account settings, Projects, a project, People, the audit log, Settings, an invite |

**Not yet:** GitLab and Bitbucket sign-in come with their CI steps; email settings and the stale and
refused-publish emails with retention; a project's setup page and its versions with the publish
endpoint, which is next.

## Where this stands — 18 Nov 2026

**Phase B's screens are designed, and now built for sign-in and organisations (above).** Private repositories now go through the customer's
CI, which sends the record (`docs/platform-plan.md` §8, rewritten 18 Nov). The design round
"Accounts and private projects" drew every screen around the documentation as the canvas's
`Accounts` page:

- sign-in and the signed-in bar;
- account settings and email settings;
- organisations, people, roles and invites;
- a project's setup, versions and settings;
- the eleven refusals of a publish;
- the audit log, the emails and the trust page.

Nav F gained the private places and the branch switcher. The user's answers, given the same day:
- Owner pages;
- Admins export;
- "Versions";
- no line references on a private project;
- AI on private projects, paid by archdoc;
- branch switching.

It is written down in `docs/accounts-design.md`, screen by screen against B2–B9. What the round
guessed is in `design/App Findings.md`; the decisions are logged on 18 Nov. Nav F's own record
(`docs/app-design.md` §3.2, §6.6) has the switcher and the places.

**Still to do for the design:** take the switcher and the places into the app's spec as revision 9
(`../archdoc/docs/platform-surface.md`); replace the guesses of `docs/accounts-design.md` §6 as B4–B7
are built.

---

## Where this stands — 17 Nov 2026

**The app's design after round 7 is drawn, and not built.** Round 7 and three navigations were judged
"not intuitive" on 7 Nov. Between 7 and 16 Nov the design was redrawn on the canvas (the Claude Design
project, now an artifact) as `Nav F - Sections`:

- nine menu entries in four groups, single words;
- C4 in a section of its own, nothing drawn over it, and archdoc's own views beside it;
- a Home that is a tour on a first visit and what changed on a return;
- a scenario read three ways on one playhead;
- one part and three questions, the honesty map, and Usage's four faces.

It is written down in `docs/app-design.md` (what it is, what changed), `docs/app-design-screens.md`
(each screen) and `docs/app-design-history.md` (how it got here, what is parked or held).

**Still to do for the design:** ~~take it into the app's spec as revision 8~~ — done 17 Nov,
`../archdoc/docs/platform-surface.md` §17; ~~settle the ten points of `docs/app-design.md` §10~~ —
settled 17 Nov; ~~copy the
canvas's page into `design/` beside the round-6 copy~~ — done 17 Nov: Nav F, the explorations
and round 7's `App.dc.html` (`design/README.md`).

**The build plan** is `docs/app-build-plan.md` (17 Nov): S3 builds from this design, in ten steps.
The shell and the views on facts alone (S3.1–S3.8) come first, with S1 beside them; the views that
explain (S3.9–S3.10) follow on S1's recorded answer; then S2 and S4.

Pushed on 17 Nov, at the user's word: `develop` up to these documents.

## Where this stands — 2 Nov 2026

**What came after 22 Oct** (the section below): the platform's Phase A, and the local work of 23 Oct:
MCP, the Action, the recheck and branches.

**29 Oct to 1 Nov, diagrams that explain** (`docs/diagrams-proposal.md`):

- Immich's target picture was made by hand.
- An interpretation over the engine's facts was asked of Sonnet 5.5 and Haiku 5.5, and measured:
  systems, areas, a thesis, key scenarios and a review.
- A first read of Immich from facts costs about 5¢, and reaches the architect's view without code
  (§4.20).
- Phase 0d cost $0.549 in all, and stopped 1 Nov at the user's word.
- For it, the engine learned to follow commands, the routes a page calls, and the job chain (engine
  `aa0712e`, `b47360b`, `b1ecca4`).
- The proposal's own phases are not run as written.

**1 Nov, the plan turned to the product:** four ways archdoc is offered, on one engine, one app and one
platform pipeline (`docs/platform-plan.md` §9). They are local, CI, hosted public and hosted private.

**2 Nov, the first to build was chosen:** hosted public, in the Dev Container, facts only (§9.6).
Nothing of it is built yet.

**Then, the same day: the design and naming come first.** They cover the new views, and C4 at industry
standard. The user's eight decisions were taken the same day (`docs/views-design.md` §6), and the app's spec
took them as revision 7 (`../archdoc/docs/platform-surface.md` §16; engine `0a4d019`). Next: round 7
in Claude Design, from §9 there, before S3.

Pushed on 2 Nov: this repository to `59c80b9`, the engine to `0a4d019`. Not pushed since: `9a663a9`
(the round 7 prompt) and what follows it.

### The first slice (`docs/platform-plan.md` §9.6)

| # | Step | Repository | Status |
|---|---|---|---|
| S1 | The interpretation, in the engine: a model in, the interpretation and its cost out | `archdoc` | `✓` 18 Nov: `archdoc.Interpret`, Haiku for both requests (about 1¢ for Immich; Sonnet a setting); tested on canned answers, byte-identical; on Immich the requests match the Python harness (the writing one byte for byte) and the recorded answers give round 4's shape, checked by hand. Four paid calls on Haiku (0.68¢) confirmed the live path. Since: `archdoc interpret` keeps it in `.archdoc/interpretation.json`, with a note on each diagram; measured over nine runs (`docs/experiments/2026-11-18-cheaper-writing/`). The schema-order fix checked on Immich: no empty thesis; then the citations repaired — groups given IDs, four more slips fixed in code — so a run keeps every review point and note (round 4). Open: features vary between runs; the platform's Explaining phase (S2) |
| S2 | The Explaining phase, in the worker: the key, the lockdown, the cap, usage per run, a failed call that never fails the run | `archdoc-platform` | `✓` 18 Nov: after Generating, in the worker, never the child; reused by architecture, unpaid; cost and tokens per run (migration 00009); `/runs/{id}/interpretation`. A pasted spring-petclinic explained in the Dev Container for 0.19¢. Open: the engine pin waits for the engine's push |
| S3 | The new views, in the shared app, through the hosted adapter — ten steps, `docs/app-build-plan.md` §4 | `archdoc` | `·` |
| S3.1 | The shell and the routes: nine entries, the link's shapes as addresses | `archdoc` | `~` 17 Nov: built, checked on Immich; the narrow menu not yet seen |
| S3.2 | Today's screens in their new places | `archdoc` | `~` 17 Nov: moved; flows not yet in Reference |
| S3.3 | Copy link, Find a part, the keys, the highlight | `archdoc` | `~` 17 Nov: built; Find a part checked on Immich; the copy message to be seen in a browser |
| S3.4 | C4 at its standard: title and key, deployment, Classic C4, two exporters | `archdoc` | `~` Built and tested; open: the exports in the real tools (permission), rule 23's box lines and arrow words (facts), the committed files' look (a decision) |
| S3.5 | One part, three questions | `archdoc` | `✓` All three, built and tested |
| S3.5b | What breaks without it: the engine records how each arrow depends, then the third tab | `archdoc` | `✓` Per way in, by two rules over the facts; a call it cannot tie is said, not guessed |
| S3.6 | The honesty map | `archdoc` | `✓` What was read, what the AI wrote, the report one step away; built and tested |
| S3.7 | Usage, four faces | `archdoc` | `✓` A face per way and part, from the facts; built and tested |
| S3.8 | Changes on the diagram; Home's return visit | `archdoc` | `✓` A change where it landed; Home since you last looked; the count on Changes; built and tested |
| S3.9 | Scenarios and the playhead; the dynamic diagram — on S1 | `archdoc` | `✓` 18 Nov: the list; one scenario played on the parts, as a sequence, as steps, on one player (space, ← →, the step in the address); Architecture's dynamic tab with its picker. Differs: the dynamic diagram numbers the boxes, not the arrows, and has no export; a story inside one container is drawn on its components |
| S3.10 | Features, the tour, the review — on S1 | `archdoc` | `✓` 18 Nov: Home's tour; the review's page; features by purpose and one feature lit on Apps and services; areas beneath the divided container; what to notice beneath each diagram; the one-part view's features and scenarios; the state without AI. Differs: areas are a list, not boxes on the diagram; the tour offers one question, not three. Checked in Chrome on Immich (`test/explained.browser.mjs`, 28 checks) |
| S4 | Validation on a few public repositories, each paid run asked first | the Dev Container | `~` 18 Nov: Immich, petclinic's microservices and eShopOnWeb pasted in the Dev Container, each documented and explained through the worker: $0.0109, $0.0032, $0.0022. Every claim's citations resolve; Immich gets three scenarios, the upload followed into its background jobs. Waiting for the user's judgement of what they say |

## Where this stands — 22 Oct 2026

The platform's development environment, data foundation and first end-to-end run, its web app, CI and context are built (steps 4–9), as are the engine's public API (step 1) and the shared app (step 2); the platform's features are not. The direction is settled (`docs/hosted-proposal.md` §8), the plan is written, and
the design is done enough to build from (`../archdoc/docs/platform-surface.md` §13, after round 5).
The three repositories exist, are siblings in one folder, and keep the same records
(`WORKSPACE.md`). The engine is frozen for new features until §5 below is met.

**Next:** the freeze lifted 22 Oct (`decisions.md`): the shared app's redesign, `../archdoc/docs/platform-surface.md` §4, in the engine — stage 1, the shell, and stage 2, the screens rebuilt around questions, built 22 Oct (but for Ask and "Did it build what I asked?", which wait on AI decisions); stage 3, the platform as the shared app — Start, Generating and the result, through its hosted adapter — built 22 Oct. The §4.8 states that apply today, built 22 Oct (engine `3203f69`). Stage 4 began with the system level, locally: `archdoc serve` on a folder of repositories shows the System map, with code links cited at both ends and drift (engine `7943bda`); and Home, `archdoc home`: every place this machine remembers, with what changed since it was last opened here (engine `2f860c2`); and the system's What changed (engine `ba7cbf2`). Stage 4 is built but for what waits on other features: generating from Home, and Home and systems on the website, which need accounts. Ask and "Did it build what I asked?" are built in the local app, on the person's own key, frugal by design (engine `0ef8ae5`); on the website they wait for accounts — whose key pays is `hosted-proposal.md` question 3. Then the platform in its dev environment, Phase A (22 Oct): a repository has an address on the website, `/{owner}/{name}`, with every version — What changed across them, an old run's link at its own version, the latest read said above the docs (engine `ba14e9f`); and pasting a link asks GitHub's API first, so a large repository is no longer refused for slowness. And live progress (engine `2d0a519`): while the engine reads, Generating says what it is doing and what it has found — the applications, each as its code is read, the services, routes and tables. And a limit on pasting links: so many a minute from one address, so many waiting at once. And a version's site refreshed when another engine reads the same architecture (decisions, 22 Oct). Phase A is done. Then the small things (engine `de7b4f2`): one update at a time, which the app shows as an update running in the terminal; a Map link to a gone part says where it went; the status menu says how long reading a version took; Update from the app built and switched off until the security analysis. Phase B as planned 22 Oct — archdoc reading private repositories — is parked (decisions, 23 Oct): private repositories will be published from the person's own CI instead. The order now, all local: `archdoc mcp` for coding agents (engine `331bbf7`) and a skill (`03c65d5`), done; the GitHub Action (`c7048d4`), done — its comment tried on real pull requests in a private test repository; the public paste's recheck (decisions, 23 Oct), done — a repository GitHub no longer shows is hidden, and deleted a day later; a branch, a tag or one commit, each its own history (decisions, 23 Oct; engine `00c3f28`), done — GitHub only for now; then publishing — sign-in and who may see — planned before it is built. Nothing goes online. The design is copied in `design/`. In parallel, the user's: step 3 (the licensor's name) and CI enforcing (rulesets on `main`). Steps 1, 2 and 4–7 and 9 are done; step 8's checks are green.

---

## Steps

| # | Step | Repository | Status | Note |
|---|---|---|---|---|
| 1 | The engine's public API | `archdoc` | `✓` | 21 Oct. Strict: every command through it, CI-checked; output identical to before on Immich and Supabase at their pins, but for the build stamp |
| 2 | The shared app — every page, one adapter per place | `archdoc` | `✓` | 21 Oct. `@archdoc/app` + host; Source with local and published adapters; capabilities replace the published flag. Structure only — the §4 redesign is feature work after the freeze |
| 3 | The engine, licensed and tagged | `archdoc` | `~` | **Paused 21 Oct, the licensor undecided.** Done: what names people or courses left the engine (the academic workstream → `docs/academic/`). The licence work waits uncommitted in the engine's working copy. Waiting: the licensor's name, then `develop` → `main` by pull request and the `v0.1.0` tag — never tagged with a placeholder, as Go's proxy keeps a version for good |
| 4 | The platform repository and the development environment | `archdoc-platform` | `✓` | 21 Oct. Opened in VS Code: the stack, the fail-closed worker lockdown, `task setup`, the API's health, git through the forwarded SSH agent |
| 5 | The data foundation | `archdoc-platform` | `✓` | 21 Oct. `repositories`, `runs`, River's tables; run and job in one transaction; two hashes per model (`decisions.md`); tests on cloned databases. `sqlc` without diff runs in CI from step 8 |
| 6 | One request, end to end | `archdoc-platform` | `✓` | 21 Oct. `POST /runs` → clone, engine, site, model → `GET /runs/{id}`; the three seed repositories documented; limits fail clearly and leave nothing. Choices in `decisions.md`; production's engine app answered in step 8 |
| 7 | The platform web app | `archdoc-platform` | `✓` | 21 Oct. Start, the run, the result embedded from its own origin; the designed states; verified in a headless browser. Here until the freeze lifts, then into the shared app (`decisions.md`). 22 Oct: every page is the shared app's — Start, the run, the result — through the hosted adapter |
| 8 | Continuous integration — all three | all | `~` | 21 Oct. Green in all three on `develop`. **Left:** rulesets on `main`, so a broken pull request is blocked — the private two need a paid plan (README, "CI") |
| 9 | Project context | all | `✓` | 21 Oct. The engine's context opens on its part in the product; the definition (§7) and vision (§2.2) amended; the platform's says where work runs. The report's wording is left to the team |

## Exit criteria — when the freeze lifts (`docs/platform-plan.md` §5)

| # | Criterion | Status |
|---|---|---|
| 1 | The CLI runs on the engine's public API, output byte-identical | `✓` 21 Oct |
| 2 | Local, published and platform are one shared app, each through its adapter | `✓` 21 Oct — the platform through the published adapter, embedded (`decisions.md`); since 22 Oct through its own hosted adapter |
| 3 | The engine repository is public, FSL-licensed and tagged | `~` public; the licence waits for its licensor; not tagged |
| 4 | The platform's Dev Container runs the whole stack with no other step | `✓` 21 Oct |
| 5 | Pasting a public repository's URL shows its documentation, end to end | `✓` 21 Oct — in the browser, by a locked-down worker, from a separate origin; since 22 Oct rendered by the app itself, made safe (`decisions.md`) |
| 6 | CI green and enforcing in all three repositories | `~` green in all three, 21 Oct; enforcing needs rulesets |
| 7 | Each repository has its own context; the definition and vision amended | `✓` 21 Oct |

## Open questions

The plan's own list is `docs/platform-plan.md` §6. Raised since, not yet there:

| Question | Where it is decided |
|---|---|
| Git inside the Dev Container: the host's SSH config mounted read-only, or HTTPS through `gh` | Step 4 |
| The `gh` CLI on this machine is signed in as an account that cannot see the private repositories | Before step 8 needs pull requests |
