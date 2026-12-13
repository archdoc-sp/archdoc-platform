# The views that explain — design and naming

> **Superseded in part, 11–16 Nov:** the design drawn after this changed where the views live. The
> menu is nine entries, not six (§4, decision 5); C4 has a section of its own with nothing drawn over
> it; the Classic C4 switch is on the C4 diagrams only (decision 6). The names, the marks, C4's
> standard and decisions 1, 2, 3, 7 and 8 stand; decision 4 stands with Home in the Overview's place.
> → `app-design.md` §7, `decisions.md` (11 Nov).
>
> **Decided 2026-11-02** (§6): all eight as suggested, and decision 6 with a Classic C4 switch. Started the same
> day as a draft to think with. The user: "the engine and the generation is tested, not
> fully tested but enough to give us the idea how it will work. now i think the better next step is the
> design and naming the new functionalities, the c4 high quality industry standards, and all the new
> diagrams and capabilities we tested on the prototype. we need to think about that".
>
> Everything here is proposed. §6 lists what is the user's to decide. When it is settled, it becomes a
> revision of the app's spec (`../archdoc/docs/platform-surface.md`) and the brief for a design round
> in Claude Design (§5). It does not repeat the diagrams plan: what each view is and why is
> `diagrams-proposal.md` §1.2, §5 and §6. This is what the views are called, how C4 meets its
> standard, and where each one lives in the app.

---

## 1. What there is to design

Bare section numbers in this file are `diagrams-proposal.md`'s; the app spec's are named with it.

Everything the prototype showed, with how far each was tested. The prototype is the three pages
made by hand on 30 Oct (`experiments/2026-10-30-immich-target/page.html`,
`experiments/2026-10-30-more-subjects/`) and phase 0d's measured pipeline (`diagrams-proposal.md`
§4.16–§4.20).

**C4, the professional documentation:**

| # | View | In the prototype | Tested | Today in the app |
|---|---|---|---|---|
| 1 | System context | "Who uses Immich, and what does it depend on?" | By hand | Built |
| 2 | Containers, with a point of view | "What runs, and what talks to what?" — the user's favourite (§4.7) | By hand; the thesis behind it measured | Built, without the point of view |
| 3 | Components, by area | "What is the server made of?" | Areas seeded and measured (round 3) | Built from names and folders: 122 on Immich's server, too many to read |
| 4 | Dynamic | "How does an upload travel through the containers?" | By hand | A sequence per route, not C4's form |
| 5 | Deployment | "Where does it run?"; on petclinic, "…and in what order?" | By hand, from Compose | Compose read, nothing drawn |
| 6 | System landscape | — | — | The System map, for several repositories |

**Deeper, how it works:**

| # | View | In the prototype | Tested |
|---|---|---|---|
| 7 | The thesis: the system in one or two sentences, from an architect's point of view | The opening of every page | Measured: 0c, 0d |
| 8 | Systems: the program by purpose, with coverage | "What is Immich made of, by purpose?" — "something I didn't know how to articulate" (§4.11) | Measured: 0d rounds 1–3 |
| 9 | One system in depth | "One system in depth: People and faces" | By hand |
| 10 | Key scenarios, across background jobs | "What happens when you upload a photo?", "…after the upload?", "How does a smart search find a photo?" | Measured: round 4, the upload followed to duplicates |
| 11 | What it holds: concepts above tables, as a conceptual ERD | "What does Immich hold?" — the first version hard to read (§4.7), redrawn | By hand |
| 12 | Lifecycle | "What does an asset go through?" | By hand; facts half there (§4.4) |
| 13 | How it is used, by whoever uses it: screens, API, command line, a script's inputs | "How is Immich used, and what does each user see?"; the script's "What do you give it, and what do you get back?" | By hand; unsettled (§12 q6) |
| 14 | Data flow | The script's "How does the data move through it?" | By hand |
| 15 | The review: what an architect would point out | "What would an architect point out?", "What does it assume?", "Why is it built this way?" | Measured: 0d |
| 16 | What is left out, and why | The script's "Which views are left out, and why?" | By hand |

**Across every view:** the marks on what is interpreted; the citation one step behind (the app's,
kept by the user, §4.7); the cost said before a paid read, or the cap on the platform (`platform-plan.md`
§9.6).

**Named now, built later**, so the names hold: Surprises in What changed; answers made of views
(§5.4); MCP in concepts; the CI comment in concepts.

The prototype's "What archdoc says today" sections compared it with the product. They are not a
view.

---

## 2. Names

The app already has its rules (`platform-surface.md` §4.7): one word per idea, everywhere; a menu entry
says a plain question; on screen, never the technical name. The prototype added one that worked: every
view's title is the question it answers.

**Four collisions to settle first:**

1. **"System" means three things.** It means C4's software system, the whole thing documented. It
   means archdoc's system level: several repositories read together, the System map (`platform-surface.md` §4.6).
   And it means the purpose slices of §1.3, such as *People and faces*. The third needs another word on
   screen.
   - **Decided: *Features*.** It is what a developer who built with AI says: "the face recognition
     feature". It is also already the app's word. *What it does* lists features today, each a
     sentence from its routes (`platform-surface.md` §6.6). With the interpretation, those become the
     purpose slices; without it, they stay as they are. One idea, a thing the program does, at two
     levels of quality, each marked.
   - The alternative is *Capabilities*, which would merge with the capability tree (§5.2).
2. **The marks: four in the interpretation, four in the app, not the same four.**
   - The interpretation has proven, derived, interpreted and unresolved.
   - The app's legend has Proven, Written by AI, Couldn't be resolved and Not read.
   - *Derived* has no word on screen. It means worked out by a rule from proven facts, with no model:
     an arrow between two areas counted from their components' uses, or coverage.
   - **Decided: no fifth mark.** A derived claim takes the weakest mark of what it rests on. An arrow
     between two areas the model named is Written by AI. A count over proven facts is Proven. Either
     way, its citation opens onto what it was worked out from.
3. **Scenario and flow.** The app says *flow* for the proven sequence from one entry point. A key
   scenario is chosen and abstracted to 6–12 steps, and crosses into background jobs.
   - ~~Leaning *Key flows*~~ — **decided: *Scenarios*, after 2 Nov's closer look (§6, decision 3).** Round
     4's upload story joins the route's flow with 11 job flows. It is not one flow chosen, so it is a
     second idea, and it needs a second word. *Scenarios* is also arc42's and the 4+1 model's word.
4. **The review and Surprises** (§12 q13). Surprises are what one change brought. The review is
   what an architect would point out about the whole. Two ideas, two words: **Review**, titled "What
   would an architect point out?"; **Surprises**, in What changed.

**The other names, proposed:**

| Idea (technical) | On screen | Title, the question |
|---|---|---|
| Thesis | No label: the Overview's first sentence, marked Written by AI. Without AI, the template sentence stays | — |
| Systems (purpose slices) | **Features** | "What is it made of, by purpose?" |
| One system in depth | the feature's own page | "How does *People and faces* work?" |
| Coverage | "**Covered** by a feature" · "**Not in a feature**" | "How much of it do the features cover?" |
| Areas | **Areas**, the readable level of C4's components | "What is the server made of?" |
| Bands (cross-cutting areas) | **Used everywhere** | — |
| Key scenarios | **Scenarios** (the draft first said *Key flows*) | "What happens when you upload a photo?" |
| Domain model, concepts | **What it stores** (the app's existing name; first proposed as *What it holds*); each concept by its own name (Asset, Person) | "What does Immich store?" |
| Lifecycle | **Lifecycles** | "What does an asset go through?" |
| The user's view | **How it's used**, with its faces: **Screens**, **API**, **Command line**, **Running it** (a script), **Library** | "How is it used, and what does each user see?" |
| Data flow | **How data moves** | "How does the data move through it?" |
| The review | **Review** | "What would an architect point out?" |
| Views left out | **Not drawn**, with the reason | "Which views are left out, and why?" |

---

## 3. C4 at industry standard

The C4 model prescribes no notation, only rules. Its notation page and diagram review checklist
(c4model.com, read 2 Nov) ask:

- **Every diagram:**
  - a title that says its type and scope ("Container diagram for Immich");
  - a key that explains every colour, shape, border style, line style and arrowhead it uses;
  - every acronym explained.
- **Every element:**
  - a name;
  - its type: Person, Software System, Container or Component;
  - a short description of its responsibility;
  - its technology, for containers and components.
- **Every arrow:**
  - one direction;
  - a label of its intent that matches that direction, "ideally avoiding single words like 'Uses'";
  - its technology or protocol between containers.
- **Colours and shapes** are free, but consistent within and across diagrams, explained in the key,
  and readable in black and white and with colour blindness.

**What archdoc adds to reach it:**

- **The checklist as a test.** Every C4 diagram archdoc draws passes it, by rule, or does not ship:
  - a title present;
  - a key listing exactly the styles the diagram uses;
  - every box with its type, its technology, and a description or a "no description" state;
  - every arrow labelled with its intent.

  "Industry standard" becomes something CI proves, not a claim.
- **Arrows that say what they do.** Many come from the facts, by rule: a query becomes "Reads from and
  writes to [SQL]", a queued job "Queues jobs on [Redis]", a call "Calls [HTTPS]". The model is needed
  only where the code does not say.
- **A description on every box.**
  - Where the code has one (a manifest's description, a README's first line), it is used.
  - Otherwise it is written by the model and marked Written by AI.
  - Without AI, the box says so rather than inventing one.
- **The missing diagrams:**
  - components by area;
  - dynamic, as numbered arrows over the container diagram, which is C4's own form for a key flow;
  - deployment, from Compose (Kubernetes, Terraform later).
- **The point of view on containers.** The prototype's *now* and *later* lanes are boundaries, named
  and explained in the key. The elements and arrows stay standard C4, so it still reads as C4.

**The notation (§12 q8).** *Decided:* archdoc's own drawing by default, following the rules above in
the app's design system: teal for data stores, magenta only for links and selection, ochre only for
couldn't be resolved. A **Classic C4** switch shows C4's usual blue and grey when needed (§6, decision
6). Plus exports in Structurizr DSL and C4-PlantUML, for teams that keep their diagrams in those
tools.

---

## 4. Where they live

> *Superseded 11 Nov: nine entries in four groups, and the placement of `app-design.md` §3 and §7.
> The table below is what was decided on 2 Nov and what round 7 drew.*

The app's menu today is Overview, What changed, Did it build what I asked?, Map, What it does and
Reference (`platform-surface.md` §4.3). *Decided: no new menu entry.* The new views fill the
entries that already ask their questions:

| Entry | Plain question | With the new views |
|---|---|---|
| **Overview** | What is this? | The thesis; the containers with a point of view; the features as tiles, with coverage; the review's first points, linked to the Review |
| **Map** | How is it put together? | **C4, all of it**, each diagram titled and keyed: landscape (system level), context, containers, components by area then one area's components, deployment. A scenario can be shown on the containers, numbered: the dynamic diagram. And the data: **What it stores**, with each concept's **Lifecycle** and **How data moves** (moved here from What it does, 2 Nov: data is part of how it is put together) |
| **What it does** | What can it do, and how does each thing work? | **Features**, each opening onto how it works: its parts, its scenarios, what it holds, its screens. Then **Scenarios**, **How it's used**, and every flow last |
| **What changed** | What just changed? | Told in features and areas, with **Surprises** first (later) |
| **Reference** | Where is the complete detail? | Unchanged: the facts, complete. The documents (arc42) filled from the new views |
| **Review** | — | Reached from the Overview, and each point shown where it applies (§6, decision 4) |

**C4 and the deeper views together (§12 q9).** *Decided with decision 5:* C4 in the Map and the deeper views in
What it does, joined through the right rail. Selecting a container or an area on the Map shows, in
the rail, the features that use it and the scenarios that pass through it. This is "deeper in
understanding, not inside in navigation" (§1.2): reached from C4, not hidden inside its boxes.

**Size decides what appears, never how good it is.** A script gets its context, How it's used
(Running it), How data moves and one scenario. The rest are **Not drawn**, each with its reason, as the
small script's page did.

---

## 5. How we get to a design

1. **Settle the names and the placement** (§6). *Done 2 Nov.*
2. **Revise the app's spec:** `../archdoc/docs/platform-surface.md`, revision 7. That means the
   words of §4.7, where every view goes (§4.4), each view's content, and what it needs from the data
   (§8). The spec is public. Nothing here is confidential, but the costs and the plan stay on this
   side. *Done 2 Nov: revision 7, §16 there (engine `0a4d019`). It adds three rules (23–25), the words,
   §6.7–§6.10, components 6.22–6.26, the data, round 7's brief, open questions 10–14, and Immich's real
   content. It found the app's existing plain names, so *What it holds* is **What it stores** there:
   the app's word, and one vocabulary.*
3. **A design round in Claude Design,** briefed as `platform-surface.md` §9 briefed the earlier ones.
   *The prompt to start it: `docs/design-round-7-prompt.md` (2 Nov).*
   The content is real and already exists: the prototype pages for Immich, petclinic's microservices
   and the small script hold every view, drawn by hand. *Leaning, in this order:*
   1. the Overview with the thesis and the containers;
   2. the Map at C4's standard, with its key and areas;
   3. a feature in depth (*People and faces*);
   4. scenarios as sequences;
   5. What it stores;
   6. How it's used, its four faces;
   7. the Review;
   8. deployment, dynamic, lifecycle and data flow;
   9. the small script: what is not drawn.
4. **Then build:** `platform-plan.md` §9.6's S3 builds what the round draws. S1 and S2 do not depend on
   the design. S1's output only has to hold what the views need, which this draft names.

---

## 6. For the user to decide

**Decided 2 Nov: all eight as suggested; decision 6 with a switch.** Asked first for more on each, so as to decide. The same eight, with mockups and a place to pick:
`views-design-decisions.html` beside this file, published as https://claude.ai/artifact/NThEKo3xGJMj23NfDeALvo
(private).

### Decision 1 — the word for the purpose slices

Phase 0d split Immich into 17 by purpose: Photo library, Sharing with people, Accounts and sign-in,
Face and people recognition, Search and map, Memories, Tags and stacks, Administration console, External
libraries, Background processing, Notifications, Backups and integrity, Video playback, Automation,
Server administration commands, App setup, Uploads and sync. "System" already means C4's whole and the
group of repositories.

- **A, *Features* — decided.**
  - It is the word of someone who builds with AI.
  - The app already lists features under What it does, from routes; these replace them, so nothing is
    renamed. Plans read naturally against it too.
  - *Cost:* "Background processing" or "App setup" read oddly as features, so the AI step is told to
    name each one as a user would.
- **B, *Capabilities*.**
  - The enterprise-architecture term ("capability maps"), and it covers upkeep well.
  - *Cost:* abstract for this reader. Either the menu changes, or the app has two words for one thing.
- **C, *Subsystems*.**
  - Familiar to engineers.
  - *Cost:* it suggests a separate block of code, when these cut across code and share parts. It also
    keeps the word "system".
- **Ruled out:**
  - *Domains:* it implies each slice owns its data, and "domain model" is taken.
  - *Modules:* a code word.

### Decision 2 — the mark on a claim worked out by a rule

Example: *Photo library* imports the shared platform 262 times. The two areas are the AI's; the 262 is
counted from proven imports.

- **A, the weakest mark of what it rests on — decided.**
  - Four marks stay, and a claim never shows more certainty than it has. That arrow is Written by
    AI; "the server has 304 routes" stays Proven.
  - *Cost:* it understates an exact count. The citation shows it.
- **B, a fifth mark, *Worked out*.**
  - The most precise.
  - *Cost:* five marks on every screen, five styles to keep apart. The distinction matters more to us
    than to a reader asking "can I trust this?".

### Decision 3 — the word for the chosen stories

Round 4's *Uploading a photo* tells about 50 steps of the route's flow and 11 job flows in 6 steps.

- **A, *Key flows*.**
  - One word family.
  - *Cost:* it is not one flow, so "the upload flow" and "the upload key flow" would differ.
- **B, *Scenarios* — decided** (changed from the first draft's leaning).
  - A different word for a different thing.
  - arc42's runtime view and the 4+1 model use it, and archdoc writes arc42.
  - *Cost:* one more word, softened by each title being a plain question.

### Decision 4 — where the Review lives

Eight points on Immich, for instance the eight-level job chain whose failures are hard to follow, and
the wide synchronous upload. It is distinct from Surprises, which belong to one change.

- **A, on the Overview, and where each point applies — decided.**
  - The first three points are on the Overview, and the whole review is one page under it.
  - Each point also shows on its feature's page, and beside its box on the Map.
  - *Cost:* a fuller Overview, within its density budget.
- **B, its own menu entry, beside the "check the work" entries.**
  - Always one click away.
  - *Cost:* thin for 5–8 points, and a seventh entry.

### Decision 5 — the menu

*Reversed 11 Nov: nine entries in four groups. Scenarios, Features and Usage each have a section, and
Architecture holds C4 alone. → `app-design.md` §3; `decisions.md`, 11 Nov.*

- **A, six entries, filled — decided.**
  - Map holds C4 and the data. What it does holds Features, Scenarios, How it's used and every flow.
  - The questions stay; the answers improve.
  - *Cost:* two entries gain a second row of choices.
- **B, a seventh entry, *How it works*,** with scenarios, data, lifecycles and data flow.
  - A clean outside and inside split.
  - *Cost:* two entries that sound alike, and the same content reached twice, since every feature
    already opens onto how it works.

### Decision 6 — how a C4 diagram looks

The same Immich container diagram, drawn both ways on the page. Both meet C4's rules.

*Narrowed 11 Nov: the switch is on the C4 diagrams in Architecture only. archdoc's own views (a
feature, a scenario playing, a change) are not C4 and have no Classic look. → `app-design.md` §4.*

- **A, archdoc's style, with Structurizr and PlantUML exports — decided, with a switch (below).**
  - The marks look the same on diagrams as in the app.
  - C4's recognisable cues are kept: the person shape, a cylinder for data, a dashed boundary, grey
    outside, blue-grey inside.
  - *Cost:* not identical to c4model.com's pictures.
- **B, Structurizr's blues.**
  - Recognised at once, and the prototype used it.
  - *Cost:* strong fills hide the marks, and the diagrams look like another product.
- **Either way, C4's checklist becomes a test in CI.**
- **The user's addition, 2 Nov:** "can we have both, like an option to visualize it Structurizr's style
  when is needed but in general show the archdoc style". Taken:
  - **archdoc's style is the default** everywhere: the app, the published site, the documents written
    to disk.
  - **Classic C4 is a switch** on the Map's C4 diagrams, and an option when a diagram is exported as
    SVG or PNG. It is for presenting to people used to C4's usual pictures, or pasting into documents
    that already use them.
  - **One diagram, two looks.** The same description, layout and rules; only colours and shapes
    change, as the decision page draws it.
  - **The marks survive the switch.** Written by AI becomes a small tag on the box; Couldn't be
    resolved keeps its ochre. The key lists both in either look.
  - **The choice is the viewer's,** remembered for them, not stored with the repository. Whether a team
    can make Classic C4 the default for its generated files is for revision 7.
  - **Named *Classic C4* on screen,** not after Structurizr, which is a product; the blue and grey are
    C4's common habit. The Structurizr DSL and PlantUML exports stay, drawn by those tools in their own
    style.

### Decision 7 — what How it's used covers

| Face | Shown when the code has | Immich | Petclinic | Small script |
|---|---|---|---|---|
| Screens | Pages | Web and mobile apps | Clinic staff's app | — |
| API | Routes, OpenAPI | Public REST API | Gateway API | — |
| Command line | Commands | Admin commands, upload CLI | Consoles | — |
| Running it | A script's entry point | — | — | The whole view |
| Library | An exported API | — | — | — |
| Background | Scheduled or queued jobs | Nightly jobs | — | — |

- **A, every kind of user — decided.**
  - Any project gets a view, and Immich shows its four faces.
  - Build it in the order the facts support: Screens (page-to-route links, 1 Nov), API, Command line
    (commands followed), Running it. Library and Background come later.
  - What a screen *shows* needs the markup read. Until then, the screen's description is written by
    the AI and marked.
  - *Cost:* six faces to design, on one shared layout.
- **B, screens only.**
  - *Cost:* a backend, a CLI or a script gets nothing.

### Decision 8 — who writes the text around a diagram

- **A, both: the template says what, the model says why — decided.**
  - There is always a walkthrough, even with AI off or when a call fails.
  - The facts part is free and exact. The model adds judgement ("nothing waits on machine learning: an
    upload succeeds even when it is down"), marked.
  - *Cost:* two voices, shown as two short parts.
- **B, always the model.**
  - *Cost:* no text without AI, a cost on every read, and plain facts marked as the AI's.
- **C, always the template.**
  - *Cost:* it says what is there, never what matters, which is the gap archdoc is meant to close.
