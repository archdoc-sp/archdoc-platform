# archdoc — Proposal: diagrams that explain

> **What this document is:** the plan for taking archdoc from a verified *index* of a system to a
> verified *explanation* of it. The AI does far more of the work, and archdoc keeps the thing it is
> proud of: every claim can be checked.
>
> **Status — direction agreed 2026-10-30; the plan stays open.** Raised 29 Oct, discussed over two
> days. Three things are agreed and recorded in `decisions.md` (30 Oct): the reader and the goal
> (§1.1), C4 at the core with deeper views beneath it (§1.2), and the direction — architect-level
> interpretation over checked facts, tried by hand in §4.6. Everything else here is still a proposal;
> until it is recorded, `../archdoc/docs/product-definition.md` and the engine's hard rule 4 govern
> what is built. `../archdoc/docs/vision.md` §2.3–§2.4 is the older, narrower form of the same idea.
> §11 lists what changes elsewhere.

| Read | For |
|---|---|
| §1 | The problem, who it is for, and what the diagrams are — C4 at the core |
| §2 | What Archify and AWS do, and the gap they leave |
| §3 | The idea: facts, then interpretation, both checkable |
| §4 | Tried by hand on Immich — the pieces, the whole as an architect would write it, what the user said, systems traced, Gemini's review, and the target picture; then asked of models, in phases 0c and 0d |
| §5–§6 | The views, in the order this reader needs them |
| §7 | The plan, phase by phase |
| §8–§10 | How we know it works, what it sends and costs, the risks |
| §11–§12 | What changes elsewhere; open questions |

**How this came about, in order:** the user found archdoc's output correct and of little value to read
(29 Oct, §1); Archify and AWS were studied (§2); the idea of checkable interpretation followed (§3);
the reader was redefined by one job (§1.1); the central views were tried by hand on Immich's facts
(§4.1–§4.5); the user asked for architect-level abstraction — the way an architect *sees* a system —
and pointed at Archify's diagrams as the bar; Claude wrote Immich up as an architect would, from its
code (§4.6); the user's reaction and two framing rules followed (30 Oct, §1.2, §4.7); then two
refinements — C4 offered, not nested, and diagrams for systems as well as the whole (§1.3, §3.6),
tried on Immich (§4.8) — and a review by Gemini (§4.9); then the target picture, everything applied
(§4.10); the user's questions on it (§4.11); its second round (§4.12); and the reaction to that,
with a new idea, answers made of views (§5.4), and Gemini's second review (§4.13); then two more
subjects, a 21-line script and eleven services (§4.14); phase 0c, facts only, on the cheaper
models (§4.15); phase 0d, the same answers for cents (§4.16); its second round, systems that span
kinds (§4.17); its third, the engine's new facts and seeds for areas (§4.18); and the job chain in
the facts (§4.19); and where phase 0d stopped (§4.20).

---

## 1. The problem

What archdoc generates is correct and traceable, and it is still not very useful to read.

The raw material is already there: Immich's routes followed to tables and outbound calls, events
followed to listeners, jobs to their own flows, 68 tables with their foreign keys, 179 components,
a data-flow view. But everything is drawn **at the code's own granularity**:

- `POST /api/assets` is a 40-step sequence. The story of an upload is about six.
- The data model is 68 tables. The domain is twelve concepts.
- The server is a hundred-odd components. Its architecture is a handful of areas and one pipeline.
- There are 364 flows. A reader needs the three that explain the system.

A diagram a person draws is valuable because of **editorial choices**: what to leave out, what to
group and name, which scenarios matter, what the shape of the thing is called, and why it is that
way. C4 and arc42 are mostly about those choices — abstraction, not inventory. archdoc makes none of
them. It is an excellent index and a weak explanation.

The cause is how hard rule 2 ("the LLM is never responsible for facts") was applied. The rule is
right; the reading of it became "the model does almost nothing" — labels, one-line descriptions,
`explain`'s sentences. Abstraction, the thing a model is best at, was left out.

### 1.1 Who it is for — agreed 2026-10-30

**The goal, in the user's words:** *someone who develops using AI can understand what the AI has
created, at a professional level, no matter if it is a big multi-repository project or a simple
script.*

**archdoc is for people who want to understand what an AI built.** One job, not a list of personas.

The reader is defined by what happened to the code, not by their title: an AI wrote it, faster than
they could read it. That covers the person who directed an AI and never typed the code, and equally
**the developer who used to know every line and can no longer keep up** — their mental model was
right once and goes stale with every session the AI runs.

Two things follow from the kind of projects archdoc reads:

- **The reader has at least some technical skill.** They can read a sequence diagram, a route, a
  table, a dependency. archdoc uses the industry's own notations — C4, sequence, ERD, state
  machines — without translating them for a non-technical reader.
- **Their constraint is time and attention, not skill.** "Readable before complete" (hosted
  proposal §8.7) still holds: one question answered in plain words first, the evidence one step
  behind. Not because they could not read the detail, but because there is too much of it.

They need it at two moments:

1. **Catching up** — the first look at a codebase an AI built, or after a long session: *what is
   this now?* The mental model, built or rebuilt.
2. **Keeping up** — after every session, commit or pull request: *what did the AI just change, and
   does my picture still hold?* The mental model, kept current.

This narrows `vision.md` §1.2 — the vibe coder with no technical knowledge is no longer designed
for — and widens hosted proposal §8.6, whose "solo developer one level above vibe coding" becomes
one case of the reader above, next to the developer who has lost track of their own code.

**"At a professional level"** sets the bar: what a software architect would explain to a colleague,
in the notations professionals use. The difference between a developer and an architect is not how
much code they write but how they see a system — its concepts, its shape, its forces — at a higher
level of abstraction. That way of seeing is what archdoc has to produce (§4.6).

**"No matter the size"** sets the range. A system of several repositories, one application, or a
script of two hundred lines each gets the same standard; size changes which views appear — views are
earned by evidence (`vision.md` §2.6) — never how good they are. A script gets its context (what it
reads, writes and calls), its steps in order, and its data; a system gets the landscape and
everything beneath it.

### 1.2 What the diagrams are: C4 at the core, deeper views beneath — agreed 2026-10-30

**C4 stays a core feature.** archdoc must generate high-quality, industry-standard C4 documentation:
the diagrams the C4 model defines, in its notation, so a professional recognises them at once — the
system landscape (several repositories), system context, containers, components, dynamic and
deployment. Today archdoc draws context, containers and components; the landscape exists as the
System map; dynamic is drawn per route as a sequence, not as a C4 dynamic diagram; deployment is read
from Compose and not drawn.

**Every other view goes deeper into what C4 describes.** C4 says what the parts are and how they
connect; the deeper views explain how they work. They are designed to describe systems: how a
section of the project works, how a system in the project works, how data travels between entities,
how the user interacts.

| C4 shows | The deeper view explains | Kinds (§5.2) |
|---|---|---|
| A container or component exists | How that section of the project works — its parts and the path through them | Architecture at area level, workflow |
| Two parts are connected | What happens between them, in order — requests, queues, fallbacks, async | Sequence |
| A part holds data | What the data is, how it is related, how it travels between entities | Domain model and ERD, data flow |
| An entity is stored | What states it moves through and how it ends | Lifecycle |
| A person uses the system | How the user interacts — what each screen shows them and what it lets them do. Not a click-by-click tutorial: an explanation of what the user is seeing | The user's view |

**The reference for the deeper views is Archify's catalogue** (§2.1) — its gallery is the bar the user
set for how these diagrams should look and read.

**"Deeper" means deeper in understanding, not inside in navigation** (the user, 30 Oct). C4 has to be
offered because it is the professional documentation. Nothing requires that clicking a C4 box opens
another diagram "inside" it. Whether the two families are woven together, with a container opening onto
its sequences, or kept in sections of their own, is a design question for the app. It is left open
(§12) until both exist and can be tried.

### 1.3 What the views describe: the whole, and its systems — 30 Oct

Archify's diagrams mostly describe a project as a whole. archdoc's must also describe **systems**: the
parts of a program that exist for one purpose. In Immich these include uploading and processing a
photo, recognising people, search, and keeping a phone in sync. Each is a slice that crosses the code's
structure and uses parts of other systems. *People and faces* runs through the web app's people
pages, two dozen API routes, four kinds of job, the machine-learning service, its own tables, and the
asset and user tables it borrows (§4.8). C4 has no level for this. Its levels follow how software is
deployed and organised, and a system cuts across them.

Each system gets the deeper views at its own scope: how it works, its key sequences, its data, its
lifecycles, its screens. The whole project gets them too. How a system is chosen, and what makes
it checkable, is §3.6.

---

## 2. What the references do

Three tools, each a different answer to "where does the diagram come from?"

### 2.1 Archify — the agent draws, a validator checks the shape

An open-source agent skill (Claude Code, Cursor, Codex CLI, OpenCode). Our closest reference, and
the one the team already compared against on 9 Oct (`../archdoc/docs/decisions.md`).

**How it works.** The agent reads a repository or a description and writes a **typed JSON IR**, one
schema per diagram type; a deterministic compiler renders a single self-contained HTML file. Every
schema rejects unknown fields; validation (schema, layout, routes, label clearance) must pass before
the file replaces the last good one, with up to two repair rounds.

**Ten diagram types**, each with its own vocabulary:

| Type | What it shows | IR |
|---|---|---|
| Architecture | Components, services, storage, boundaries | `components`, `boundaries`, `connections`; kinds `frontend`, `backend`, `database`, `cloud`, `security`, `messagebus`, `external`; an optional `deployment-ownership` profile (owner, region, security group on everything) |
| Workflow | CI/CD, approvals, runbooks — participants across lanes | `lanes`, `phases`, `groups`, `mainPath`, `nodes`, `edges`; checks such as `requiredPaths` |
| Sequence | One interaction over time — API calls, cache fallback, async | `participants`, `messages`, `segments`, `activations` |
| Data flow | Pipelines, lineage, **sensitivity boundaries** — PII and who consumes it | `stages`, `nodes`, `flows`; flow kinds `emphasis`, `security`, `dashed`, `database` |
| Lifecycle | States, events, retries, waits, terminal outcomes | `mainPath`, `states`, `transitions` |
| ERD | Tables, typed columns, keys, cardinality | `entities`, `relationships` |
| Class | Types, members, inheritance, composition | `types`, `relationships` |
| Tree | One-parent hierarchies — modules, capability breakdowns | `nodes` with `parent` |
| Timeline | Events on one clock, a lane per source | `events`, `lanes` |
| Waterfall | Nested spans — where time went in one request | `spans` |

**The gallery** (archify.si/gallery, read 30 Oct) — the user's reference. Twelve example diagrams in
six of the types, each built around one point and one focused node:

| Type | The gallery's question | Its examples, and what each makes visible |
|---|---|---|
| Workflow | How does a process move through its steps, gates and recovery paths? | *Agent tool call* — user, runtime, policy and tool lanes; *Release delivery* — build, blocking gates, human approval, canary, rollback; *Incident runbook* — detection to recovery, escalation, rollback |
| Architecture | What does the system look like, and who owns each part? | *Production deployment ownership* — regions, private networks, owners, named boundary crossings; *Three-tier web app* — edge, auth, API, cache, persistence, background work |
| Sequence | What happens, in what order, between participants? | *Cache-miss request* — auth, cache fallback, persistence, return traffic; *Async job round trip* — fast acknowledgement, durable queue, retry, webhook, polling fallback |
| Data flow | Where does data come from, get transformed, and go? | *Product analytics* — consent, streaming, PII isolation, warehouse, governed consumers; *Order event stream* — partitioned topics, idempotent state, dead letters, replay |
| Lifecycle | What states can an object pass through, and how does it end? | *Agent run* — planning, review, approval, retry, cancellation; *Deployment release* — verification, promotion, health pause, rollback, terminal states |
| Entity-relationship | What entities exist, and how are they related? | *Order management schema* — columns, keys, crow's-foot cardinality at both ends |

Every example holds **6 to 12 nodes**, names its **focus**, and draws the unhappy paths — fallback,
retry, rollback, dead letter — as first-class parts of the picture. Beside them the gallery shows
**explainers**: one page that answers one question ("How does finalize keep the last good file? Read
from the repo") with a diagram, excerpts of the repository, and a written draft. The question-led
page is the shape §6.1 adopts.

**The viewer:** search and focus, upstream/downstream reach, a route probe between two nodes,
semantic lenses, an overview radar, a presentation stage, Before/Delta/After, share cards, stable
links. The agent chooses hierarchy, spacing and emphasis — "layout is the product". Its guidance
for a good diagram: **8–12 core components, one primary path, detail in cards instead of edges.**

**What its checking does not do.** Evidence is optional: a node can carry up to three `sources`,
and git confirms the file, commit and lines exist. Whether those lines support the claim is not
checked. A review put it exactly: *"The validation gates prove that the picture is not broken, and
they do not prove that the picture is right."* An unmarked node is drawn without evidence; what was
left out is not marked as left out; reach follows authored edges, not the code's.

### 2.2 AWS — the agent draws from a description

The blog post the team found (Kiro CLI / Amazon Q CLI with MCP) uses a **Diagrams MCP server**: the
model writes Python against the `diagrams` library, it runs through Graphviz, and a PNG or SVG
comes back. A second server, AWS Documentation, checks the design against best practices first.

What it draws: provider architecture diagrams — official service icons, **nested clusters** (VPC ›
subnet › availability zone, security groups), labelled edges for data flow; three-tier, serverless,
data-pipeline layouts, from high level down to subnet level.

What it does not do: look at anything real. The input is a prompt; the post itself warns that
layout and details vary between runs. The MCP server has since been withdrawn in favour of an agent
skill in `awslabs/agent-plugins` (`deploy-on-aws`, for Claude Code), which now emits **draw.io XML**
— an editable file, not a picture.

### 2.3 AWS — the platform discovers, then an agent explains

The tool half-remembered is **Workload Discovery on AWS** (formerly AWS Perspective): it inventoried
live resources across accounts and regions every 15 minutes, mapped their relationships, drew them,
put cost on them, and exported to PNG, JSON, CSV and draw.io. **It is discontinued.** AWS now points
to **CloudWatch Application Map** and the **AWS DevOps Agent**, whose *topology* is built from
configuration, CloudFormation stacks, tags and **runtime traces**, linked to the CI/CD deployments
and code changes that produced it — and walked by the agent outward from a failing resource to map
the blast radius.

### 2.4 What they teach

| | Where the picture comes from | What is checked | What it is good at |
|---|---|---|---|
| AWS Diagrams MCP / skill | A prompt | Nothing against reality | A standard visual vocabulary; editable output |
| Archify | The agent's reading of the code | That the picture is well-formed; optionally that a cited line exists | Abstraction, curation, many diagram kinds, a beautiful viewer |
| Workload Discovery → DevOps Agent | Discovered from the running system | It is the system | Truth at the infrastructure level; then an agent explains and walks it |
| **archdoc today** | **Extracted from the code** | **Every value against its line** | **Truth at the code level — and nothing more** |
| **archdoc, proposed** | **Extracted, then interpreted** | **Facts against lines; every interpretation against the facts** | **Both** |

The lesson from AWS is the shape of its own evolution: a discovered fact graph first, an agent on
top for explanation and impact. That is archdoc's architecture already — we built the first half.

The lesson from Archify is the gap: it interprets freely and checks only the drawing. **We can check
the interpretation**, because we hold the fact model it must agree with. Nobody else can say "this
concept covers exactly these 11 tables; this arrow exists because these 4 foreign keys cross it;
this step stands for steps 4–15 of a flow traced from this line".

---

## 3. The idea: facts, then interpretation, both checkable

### 3.1 Two layers

1. **Facts** — what archdoc has now: elements, routes, flows, tables, accesses, each declared at a
   line. Extracted, never by a model.
2. **Interpretation** — new: concepts, scenarios, classifications, explanations. Written by the
   model **as claims over facts**, each checked mechanically against the fact layer, remembered,
   and marked stale when the facts it rests on change.

Every thing on screen carries one of four marks — the app's truth-state legend, extended:

| Mark | Means | Example |
|---|---|---|
| **Proven** | Declared at a line | The `asset` table, `asset.table.ts:65` |
| **Derived** | Computed from proven facts by a rule | An arrow between two concepts, counted from the foreign keys that cross them |
| **Interpreted** | The model's claim, checked for consistency, opens to its facts | "People and faces", "this column holds personal data" |
| **Unresolved** | The code does not say, or archdoc cannot see it | A call to a URL computed at run time |

### 3.2 Five kinds of claim, and how each is checked

The model never adds an element and never draws an arrow. It makes one of five kinds of claim:

| Claim | The model says | The check |
|---|---|---|
| **Grouping** | "These components / tables / routes are one thing, called X, for Y" | Every member resolves; a partition where the view needs one (each table in exactly one concept); **arrows between groups are derived, never authored** |
| **Abstraction** | "Steps 4–15 of this flow are *saves the asset and what is known about it*" | The range resolves and is contiguous; the abstract steps cover the flow in order; actors are only those the range contains |
| **Selection** | "These are the key scenarios / the main path, because…" | Each pick resolves; the reason is stored and shown; everything not picked stays reachable and is counted as left out |
| **Classification** | "This column is personal data"; "this component is the API layer"; "every table has an audit twin for sync" | The subject resolves; the class comes from a closed list; the evidence named exists |
| **Narrative** | Sentences, chapters, the *why* | `explain`'s rule, as now: every sentence cites the facts it rests on or is refused |

This is within hard rule 4 as written — "labels, descriptions **and groupings**" — stretched to
abstractions, selections and classifications. The stretch needs a decision; the principle does not
change: **the model never produces a fact, and every claim it makes points to the facts it is
about.**

### 3.3 Rules first, the model where judgement is needed

Every claim kind has a deterministic fallback, so archdoc without a model still draws every view —
duller, never wrong — and the model is asked only where a rule cannot decide:

| Claim | The rule | Where the model earns its place |
|---|---|---|
| Grouping tables | Name prefix, joined by foreign keys | Concepts that cross prefixes — §4.3 |
| Grouping components | Folders and names, as now | Areas that cross folders; naming them |
| Abstraction | Consecutive steps on the same component and its tables collapse into one | Naming the step in the product's words; judging which detail matters |
| Selection | The widest flows, by the rule of 9 Oct | Which scenarios a reader needs first, and why |
| Classification | None | All of it |
| Narrative | Templates, as the Overview's structure sentence | All of it |

Rule 2's promise holds: remove the model and the views are still there, still correct.

### 3.4 Concepts must be stable

For **keeping up**, a concept is only useful if it is the same concept next week. If every run
regroups from scratch, "the AI added a table to *Assets*" is meaningless — *Assets* may not exist
next time.

- **A concept has an identity**, assigned when it is created; its name and members can change, the
  identity does not.
- **New facts are placed, not regrouped.** When a commit adds three tables, the model is asked
  where they go among the existing concepts — a small, cheap question — and may propose a new
  concept only when none fits. Regrouping from scratch happens only when a person asks.
- **The person can correct it**, and the correction survives: rename a concept, move a table,
  merge two, split one — in `rules.yaml`, compiled to operations and checked by the same validator,
  as every rule already is. The developer who knew every line can turn the AI's picture into
  *theirs*. That is the strongest form of "the mental model, kept current".

### 3.5 A third role, to decide: the model proposes, the parser proves

§4.2 finds the most important scenario in Immich invisible to extraction, because its chain is a
`switch` on a job's name. A model reading that code sees the chain at once. One option, which
**needs a decision of its own**:

- the model proposes a fact — "when `StorageTemplateMigrationSingle` finishes, `job.service.ts:120`
  queues `AssetGenerateThumbnails`";
- the extractor checks it at the line: a queue call, naming that job, inside a branch on that name;
- only what the parser confirms enters the fact layer, cited at the line, marked **proven**. What it
  cannot confirm is dropped, not shown.

The fact is still established by the parser; the model only says where to look. It would let
archdoc follow patterns it has no framework pack for. It also sends code to a model (§9), and it
blurs rule 4's line, which is why it is held apart here.

### 3.6 Systems: the model chooses the purpose, archdoc traces the slice

**A system is a purpose, the entry points that serve it, and everything their flows reach.**

- **The model's claim** is small: the purpose (a name and a line) and which entry points serve it,
  chosen from routes, pages, jobs, commands and listeners. It is a selection with a name (§3.2).
- **archdoc's part is derived.** The members are traced by following each entry point's flow: the
  components, the tables and so the concepts, the jobs queued, the events emitted, the calls that
  leave a container. Nothing is in a system because the model said so, except its entry points. That
  is what makes a system checkable, and stable while the code is.
- **Three kinds of member, by rule.** A system's **own parts** are where its entry points are
  handled. **Borrowed parts** are another system's own parts. **Shared plumbing** is what most systems
  reach and holds no data: the job queue, crypto, the websocket, logging. A diagram of the system draws
  its own parts, shows borrowed ones at its edge under their system's name, and leaves plumbing to a
  note. This is how "involves parts of other systems" becomes visible.
- **Checks:** every entry point resolves; every entry point belongs to a system or is listed as
  unassigned; systems may overlap, since unlike concepts they are not a partition; a system that
  reaches nothing but plumbing is refused.
- **Coverage is shown, not only checked.** The systems map says what share of the routes, pages,
  jobs and commands its systems cover, and lists the rest by group. A reader who does not know the
  program can then tell how much of it they are seeing (§4.11: Immich's first ten covered about half).
- **Candidates by rule, as the fallback:** entry points grouped by path prefix and handling component
  (`/api/people` → `person`), joined through the jobs they queue and the pages that share the prefix.
  The model merges, splits and names them. A person corrects them in `rules.yaml`.
- **Identity and correction** as for concepts (§3.4).
- **Across repositories,** a system follows its flows where they cross from one repository to another
  (a gateway to a service). That is the System map's level, and it answers part of §12's question 4.
- **A small project** is usually one system, and gets no systems page of its own.

---

## 4. Tried by hand on Immich

Before asking a model anything, the two central views were made by hand from `.archdoc/model.json`
at the pinned revision, to see whether the claims hold and the checks are enough. **Every grouping
and wording below was written by hand as an illustration — no model was asked.** The counts are
real.

### 4.1 Upload a photo — 40 steps, six said

Today, `POST /api/assets` is 40 steps across 27 participants. Grouped into contiguous ranges:

| # | The step, said | Covers | What it touches |
|---|---|---|---|
| 1 | Checks the user may upload, and has space | 2–3 | — |
| 2 | Saves the asset, its file, and what is known about it | 4–15 | `asset`, `asset_metadata`, `asset_file`, `asset_audio`, `asset_video`, `asset_keyframe`, `asset_exif` |
| 3 | Hands the file to background processing | 16–21 | the job queue: `AssetExtractMetadata` |
| 4 | Adds it to the shared link or album it came through, and tells the album | 22–34 | `shared_link_asset`, `album`, `album_user`, `album_asset`; the websocket; `NotifyAlbumUpdate` |
| 5 | Counts it against the user's storage | 35–37 | `user` |
| 6 | Runs the user's automation workflows | 38–40 | `workflow` |

**What this shows.** The ranges are contiguous and cover the flow — the abstraction check of §3.2
is enough here. The rule of §3.3 alone (consecutive steps on one component collapse) gets steps 2
and 5 close; it does not get 1, 3, 4 or 6, which mix components. The words are what a reader needs
and no rule writes.

### 4.2 What the upload really sets off — invisible today

Step 3 is where an upload becomes interesting: metadata extraction, then the storage template, then
thumbnails, then — in parallel — smart search (machine learning), face detection (machine
learning), OCR (machine learning) and, for a video, encoding. That pipeline is the heart of Immich.

archdoc has each job's own flow (SmartSearch reaches `MachineLearningRepository.encodeImage` and
writes `smart_search`), but **not the chain**: it is in `JobService.onDone`
(`server/src/services/job.service.ts:103`), a `switch` on the finished job's name that queues the
next. No flow reaches it. The key scenario is six disconnected flows that nobody joins. **Done 1 Nov
(§4.19):** the engine follows the switch, and the chain is in the facts.

**What this shows.** Some conceptual views need **fact work first**, not only interpretation. The
model must not be allowed to draw the chain from what it believes Immich does; either the fact
layer follows this dispatch pattern (by a rule, or by §3.5), or the scenario is drawn up to step 3
and says *"continues in the background — archdoc cannot see how"*, marked unresolved. Also: 69 of
the 364 flows — the upload among them — are cut at the fixed depth flows are followed to, so a
scenario that chains flows needs a longer reach.

### 4.3 The domain model — 68 tables, twelve concepts

Sixteen of the 68 tables are `_audit` twins (`asset_audit`, `album_audit`, …). The other 52, grouped
by hand:

| Concept | Tables |
|---|---|
| Assets | `asset`, `asset_file`, `asset_exif`, `asset_metadata`, `asset_audio`, `asset_video`, `asset_keyframe`, `asset_edit`, `asset_job_status`, `stack`, `move_history` |
| People and faces | `person`, `person_group`, `asset_face`, `face_search`, `cluster_group`, `cluster_group_request` |
| Users and sessions | `user`, `user_metadata`, `session`, `session_sync_checkpoint`, `api_key`, `notification` |
| Search | `smart_search`, `ocr_search`, `asset_ocr`, `geodata_places`, `naturalearth_countries` |
| Workflows and plugins | `workflow`, `workflow_step`, `workflow_log`, `plugin`, `plugin_method` |
| Sharing | `shared_link`, `shared_link_asset`, `partner`, `activity` |
| Albums | `album`, `album_asset`, `album_user` |
| Tags | `tag`, `tag_asset`, `tag_closure` |
| Video streaming | `video_stream_session`, `video_stream_segment`, `video_stream_variant` |
| System | `system_metadata`, `version_history`, `integrity_report` |
| Memories | `memory`, `memory_asset` |
| Libraries | `library` |

**Derived, not drawn:** of the 68 column references between these tables, 38 stay inside a concept
and 30 cross one — **19 arrows**, each one counted from the foreign keys behind it: Sharing → Users
and sessions (4), Search → Assets (3), Albums → Assets (2), … Every arrow opens to its keys.

**The rule's answer, for comparison:** grouping by name prefix gives **27 groups**, puts `asset_face`
and `asset_ocr` under assets, and leaves `face_search`, `smart_search`, `partner` and `stack` alone.
Twelve concepts against twenty-seven fragments is the model's contribution, and it is checkable:
every table placed exactly once, every arrow derived.

**And a classification:** "every table that a mobile client syncs has an `_audit` twin that records
deletions" — a design decision the code shows and no single line states. A reconstructed decision
(forces and decisions, §5.3), with sixteen tables as its evidence.

### 4.4 A lifecycle — the facts are half there

`asset.status` is typed `AssetStatus`, and archdoc reads the type. It does not read the enum's
values — `active`, `trashed`, `deleted` (`server/src/enum.ts:409`) — nor where each is assigned. A
lifecycle view needs both: **fact work** (enum values; assignments of an enum member to a column),
then naming the transitions.

### 4.5 What the trial says about the plan

1. **The claims and checks hold.** Contiguous ranges, partitions and derived arrows are enough to
   catch a model that invents or drops something.
2. **Rules get part of the way; the model earns its place at the crossings** — steps that mix
   components, concepts that cross prefixes, every name.
3. **Each new view needs fact work too.** The plan carries both, view by view.
4. **The derived arrows are the selling point.** "Albums → Assets, because of these two foreign
   keys" is a sentence no other tool can say.

### 4.6 The whole, as an architect would write it — 29 Oct

§4.1–§4.5 tried the pieces bottom-up. The user then named what was still missing: the way an
architect sees a system, at a much higher level of abstraction than a developer — concepts, shape,
forces — and pointed at Archify's diagrams as the bar. The question became whether Claude can do that
at all, so Claude did it, by hand, on Immich.

**How:** in a Claude Code session, Claude read about forty files of Immich at the survey's pinned
commit (`cbf5d83`), top-down — the thesis first, then evidence for it. No model was called through
archdoc. Immich's own architecture page was read only afterwards, as an answer key. Each claim was then
marked by how far archdoc could check it, using `.archdoc/model.json` of 9 Oct.

**The result:** a page — *Immich, read like an architect* —
https://claude.ai/artifact/9ivYMcDjkrb7SD245AVKDD, kept in `docs/experiments/2026-10-29-immich-architect/`.
It holds:

- **A thesis:** "Immich is an ingestion pipeline with a gallery on top. An upload is accepted fast and
  cheaply: checked, recorded, queued. Everything that makes a photo useful happens later, in a fixed
  order of background jobs… Two concepts carry the weight, Asset and User… And the phone keeps its
  own copy of your library, which is why every table it syncs has an audit twin."
- **Four diagrams:** (1) *the shape* — a container view split into what happens inside the request
  and what happens later, with the one call that waits on machine learning picked out; (2) *the
  spine* — the upload pipeline, with the three different mechanisms that chain it (a direct queue,
  a domain event, `JobService.onDone`'s switch); (3) *the concepts* — twelve concepts with Asset and
  User as hubs and arrows counted from foreign keys; (4) *an asset's life* — active, trashed,
  deleted, gone, and the trigger that tells the phones.
- **Forces and decisions**, **what was left out on purpose**, and a **comparison with Immich's own
  page**.

**What it found that no document of Immich says:** that the pipeline's order is written in three
different ways, so no file says what happens to a photo; that the audit twins exist for the phone's
replica; that a smart search is the one request that waits on machine learning.

**Immich's own architecture page** turned out to be an inventory too — "a traditional client-server
design" — and two of its facts no longer match the code: it describes two server containers where
there is now one image with two workers, and Isar on the phone where the code uses drift on SQLite.
A page written once by people drifts; that is the problem archdoc exists for.

**The ledger** — 43 claims:

| Mark | Claims | What they are |
|---|---|---|
| archdoc proves | 13 | Already in the facts, cited |
| Derived | 1 | The concept arrows, counted from foreign keys |
| In the code | 16 | True at a cited line archdoc does not read yet |
| Inferred | 13 | The thesis, the forces, the groupings, the consequences |

**The architecture is the inferred part, and each inferred claim rests on checkable claims beneath
it.** That is the shape §3 proposed: interpretation on top, checked facts underneath. The 16 "in
the code" claims are a concrete list of fact work: dispatch by job name, events past the depth flows
are cut at, enum values and their assignments, database triggers, the worker split's setting, the
mobile app's manifest and local database, an image tag's variant.

### 4.7 What the user said — 30 Oct

- **The direction is right**: "a really good starting point… it really starts to give shape to the
  type of documentation I want to generate".
- **More descriptive.** The diagrams need more explanation around them. → Every view comes with a
  written walkthrough (§6.1).
- **Diagram 1, the shape, is the most useful.** It is a C4 container view with a point of view — the
  lanes *now* and *later* make the thesis visible. → C4, drawn with a thesis, is where to start (§6).
- **Diagram 3, the concepts, is the least useful — not wrong, but hard to read.** Hubs, counted
  arrows and numbers on lines needed reading instructions the page did not give. → The domain view is
  redrawn as a conceptual ERD in standard notation, with its walkthrough (§5.2).
- **The evidence: the way the archdoc app already handles citations is good enough.** The marks
  beside every claim were for this experiment; in the product, the citation stays one step behind,
  as the app does today, and the truth-state legend carries proven, derived, interpreted and
  unresolved (§3.1).
- **The most significant diagram missing is the sequence diagram.** → Sequence moves up (§6).
- **The reference is Archify's gallery** (§2.1).
- **Two framing rules** (§1.2): C4 stays a core feature, at industry standard; every other view goes
  deeper into what C4 describes. And the goal (§1.1): a professional understanding of what an AI
  built, whatever the size.
- **Later the same day, two refinements:** C4 at the core does not mean the other diagrams open
  "inside" C4's boxes. C4 must be offered, and how the two families sit together is open (§1.2).
  And the deeper views must describe **systems**, not only the whole: slices of the program that
  involve parts of other systems. How they are chosen is §1.3 and §3.6.

### 4.8 Systems, traced on Immich — 30 Oct

§3.6 tried on the facts. For nine systems the entry points were picked by hand, standing in for the
model. Everything else was traced from the flows in `.archdoc/model.json`:

| System | Entry points (routes · pages · jobs) | Its slice reaches |
|---|---|---|
| Upload and processing | 1 · 1 · 6 | asset, metadata, media, storage, duplicate, ocr, person, album, shared-link, workflow, user, map; Assets, Search, People, Albums |
| People and faces | 23 · 3 · 6 | person, face, cluster-group, machine-learning, search, media, asset, user; People, Assets, Users |
| Search | 10 · 3 · 4 | search, smart-info, ocr, machine-learning, person, asset; Search, Assets, People, Tags, Albums |
| Albums and sharing | 31 · 8 · 2 | album, shared-link, partner, activity, notification, email, asset, user; Albums, Sharing, Users, Assets |
| Sign-in and access | 32 · 6 · 1 | auth, oauth, session, api-key, user, telemetry; Users |
| External libraries | 9 · 4 · 8 | library, storage, asset, workflow, user; Libraries, Assets, Users |
| Workflows and plugins | 13 · 2 · 1 | workflow, plugin; Workflows, Assets |
| Trash and deletion | 4 · 1 · 4 | trash, asset, stack, move, storage, user; Assets, Tags, Users |
| Mobile sync | 4 · 0 · 0 | sync, session, middleware; Users |

**What it shows:**

1. **The slices are recognisable.** *People and faces* reaches the machine-learning service, the
   face-vector search and person thumbnails, and borrows assets and users. That is what a person who
   knows Immich would draw.
2. **Plumbing is everywhere.** `job` appears in 7 of the 9 systems, `crypto`, `asset` and `user` in 6,
   `notification` and `websocket` in 5. Without the own, borrowed and plumbing rule of §3.6, every
   system would look like the whole.
3. **A slice is only as good as the flows.** *Mobile sync* traces to three components and two tables,
   yet its stream reads almost every table the phone mirrors. The queries sit past where its flows
   are cut. That is fact work for the sync service, and a reason to say "traced so far" rather than
   imply completeness.
4. **An engine defect, found on the way.** Names of Kysely common table expressions (`.with('cte', …)`,
   `'shared'`, `'mapping'`) are read as tables, and appear as participants in flows
   (`server/src/repositories/duplicate.repository.ts:197`, `person.repository.ts:515`, `:531`).
   → the engine's `.claude/NOTES.md`.

The script is kept with the experiment, `docs/experiments/2026-10-30-immich-target/systems.py`.

### 4.9 A review by Gemini — 30 Oct

The user had Gemini review this plan. Its reading came from an earlier version, before §1.2–§1.3
and §4.6–§4.8. What it adds, and what it does not:

**Taken:**

- **Identity has to live in a committed file.** `history.db` is a local cache and git is the archive
  (the engine's package map). If concepts' and systems' identities, and the remembered claims, lived
  only there, CI, the hosted platform and a teammate's machine would each invent their own concepts,
  and keeping up would break. They belong in `.archdoc/`, committed beside `model.json`. Gemini
  proposed `concepts.yaml`; YAML is what people write in archdoc (`rules.yaml`, `layout.yaml`), so this
  is machine-written JSON, its name decided in phase 1.
- **The hand trial's own cost is a warning.** §4.6 took Claude about forty file reads over many tool
  calls. In the product that is an agentic run. Phase 0c measures it in steps, tokens and money per
  subject, against the structure-only run.
- **Corrections from the app.** The app already appends to `rules.yaml` (the surface's C-2), so §12's
  question 5 leans yes: correct a concept or a system in the app, and it is written as a rule.
- **Agents.** Interpretations reach MCP clients with their marks; the skill in `skills/archdoc/`
  changes with them.

**Already covered** (Gemini lacked the context): cost control — the dry run, the cost shown before,
consent, and a run that never sends more than was agreed, since 23 Oct; a verified badge with its
citation — the truth-state legend and the citations the app shows; timelines and waterfalls as
future work, with their data source named (§5.3); an early user study (§8, the comprehension pilot).

**Not taken, for now:**

- **Building the concept file and a rule engine first.** That puts infrastructure ahead of evidence
  that the interpretation is worth having. Phases 0b and 0c come first; the storage is designed in
  phase 1, once 0c says go. Migration tooling waits until a project has concepts to migrate.
- **Its biggest risk**, "deterministic rule logic that can be trusted without human oversight".
  The rules are the fallback, and the checks are simple: resolve, partition, contiguity. §4.7
  showed the live risk is elsewhere: whether the interpretation reads well.

### 4.10 The target picture — 30 Oct

Phase 0b, done: *Immich, explained* — https://claude.ai/artifact/Xs1dQGRhe7qxkpe3KgTsdj, kept in
`docs/experiments/2026-10-30-immich-target/`. It is §4.6 again with everything since applied, and it
is what the product is built towards:

- **Part one, C4:** the system context and the containers, in C4's notation: people, system and
  external systems in C4's colours, element types and technology in brackets, a key. The containers
  keep §4.6's point of view as two bands, *now* and *later*, labelled as an addition to C4.
- **Part two, how the whole works:** the systems map (§3.6); three sequence diagrams for the whole —
  the upload request, the pipeline after it, a smart search — with `alt` and `par` fragments and
  numbered steps; a conceptual entity diagram in crow's-foot notation, eleven entities over 52
  tables, ownership written inside the boxes instead of drawn; the asset's lifecycle; the user's
  view, eight screens with what each shows, what it loads and which system it belongs to.
- **Part three, one system in depth:** *People and faces* — its own parts, borrowed parts at its
  edge, plumbing in a note; and its sequence, *how a face becomes a person*.
- **Every view** is a question as its title, a walkthrough that says what to look at first, the
  diagram, and its evidence folded underneath (§6.1).

The sequences, the entity diagram and the systems map were generated from archdoc's facts by a script.
The C4 diagrams, the lifecycle and the system in depth were drawn by hand. What a generator would
need to draw them is part of phase 2's and phase 4's work. The C4 part holds two of C4's levels
only (§4.11). One claim was corrected while making it:
the walkthrough first said nothing about your photos leaves the machine, but map-tile requests reveal
the areas you look at. One finding is new: machine learning only turns a face into a vector, and
deciding who it is happens in Postgres, as a nearest-vector query that waits for enough similar faces.

### 4.11 The user's questions on the target picture — 30 Oct

Phase 0c is on hold until these are settled. The user's reading: "what is being shown there is really
good, it kind of matches what I wanted, still some details."

**Why only two C4 levels?** Partly by choice, partly a gap. C4 defines four levels — context,
containers, components, code — and three supplementary diagrams — the system landscape, dynamic and
deployment. For Immich:

| C4 diagram | In the target picture | Why |
|---|---|---|
| Context | Yes | — |
| Containers | Yes | — |
| Components | **No** | The server has 122 components. A readable component diagram needs them grouped into areas first, and that grouping, the interpretation §3.2 proposes, was not done by hand. It should be: it is the level C4 users look at most after containers |
| Code | No, by design | Out of scope (`vision.md` §2.3), and C4 itself calls it optional, best left to an IDE |
| System landscape | No | It is for several systems; Immich is one repository. archdoc's System map is the landscape when there are several |
| Dynamic | Not in C4's form | The sequences say the same thing. A C4 dynamic diagram, numbered arrows drawn on the container diagram, would show the upload's path in C4's own form |
| Deployment | **No** | A gap. Compose describes one host with four containers and two volumes, enough for a deployment diagram |

So the C4 part of the target picture should gain the components (as areas), a dynamic diagram and a
deployment diagram. "C4 at the core" means the full set C4 defines, wherever the evidence supports
it.

**The systems (view 3).** "A really good implementation. This feature is something I didn't know how
to articulate." It may need improvement, which more testing will show.

**Does it describe the whole of Immich?** The user cannot judge, not knowing Immich. That is exactly
the reader archdoc is for, so archdoc has to answer this itself. §3.6's coverage check does: every
entry point belongs to a system or is listed as unassigned. Measured on the ten systems:

| | Covered | Of |
|---|---|---|
| API routes | 143 | 304 |
| Pages | 36 | 55 |
| Jobs | 32 | 66 |
| CLI commands | 0 | 17 |

About half. The unassigned entry points name the missing systems themselves:

- **Administration:** 42 admin routes, 12 admin pages, user management, settings and queues.
- **Server upkeep:** integrity checks (10 jobs), database backup, file migrations, the version check,
  maintenance mode.
- **Memories:** 9 routes and the jobs that generate them.
- **Tags:** 10 routes.
- **Notifications and email.**
- **Your account:** user routes and settings.
- **The command line:** two different ones. The server's admin commands (`grant-admin`,
  `reset-admin-password`, maintenance mode) and the CLI client's (`upload`, `login`).
- **Asset routes** outside upload: editing, details, bulk changes.

So the picture describes what Immich is *for* well and leaves out much of what it takes to *run* it.
**Coverage becomes part of every systems map**: the share covered, and what is not, by group, so
the reader knows how much of the program they are seeing.

**The user's view, for something without screens.** The user is not sure yet what this view should
be, and asks that it work for a backend service or a script too. Proposed, to keep in mind: the view
is **how the thing is used, as whoever uses it sees it**. Its form follows the entry points the facts
show:

| The project has | Who uses it | The view shows |
|---|---|---|
| Pages | A person, in a browser or app | The screens: what each shows, what it lets them do, where it leads |
| HTTP routes without pages | A developer or another service | The API by capability: what a client can do, what it must send, what it gets back, the usual order of calls |
| Commands | An operator at a terminal | The commands: what each does, its inputs, what it prints or changes |
| A script's `main` | Whoever runs it | What you give it (arguments, environment, files), what it gives back, what it touches on the way |
| An exported API | A programmer | The library's surface: the few calls that matter and how they combine |
| Jobs on a schedule or queue | Nobody directly | What triggers it, what it does, what it emits |

Immich has four faces at once: the web and mobile screens; its public REST API, which third parties
use through the OpenAPI spec; the server's admin commands; and the CLI client. The target picture
showed the first only. → §12, question 6.

### 4.12 The target picture, second round — 30 Oct

The user's go-ahead: "one more round on Immich with those improvements." Same link, version 2; round
one kept beside it in `docs/experiments/2026-10-30-immich-target/`. What changed:

- **C4, every diagram the evidence supports.** Five, up from two:
  - *Components* (view 3): the server's 75 components in ten areas, plus two bands that every area
    relies on. The arrows between areas are derived from archdoc's uses: 298 uses cross from one area
    to another, and only the pairs with two or more are drawn.
  - *Dynamic* (view 4): an upload numbered across the containers.
  - *Deployment* (view 5): one Docker host, four containers, the two folders that hold everything,
    and the optional GPUs.

  The landscape does not apply to one repository, and the code level is left to the code.
- **Systems to full coverage.** Fifteen systems, up from ten, with coverage shown under the map:
  every page, job and command, and 295 of 304 routes. The nine routes left are named, with the
  reason: three belong to the machine-learning service itself, and six let a client discover and
  theme the server.
- **The usage view with all four faces** (view 12): the screens; the API as a developer sees it, with
  its 274 operations in seven groups, its three ways to authenticate, and the CLI's upload as the usual
  order of calls; and the two command lines, with archdoc's own summaries for every command.

**Found on the way:**

- **Accounts and access is a hub.** Every area of the server calls it, so access is decided in one
  place. The component view draws it as a band rather than as a dozen arrows. This is an editorial
  choice an architect makes, and the data supports it.
- **The job worker reaches your phone through Valkey.** The worker runs a websocket adapter backed by
  Valkey, so "photo ready" goes from the worker through the queue to the API's socket (view 4). This
  is read from the adapter's set-up, not from a traced flow.
- **Two engine findings**, sent to the engine's `.claude/NOTES.md`:
  - Folder-named components (`controllers`, `services`, `repositories`, `dtos`) are barrel files.
    Their imports read as every domain component being "used" by plumbing.
  - The mobile app's Dart packages are not listed among its dependencies, so `drift` is missing.
- **A rendering defect in the page itself**, fixed: CSS `text-anchor` overrode the SVG attribute, so
  every left- or right-aligned label had been centred since round one.

### 4.13 The reaction to round two, and Gemini's second review — 30 Oct

**The user:** "I like what I'm seeing, this is really solving questions people will have when they
can't catch up with what AI is doing." There is still room for improvement, so more testing comes
first. **Phase 0c stays on hold.**

**A new idea from the user:** the platform's search and questions feature could answer with a
complete response built from these diagrams. "I think we have almost all things needed for that."
→ §5.4.

**Gemini reviewed the plan again** after §4.10–§4.12. What it adds:

- **Fix the parser defects before 0c.** Taken, in part. The common-table-expression tables and the
  barrel-file uses distort exactly what a model would be given in 0c: tables that do not exist, and
  uses that are not real. They are fixed first (phase 0, "before 0c"). The missing Dart packages
  matter less, and wait.
- **A numeric rule for when an area becomes a band.** Tested on Immich, and it does not hold as
  proposed. Gemini's rule was "used by more than 70% of the other areas, and uses none of them":
  - *Accounts and access* is used by all ten other areas, but it uses three of them, so the rule
    rejects it.
  - Dropping the second condition is no better. *Library and media* is used by nine of ten, so it
    would become a band too, when it is the centre of the domain.
  - How concentrated the incoming uses are doesn't separate them either. Into Accounts, `auth` and
    `user` take most of them (26 and 17 of 44); into Library, `asset` takes 13 of 17.

  The difference is in meaning, not in numbers. Areas use Accounts to learn *who is calling*: 32 of
  the 54 services import the caller's identity, `AuthDto`. They use Library for *what it holds*. So
  the rule decides only who is a **candidate**: an area used by at least 70% of the others. Whether a
  candidate is cross-cutting or the centre of the domain is a **classification** (§3.2) from a closed
  list, remembered and correctable like any other claim. That answers Gemini's own worry that bands
  would change from run to run. Without a model, nothing becomes a band; the heavy arrows are
  simply drawn.
- **Seeds for open questions**, recorded in §12:
  - Surprises limited to architectural violations.
  - Concepts kept per service, while systems span repositories.
  - Systems overlap and never nest, linked by what one sets off in another.
  - C4 and the deeper views as tabs on the same selection.
  - §3.5 adopted, but only for queue and event hand-offs.
- **Gates for 0c, as numbers.** Gemini cites "the quantitative criteria in Section 8", but §8 has
  none; that was read in. It suggests: the same answer across three runs, under $0.50 a run, and
  repairs succeeding more than 90% of the time. A good start, and set when 0c is planned. The cost
  gate depends on whether the model reads code: §4.6 needed about forty file reads (§4.9).
- **"Proceed directly to Phase 0c."** Not taken: the user holds it until more testing is done.

### 4.14 More testing: a 21-line script and eleven services — 30 Oct

The target picture made by hand for two subjects unlike Immich, kept in
`docs/experiments/2026-10-30-more-subjects/`:

- *small-script, explained* — https://claude.ai/artifact/VcavvuEhjE5EkXevpN97oz: one Python file of 21
  lines that converts a CSV of amounts with rates from an exchange-rate API.
- *Petclinic Microservices, explained* — https://claude.ai/artifact/GqeUAfZ9m2RB46BzXzCNU4: eleven
  containers in one repository, three business services, a gateway, an AI assistant, six platform
  services.

**What held across all three subjects:**

- **One page, one skeleton, at every size.** The thesis; C4 as far as the evidence goes; systems
  when there is more than one; sequences; data; lifecycles where something changes state; the usage
  view's faces; a professional's review; and what archdoc says today. Size changed which views
  appear, never the standard.
- **Bands carry the point of view.** They appeared on all three subjects: *now* and *later* on Immich's
  containers; Accounts and access as a band in Immich's components; *the clinic* and *the platform*
  in petclinic. It is the most reusable editorial device found so far.
- **The review is where the judgement shows.** "What an architect would point out" came naturally on
  every subject, and it is the part a developer who cannot keep up most needs. It mixes what the
  code proves with questions the code cannot settle, marked as such.

**From the script — the small end:**

- **"Views left out, and why" is a view.** Listing containers, components, deployment, systems,
  entities and lifecycle with one line each on why there is nothing to draw tells the reader they
  have seen everything. It does for a small program what coverage does for a large one (§3.6).
- **For a script, the usage view is its contract:** what you run, what you give it, what you get
  back, what it touches, what it needs. That confirms §4.11's proposal for something without screens.
- **Data flow, not an entity diagram.** A script that stores nothing has data moving through it: two
  inputs joined on a currency code, one output.
- **What it assumes is most of the value.** For 21 lines the architecture is obvious. What a
  professional adds is what the code takes for granted: an argument is required, every currency must
  be in the answer, there is no timeout, no key is sent. It also asks one question the code cannot
  answer: which currency the results are in.
- **C4 has no element for a file.** The script's input had to be drawn as a file outside C4's
  vocabulary. archdoc's C4 needs a data-source element for programs whose world is files.
- **The fact work is cheap:** the script's arguments, the files it opens, the columns it reads, what
  it prints, whether a request has a timeout.

**From petclinic — across services:**

- **Systems span services, as §3.6 predicted.** *Owners and pets* is owned by customers-service, but
  its main page is built by the gateway and borrows visits. *The assistant* lives in genai-service,
  borrows from two services and writes to one.
- **Components only where they are earned.** One container of eleven, the assistant, was large
  enough for a component diagram. That is §2.6 of the vision applied per container.
- **The C4 dynamic diagram suits the platform.** Sequences told the business flows; the dynamic
  diagram told how a service finds its settings and its peers. Each form has its own job.
- **A reference across databases is a finding archdoc can derive.** `visits.pet_id` is indexed but has
  no foreign key, and `pets` lives in another service's database. A column named for a table in
  another service, with no constraint, is a rule over facts archdoc already has.
- **Operators are a face of their own.** The consoles (Eureka, Spring Boot Admin, Zipkin, Prometheus,
  Grafana) are known images with known ports. The usage view gains a third kind of user beside
  people using the product and clients calling its API.
- **The review found what matters:** no sign-in anywhere while an AI can write to the records; the
  assistant's vets come from a snapshot shipped in the service; one chat memory for everyone, a
  question the code alone cannot settle; configuration that lives in another repository.

**The most important finding of the round: two of archdoc's facts mislead.**

- **A call that always happens is missing, silently.** genai-service calls customers-service on
  every question about owners, but it finds the address at run time
  (`discoveryClient.getInstances("customers-service")`). archdoc draws no arrow, and does not list
  the call as unresolved either, so the gap is invisible. That breaks the promise of §3.1: what
  archdoc cannot see, it says.
- **A call that almost never happens is drawn.** genai-service → vets-service is cited at a real
  line, but the line runs only when a file that ships with the service is missing. It is proven at
  a line, yet it does not happen.

"Proven at a line" says a call *exists*, not that it *runs*. Edges need a condition: **always**,
**conditional** (inside a branch, with the condition cited), or **fallback**. Most of that is
fact work, the branch around the call. Naming the condition in words is interpretation. → the
engine's notes; §12, question 12.


### 4.15 Phase 0c: the interpretation, asked of a model — 30 Oct

The user's call, before anything was sent: not Opus. This step runs on every update, so it has to
be cheap, and its cost should be measured, not assumed. The two cheaper tiers were run side by side
(`docs/experiments/2026-10-30-phase-0c/`):

- **Models:** Claude Sonnet 5.5 at medium effort, and Claude Haiku 5.5.
- **Input:** archdoc's facts only, built with the fixed engine and written nowhere. That is names,
  routes with their summaries, tables, flows, and the twelve widest flows step by step. Never code.
- **Subjects:** Immich and spring-petclinic-microservices, two runs each.
- **Checking:** every answer checked by `checks.py`, with one repair round carrying the checker's
  findings.
- **Cost:** eight runs, **$0.89**.

| | Haiku 5.5 | Sonnet 5.5 |
|---|---|---|
| Cost of one Immich run | $0.008–$0.034 | $0.20–$0.58 |
| Cost of one petclinic run | $0.006 | $0.02–$0.05 |
| Checks pass on the first try | 1 of 4 | 2 of 4 |
| Checks pass after one repair | 4 of 4 | 3 of 4 |
| Same answer twice, Immich: systems / concepts / areas | 0.41 / 0.27 / 0.26 | 0.46 / 0.65 / — |
| Same answer twice, petclinic | 1.0 on all three | 1.0 on all three |
| Agreement with the hand-made concepts (Immich, 52 tables) | 0.66 / 0.41 | 0.79 / 0.62 |

Agreement and stability are the share of pairs grouped together in one answer that the other also
groups together; 1.0 is the same grouping. Sonnet's second Immich run named the container
`immich-server` where its id is `svc:immich-server`, so its areas could not be compared, and the
repair did not fix that.

**What it shows:**

1. **The checks and one repair work.** Five of eight first answers failed, nearly all on format:
   `table:owners` for `owners`, a container's name for its id, a scenario on a flow whose steps were
   not given. After one repair, seven of eight passed. The repair round belongs in the product.
2. **Small systems are stable; large ones are not, in one shot.** Petclinic came out the same
   twice on both models. Immich did not: Haiku grouped its tables almost differently each time
   (0.27). §3.4 is confirmed. For a system of Immich's size, concepts and areas must be kept and
   new facts placed among them, not regrouped on each run. A rule can seed the first grouping, such
   as table-name prefixes, and the model names and merges it, which narrows what can vary.
3. **Systems cannot be chosen by listing entry points.** The models assigned 71 to 109 of
   Immich's 442 entry points; nobody lists four hundred ids. §3.6's candidates by rule must come
   first: entry points grouped by path prefix and handling component. The model then names, merges
   and splits groups, never individual ids.
4. **Facts alone give a sound inventory, not an architect's point of view.** All four theses say
   "a monorepo built around one NestJS server". None reaches "an ingestion pipeline with a gallery on
   top", because the job chain that shows the pipeline is not in the facts (§4.2), and the models did
   not read code. The concepts were close to the hand-made ones: Sonnet 0.79.
5. **The reviews are useful from facts alone, Sonnet's especially:**
   - `BaseService` couples everything.
   - Maintenance mode duplicates routes.
   - The mobile app appears to be mid-migration to a new data layer (`drift-album` beside
     `album`). This is true, and the hand-made pages missed it.
   - PUT and PATCH duplicate the same operations.
   - The audit tables back the sync stream.

   Haiku found petclinic's cross-database `pet_id` on its own.
6. **"Proven" is not checked.** Sonnet marked the audit-tables point "proven", but it was an
   inference. The checker verifies that a citation resolves, not that the facts cited establish the
   claim. The label needs a rule of its own, or should be left out of what the model decides.
7. **The tiers split by job.** Haiku is about twenty times cheaper and good enough for what is
   mechanical: partitions of small sets, placing a new fact among existing concepts. Sonnet is
   steadier and judges better: the thesis, the review, the first grouping of a large system.
   Opus was not needed for anything measured here.

**Verdict: go, agreed 31 Oct,** with the changes 2 and 3 make to phase 1. Keep identity and
placement; seed groupings and systems by rule; let the model name, merge and judge. The user added a
condition: the same answers for cents, not dollars (§9). Phase 0d measures that. The with-code run is
still untested. It is what can reach the point of view of item 4, and it decides the egress question
of §9. Spent so far on phase 0c: $0.89.
### 4.16 Phase 0d: the same answers, for cents — 31 Oct

The user's condition on the go: the same answers for cents, not dollars (§9). The harness of 0c was
rebuilt the way §9 says brings the cost down (`docs/experiments/2026-10-31-phase-0d/`):

- **Rules seed the groupings.** A table and its audit table make one seed. Each component of the
  largest container is a seed. Entry points are seeded by first path segment (routes, pages), by
  handling class (jobs) and by file (commands). Immich has 52 table seeds, 75 component seeds and 114
  entry-point seeds for its 442 entry points.
- **Stage 1, Haiku:** names and merges the seeds into concepts, areas and systems. It never splits a
  seed, so the partitions hold by construction.
- **Stage 2, Sonnet:** writes the thesis, up to three scenarios and the review from a summary of
  stage 1's groups. The summary gives what each system's flows reach, which jobs queue which, the most
  used components, and four flows step by step. Review points are an observation or a question;
  "proven" is no longer the model's to say (§4.15, item 6).
- **The code variant:** stage 2 also gets code archdoc picks by rule, under a budget of characters.
  First comes the code where archdoc's facts stop. The rule learns the call that hands work on, at
  the sites archdoc followed (in Immich, `this.jobRepository.queue`), and shows where the same call
  appears unfollowed. Then come the hand-offs it followed, then the handler of each large system's
  widest flow. On Immich that is 60 snippets, 30,000 characters.
- **No caching and no repair round.** Each call is sent once. What is mechanical is fixed in code and
  recorded: an id normalised, a citation that does not resolve dropped, a group the model left out
  placed by the rule.

**Thirteen calls, $0.316 in all.** A first read is stage 1 plus stage 2:

| A first read | 0c, one Sonnet call | 0d, facts | 0d, with code | Target (§9) |
|---|---|---|---|---|
| Immich | $0.20–$0.58 | $0.046–$0.053 | $0.080–$0.088 | under $0.15 |
| petclinic | $0.02–$0.05 | $0.020 | $0.025 | under $0.02 |
| small-script | not run | $0.008 | $0.011 | under $0.01 |

| Immich, stage 1 | 0c Haiku | 0c Sonnet | 0d, Haiku over seeds |
|---|---|---|---|
| Entry points placed in a system | 71–74 of 442 | 94–109 of 442 | all 442 (114 of 114 seeds) |
| The same twice: concepts / areas / systems | 0.27 / 0.26 / 0.41 | 0.65 / n.a. / 0.46 | 0.63 / 0.45 / 0.43 |
| Against the hand-made answers: concepts | 0.41–0.66 | 0.62–0.79 | 0.57–0.71 |
| Against the hand-made answers: systems | 0.15–0.19 | 0.18 | 0.22–0.48 |
| Against the hand-made answers: areas | 0.26–0.29 | 0.23 | 0.31–0.41 |

**What it shows:**

1. **A large repository's first read costs cents.** Immich costs 5¢ from facts and 8–9¢ with code:
   four to seven times less than 0c's Sonnet run, with better answers. Sonnet reads 11,000–29,000
   tokens instead of 98,000 and writes about 2,000 instead of 14,000. Haiku's stage costs under a cent.
2. **Small subjects meet a floor: Sonnet's answer itself.** About a thousand tokens of answer is
   about 1¢. With code, petclinic ($0.025) and the small script ($0.011) missed their targets by
   fractions of a cent. Either Haiku writes stage 2 for small subjects, which is untested, or the
   targets for small and medium are a few cents.
3. **Seeds fix coverage and steady the groupings.** Every entry point is in a system. Concepts came
   back the same at 0.63 (0c's Haiku: 0.27) and areas at 0.45 (0.26). Agreement with the hand-made
   answers rose on every count. Haiku over seeds matches 0c's Sonnet on concepts and beats it on
   systems and areas, for under a cent.
4. **Systems still vary.** Run A drew fifteen systems by purpose. Run B drew seven, by container:
   "Web app", "Photo API server". Both put every job into one "Background processing". The next
   rule: seeds that already span kinds. Routes and jobs would be seeded by the component that handles
   them, and pages joined to the routes they name, so a system cannot be drawn by container. A check
   would flag a system drawn from one container when others serve its purpose. **Done 1 Nov (§4.17):**
   no system drawn by container in three runs.
5. **Code picked by rule reaches the architect's point of view.** Both code runs on Immich got
   there: "a chain of small queue-driven stages does the processing", and "behaves like a pipeline
   driven by queue hand-offs". The review found:
   - the central follow-up switch in `job.service.ts`;
   - cron jobs guarded by a database lock, which matters once there are several servers;
   - e-mail queued and de-duplicated.

   On the small script, code turned "the facts show no internal structure" into a concrete review:
   no timeout, no input validation, a base currency never stated. Every code citation resolved.
6. **Facts alone improved too.** The job chain, which jobs queue which, comes from the jobs' own flows.
   Shown as its own section, it moved the facts-only thesis to "fans out into chained background
   jobs". Every fact the engine adds is code the model does not need: following `onDone` (§4.2) would
   put the pipeline itself in the facts. **Done 1 Nov (§4.19).**
7. **No repair round was needed.** In thirteen calls, everything was fixed in code: three citations
   dropped, one review point with them, seven area ids invented for petclinic, which has no areas, and
   two scenarios asked of a script with no flow.
8. **What leaves is known before it is sent.** The code variant records the exact files and lines
   sent. The dry run can list them, which gives §9's code egress class something concrete to consent
   to.

**Agreed 1 Nov: this pipeline is phase 1's design.** Rules seed, Haiku names and merges, Sonnet judges
over a summary, and code is picked by rule under a budget. Still open: seeds that span kinds (item 4,
done 1 Nov in §4.17);
Haiku for stage 2 on small subjects (item 2); consent for sending code; and the cost of an update,
which placement is meant to keep near zero and which is not measured yet.

### 4.17 Phase 0d, round 2: systems that span kinds — 1 Nov

The user agreed that 0d's pipeline is phase 1's design, and asked for §4.16's item 4 next: systems drawn by
container. One small paid round ran on Immich: four calls, $0.070
(`docs/experiments/2026-11-01-phase-0d-round-2/`). It made three changes and kept the rest of round 1:

- **Seeds that span kinds.** Entry-point seeds are joined by two rules:
  - **Routes and jobs** handled by the same component become one seed. This is proven: the component holds
    their handlers.
    - A role keeps routes apart: `/admin/users` stays apart from `/users`.
    - Jobs join the routes without a role.
    - Nothing joins through a layer, a component with four or more seeds of one kind. So a `controllers`
      folder cannot fold every route into one seed.
  - **Pages** join the routes that name the same resource: `/albums` with `/api/albums`, `/memory` with
    `/api/memories`. This applies only where the pages' container is proven to call the routes' container's
    API. It is derived, by name: archdoc does not yet trace a page to the routes it calls.
  - **Commands** stay by file. Their folder says little about their purpose, and the model cannot split a
    seed.

  Immich goes from 114 entry seeds to 79. Of its 55 pages, 30 now share a seed with routes, and so do 44
  of its 66 jobs.
- **One sentence in stage 1's prompt:** name a system for what it is for, never for where it runs or how
  it starts.
- **A check, which flags and changes nothing:** it flags a system that holds half or more of a
  container's entry seeds. It also flags a system made of one kind that holds half or more of that kind's
  seeds. Either applies only when that half is eight seeds or more.

| Immich, stage 1 | Round 1, two runs | Round 2, three runs |
|---|---|---|
| Entry-point seeds | 114 | 79 |
| The seeds' purity against the hand-made systems | 0.965 | 0.942 |
| The seeds alone, as systems, against the hand-made ones | 0.28 | 0.35 |
| The same twice: systems | 0.43 | 0.54–0.73 |
| The same twice: concepts / areas (their seeds unchanged) | 0.63 / 0.45 | 0.62–0.81 / 0.33–0.43 |
| Against the hand-made answers: systems | 0.22–0.48 | 0.55–0.57 |
| Systems drawn by container | two, in run B | none |
| A first read from facts | $0.046–$0.053 | $0.053 |

**What it shows:**

1. **Systems hold.** No run drew one by container. The jobs went into the systems they serve: faces with
   people, the trash jobs with the trash routes, library scans with libraries. Agreement with the
   hand-made answer is about the same in all three runs (0.55–0.57); in round 1 it ranged from 0.22 to
   0.48. Part of the gain comes from the seeds themselves, which are fewer and larger: the seeds alone
   rose from 0.28 to 0.35. The model adds the rest.
2. **The joins rarely disagree with the hand-made answer.** Purity fell from 0.965 to 0.942.
   - The first version of the rule, without roles, fell to 0.901. It joined `/admin/users` with `/users`,
     which the hand-made answer keeps apart: one belongs to the administrator, the other to the user.
   - With roles, what stays mixed is mostly upkeep jobs joined to their component's routes, such as the
     integrity checks with `/admin/integrity`. An architect might group those the same way.
3. **The check catches the one kind still drawn as a system: the command line.** Two of three runs made
   the server's commands one system ("Server command-line tools"). archdoc traces no flow from a command,
   so nothing joins a command to what it serves.
   - As first written, the check also flagged "Accounts and sign-in", which holds five commands among its
     routes and pages: a grouping by purpose. After the run, the check was narrowed to systems made of
     one kind, and the flags were recomputed from the saved answers.
   - The fix belongs in the engine. If it traced commands' flows as it traces routes and jobs, commands
     would join by component, like jobs.
4. **The reader's answer improved with it.** Both of round 1's stage-2 answers spent a review point on
   the systems overlapping: "the same upload route appears under the API server, web app and CLI". That
   was a symptom of systems drawn by container, and the point is gone. In its place are two findings:
   - the OAuth callback fetches a profile picture from an address computed at run time, which is worth
     checking for server-side request forgery;
   - the cluster-group feature crosses sign-in, albums and faces.

   The cost is the same as round 1's: 4.4¢.
5. **Areas are now the weakest grouping.** This round did not touch them. They came back the same at
   0.33–0.43, and agree with the hand-made answer at 0.29–0.41. Concepts vary as before (0.62–0.81).

**Proposed:** the joined seeds and the check become phase 1's rules. Still open:

- **Engine work:** trace commands' flows. Trace a page to the routes it calls through the generated
  client, which would turn the join by name into a proven one. **Done 1 Nov (§4.18).**
- **Areas:** a rule for their seeds. **Done 1 Nov (§4.18).**
- **What a flag does in phase 1:** a mark on the system, or one repair by Haiku for under a cent.

Petclinic was not run again. Its seeds changed too, from 8 to 5, because one service's routes joined
through its web component; its systems were already steady at 0.98.

### 4.18 Phase 0d, round 3: the engine's new facts, and seeds for areas — 1 Nov

The user asked for both of §4.17's next steps: the engine work, and a rule for areas. One paid round
ran on Immich: three stage-1 calls, $0.022 (`docs/experiments/2026-11-01-phase-0d-round-3/`).

**The engine** (`../archdoc`, commit `b47360b`, on develop, not pushed). No other subject changed.

- **Commands:** a command a class runs is now followed from its run method, as a route is from its
  handler. Immich's 13 server commands now reach the tables they change, through `CliService`.
- **Pages:** a page's flow is now the routes it calls through a generated client.
  - The chain: the client names each function after an operation's `operationId`, and the operation is
    a route the server declares.
  - Each step cites the call. Where the call is not inside a function, it cites the import, and names
    the operation's line either way.
  - Only a page's own files are read; the components it uses are shared between pages.
  - Immich: 31 of 55 pages, through `@immich/sdk`.

**What a page calls is not always what it is for.** Most of the calls confirm the joins by name:
albums, people, search, tags, workflows, queues and auth. But a page that makes one call often makes
it for something incidental:

- `/locked` calls an auth route;
- `/partners` calls a users route;
- `/` calls the backup routes.

The hand-made answer files all three elsewhere. Since the model cannot split a seed, calls join a
page only where nothing else does. A page with no name match joins the routes it calls when all of
two or more calls go to one seed; on Immich that is only `/admin/system-settings` with
`system-config`. Everything else a page calls goes to the model as a fact: "its pages also call
routes of e34, e20, e37".

**The seeds:**

- **Commands** join a component when exactly one handles routes or jobs, counting the command's own
  component and those its flow reaches. An operator runs them, so they join the administrators' routes
  where there are any.
  - `grant-admin`, `revoke-admin` and `list-users` join `/admin/users`; `version` joins the version
    check.
  - The other commands reach two or more such components and stay by file; the model sees what they
    reach.
- **Area seeds:**
  - The plumbing is one seed. It holds the parts that handle no entry point and that either a quarter
    of the others use or use a quarter of the others: the engine's shared and wiring parts (F-10). It
    also holds parts nothing uses, which are where a process starts.
  - Parts whose entry points are in one seed join: `asset` and `video-stream`.
  - A part with no entry point that only one seed uses joins that seed: `hls` into `asset`, and five
    parts into the plumbing.

  Immich's 75 components make 60 seeds. The plumbing seed holds 14, all plumbing in the hand-made
  answer too except one: `access`, a permission checker it files under accounts.

| Immich, stage 1 | Round 2 | Round 3 |
|---|---|---|
| Entry-point seeds; their purity against the hand-made systems | 79; 0.942 | 75; 0.942 |
| Systems drawn by container or kind | the command line, in two of three runs | none |
| The same twice: systems | 0.54–0.73 | 0.53–0.70 |
| Against the hand-made answers: systems | 0.55–0.57 | 0.58–0.61 |
| The same twice: areas | 0.33–0.43 | 0.45–0.73 |
| Against the hand-made answers: areas | 0.29–0.41 | 0.41–0.56 |
| Concepts: the same twice / against the hand-made answers (seeds unchanged) | 0.62–0.81 / 0.52–0.72 | 0.60–0.72 / 0.59–0.77 |
| Stage 1's cost | 0.9¢ | 0.7–0.8¢ |

**What it shows:**

1. **No system is drawn by container or by kind.** The command line, the one kind left in round 2,
   is gone from all three runs. Three commands are joined by their flows, and the model places the
   rest by what their flows reach. Systems also agree with the hand-made answer a little more
   (0.58–0.61).
2. **Areas improved the most.** Agreement with the hand-made answer rose from 0.29–0.41 to 0.41–0.56,
   and the areas came back the same at 0.45–0.73 instead of 0.33–0.43. Part of the gain comes from the
   seeds themselves: runs used to scatter the plumbing across "framework wiring", "accounts" and
   "server administration", and now it is one seed.
3. **Areas projected from systems are steadier, but further from the hand-made answer.** Projection
   uses no model: a part goes to the system that holds most of its entry points, and a part with none
   goes where its users went.
   - These areas come back the same at 0.68–0.77, but agree with the hand-made answer only at
     0.34–0.37.
   - The reason: systems split what the hand-made answer keeps as one area ("Library and media" holds
     upload, browsing and trash), and give 13–18 areas instead of 6–12.
   - On round 2's answers, before the area seeds, projection had been steadier and about as close to
     the hand-made answer (0.37–0.39, against the model's 0.29–0.41).
   - It depends on the code being organised by feature. In 94–96% of Immich's parts with entry
     points, one system holds most of them. In a container organised by layer that share should be
     low, and projection would not apply.
4. **Stage 1 got cheaper:** 0.7–0.8¢ a run, from 0.9¢, because the seeds leave the model less to
   write.

**Proposed:** the command and page joins and the area seeds become phase 1's rules, with the model
merging the area seeds. Projection stays an option: free and the steadiest, for a reader who wants
areas to match the systems exactly. Still open:

- what a flag does (§4.17);
- `onDone`, the job chain (§4.2). **Done 1 Nov (§4.19).**
- the commands of the CLI package (`packages/cli`), which a builder declares with no method to follow.

### 4.19 The job chain in the facts — 1 Nov

The user asked for it after §4.18, once it was explained. The pipeline after an upload was missing
from the facts, so only the runs that sent code saw it (§4.16, items 5 and 6). The engine changed in
three ways (`../archdoc`, commit `b1ecca4`, on develop, not pushed):

- **The switch:** a job queued in a `switch` case now records the case. The job that case is for ends
  its flow with that step, matched by name and cited at the queue. For example, `onDone`'s case for
  thumbnails queues faces, smart search, OCR and video encoding.
- **Hand-offs past the cut:** the metadata job does about forty steps of work before its last line
  emits the event that queues the file move, so its flow used to be cut before that line. A cut flow
  now keeps what its handler hands on: the jobs it queues, and the events it emits along with what
  their listeners queue.
- **Self-calls that lead nowhere:** a call a class makes on itself is now kept only if it leads
  somewhere, as a plain function's already was. Half of the metadata flow had been `MediaRepository`
  calling its own number parsers.

Immich now has the pipeline in its facts, each link at a line:

> upload → metadata extraction → file move → thumbnails → faces (→ face recognition), video encoding
> (→ file deletion), OCR, smart search (→ duplicate detection)

Across Immich's 408 flows:

- 492 fewer steps;
- cut flows fell from 69 to 44;
- no flow lost a table or job it reached, and 18 more are reached.

Elsewhere, eShopOnWeb's eight one-arrow flows are gone: each was an endpoint calling its own
`HandleAsync`. Petclinic loses a validation helper. Immich's sync stream is still cut by depth.

**Not read: the switch's conditions.** Thumbnails follow the file move only for an upload or a copy,
and duplicate detection follows smart search only after an upload. Conditional edges are an open
engine item (found on petclinic, the engine's `.claude/NOTES.md`).

**The facts-only read, asked again (round 4, $0.0455,
`docs/experiments/2026-11-01-phase-0d-round-4/`).** The call reused round 3's stage-1 groups, because
the seeds were unchanged.

- **The thesis did not move:** "most heavy work runs as chained background jobs", about what it said
  before.
- **The model saw the pipeline.** It wrote a review point: "thumbnails queue face detection, video
  encoding, OCR and smart search, and metadata extraction leads back to thumbnails". But it cited bare
  job names, which are not ids, so the fixes dropped the point.

**The summary hid what the facts hold.** It gave the chain as a flat list of 38 lines without ids, so
the model had to assemble the path itself and had no ids to cite. Two free fixes, made after the call:

- **Bare names fixed in code:** the fixes turn a job's bare name into its id. On the same answer, the
  point now survives, cited to the three jobs.
- **The chain drawn as trees:** the summary shows the deepest chains of jobs, each drawn once with ids.
  Beside each job are the entry points that set it off: the upload starts the chain at metadata
  extraction. This adds about 700 tokens.

**With the trees, the facts-only read reached the shape (run T, $0.0458, no fixes needed).**

- **The thesis:** "Most behaviour is a thin controller-to-service-to-repository path that writes tables and
  then queues background jobs. Upload, thumbnails, faces, OCR, search and notifications are chains of those
  queued jobs."
- **A review point on the pipeline, cited to the jobs:** "a long chain of jobs, from library sync through
  sidecar, metadata, thumbnails, faces and recognition. A failure partway leaves an asset half processed. The
  facts do not show how retries or partial failure are handled."

This is close to what the runs with code said in round 1 ("a chain of small queue-driven stages does the
processing"), for 5¢ instead of 8–9¢: the engine's facts replaced the code that had shown it. It rests on
one call each way, so how much it varies between runs is not measured.

Two things this showed:

- **The upload scenario still ends at the first queued job:** "so heavy processing happens in the
  background". A scenario is told from one flow's steps, and the chain is not in them. The scenario could
  be given the chain its flow sets off.
- **A review point was spent on archdoc's own grouping:** "admin user routes appear in two systems". Round
  1 had points like it. Stage 2 could be told that the groupings are archdoc's, not the code's, and are
  not to be reviewed.

**Both fixes, tried (run S, $0.0497, no fixes needed).**

- **Background steps worked.** Each stepped flow now continues, numbered on, with what its queued jobs
  queue. The upload scenario follows the chain to the end: "metadata extraction leads to storage-template
  migration, then thumbnail generation. Thumbnail generation fans out into face detection (then facial
  recognition and person thumbnails), video encoding, OCR and smart search, which in turn queues duplicate
  detection".
  - The thesis sharpened: "Requests do the quick work and hand the rest to chains of background jobs".
  - The review gained an architect's point: thumbnails, and everything after them, are tied to the
    storage-template step.
- **The instruction not to review archdoc's grouping did not hold.** The point on routes in two systems
  came back. The cause is stage 1, which may place a seed in two systems, and the summary shows that
  plainly. Two ways out, neither tried:
  - the summary names a shared seed under one system, with "also serves" beside it;
  - the fixes drop a review point that rests only on entry points placed in several systems.

  The second could drop a real point about those routes.

### 4.20 Where phase 0d stopped — 1 Nov

The user stopped the testing here: "we are just doing test after test". Four rounds cost $0.549 in all:
$0.316, $0.070, $0.022 and $0.141.

**Where it stands, on Immich:**

- **Cost:** a first read from facts costs about 5¢: stage 1 about 0.8¢, stage 2 about 4.6–5¢. Phase 0c's
  single Sonnet call cost 20–58¢.
- **The facts-only read now reaches the architect's view without code.** Requests do the quick work and
  hand the rest to chains of background jobs. The upload scenario runs from the request to duplicate
  detection, and the review finds couplings in that chain.
- **Systems** are no longer drawn by container or by kind, and agree with the hand-made answer at
  0.58–0.61.
- **Areas** are seeded and agree at 0.41–0.56.
- **The engine** follows commands, the routes a page calls, and the job chain (`b47360b`, `b1ecca4`; on
  develop, not pushed).

**Left open, and not to be tested further for now:**

- review points on archdoc's own grouping; the remedy to try first is naming a shared seed under one
  system (§4.19);
- how much stage 2 varies between runs, since each of round 4's changes rests on one call;
- the cost of an update, which placement is meant to keep near zero;
- small subjects' floor of about 1¢;
- consent for sending code;
- what a flag does;
- the commands of the CLI package;
- conditional edges.

**What came next, 1–2 Nov:** the plan turned to the product. What is built, and in what order, is
`platform-plan.md` §9:

- **1 Nov:** four offerings, on one engine, one app and one platform pipeline.
- **2 Nov:** the first to build is hosted public, in the Dev Container, facts only, with this pipeline
  as the engine's step (§9.6).

§7's phases are not run as written.

---

## 5. The views

Two families (§1.2): C4 at the core, at industry standard; and the deeper views beneath it, in
Archify's vocabulary, for what archdoc can know. A few lenses apply across both.

### 5.1 C4, at industry standard

| View | C4 diagram | Today | To reach the standard |
|---|---|---|---|
| **System landscape** | Landscape | The System map: several repositories, links read from their manifests, cited at both ends | C4 notation; each system's purpose |
| **System context** | Context | Built: the system, its people and external systems | The purpose of each external system; user roles from auth |
| **Containers** | Container | Built, every value cited | A point of view — the *now* and *later* lanes of §4.6's first diagram; each container's responsibility in a line |
| **Components** | Component | Built from names and folders — 122 on Immich's server, too many for one picture | Areas (§3.2's grouping) as the readable level, 6–12 to a diagram; the components of one area beneath |
| **Dynamic** | Dynamic | A sequence per route, from the code (arc42 §6) | Key scenarios at container and component level, numbered as C4's dynamic diagrams are, crossing jobs and events (§4.2) |
| **Deployment** | Deployment | Compose is read; nothing is drawn | Deployment nodes from Compose; Kubernetes, Terraform and CloudFormation later |

Every C4 diagram carries what the C4 model asks of one: a title, a key, the element's type and
technology on every box, a label and technology on every arrow — so it reads as C4 to anyone who
knows C4. It is also exported as Structurizr DSL (§6.2), the format of C4's author.

### 5.2 Deeper, beneath C4

| View | The question | Archify | Beneath | Facts | Interpretation |
|---|---|---|---|---|---|
| **Sequence** | What happens, in what order, between the parts? | Sequence | Dynamic; any arrow between two parts | Flows: calls, queries, queued jobs, events | Which scenarios matter; each abstracted to 6–12 steps; fallbacks and async segments named |
| **How a section works** | What are this area's parts, and the path through them? | Architecture | Component | Components, uses, routes | The area's thesis; its main path; detail in cards |
| **Workflow** | How does a process move through its steps, gates and recovery? | Workflow | Container, for background work | Jobs, queues, events, schedules, CI files | Lanes and phases; retries and failure paths |
| **Domain model and ERD** | What does it hold, and how is it related? | Entity-relationship | Container, for a data store | Tables, columns, keys | Concepts above tables, drawn as a conceptual ERD in crow's-foot notation; each concept's tables beneath |
| **Data flow** | Where does data come from, how is it changed, where does it go? | Data flow | Container | Accesses, flows, outbound calls | Stages; what is personal or secret, and where it crosses a boundary |
| **Lifecycle** | What states can it pass through, and how does it end? | Lifecycle | Domain model | Enum values and where they are assigned — fact work (§4.4) | Transitions named; the main path, undo, terminal states |
| **The user's view** | What does the user see, and what can they do there? | — archdoc's own | Context: the person using the system | Pages and their routes; what each page loads and calls; links between pages | What each screen is for and what it shows, and how screens lead to each other |
| **Capability tree** | What does it do, organised? | Tree | Context | Routes, pages, commands, jobs | Capabilities named in the product's language |

**The user's view** is the one Archify has no type for, and it answers the user's own words: *how the
user interacts — what the user is seeing, not a click-by-click tutorial.* archdoc already reads the
pages of SvelteKit, Next.js, React Router, TanStack Router and Spring MVC, and the API calls in the
code; what a page fetches and which pages it links to are within reach. The interpretation explains
the screen — "the timeline: every photo you own, by date; from here you open one, select several,
or search" — cited to the page and the routes it calls.

**At two scopes.** Each deeper view is drawn for the whole project and for each system (§1.3): *how
People and faces works*, its sequences, its concepts, its screens. One more view comes with systems:
**the systems map**, which shows what systems the project has, what each is for, and which parts
each owns, borrows and shares (§3.6).

**Not by default:** class diagrams are C4's code level, out of scope (`vision.md` §2.3), drawn for one
component only when asked. Timelines and waterfalls need runtime traces (§5.3).

### 5.3 Across the views

Lenses that apply to any view rather than being one:

- **Change** — what a commit or pull request did, told in the concepts of the views (§3.4).
- **Surprises** — what the AI did that you would want to know: a new dependency, external call or
  table; a public route without a guard; a layer skipped; a second way of doing what one place
  already did. That it appeared is proven; why it matters is interpreted.
- **Forces and decisions** — the why, reconstructed and marked so (§4.6).
- **Hotspots** — where areas are tangled, from imports and git history.
- **The guided tour** — chapters that walk the views in order.

Out of reach from code alone: **timelines and waterfalls**. A later evidence tier — OpenTelemetry
traces, as AWS's topology uses — would bring them, and would confirm or contradict the static flows.

### 5.4 Answers made of views — a future feature

*Raised by the user, 30 Oct.* Search and Ask answer a question in prose today. Once the views
exist, an answer can be built from them. The question picks what it is about, and the answer shows
the views of exactly that:

| The question | The answer shows |
|---|---|
| "How does a face become a person?" | The sequence, scoped to that flow |
| "What touches the people tables?" | The system's slice: own, borrowed, plumbing |
| "What happens if machine learning is down?" | The containers, with the arrows into ML picked out, and the sequence that waits on it |
| "What is stored about a user?" | The entity diagram, cut down to User and what points at it |
| "How would a script upload photos?" | The usage view's API face and the CLI's sequence |

**Almost everything it needs already exists or is planned:**

- Ask is built in the local app: facts chosen without a model, the cost said first, answers
  remembered.
- What the answer is about is a selection of entry points, components, tables or systems. That is
  a claim of the kind §3.2 already checks.
- The diagrams come from the same generators as the views, scoped to that selection. The systems
  slice (§3.6) already works this way.
- The prose follows `explain`'s rule: every sentence cites what it rests on.

The answer opens in the right rail, where Ask's answers open now (`platform-surface.md` §4.3), and can
be kept as a page. Coding agents get the same answers over MCP. → §7, Later.

---

## 6. The order, for this reader

Set by §1.1, §1.2 and the user's reaction (§4.7):

| Order | Views | Why here |
|---|---|---|
| 1 | **C4 with a point of view**: context, containers as §4.6's first diagram, components as areas | The core feature, and the diagram the user found most useful |
| 2 | **Sequence**: the key scenarios, across jobs and events | The most significant diagram missing |
| 3 | **Domain model and ERD**, redrawn to read; **the systems map**; **how each system works** | The mental model: what it is about, what it is made of by purpose, how each part works |
| 4 | **Change** and **Surprises**, told in those concepts | Keeping up |
| 5 | **Lifecycle**, **workflow**, **data flow**, **the user's view** | How it behaves, and what its user meets |
| 6 | Landscape and deployment in C4 notation; the capability tree; forces and decisions; hotspots; the tour | Depth |

Rows 3 and 4 are one feature seen twice: change is only readable in concepts once the concepts
exist.

### 6.1 How they look and read

- **Every view is a page that answers one question** — Archify's explainer, and the app's own rule
  (hosted proposal §8.7): the question as its title; a short walkthrough — what to look at first,
  what it means, what to notice; the diagram; then the detail. The user asked for more description
  (§4.7): no diagram stands alone.
- **One point per diagram:** 6–12 elements, a named focus, the main path emphasised, detail in cards
  rather than more arrows — the gallery's discipline. The unhappy paths — fallback, retry, undo,
  failure — are drawn, not left out.
- **Standard notation, deterministic layout:** C4's conventions for C4; UML sequence and state
  diagrams; crow's-foot for ERDs; nested boundaries and technology icons from the catalog.
  Model-proposed layout stays the experiment of `vision.md` D-12.
- **Every interpreted shape opens to its facts:** a concept to its tables, a derived arrow to the
  foreign keys or calls behind it, an abstract step to the real steps it stands for.
- **Evidence the way the app already shows it** (§4.7): the citation one step behind; the
  truth-state legend for proven, derived, interpreted and unresolved.

### 6.2 Where they live

| Place | Today | With this |
|---|---|---|
| **Overview** | A structure sentence, one picture | The thesis, and the containers with a point of view |
| **Map** | Context, containers, components | C4 throughout — landscape, context, containers, areas, components, deployment — with the domain model beside them |
| **What changed** | One version, grouped by meaning | Told in concepts, with **Surprises** first |
| **What it does** | Features, each a sentence from its routes | Key scenarios as sequences first, then every flow (the Flows screen of 9 Oct); the user's view |
| **Reference** | Everything | Unchanged — the facts, complete |
| **Documents** | arc42, five sections filled | §3 and §5 in C4; §6 from the key scenarios; §7 deployment; §8 the domain model and lifecycles; §9 reconstructed decisions; §11 hotspots — each marked interpreted where it is |
| **MCP** | What it is, one thing with its proof, impact, change | Plus concepts and scenarios: "what is *People and faces*, and what does a change to it touch?" |
| **CI** | The architectural diff on a pull request | Told in concepts, with Surprises |
| **Exports** | Mermaid, SVG, the site | Plus Structurizr DSL for C4, PlantUML, draw.io |

---

## 7. The plan

Phases in dependency order; each ends on something a person can judge. No phase is dated here — the
order is the plan. Fact work and interpretation are listed separately so neither is forgotten.

> *1 Nov: the user, "we are also not doing phase 1". These phases are not run as written. What is
> built, and in what order, is `platform-plan.md` §9, whose first slice is §9.6 (2 Nov).*

### Phase 0 — The experiment

- **0a — By hand, the pieces and the whole. Done 29 Oct** (§4.1–§4.6): the claims and checks hold;
  Claude can see a system as an architect does; the user's reaction is §4.7.
- **0b — The target picture. Done 30 Oct** (§4.10). The Immich page again, with the user's feedback: a walkthrough for
  every diagram; C4 context and containers at standard, with their point of view; the key
  scenarios as sequence diagrams; the domain as a conceptual ERD; the systems map, and one system
  (*People and faces*) in depth; the user's view of Immich's web app. Made by hand, free. It is
  what the product is built towards — the answer key for 0c.
- **0b, second round. Done 30 Oct** (§4.12). What §4.11 found missing from the target picture: C4's
  component level as areas, a C4 dynamic and a deployment diagram; systems up to full coverage, with
  coverage shown; and the usage view's other faces — the REST API as a client sees it, and the two
  command lines.
- **More testing, by hand. Done 30 Oct** (§4.14). The target picture made for subjects unlike Immich:
  - **spring-petclinic-microservices:** several services, Java and Spring, calls between services.
    It tests the landscape and systems that span services.
  - **A small subject** (`small-script` or `small-app`): no screens, a few files. It tests "no
    matter the size", and the usage view for something without screens.
- **Before 0c: the engine fixes. Done 30 Oct.** Both defects that would distort what a model is
  given are fixed in the engine, tested, and logged in its `docs/decisions.md`:
  - **Common table expressions are no longer tables.** A name `.with` declares is the CTE's,
    except inside its own definition, where it still means the real table. Immich loses 16 queries
    that named `cte`, `agg`, `mapping` and the like, and keeps every real read and write.
  - **Registries no longer "use" what they list.** The defect was not barrel files, as first noted
    (§4.12): Immich's four index files are registries, each an array of every class for NestJS to
    wire. Their imports drew 133 of the server's 1,694 uses. Re-exporting indexes keep their edges,
    because their importers do use what they re-export.

  Every other subject reads identically before and after, and two runs give byte-identical output.
  The figures in §4.8 and §4.12 were measured before the fixes; the plumbing counts there would come
  out lower now.
- **0c — With a model. Facts only, done 30 Oct** (§4.15): Sonnet 5.5 and Haiku 5.5, not Opus;
  Immich and petclinic, two runs each; $0.89. The with-code run is still to do. The same through archdoc: once given only archdoc's facts
  (`model.json`), once allowed to read code (§9). Paid — the dry run and the cost are shown first,
  and nothing is sent without a yes. **Measure:** do the checks of §3.2 pass, and how often a first
  answer needs repair; ask three times and compare; the cost; a person's judgement against 0b.
  **Also on** one subject unlike Immich — Supabase or spring-petclinic-microservices — and one
  small one, since the goal covers a simple script too (§1.1).
- **0d — The same answers, for cents. Done 31 Oct** (§4.16): Immich's first read for 5¢ from facts
  and 8–9¢ with code; thirteen calls, $0.316. The user's condition on the go (31 Oct): "if our product
  spend tens of dolars on this is not sustainable we need to aim for spending cents". 0c's harness
  rebuilt as §9's cheap pipeline: groups and systems seeded by rule; Haiku over the full facts;
  Sonnet over a summary of fixed size; mechanical fixes in code instead of a repair round; caching
  only where calls share it. Then the with-code variant, its code picked by rule under a token
  budget. **Measure** against the three hand-made targets (Immich, petclinic, the small script): the
  checks, stability, agreement, a person's judgement of the thesis, and the cost against §9's
  targets. Building it is free. Each paid round is shown as a dry run first, at roughly $0.10–$0.50.
- **Ends with:** go or no-go on the interpretation layer, with numbers — recorded in `decisions.md`.
  **Go recorded 31 Oct;** 0d's numbers set phase 1's budgets. **1 Nov:** the user agreed that 0d's
  pipeline is phase 1's design. Its second round joined seeds across kinds, and systems held (§4.17).
  Its third put the engine's new command and page flows in the seeds, and seeded areas (§4.18). The
  job chain then entered the facts, and the facts-only read reached the pipeline view (§4.19). **Testing
  stopped 1 Nov at the user's call (§4.20).**

### Phase 1 — The interpretation layer

The engine's foundation; no new view yet.

- **Claims** as typed records — grouping, abstraction, selection, classification — beside
  `Explanations` in the model, each with its fingerprint, its provenance (origin semantic, the model
  named) and its stale flag. Narrative is `explain`, as now.
- **The checks** of §3.2 in the validator; a claim that fails is repaired within the retry budget or
  left out and reported — never shown unchecked (rule 5's spirit).
- **Remembered** like explanations: reused while the facts are unchanged, so a run with no change
  costs nothing and is byte-identical (AC-7).
- **Stable identity and placement** (§3.4): a new fact is placed among existing concepts.
- **Corrections in `rules.yaml`**: rename, move, merge, split a concept.
- **The fallbacks** of §3.3.
- **The four marks** (§3.1) in the app's truth-state legend and in the documents.
- **The pipeline of phase 0d** (§4.16, §4.17), agreed 1 Nov: seeds by rule, joined across kinds; Haiku
  names and merges; Sonnet judges over a summary; code picked by rule; the check against systems drawn by
  container or kind.
- **Fact work** that the seeds need (§4.17): flows traced from commands, as from routes and jobs; a page
  traced to the routes it calls through a generated client, so the join by name becomes proven. **Done
  1 Nov** in the engine, `b47360b` (§4.18).
- **The seeds of §4.18:** commands and pages joined by their flows; areas seeded, the plumbing as one
  seed.
- **Ends with:** one claim kind end to end on Immich — asked, checked, remembered, corrected by a
  rule, drawn — and the same view with no model.

### Phase 2 — C4 at standard, with a point of view

Order row 1.

- **Drawing:** C4's notation in full — titles, keys, types and technology on every box and arrow;
  nested boundaries; the landscape (the System map) and deployment drawn as C4.
- **Interpretation:** the thesis; each container's responsibility; the *now* and *later* split where
  the facts show one (requests against queued work); components grouped into areas.
- **Exports:** Structurizr DSL.
- **Ends with:** Immich's context and containers reading as §4.6's first diagram, and two other
  subjects — one of them small — at the same standard.

### Phase 3 — Sequence

Order row 2.

- **Fact work:** follow dispatch by name — a queue or event chosen in a branch on a name, as
  `JobService.onDone` (§4.2) — by rule, or by §3.5 if it is agreed; a longer reach for flows that a
  scenario chains. **The switch on a job's name is done (1 Nov, §4.19),** with what a cut flow hands on.
- **Interpretation:** selection of the key scenarios; abstraction of each to 6–12 steps; fallbacks
  and async segments named.
- **Drawing:** the Flows screen as planned on 9 Oct, opening on the key scenarios — Simple and Every
  step being the abstraction and the facts; C4 dynamic diagrams at container level.
- **Ends with:** "upload a photo" on Immich, from the request through the machine-learning pipeline,
  in a sequence a person can expand to every proven step.

### Phase 4 — The mental model

Order row 3.

- **Interpretation:** concepts over tables; systems — their purpose and entry points (§3.6); the
  thesis of each area and each system.
- **Fact work:** the own, borrowed and plumbing rule; flows that reach far enough for a system's
  slice to be whole (§4.8's *Mobile sync*).
- **Drawing:** the domain as a conceptual ERD in crow's-foot notation, each concept opening to its
  tables; the systems map; *how each system works*.
- **Documents:** arc42 §4, §5 at the area level, §8.
- **Ends with:** the first comprehension pilot (§8): a person who has not read the code says what
  the system is about from the Overview and the domain alone.

### Phase 5 — Keeping up

Order row 4.

- **Fact work:** the Surprises detectors, deterministic — a new dependency, external call or table;
  a route without a guard (needs guard facts); a controller reaching a table directly; a
  near-duplicate of an existing flow.
- **Interpretation:** the diff told in concepts — placement of what is new (§3.4); one line on why
  each surprise matters.
- **Where:** What changed; `archdoc diff`; the Action's pull-request comment; MCP after an agent's
  task.
- **Ends with:** two real commits of a real repository told in concepts, with their surprises.

### Phase 6 — Behaviour and the user

Order row 5.

- **Fact work:** enum values and the assignments of an enum member to a column (§4.4); what a page
  loads and calls, and which pages it links to.
- **Interpretation:** lifecycles' transitions; workflows' lanes and phases; data-flow stages and
  sensitivity; what each screen is for.
- **Drawing:** lifecycle as a state diagram; workflow in lanes; data flow in stages; the user's view.

### Phase 7 — Depth

Order row 6.

- **Fact work:** auth guards and public routes; Terraform, CloudFormation, CDK and Kubernetes as
  configuration evidence; secrets and where they are read.
- **Interpretation:** trust boundaries; the purpose of each external system; reconstructed decisions;
  the capability tree.
- **Exports and agents:** PlantUML, draw.io; concepts and scenarios over MCP.

### Later

Hotspots and the guided tour — each reuses the claims of the phases above and adds no new kind.
**Answers made of views** (§5.4): Ask's answer built from the views, scoped to what the question is
about.

---

## 8. How we know it works

| What | How |
|---|---|
| **The checks** | Per claim kind: how often a first answer passes, how often repair saves it, how often it is left out |
| **Stability** | The same question asked three times: how much of the grouping comes back the same (overlap of members per concept). Unstable concepts break keeping up (§3.4) |
| **Against the rule** | Every interpreted view next to its fallback (§3.3): if a person cannot tell which is better, the model is not earning its cost |
| **Comprehension** | `vision.md` D-14's test, reshaped for this reader: **catching up** — questions about an unfamiliar AI-built app, with today's views and with the interpreted ones; **keeping up** — after a commit, "what changed and does it matter?", against the diff alone and against a coding agent |
| **Cost** | Per first read and per update, by subject size, against §9's targets; the dollar figure in every run's record, with where it went (input, cache, output) |
| **Subjects** | Immich, Supabase, spring-petclinic-microservices, eShopOnWeb, the three small ones — the survey's pinned revisions |

---

## 9. What it sends and what it costs

- **Structure only, as now.** `explain` sends names, paths and the code's own one-line summaries,
  logged as `structure-and-summaries`. Grouping, abstraction and selection need nothing more:
  table and column names, foreign keys, flow steps.
- **Code, for some claims.** Patterns, reconstructed decisions, sensitivity and §3.5's proposed
  facts are far better with code. That is a **new egress class** — logged as such, consented to
  separately, never on by default — and on the hosted platform it waits on the security analysis.
- **Cost: cents, not dollars** (the user, 31 Oct): a product that spends dollars a run is not one
  people will choose. Measured, not guessed. Immich cost $3.29 across eleven runs before phase 0c;
  0c added $0.82 over four, and 0d $0.25 over six calls.

  **Targets, proposed**, with phase 0d's measurements (§4.16). The update column is not measured yet:

  | Subject | First read | Measured, facts / with code | An update |
  |---|---|---|---|
  | Small: a script, a few files | under 1¢ | 0.8¢ / 1.1¢ | under 0.1¢ |
  | Medium: petclinic's eleven services | under 2¢ | 2.0¢ / 2.5¢ | under 0.5¢ |
  | Large: Immich | under 15¢ | 4.6–5.3¢ / 8.0–8.8¢ | under 1¢ |

  **Where 0c's money went.** Sonnet on Immich, the $0.58 run:
  - Writing the 98,000-token digest to the one-hour cache: $0.39. That is twice the plain price,
    for a cache that one other call read.
  - The output, mostly thinking, about 14,000 tokens at $10 a million: $0.15.
  - The repair round, which sent the whole digest again.

  The warm run, with no repair, cost $0.20. Haiku reads the same digest for under a cent.

  **What brings it down.** The first three cost no quality:
  1. **Cache only what several calls share.** A single call pays the plain price. That alone would
     have taken $0.19 off the $0.58.
  2. **Fix what is mechanical in code, not with a repair round:** a `table:` prefix, a container's
     name for its id. A repair round sends everything again.
  3. **Ask for ids, not prose that restates them;** low effort where the work is mechanical.
  4. **Rules seed groups and systems** (§4.15, items 2 and 3). The model names and merges about
     thirty groups instead of placing hundreds of ids. The output is smaller and steadier.
  5. **Haiku reads everything; Sonnet reads a summary.** Haiku does the wide, mechanical work over
     the full facts: 100,000 tokens cost it a cent. Sonnet gets a summary of fixed size, about
     15,000–20,000 tokens whatever the repository's size, for the thesis, the systems' story and
     the review.
  6. **Facts before code.** Every fact the engine reads is one the model no longer needs code for:
     §4.2's job chain, enum values, discovery calls. When code is needed, archdoc picks it by rule
     under a token budget: entry handlers, hubs, the pipeline's jobs. There is no open-ended
     exploration loop; §4.6 took forty reads.
  7. **Pay once, then place** (§3.4). An update sends only the changed facts, to Haiku. Sonnet runs
     again only when the structure moves past a threshold. A run with no change costs nothing
     (phase 1).
  8. **The Batch API halves the price** of a first read that can wait.

  **The estimate made before phase 0d**, for Immich's first read. Measured: 8–9¢ with code (§4.16):

  | Part | Cost |
  |---|---|
  | Haiku over the full facts | $0.01–$0.02 |
  | Sonnet over the summary | $0.05–$0.08 |
  | Code picked by rule | $0.03–$0.04 |
  | **Total** | **$0.10–$0.15**, about half that through the Batch API |

  An update: $0.001–$0.01.

---

## 10. Risks

| Risk | Why it is real | What answers it |
|---|---|---|
| Interpretations read as facts | A clean concept map looks authoritative | The truth-state legend; every interpreted shape opens to its facts (§6.1) |
| A diagram nobody can read | §4.7: the concept graph was right and unread | One question per page, a walkthrough with every diagram, standard notation (§6.1) |
| Concepts drift between runs | Models are not deterministic | Remembered claims, placement instead of regrouping, stability measured in phase 0 |
| The model's picture is plausible and wrong | Consistency is not correctness: a grouping can partition perfectly and still split the domain badly | The comparison with the fallback; the person's corrections in `rules.yaml`; the comprehension test |
| Fact gaps make scenarios look complete | §4.2: the pipeline would end at step 3 with nothing said | Unresolved as a first-class state: "continues — archdoc cannot see how" |
| Cost | Every view adds requests | Rules first (§3.3), remembered claims, placement, the dry run before any paid run |
| Sending code | Some claims need it | A separate egress class and consent (§9) |

---

## 11. What changes elsewhere

**Done, 30 Oct:**

- `decisions.md` — three entries: the reader and the goal (§1.1); C4 at the core with deeper views
  beneath, Archify's catalogue as the reference (§1.2); the direction — architect-level interpretation
  over checked facts, evidence shown as the app already does (§3, §4.6, §4.7).
- Hosted proposal §8.6 — points at the widened reader.

**When the rest is agreed:**

- `decisions.md` — the interpretation layer and its five claims (§3), after phase 0c; §3.5
  separately, if taken.
- Engine hard rule 4 and `product-definition.md` — the wording, stretched from groupings to
  abstractions, selections and classifications.
- `vision.md` §1.2 — the reader (the engine's copy of the old audience table).
- `platform-surface.md` §4 — the screens of §6.2.
- The engine's 9 Oct decision on the Flows screen ("every flow, main ones by rule") — kept, with the
  curated layer on top; it should point here.
- The README's opening and the website's — the same reader, the same sentence.

---

## 12. Open questions

1. **§3.5 — the model proposes, the parser proves.** Take it, or follow each pattern by rule? Gemini
   leans to taking it for queue and event hand-offs only (§4.13).
2. **Which subjects** for phase 0c — one unlike Immich, and one small.
3. **Surprises:** which ones a reader actually wants, before building detectors — a short list
   asked of a few developers who use AI daily. A seed from Gemini (§4.13): cycles between areas, a
   table reached without its repository, a public route with no guard, a new call that leaves.
4. **Concepts across repositories:** a system of several repositories (the System map) — do concepts
   span them? Leaning (Gemini, §4.13): concepts stay within their service; systems span repositories.
5. **The person's corrections:** in `rules.yaml` only, or also from the app (drag a table into a
   concept), written back to `rules.yaml`? Leans yes: the app already appends to it (§4.9).
9. **C4 and the deeper views together or apart:** a container opening onto its sequences and
   systems, or each family in its own section (§1.2). Decided once both exist and can be tried. One
   option (Gemini): C4 leads, and a selected container or area offers its deeper views as tabs beside it.
10. **What makes a good system:** how many a project has, how large one is, and whether systems nest.
    *Upload and processing* sets off *Search*'s indexing. Is that one system using another, or one
    system inside another? Leaning (Gemini, §4.13): overlap, never nest. Systems are peers, linked by
    what one sets off in another, and the systems map could draw those links.
11. **Bands:** which areas are drawn as cross-cutting bands. §4.13 tried a numeric rule; it only finds
    candidates, and the rest is a classification. Is 70% the right threshold for a candidate?
12. **Edges with conditions** (§4.14): should every call carry *always*, *conditional* or *fallback*,
    and should a conditional call be drawn by default, or only when its condition holds?
13. **The review as a view:** "what an architect would point out" appeared on every subject (§4.14).
    Should it be a view of its own, beside Surprises (§5.3), or the place Surprises live?
6. **The user's view:** what it should be is not settled. The user is unsure, and it must work for a
   backend service or a script as well as an app with screens. Proposed in §4.11: *how the thing is
   used, as whoever uses it sees it*, its form chosen by the kinds of entry points. And how far the
   facts reach: what a page loads and calls is readable for the frameworks archdoc knows, but what a
   screen *shows* may need the page's markup read, which is a new kind of fact.
7. **The walkthroughs:** written by the model as narrative claims, each sentence cited (`explain`'s
   rule) — or by a template where the facts allow, as the Overview's sentence is today?
8. **C4 notation:** which conventions exactly — Structurizr's default styles, the C4-PlantUML
   shapes, or archdoc's own within the model's rules?

---

## Sources

- AWS, *Build AWS architecture diagrams using Amazon Q CLI and MCP* —
  https://aws.amazon.com/blogs/machine-learning/build-aws-architecture-diagrams-using-amazon-q-cli-and-mcp/
- Archify README and schemas — https://github.com/tt-a1i/archify (read through jsDelivr)
- Archify gallery — https://archify.si/gallery (read 30 Oct)
- Immich's own architecture page — `docs/docs/developer/architecture.mdx` at the pinned revision
- *What to trust and what to verify — Archify 3.0.1* —
  https://braindetox.kr/en/posts/archify_code_to_system_diagram_agent_skill_2026.html
- Workload Discovery on AWS, discontinuation notice —
  https://docs.aws.amazon.com/solutions/latest/workload-discovery-on-aws/solution-overview.html
- AWS DevOps Agent, *What is a DevOps Agent topology?* —
  https://docs.aws.amazon.com/devopsagent/latest/userguide/about-aws-devops-agent-what-is-a-devops-agent-topology.html
- AWS agent plugins (`deploy-on-aws`, `aws-architecture-diagram`) — https://github.com/awslabs/agent-plugins
- Immich at the survey's pinned revision (`cbf5d83`): `.archdoc/model.json` (generated 9 Oct) and
  the files cited in §4 and on the experiment's page
