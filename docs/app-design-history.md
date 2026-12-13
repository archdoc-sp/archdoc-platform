# The app's design — how it got here, and what waits

> The path from round 7 to `Nav F - Sections` (3–16 Nov 2026): what each exploration tried, what the
> user said, and why it was left; what was taken from Archify; and the ideas parked or held, so they
> are not proposed again as new. The design itself is `app-design.md`; its screens are
> `app-design-screens.md`.
>
> Read before proposing a change to the navigation, or a new view.

| § | What |
|---|---|
| 1 | The problem, in the user's words |
| 2 | The explorations, A to F |
| 3 | What was taken from Archify, and what was not |
| 4 | Parked: designed for, not drawn |
| 5 | Held: good ideas, for later |
| 6 | Skipped |
| 7 | The dates |

---

## 1. The problem, in the user's words

Round 7 drew the views that explain inside the six menu entries decided on 2 Nov
(`views-design.md`). On 3 Nov three navigation explorations were drawn beside it. On 7 Nov the user
judged all four:

> "i didnt like any of them, maybe the only thing i liked is the Nav A with icon next to the label on
> the side menu, that was good also that the items are single words named"

> "the problem i have with the current design is that is not intuitive, some learning curve is
> acceptable, but the things is that the user will enter the platform and dont understand what he is
> seeing, maybe the user will not even know what he is looking for"

And on a first proposal to lead with a guided overview:

> "my concern with that is that the path until the answer will be long, thats why the side menu with
> architecture, diagrams, behaviour made sense to me cause they where like easy access … also i think
> the options become like abstract"

On 11 Nov, after the product was read again from the whole record (`app-design.md` §1):

> "the ui, the style guide we have now i like it colors, shapes, fonts, that i think is ok, the ux i
> think is the problem, i need this to be appealing to the user, intuitive to use, and easy to use,
> average user will use it a couple of times and then get bored we need to mitigate that, at the same
> time the feature we have are i would say necesary"

So the brief for everything after: **keep the style guide and every feature; change how a person
finds, reads and comes back to them.**

---

## 2. The explorations

All are pages of the canvas, kept for reference. A, B and C share one sample file, `nav-data.js`,
which D, E and F reuse.

| | Page | What it tried | What happened to it |
|---|---|---|---|
| — | **App** (rounds 3–7) | The views that explain, inside six entries; later regrouped on the canvas to ten, under *How it's built*, *What it does*, *In detail* | The reference for every screen not redrawn since. Judged "not intuitive" (§1). Its regrouping already had F's sections |
| A | **Nav A - Index** (3 Nov) | Six short nouns in a side menu with icons; the question as the hover title; the menu narrows on Diagrams | Not liked as a whole. Kept from it: **single words, an icon each, a menu that narrows** |
| B | **Nav B - Map first** (3 Nov) | The diagram always there; a docked panel for everything else | Not liked; the user gave no reason of its own |
| C | **Nav C - Moments** (3 Nov) | Top tabs by moment: Understand, Changes, Plan check, Look up | Not liked; the user gave no reason of its own |
| D | **Nav D - Overview first** (7 Nov) | A's menu; an Overview that orients at once: the thesis, the plan's verdict as one line, the containers, the architect's points | Superseded by E and F. Kept from it: **the plan's verdict in one line on the first screen** |
| E | **Nav E - Story and map** (11 Nov) | Five entries (Home, Map, Changes, Plan, Reference). Home as a tour on a first visit and as what changed on a return. One Map, with a panel to *show on it* a feature, a scenario playing, or a change | Left for F. Kept from it: **the tour, the return visit, playing a scenario, a change shown where it landed** |
| F | **Nav F - Sections** (11–16 Nov) | E's behaviour in nine sections; C4 kept pure | **The design.** "i love it" (14 Nov) |

**Why E was left,** the user on 11 Nov:

- On the panel that held features, scenarios and changes together: scenarios "deserves its own
  section, cause the features list can get long, the screen is already crowded".
- On drawing things over the C4 diagrams: "im just worried that we will lose the esence of c4,
  archdoc/classic c4 is not useful here cause this are custom diagrams that would work if those were
  pure c4 diagrams".
- On what was missing: "i think we are leaving some diagrams that can be useful to us like the sequence
  diagrams".

**What E got right, and F kept as behaviour, not structure:** E merged too much into one Map. The App
design's regrouping already had the sections. What E added was how they behave: a home that changes
with the visit, a story that plays, a change shown where it landed.

**The user on F,** 14 Nov:

> "i love it, scenarios functionality looks promising it adds dynamism. to the page. menu looks good,
> functional, easy to understand there is room for improvement but its ok"

---

## 3. Archify

The reference for the deeper views since 30 Oct (`diagrams-proposal.md` §2.1). Its site was read again
on 11 Nov, at version 3.2.0.

### 3.1 Its ten diagram types

Judged by one test: a diagram earns a place only if it answers a reader's question no view already
answers.

| Type | Verdict | Its job in archdoc |
|---|---|---|
| Architecture | Have | The C4 set |
| Sequence | Have, drawn in F | A scenario, as a sequence |
| Entity-relationship | Have | What it stores; each concept opens onto its tables |
| Workflow | Parked (§4) | "What runs when nobody is asking?": the job chain in lanes; scheduled jobs; the CI pipeline |
| Lifecycle | Parked (§4) | "What does an asset go through?", stepped with the playhead |
| Data flow | Parked, to redo (§4) | "What data goes where, and what leaves?" |
| Timeline | Parked (§4) | "How did it get here?": the architecture's history |
| Tree | **Skipped** (§6) | — |
| Class / interface | **Skipped** (§6) | — |
| Waterfall | **Skipped** (§6) | — |

### 3.2 Its viewer

| Archify has | In archdoc |
|---|---|
| Route Journey: inspect and play a route | A scenario, played. Drawn |
| Focus, with upstream and downstream reach | The one-part view: what it touches, what depends on it. Drawn |
| A find box for a node (`/`) | Find a part. Drawn |
| "Live by default": each type moves the way it reads, with a Still switch | Only the current step's arrow moves; reduced motion stops it. Drawn |
| One-page answers: the conclusion first, a panel per question, steps that light the diagram, numbered sources | What Ask returns. The user's own "answers made of views" of 30 Oct (`diagrams-proposal.md` §5.4). Named in the design, not drawn; held (§5) |
| Compare: before and after as one delta diagram | Changes. Parked with the timeline (§4) |
| A presentation stage; export as a short video or a long image | Present mode. Parked (§4) |
| A semantic radar and lens | Not taken |

Its own site says its validation "checks the authored artifact, not the truth of every claim". That
stays archdoc's difference.

---

## 4. Parked: designed for, not drawn

The user, 14 Nov: "just consider those i mentioned, the rest are good to keep in mind in the future we
might add them but for now just what i said". Each fits an existing section, so none adds a menu
entry.

| Idea | Its question | Where it would live | Reuses |
|---|---|---|---|
| The job chain in lanes | What runs when nobody is asking? | Scenarios | The playhead |
| Lifecycles | What does an asset go through? | Data, from a concept | The playhead |
| Data flow, redone | What data goes where, what is personal, and what leaves? | Data | The highlight |
| The architecture's history, with before and after | How did it get here? | Changes | The playhead |
| The plan, on the diagram | Where was each requirement built, and where was it looked for? | Plan | The highlight |
| A feature-by-part grid | Which features use which parts? | Features | — |
| Present mode | Can I show someone? | The tour, full screen; a played scenario as a short video | The playhead |

Also said and not drawn: **"Why is it built this way?"** as a named part of the story. It sits inside
the review today; it is what separates an architect's explanation from a description.

---

## 5. Held: good ideas, for later

Proposed on 16 Nov. The user: "lets hold all of them but take not of them, actually those are really
good ideas we might implement later".

1. **Evidence one click away.** Any box, arrow or sentence opens the lines that prove it, with the
   file and a link to its host. The guarantee is stated in this design and never demonstrated: it shows
   citations as text only. The App design has the evidence toggle and the inspector's *Proven* chip;
   this design does not redraw them.
2. **"Hand it to my agent".** The reader directs an AI; they do not write the code. From a missing
   plan item, a review point, or a gap on the honesty map, one control copies a ready task for their
   coding agent, with the files and lines. A code wiki cannot do it, because its facts are not checked.
3. **Unseen since it changed.** A small mark on every feature, scenario and part that changed since
   this reader last looked at it, as unread mail has. The return visit says what changed overall; this
   says where, from anywhere.
4. **Every question lands on a view.** One suggested question already opens its answer. All should:
   "where are the photos kept?" opens Data; "what does it send outside?" opens the context diagram
   with the outside systems lit.
5. **Correct it in place.** Rename a feature, fix a description, or mark a review point "intended",
   where it is seen. Corrections already survive an update (`rules.yaml`); this design has no way to
   make one.

The same day's three small touches were drawn: the player's keys, the link to the exact view, finding
a part (`app-design.md` §6).

---

## 6. Skipped

The user, 14 Nov: "lets skip diagrams tree, class/interface, waterfall".

| | Why |
|---|---|
| Tree | As a map of the repository coloured by feature or by change, it was a maybe; not wanted now |
| Class / interface | The code level, out of scope since `vision.md` §2.3 |
| Waterfall | Needs measured timings. Drawn from code alone it would imply times archdoc does not have |

Also decided: **Plan stays a checker**, not a tracker of every plan over time ("plan lets leave it as
checker for now", 11 Nov).

---

## 7. The dates

| Date | What |
|---|---|
| 2 Nov | The views' names and placement decided; the spec's revision 7; round 7 drawn in Claude Design |
| 3 Nov | Nav A, B and C drawn. After round 7, *What it does* was also redesigned on the canvas (`design/App Findings.md`, last section, undated) |
| 7 Nov | The Claude Design project moved to an artifact; the standalone project is read-only. The user judges A, B, C and the App design. Nav D drawn |
| 11 Nov | The product read again from the whole record, and the reading agreed. Nav E drawn and judged. Archify's site read. Decided: C4 pure and apart; nine entries; Usage its own entry; Plan a checker. Nav F drawn: the menu, Home, Architecture, the scenario read three ways |
| 14 Nov | "i love it". Chosen: what breaks if a part is down, with why; impact as reach; the honesty map. Both drawn |
| 16 Nov | Usage's four faces drawn. Five ideas held. The keys, the link and finding a part drawn |
| 17 Nov | These three documents written |
