# The app's build plan — Nav F, and the first slice

> **What this is:** how the app's design after round 7 (`app-design.md`, the canvas page
> `Nav F - Sections`, copied in `design/`) is built into the shared app, and where that work sits
> against the first slice of `platform-plan.md` §9.6. It is the detail of §9.6's **S3**, and the
> order of S1–S4 around it. Written 17 Nov 2026, the day the user agreed the order and the ten
> points of `app-design.md` §10 ("i agree with all, write the build plan").
>
> **Nothing here is built yet.** Each step says what it is, where it lives and when it is done;
> `PROGRESS.md` tracks it.

| § | What |
|---|---|
| 1 | Where it starts: the app today against the design |
| 2 | The ten points, settled |
| 3 | The order, and why |
| 4 | The steps |
| 5 | What the app needs from S1 |
| 6 | Not in this plan |
| 7 | How each step is worked and checked |

---

## 1. Where it starts

The app is `@archdoc/app` (`../archdoc/web/app`): React 19, TanStack Router on hash routes, React
Flow, about 10,000 lines, every read through a Source. Six menu entries and Settings. Its four rules
stay: compute nothing the engine did not store; cite every fact; every view state lives in the URL;
every read and write goes through the Source.

Most of the design is today's screens **moved and renamed**. What is new splits into what the facts
already hold and what waits for the interpretation (S1).

| Design (Nav F) | Today | What is missing |
|---|---|---|
| Nine entries in four groups, icons, a narrow form | Six entries, no icons (`shell/Nav.tsx`) | The menu; the routes (`route.ts` maps a screen to one fixed path, with no path parameters) |
| Search and ask (⌘K) | Built (`shell/Palette.tsx`) | — |
| Copy link, Find a part, the keys | — | All three |
| **Home**, a return visit | Overview; What changed since a version | Its layout; the plan's verdict in one line; a count on Changes |
| **Home**, the tour of a first visit | Overview's structure sentence | The thesis, features, a scenario, the review: **S1** |
| **Architecture**: context, containers, components | The Map's levels (`screens/explorer/`) | A title and a key on each (rule 23); C4 apart from data |
| Architecture: deployment | Compose is read (`Deployment` in `internal/core`); nothing is drawn | The diagram, in the engine and the app |
| Architecture: dynamic | — | Needs scenarios: **S1** |
| Architecture: components by area | Components by folder, or main ones | Areas: **S1** |
| The Classic C4 look; Download as Structurizr DSL and C4-PlantUML | SVG and Mermaid exist | The look; two exporters, in the engine |
| **Data** | The Map's *What it stores* and *How data moves* | Its own entry; nothing else (the design keeps both as placeholders) |
| **One part, three questions** | The Impact panel (`screens/Impact.tsx`) | The view, on the diagram, with a reason for each part |
| **The honesty map** | About these docs, Coverage | The same, drawn on the system |
| **Usage**, four faces | Reference › Every entry point | The layout, and the small map per entry |
| **Features**, one feature | What it does: features from route verbs (`features.ts`) | Features by purpose and the parts each reaches: **S1** |
| **Scenarios**, read three ways | A sequence per route (`ui/Sequence.tsx`) | Scenarios: **S1**. The playhead: new |
| **Changes**, one change where it landed | What changed (`screens/WhatChanged.tsx`, `Changes.tsx`) | The change on the diagram. Its place in a feature waits for stable concepts (§6) |
| **Plan** | Did it build what I asked? (`screens/PlanCheck.tsx`) | The name |
| **Reference** | Reference | Every flow moves here from What it does |
| The Review's page | — | **S1** |

The app has no tests of its own: its gate is the typecheck and the build (`cd web && npm run build`).

---

## 2. The ten points, settled

`app-design.md` §10, settled by the user on 17 Nov as recommended.

| # | Point | Settled |
|---|---|---|
| 1 | Nine entries against rule 15's seven | **The rule is reworded:** no group holds more than three entries, and no menu more than four groups. The groups are what keep it scannable |
| 2 | The plan strip's ochre edge | **A dark ink edge,** like the band. Ochre stays only for *Couldn't be resolved* |
| 3 | Home's first visit is long | **Kept, with the tour strip.** Judged in S4 on real repositories, not guessed now |
| 4 | "What breaks": three outcomes, two wordings | **One set:** *Stops* · *Degrades* · *Not affected*. The *Degrades* group's heading explains it: "still works, with something late or missing" |
| 5 | "What breaks" shows no mark | **Proven,** since it is a rule applied to proven facts (rule 24), with its "Worked out from…" line. It also says that whether a call always runs is not known |
| 6 | The Classic C4 switch's other half says "archdoc" | **"archdoc's look"** · **"Classic C4"** |
| 7 | Two tabs named "Command line" | **Kept,** with the tool's name beneath, as drawn |
| 8 | "An archdoc view" | **The on-screen term.** The counterpart to "C4 diagram" |
| 9 | The link's shapes (`app-design.md` §6.2) | **The route scheme,** on the app's hash routes (S3.1) |
| 10 | Where the Review's own page lives | **Home › What an architect would point out.** No menu entry, like the honesty map; reached from the tour's part 4 and from a box's panel |

---

## 3. The order, and why

§9.6 says S1 comes first and S2 and S3 follow it. That holds for the views that **explain**. About
half the design rests on facts alone (`app-design.md` §11), so the app does not wait for S1:

```
  S3.1 shell & routes ─ S3.2 screens moved ─ S3.3 every screen ─┬─ S3.4 C4 at standard
                                                                ├─ S3.5 one part
                                                                ├─ S3.6 honesty map
                                                                ├─ S3.7 usage
                                                                └─ S3.8 changes & return visit
  S1 the interpretation (engine) ─────────── its output fixed ──┬─ S3.9  scenarios & the playhead
                                                                └─ S3.10 features, the tour, the review
                                                   S2 the worker's phase ── S4 validation
```

1. **The app on facts: S3.1–S3.8.** The shell first, since every later view lands in it; then the
   facts-only views, in any order. Each one makes the app better on every repository today, AI or not.
2. **S1, the interpretation, in parallel.** Engine work with no UI. Its output's shape is fixed
   first (§5), so S3.9–S3.10 can be built against a recorded answer before S2 exists.
3. **The views that explain: S3.9–S3.10,** on S1's output.
4. **S2, then S4,** as §9.6 has them. S4 is where point 3 (Home's length) is judged.

---

## 4. The steps

Steps are in `../archdoc` (public) unless they say otherwise. Every step ends with
`cd web && npm run build` passing and the step checked in the browser (§7).

### S3.1 — The shell and the routes

- **The menu:** nine entries in four groups, single words with an icon each, the question as the
  hover title (`app-design.md` §3.1). Narrow form: icons only, group labels become separators. An
  entry appears only when there is evidence behind it, never disabled (as today): no Scenarios without
  an interpretation; no Usage without entries; Plan only where the place can ask. Settings stays below,
  as now. The development-only *Not built yet* list and its dashed placeholders are retired: the 9 Oct
  design they tracked is superseded, and this plan tracks what is left.
- **The routes, from the link shapes (point 9):** `/home`; `/architecture/{context|containers|components|deployment|dynamic}`
  with `?part=`; `/architecture/part/:id/{touches|depends|down}`; `/data/{data|dataflow}`;
  `/features`, `/features/:id`; `/scenarios`, `/scenarios/:id/{played|seq|steps}?step=`;
  `/usage/:face/:entry`; `/changes`, `/changes/:id`; `/plan`; `/reference/…` as today;
  `/about/what-was-read`, `/about/what-the-ai-wrote`, `/about/what-left`; `/settings`. `route.ts`
  moves from a fixed path per screen to path patterns; the search keys stay in a fixed order, so one
  view has one address.
- **No redirects from the earlier addresses** (the user, 17 Nov: "this new design is the goal"; nothing
  is public yet, so no one holds an old link). An unknown address opens "There's no page at this
  address", as any mistyped link does.
- **Breadcrumbs** for the views with no entry (`app-design.md` §3.3); the menu keeps their section lit.
- **The top bar** as §3.2: search and ask, Copy link, Share; the rest as the App design has it.

**Done when:** every screen of today opens at its new address; an unknown one says so; the menu reads at
full and narrow width; an entry with no evidence is absent; the four rules hold.

**When the platform moves its engine pin** past S3.1: its hosted adapter (`web/src/hosted.ts`) drops
`plans` from its capabilities, which the Source no longer has.

### S3.2 — Today's screens in their new places

No new content: the screens move.

| Entry | From |
|---|---|
| Home | Overview, as it is, until S3.8 and S3.10 |
| Architecture | The Map's C4 levels as tabs: context, containers, components (by folder or main ones, until areas exist) |
| Data | The Map's *What it stores* and *How data moves* |
| Features | What it does: the route-verb features, as the version without AI |
| Changes | What changed |
| Plan | Did it build what I asked? The question stays as the page's title |
| Reference | Reference, and every flow from What it does |
| About | About these docs, Coverage, What left this machine — until S3.6 |

**Done when:** nothing reachable today is lost; Architecture holds C4 only, and Data its two
diagrams; the Classic C4 switch, when it comes (S3.4), can only appear in Architecture.

### S3.3 — The same on every screen

- **Copy link** in the top bar. The toast says the view in words: "Link copied · Scenarios › Uploading
  a photo › step 4 of 6" (`app-design.md` §6.2).
- **Find a part** in every diagram's toolbar, `/` to reach it: matches lit, the rest dimmed, a count;
  Enter selects the first where boxes can be selected; Esc clears (§6.3).
- **The keys** (§6.4): ⌘K and Ctrl K, Esc, `/`; Space and ← → wait for the player (S3.9). No key works
  while typing in a box.
- **The highlight** (§5.2) as one shared piece: a set of lit parts, the rest at about a fifth, a tag
  on a box. Find a part is its first user; S3.5, S3.6, S3.8 and S3.10 reuse it.

**Done when:** a copied link reopens exactly the view; Find a part works on every diagram; the keys
match §6.4 and none fires while typing.

### S3.4 — C4 at its standard (engine and app)

Revision 7's items that rest on facts (`../archdoc/docs/platform-surface.md` §16.1):

- **A title and a key on every C4 diagram,** its type and scope ("Container diagram for Immich"), a key
  for every style it uses, in the app and in every export. Rule 23 checked in CI.
- **Deployment,** drawn from what Compose already gives (`internal/render`), as Architecture's fourth tab.
- **The Classic C4 look,** as a switch, "archdoc's look" · "Classic C4" (point 6), on the C4 tabs only;
  its state in the URL.
- **Download:** SVG, PNG, Mermaid, and two new exporters in the engine, Structurizr DSL and
  C4-PlantUML. The same writer feeds the CLI's files, so the formats are one implementation.

**Done when:** every C4 diagram carries its title and key, and CI fails one that does not; Immich and
petclinic draw a deployment diagram; the two new exports open in Structurizr and PlantUML (a
development-time oracle, as `docker compose config` is for Compose) and are byte-identical across runs
(AC-7).

**As built:**

- **Title and key:** every figure the engine writes — the committed SVGs, `/api/svg` — opens with its
  C4 type and scope ("Container diagram for immich"), its plain name, and a key of exactly the styles
  it draws (`internal/render/figure.go`). The scene answer carries the same heading and key; the app
  shows them above the diagram with *What it shows*. Tested in `go test ./internal/render/`, so CI
  fails a figure without them.
- **Where it runs:** a deployment view when the Compose file runs services (Immich 4, petclinic 2,
  petclinic-microservices 11, eShopOnWeb 3): the Compose file as one deployment node, its services
  inside, the outside systems they reach. Also drawn in arc42's deployment chapter; `generate` writes
  `deployment.svg` and `.mmd`, inside the existing write set.
- **The look:** *archdoc's look* · *Classic C4* (point 6), on the C4 tabs; in the address
  (`look=classic`) and remembered per viewer; the key and the downloads follow it.
- **Download:** SVG and PNG in the look on screen, Mermaid; Structurizr DSL and C4-PlantUML for the C4
  views (`/api/export`). The published site holds them all.

**Not done, and why:**

- **Rule 23's other two lines.** A line on what each box does needs descriptions (the AI's, or a
  README's); "never a bare *uses*" needs arrows labelled by rule from what they carry — a query, a
  queued job — and the facts do not tie a query or a job to the store it reaches (the S3.5b gap).
- **Opened in Structurizr and PlantUML.** Their tools were downloaded to the scratchpad, but running
  them was refused by the session's permissions; the user decides. Until then the exports are checked
  by structure — every relationship names a declared element, once; braces balance; the same each
  time — on a fixture and on all twelve of Immich's.
- **The look of the committed files.** The spec says archdoc's look is the default everywhere,
  including the files on disk; they stay in C4's blues, as they always were, until the user decides.

Tested: `c4text_test.go`, `deployment_test.go`, 3 more app tests, 18 more browser checks (108).

### S3.5 — One part, and three questions

`app-design-screens.md` §6. An archdoc view on the *Apps and services* layout, with its band. Replaces
the Impact panel.

- **What it touches** and **what depends on it:** reach downstream and upstream on the container graph,
  each part with how the subject reaches it, the arrow's words and the line; *through X* on a part
  reached indirectly; a row selected makes that part the subject.
- **What breaks without it:** from whether each call waits for an answer or is only queued, both in
  the facts. *Stops* · *Degrades* · *Not affected* (point 4), marked **Proven** with "Worked out from
  what waits for an answer and what is only queued", and a line that whether a call always runs is not
  known (point 5). The rule lives in one small pure function, so it is tested and cited.
- **Its groups by feature and by scenario:** over the features that exist. On facts alone those are
  the route-verb features, and there are no scenarios; S3.10 fills them from the interpretation.

**Done when:** on Immich, machine-learning down gives the parts that stop and degrade from the facts,
each with its reason and line; the same model gives the same answer; selecting a box or finding one
changes the subject and keeps the question; the database and the server read "Every feature".

**As built:** *what it touches* and *what depends on it*, with the band, the diagram, the list and
its citations, at `/architecture/part/<part>/<touches|depends>`, opened from a box's panel on Apps
and services. Components and tables keep the old "What does this touch?" panel. **What breaks
without it was not built**, because the facts do not have what it rests on (see S3.5b below).
Tested: the reach and the sentence in `web/app/test/part.test.ts`, the addresses in
`route.test.ts`, the view in a browser by `web/app/test/browser.mjs` (26 checks on Immich).

### S3.5b — What breaks without it: the facts first (engine, then app)

Found while building S3.5: the facts **do not** record whether a call waits for its answer or only
queues work, at the level of Apps and services. On Immich:

- the tables belong to immich-server (their parent), not to the database box;
- a job is queued by name, and nothing ties the queue to redis;
- the call to machine-learning has an address computed at run time (an unresolved call), so nothing
  ties it to the machine-learning box. Its arrow comes from Compose, not from the call.

Stops or Degrades drawn from that would be a guess marked Proven. So, in the engine:

- which store holds an application's tables, and which backs its job queue, from the settings that
  connect them (Compose environment, configuration files), cited;
- a call to an address computed at run time tied to the box it reaches where the settings name it
  (`IMMICH_MACHINE_LEARNING_URL`), cited at both ends, and left unresolved where they do not;
- for each arrow between two boxes, whether the flows reach it while a request waits or only from
  queued work, with the steps that prove it.

Then the third tab, as `app-design-screens.md` §6 draws it, with *Stops* · *Degrades* · *Not
affected*.

**Done when:** on Immich, machine-learning down reads from recorded facts — each part's reason with
its line — and a part whose dependency the facts cannot tell says so instead of guessing.

**As built** — not by recording new facts, but by two rules over the ones there, each said in the
band (`internal/render/breaks.go`, `/api/breaks`):

- a part's tables are in the **one relational store** it connects to (the rule *How data moves*
  already drew by), and its jobs in the **one queue store** (Redis, Valkey, RabbitMQ, Kafka…);
- what breaks is told **per way in** — route, page, command, background job — from what the engine
  followed of each: a table it reads or writes, a job it queues. Each stop is cited at that line.

On Immich: **database** down stops 240 routes and 62 background jobs of immich-server (61 untouched,
17 not followed); **redis** down stops the 36 routes that queue a job and all 66 background jobs.
**machine-learning** cannot be told: the server calls it at an address set at run time, so which of
its ways in make the call is not recorded — the view says so and cites the arrow, as the done-when
asks. Parts that reach it only through another are named as such.

Differs from the drawing: **per way in, not per feature or scenario** — those are the
interpretation's (S3.10), and the groups by feature come then. **No *Degrades* group yet**: nothing in
the facts says a way in still works with something late. Tested: `breaks_test.go`, `down.test.ts`, 13
more browser checks (121).

### S3.6 — The honesty map

`app-design-screens.md` §14. Two tabs, an archdoc view each:

- **What was read:** the system drawn by what archdoc read: *Partly read* hatched, counts of what
  could not be resolved in ochre, the gaps listed with their lines. From the coverage report and the
  unresolved state, both built.
- **What the AI wrote:** every block the model wrote, with its diamond; on a run without AI it says so
  in one sentence.
- Reached from Home ("How much can you trust it?") and the tour's end. *What left this machine* stays
  under About.

**Done when:** Immich's and the small script's coverage read on the diagram; every count opens its
list; nothing on it is computed that the engine did not store.

**As built:** both tabs at `/about/what-was-read` and `/about/what-the-ai-wrote`, reached from Home's
trust sentence and ⋯; the old page is now *About these docs* at `/about/report`, one step away. Where
it differs from the drawing, because of what the facts hold:

- **No total of the repository's files.** The drawing's "4,812 of 4,951 files" was a guess; the band
  says what was read of each application, in files and lines.
- **"Partly read"** is an application with files parsed only in part (Immich: 7 in immich-server, 26
  in immich-web); **"Not read"**, one in a language archdoc has no reader for. No subject has one yet;
  the tests cover it.
- **No dashed ochre "?" box.** It is not in the engine's layout; the "? N" count on the box says it.
- **No "What to notice".** It is the AI's, and waits for the interpretation.
- **"Every box and arrow is traced"** needed the engine: the report now carries that count as numbers
  (`traced`, `of`). A report made before it says nothing about tracing rather than guess.

Tested: `web/app/test/facts.test.ts`, and 26 more checks in `browser.mjs` (52 in all).

### S3.7 — Usage, four faces

`app-design-screens.md` §10. One layout: what can be done at the left; the chosen entry and the parts
it touches at the right, lit on a small map. The faces present in the facts: Screens (pages and the
routes each calls), API (routes, and the OpenAPI document where there is one), a Command line per tool,
with the tool's name beneath (point 7). Reference keeps the complete list of entry points.

**Done when:** Immich shows its faces from the facts; a repository with only an API shows one face;
every entry cites its line; an entry's link is its own address.

**As built:** at `/usage/<screens|api|cli>/<part>?entry=…`, one face for each way and each part —
on Immich, five: the screens of immich-web (55 pages), the APIs of immich-server (301 routes) and
immich-machine-learning (3), the command lines of immich-server (13) and @immich/cli (4). Background
jobs are not a face; the complete list of entry points stays in Reference
(`/reference/entry-points`). Where it differs from the drawing, because of what the facts hold:

- **The three facts** are what the engine records, each cited: *Handled by*, *Uses* (what the handler
  is given), *Sets off* (the tables it reads and changes, the jobs it queues, as the engine followed
  it). The drawing's *Sends / Gets back / Called by*, *Asks for / Prints / Changes* and *Leads to /
  Calls* are not in the facts: no request or response shapes, no page markup, no page's calls on
  Immich.
- **An entry's name** is its code's own summary (291 of Immich's 442 entries state one); else its
  address.
- **The small map** lights only the part the entry runs in: which other parts each entry reaches is
  not recorded — the same gap as S3.5b.
- **Its feature, What happens next, and the API's usual order of calls** are the interpretation's;
  they come with S3.10.

Found by its tests: since the addresses were rewritten (S3.1), a link to one entry in the complete
list opened the list at the top; fixed. Tested: `web/app/test/usage.test.ts`; 21 more checks in
`browser.mjs` (73 in all).

### S3.8 — Changes, and Home's return visit

- **One change, where it landed:** the change on *Apps and services*, with the highlight and tags
  (*New route*, *Now Valkey 9*), from the diff as today. Its place in a feature waits (§6).
- **Home on a return visit:** what changed since this visitor last looked; the plan's verdict in one
  line with a dark ink edge (point 2); a count on the Changes entry.

**Done when:** a version with changes shows them on the diagram, each cited; a first visit and a return
visit differ as `app-design-screens.md` §2–§3 say, with the tour itself waiting for S3.10.

**As built:** every change in a version's story has *See where it landed →*, opening it at
`/changes/<version|latest>/<change>` — `?from=` when compared with an earlier version than the one
before it, as Home's links are. The story (`story.ts`) records the elements each change touched; a
component or a table lands on the part it is inside. Home on a return visit — where the place keeps
versions, and this browser looked before — opens with: since when; what the versions since did, in
one sentence; the first five changes, each with its line and where it landed; the plan's verdict in
one line with an ink edge (point 2), where a check is stored. The menu counts those versions on
Changes. What was last seen is read once a visit, so every screen agrees. Where it differs from the
drawing:

- **"It landed in" names parts, not a feature.** A feature that stays the same between runs needs
  stable concepts (`diagrams-proposal.md` §3.4), not built.
- **Not on the return visit:** the questions to ask, *Pick up where you left off*, *The story so far*
  and *Yours* — the interpretation's (S3.10) or held (`app-design-history.md` §5).

Tested: `web/app/test/changes.test.ts`; 17 more checks in `browser.mjs` on the Immich of 9 Oct, 30
versions, served from a copy (90 in all).

### S1 — The interpretation, in the engine

As `platform-plan.md` §9.6 has it, in `internal/semantic` and the public API. Two things are added
here: **its output's shape is fixed first** (§5), and a recorded answer on Immich is kept as a fixture
the app is built against. Done when §9.6 says.

### S3.9 — Scenarios, and the playhead

> **Built 18 Nov** (`PROGRESS.md`). The interpretation reaches the app at `/api/interpretation`, in all three places.

- **The playhead** as one shared piece (`app-design.md` §5.1): play and pause, previous and next, a dot
  per step, the *while you wait* or *in the background* chip, later steps dashed. Space and ← →. With
  reduced motion nothing moves.
- **One scenario, three ways** on the one playhead: played on the parts, as a sequence, as steps.
  Switching keeps the place; the step is in the URL.
- **The scenario list,** and **Architecture's dynamic tab,** with a scenario picker; each links to the
  other.

**Done when:** Immich's three scenarios read all three ways from the recorded answer; each step links
to the flows it stands for; the dynamic diagram is numbered as C4's are, has its title and key, and
exports; a link to step 4 opens on step 4.

### S3.10 — Features, the tour, the review

> **Built 18 Nov** (`PROGRESS.md`), with the differences it lists.

- **Features by purpose,** and one feature: its line, its parts lit on *Apps and services*, the
  scenarios through it. The route-verb features stay as the version without AI.
- **Components by area** in Architecture.
- **Home's first visit, the tour** (`app-design-screens.md` §2): the thesis and the diagram, the
  features, a scenario, the review's three points; the tour strip; the honesty link; suggested
  questions. Kept long, with the strip (point 3).
- **The Review's page** at Home › What an architect would point out (point 10), with a count in a
  box's panel.
- **What to notice** beneath each diagram, where the interpretation wrote one.
- **The one-part view's groups** by feature and by scenario, from S1.
- **The states** a run can be in: no AI, the AI step failed, partly read: each view says which, and the
  facts' version stands in.

**Done when:** an explained run reads in the browser, every claim linked to its facts and every block
the model wrote marked (§9.6's S3); a run without AI reads as the facts' version; nothing is drawn
that the interpretation did not write.

### S2 and S4

As `platform-plan.md` §9.6. S2's done-when gains one line: the hosted adapter serves the
interpretation through the Source, and the platform's engine pin moves to the commit that has S1 and
the views. S4 also judges Home's first visit (point 3).

---

## 5. What the app needs from S1

The app computes nothing the engine did not store, so S1's result must carry, for each claim, the facts
it cites and its mark:

| For | It carries |
|---|---|
| Home, the tour | The thesis; its systems grouping the diagram |
| Features | Each feature's name, one line, and the parts, entry points and flows it reaches |
| Areas | For each container, its areas and their components |
| Scenarios | Each scenario's title and steps; per step its sentence, *while you wait* or *in the background*, the flows and edges it stands for, the parts it crosses |
| The review | Each point, whether it is a point or a question, what it is about (parts, flows), its citations |
| What to notice | One per diagram, where written. *18 Nov: written — the writing request asks for a note on each diagram, by its name (`notes` in the result); measured on three repositories* |
| The run | Which models ran, the cost by model and by input and output, what failed and why |

It reaches the app as a file beside the model (§9.6, rule 2), read through the Source like every
other answer. Its name is chosen in S1.

---

## 6. Not in this plan

- **Parked and held ideas:** `app-design-history.md` §4 and §5. None is built here.
- **A change's place in a feature:** needs concepts that stay the same between runs
  (`diagrams-proposal.md` §3.4).
- **Data beyond today's two diagrams:** lifecycles, and data flow redone (parked).
- **Ask's answer as one page:** not drawn.
- **What the design does not draw** (`app-design.md` §8): Settings, the status pill, Share's contents,
  Home's cards and the system level, Generating, accounts, the phone width and the dark theme. They
  keep their current design; each screen built here still works at phone width and in the dark theme.
- **The local and published adapters** get the views for free where they serve the same files; any
  place-specific work comes after S4.

---

## 7. How each step is worked and checked

- **Where:** facts-only steps (S3.1–S3.8) are developed against `archdoc serve` on Immich and the small
  script, with the dev host; each is checked through the hosted adapter in the Dev Container before it
  is done. S3.9–S3.10 are developed against S1's recorded answer.
- **The gate:** `cd web && npm run build` (typecheck and build), `go test ./internal/... ./cmd/...` for
  engine work. Proposed with S3.1: a small test runner for the app's pure logic (the routes, the
  "what breaks" rule, the playhead), since today the app has none.
- **Records:** each step marked in `PROGRESS.md` (here) and the engine's, and a screen built against
  `app-design-screens.md` is noted in the spec when it differs.
- **Paid runs:** only S1's recordings and S4. Each is asked first.
