# The views that explain — design and naming

> **A draft to think with, started 2026-11-02.** The user: "the engine and the generation is tested, not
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
   - **Leaning *Features*.** It is what a developer who built with AI says: "the face recognition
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
   - **Leaning: no fifth mark.** A derived claim takes the weakest mark of what it rests on. An arrow
     between two areas the model named is Written by AI. A count over proven facts is Proven. Either
     way, its citation opens onto what it was worked out from.
3. **Scenario and flow.** The app says *flow* for the proven sequence from one entry point. A key
   scenario is chosen and abstracted to 6–12 steps, and crosses into background jobs.
   - **Leaning *Key flows*:** one family. *Key* says chosen, and each key flow opens onto the flows it
     stands for. *Scenario* would be a second word for nearly the same thing.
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
| Key scenarios | **Key flows** | "What happens when you upload a photo?" |
| Domain model, concepts | **What it holds**; each concept by its own name (Asset, Person) | "What does Immich hold?" |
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

**The notation (§12 q8).** *Leaning:* archdoc's own drawing, following the rules above, in the
app's design system: teal for data stores, magenta only for links and selection, ochre only for
couldn't be resolved. Plus exports in Structurizr DSL and C4-PlantUML, for teams that keep their
diagrams in those tools. C4's blue and grey boxes are a habit, not a rule.

---

## 4. Where they live

The app's menu today is Overview, What changed, Did it build what I asked?, Map, What it does and
Reference (`platform-surface.md` §4.3). *Leaning: no new menu entry.* The new views fill the
entries that already ask their questions:

| Entry | Plain question | With the new views |
|---|---|---|
| **Overview** | What is this? | The thesis; the containers with a point of view; the features as tiles, with coverage; the review's first points, linked to the Review |
| **Map** | How is it put together? | **C4, all of it**, each diagram titled and keyed: landscape (system level), context, containers, components by area then one area's components, deployment. A key flow can be shown on the containers, numbered: the dynamic diagram |
| **What it does** | What can it do, and how does each thing work? | **Features**, each opening onto how it works: its parts, its key flows, what it holds, its screens. Then **Key flows**, **How it's used**, **What it holds**, **Lifecycles**, **How data moves**, and every flow last |
| **What changed** | What just changed? | Told in features and areas, with **Surprises** first (later) |
| **Reference** | Where is the complete detail? | Unchanged: the facts, complete. The documents (arc42) filled from the new views |
| **Review** | — | Reached from the Overview. Or a menu entry of its own: §6, decision 4 |

**C4 and the deeper views together (§12 q9).** *Leaning:* C4 in the Map and the deeper views in
What it does, joined through the right rail. Selecting a container or an area on the Map shows, in
the rail, the features that use it and the key flows that pass through it. This is "deeper in
understanding, not inside in navigation" (§1.2): reached from C4, not hidden inside its boxes.

**Size decides what appears, never how good it is.** A script gets its context, How it's used
(Running it), How data moves and one key flow. The rest are **Not drawn**, each with its reason, as the
small script's page did.

---

## 5. How we get to a design

1. **Settle the names and the placement** (§6).
2. **Revise the app's spec:** `../archdoc/docs/platform-surface.md`, revision 7. That means the
   words of §4.7, where every view goes (§4.4), each view's content, and what it needs from the data
   (§8). The spec is public. Nothing here is confidential, but the costs and the plan stay on this
   side.
3. **A design round in Claude Design,** briefed as `platform-surface.md` §9 briefed the earlier ones.
   The content is real and already exists: the prototype pages for Immich, petclinic's microservices
   and the small script hold every view, drawn by hand. *Leaning, in this order:*
   1. the Overview with the thesis and the containers;
   2. the Map at C4's standard, with its key and areas;
   3. a feature in depth (*People and faces*);
   4. key flows as sequences;
   5. What it holds;
   6. How it's used, its four faces;
   7. the Review;
   8. deployment, dynamic, lifecycle and data flow;
   9. the small script: what is not drawn.
4. **Then build:** `platform-plan.md` §9.6's S3 builds what the round draws. S1 and S2 do not depend on
   the design. S1's output only has to hold what the views need, which this draft names.

---

## 6. For the user to decide

1. **The word for systems** (the purpose slices): *Features* (leaning), *Capabilities*, or another.
2. **A derived claim's mark:** the weakest mark of what it rests on (leaning), or a fifth mark.
3. **Key flows** (leaning) or *Scenarios*.
4. **Where the Review lives:** reached from the Overview (leaning), or a menu entry of its own.
5. **No new menu entry** (leaning): the new views fill Overview, Map and What it does.
6. **C4's look:** archdoc's own drawing in the app's design, with Structurizr and PlantUML exports
   (leaning), or Structurizr's familiar style.
7. **How it's used:** "how the thing is used, as whoever uses it sees it", its form chosen by the entry
   points (§4.11). Confirm.
8. **The walkthroughs** around each diagram (§12 q7): a template where the facts allow, and the
   model, marked, elsewhere (leaning); or always the model.
