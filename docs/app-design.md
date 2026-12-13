# The app's design after round 7 — sections, views and how they behave

> **What this is:** the app's design as it stands on 16 Nov 2026, written down so that a session
> without the canvas knows every UI and UX decision in it. **Updated 18 Nov:** the branch switcher
> (§3.2) and the places a project's documentation is read in (§6.6), from the accounts design.
> **27 Nov:** §8.1, what was built since without a design round, for the next one.
>
> **A design, not code.** Nothing here is built. It is one page of the design canvas,
> `Nav F - Sections`, at https://claude.ai/artifact/NegMAjEcWMkh7N7X6oRZJQ (the Claude Design project of
> rounds 1–7, moved to an artifact on 7 Nov). The page is a clickable prototype on sample content,
> Immich.
>
> **Where it stands against the other documents.** It was drawn after `views-design.md` (decided
> 2 Nov) and after revision 7 of the app's spec (`../archdoc/docs/platform-surface.md` §16). Where they
> differ, this is the later decision: §7 lists every difference. **The spec took it as revision 8 on
> 17 Nov** (`../archdoc/docs/platform-surface.md` §17): the design, without the plan or the sample's
> provenance. This file stays the full record — §9's sample content and §11 are only here.
>
> Decisions are logged in `decisions.md` (7–16 Nov). Each screen is specified in
> `app-design-screens.md`. How the design got here, what was tried and rejected, and what is held for
> later are in `app-design-history.md`.

| Read | For |
|---|---|
| §1 | What the product is, as this design reads it |
| §2 | The principles the design follows |
| §3 | The navigation: ten entries, and the views that have none |
| §4 | The two kinds of diagram: C4, kept pure, and archdoc's own views |
| §5 | The two mechanisms everything reuses: the playhead and the highlight |
| §6 | What is the same on every screen: search, the link, finding a part, the keys; each place (§6.6) |
| §7 | What changed from `views-design.md`, the spec and the App design |
| §8 | What is drawn, what is a placeholder, what is not drawn |
| §9 | Sample content that was invented for the drawing |
| §10 | The inconsistencies it left, settled on 17 Nov |
| §11 | What each view rests on, as a first reading |

---

## 1. What the product is, as this design reads it

Agreed with the user on 11 Nov, after reading the whole record: "yes this is a good reading of the
project".

**In one sentence:** archdoc explains a codebase the way its architect would, at any size, and proves
every sentence.

**C4 answers one question; a person who understands a project can answer about nine.** The features
now cover all of them:

| The reader's question | What archdoc offers | Where it comes from |
|---|---|---|
| What is it? | The thesis | archdoc's own |
| What is it for? | Features, with coverage | archdoc's own |
| What is it made of? | C4: context, containers, areas, components, landscape | C4 |
| What happens when…? | Scenarios, sequences, every flow | Archify's catalogue, C4's dynamic diagram |
| What does it keep? | What it stores, lifecycles, how data moves | Archify's catalogue |
| How is it used? | Screens, API, command line, running it | archdoc's own |
| Where does it run? | Deployment | C4 |
| What should I know that nobody told me? | The review; what was not read; what is not drawn | archdoc's own |
| What changed, and is it what I asked? | What changed, the plan check, impact | archdoc's own |

That is the ground thirty years of architecture practice (4+1, arc42, C4) says an explanation needs.
What is new is that it is generated, provable, and holds from a script to several repositories.

**Three things the design takes from that reading:**

1. **AI-built code stays the design target, though the product serves any project.** An ordinary
   project needs explaining once. An AI-built one needs explaining, then keeping up, then checking
   against what was asked. Designed for the harder case, the general one follows.
2. **Archify gave diagram forms, and forms do not organise the product.** A catalogue of forms is a
   toolbox: the user must already know which diagram they want. The questions organise the app, and a
   diagram is how one answer is drawn.
3. **The strongest parts are the ones not borrowed:** features with coverage, the review, the honesty
   about what was not read, the plan check. "C4 plus new diagrams" undersells it.

**Two notes from the user, 11 Nov, which the design answers:**

- "ai is changing … so is very likely that this idea will change also, so this tool need to be open
  for improvement". → §2, principle 1.
- "the style guide we have now i like it colors, shapes, fonts, that i think is ok, the ux i think is
  the problem, i need this to be appealing to the user, intuitive to use, and easy to use, average
  user will use it a couple of times and then get bored we need to mitigate that, at the same time the
  feature we have are i would say necesary". → the style guide is unchanged; §2, principles 4 to 6.

---

## 2. Principles

1. **Questions organise; views plug in.** Diagram types will change as AI improves; the reader's
   questions will not. Every section is named for one question, and a view is one answer placed under
   it. A new kind of view becomes a new answer in an existing place, never a new menu entry.
2. **The story is the spine.** Thesis, then features, then scenarios, then what an architect would
   point out, in a reading order. It is the default path on a first visit, never the only one.
3. **C4 is kept pure and kept apart.** The C4 diagrams are the professional documentation: nothing is
   dimmed, played or drawn over them. archdoc's own views reuse the same boxes in the same places, and
   say what they are (§4).
4. **Two mechanisms, reused everywhere:** the playhead and the highlight (§5). The product gains
   views without the user learning a new interaction, and it does not become a gallery.
5. **Useful in thirty seconds, on every visit.** Nobody browses documentation for fun. People return
   when something is new or they have something to do. So Home changes with the visit: the story the
   first time, what changed after.
6. **A short menu of single words, each with an icon.** Nothing is more than one click from the menu.
   The user's condition for any guided path: "the path until the answer will be long, thats why the
   side menu … made sense to me cause they where like easy access".
7. **Every view leads onward.** A feature names its scenario; a scenario names its feature and its C4
   form; a change names where it landed. Shown as *One step away*.
8. **Honest about what it knows.** What archdoc could not read or resolve is drawn on the system
   itself, not only listed on a page.
9. **Kept as they were:** the design system (tokens, the three typefaces, the shapes); the marks
   (Proven, Written by AI, Couldn't be resolved, Not read) and their colours; plain names first with
   the technical term smaller; one question per screen; a sentence before a picture; a judgement never
   shown as a score (`platform-surface.md` §1, rules 9 to 25).

---

## 3. Navigation

### 3.1 The side menu: ten entries in four groups

Single words, an icon each. Hovering an entry gives its question. The menu narrows to its icons, and
the group labels become separators.

| Group | Entry | Its question | Holds |
|---|---|---|---|
| — | **Home** | What is this, and what is new? | The story on a first visit; what changed on a return visit |
| How it's built | **Overview** | Where does it run, and what talks to what? | Since 26 Nov: the whole system in one picture — zones by where each part runs, outside services by provider at the edge, logos, host and port on each box, protocol and port on each arrow; a box selected or found. Not C4, so apart from Architecture. Drawn in Nav F on 28 Nov, from the built one; its look is the slides' drawing (`docs/academic/diagrams/general-architecture.*`). On a system, on the System map below the links |
| | **Architecture** | How is it put together? | The C4 diagrams, and nothing else (§4) |
| | **Data** | What does it store, and how does data move? | What it stores; how data moves. Not C4, so kept apart |
| What it does | **Features** | What is it for? | All the features — since 25 Nov each a process, end to end, its page the process standing still (`design/Features as processes.dc.html`, `docs/local-version.md` §16.11) |
| | **Scenarios** | What happens when…? | The chosen stories — since 25 Nov examples of the features, each one path through its feature; each read three ways |
| | **Usage** | How is it used? | Screens, API and the command lines, on one layout |
| Keeping up | **Changes** | What changed since you last looked? | Each change, and where it landed. A count sits on the entry on a return visit |
| | **Plan** | Did it build what you asked? | The plan check, as a checker — **hidden since 24 Nov** (decisions): archdoc can't tell a person works from plans |
| In detail | **Reference** | Where is the complete detail? | Every part, route, table and flow |

**Settings** is not drawn in this design; it stays as the App design has it.

### 3.2 The top bar

The wordmark; the repository, its branch and when it was read; one box to **search or ask** (⌘K);
**Copy link** (§6.2); **Share**.

**The branch is a switcher** (decisions, 18 Nov), in every place. Its menu lists the branches
documented, each with when and at which commit. Choosing one shows a band under the bar, "You're
reading release, as of 3 days ago · 51b0a2e. Every view shows this branch", with *Back to main*. Each
branch is documented on its own, with its own versions. A private project's bar differs (§6.6).

The status pill, the breadcrumb switcher, the theme switch, ⋯ and the "you" slot of the App design
are not redrawn here. They stay as the App design has them — but for the status pill, which since 24
Nov sits beside the branch, and **Enhance with AI**, last in the bar: both drawn in
`design/Enhance with AI.dc.html` (`docs/local-version.md` §14.9).

### 3.3 Views with no menu entry

Five views are reached from somewhere, never from the menu. Each opens with a breadcrumb back to
where it belongs, and the menu keeps that entry lit.

| View | Reached from | Breadcrumb |
|---|---|---|
| One feature | Features; Home; a box's panel; a change; an entry in Usage | Features › *its name* |
| One scenario | Scenarios; Home; a box's panel; a feature; an entry in Usage | Scenarios › *its name* |
| One change | Changes; Home on a return visit | Changes › *its name* |
| One part, and three questions about it | A selected box in Architecture; a suggested question on Home | Architecture › *its name* |
| What archdoc knows (the honesty map) | Home, beside the thesis and at the end of the tour | Home › What archdoc knows |

---

## 4. Two kinds of diagram

The user, 11 Nov: "im just worried that we will lose the esence of c4, archdoc/classic c4 is not
useful here cause this are custom diagrams that would work if those were pure c4 diagrams". Decided
the same day: "yes pure c4 separate".

| | **C4**, in Architecture | **An archdoc view** |
|---|---|---|
| Which | Context, containers, components (areas), deployment, dynamic | A feature's slice; a scenario playing; a change where it landed; one part's reach; what breaks; the honesty map |
| Drawn over | Never. Only selecting a box, which outlines it | Dimmed, numbered, tagged, hatched or animated, as the view needs |
| Title and key | Always: its type and scope, and a key for every style it uses (rule 23) | A band above it: what kind of view it is, its question, one sentence |
| Says what it is | "Container diagram for Immich" | "… · an archdoc view" in the band |
| Classic C4 switch | Yes, on all five | No. The switch means nothing on a diagram that is not C4 |
| Download | SVG, PNG, Mermaid, Structurizr DSL, C4-PlantUML | Not offered in this design |
| Its boxes | Selectable; a panel opens | Not selectable, except in the one-part view, where selecting a box changes the subject |

**The same boxes, in the same places.** An archdoc view is drawn on the layout of *Apps and services*,
so the reader recognises the system they saw in Architecture.

**A scenario exists in both kinds, and each links to the other.** In Architecture it is C4's dynamic
diagram: only the parts it crosses, its arrows numbered, nothing moving, ready to export. In Scenarios
it is played. This settles round 7's finding that the dynamic diagram "from the Map alone … can't be
reached" (`design/App Findings.md`, round 7, §2).

**Data is neither.** What it stores and how data moves use their own notations (a conceptual ERD; a
data-flow picture), carry a title and a key, and have no Classic C4 look.

---

## 5. Two mechanisms

### 5.1 The playhead

One position in an ordered story, with one set of controls: play or pause, previous and next, a dot
per step that can be picked, and a chip saying whether the step happens *while you wait* or *in the
background*. Steps that run later are drawn dashed, in the dots and in the pictures.

**Used now:** a scenario. The same playhead drives all three ways of reading it (played on the parts,
as a sequence, as steps), so switching the way of reading keeps the place.

**Meant for, when they are drawn:** a lifecycle's states, the job chain, the architecture's history
(`app-design-history.md` §4).

### 5.2 The highlight

One thing shown on the system: what belongs to it stays lit, the rest dims to about a fifth, and a
small tag can sit on a box.

| What is highlighted | Where | Tags |
|---|---|---|
| A feature's parts | Its own view; the small map on Home; the small map in Usage | — |
| A scenario's steps so far | The scenario, played | The step's number on each arrow |
| Where a change landed | The change's view | What changed, on the box: *New route*, *Now Valkey 9* |
| What a part touches, or what depends on it | The one-part view | *through immich-server* on parts reached indirectly |
| What breaks if a part is down | The one-part view | *Down* on the part, hatched; *depends on it* on its callers |
| What archdoc knows | The honesty map | *Partly read*, hatched; a count of what couldn't be resolved |
| A part found by name | Any diagram (§6.3) | — |

---

## 6. The same on every screen

### 6.1 Search and Ask

One box in the top bar, opened by ⌘K. It finds diagrams, features, scenarios, flows and tables as you
type. When what is typed is not a name, it offers to **ask** it, and says the answer comes "as one
page: the conclusion first, each claim cited, with the diagrams it needs".

Home offers three suggested questions on a first visit and two on a return visit. One of them,
"What happens if machine-learning is down?", opens the view that answers it. The others open the
box with the question typed. The answer page itself is not drawn (§8).

### 6.2 A link to exactly what is on screen

**Copy link**, in the top bar on every page. The link carries the view, the selected part, and the
step a scenario is on. A short message confirms it and says the view in words: "Link copied ·
Scenarios › Uploading a photo › step 4 of 6".

| On screen | The link, after the repository's address |
|---|---|
| Home | *(nothing more)* |
| A C4 diagram, a box selected | `/architecture/containers?part=immich-server` |
| A dynamic diagram | `/architecture/dynamic/upload` |
| One part, one question | `/architecture/part/machine-learning/down` |
| Data | `/data/data`, `/data/dataflow` |
| A feature | `/features/face-and-people-recognition` |
| A scenario, a way of reading, a step | `/scenarios/upload/seq?step=4` |
| Usage, a face, an entry | `/usage/screens/timeline` |
| A change | `/changes/14-oct` |
| The honesty map | `/about/what-was-read`, `/about/what-the-ai-wrote` |

The paths after the address are the design's proposal, not a decided URL scheme. Since 18 Nov the
address itself is decided (decisions): the app is on `app.archdoc.dev`, a public repository at
`/{owner}/{name}`, a private project at `/o/{organisation}/{project}`, another branch at
`/tree/{branch}` before the view. Before that, `archdoc.dev` in the design was the
placeholder domain of the earlier rounds.

### 6.3 Finding a part

A small box, **Find a part**, in the toolbar of every diagram; `/` moves to it. As you type, the
matching boxes stay lit and the rest dim, with a count ("1 found"). Enter selects the first match
where boxes can be selected: in Architecture and Data its panel opens; in the one-part view it becomes
the subject. Esc clears it.

### 6.4 The keys

| Key | Does | Where |
|---|---|---|
| ⌘K, Ctrl K | Opens search and ask | Everywhere |
| Esc | Closes search, a menu, the find box | Everywhere |
| `/` | Moves to Find a part | Any diagram |
| Space | Plays and pauses | A scenario. A focused button keeps its own Space |
| ← → | Previous and next step | A scenario |

The scenario's player shows its keys. No key works while typing in a box.

### 6.5 Marks, colour and motion

- **Magenta** is only for links, selection, and the step or part that is current.
- **Ochre** is only for *Couldn't be resolved* and, since 24 Nov, warnings (`design/Banners.dc.html`).
- **Banners** are of three kinds, one look each (24 Nov): a notice in the page, a status strip under
  the bar, a warning strip — `design/App Findings.md`, "Banners".
- **A grey hatch** is only for *Not read* and *Partly read*, and for a part switched off as *Down*.
- **The diamond** and the words *Written by AI* mark a block the model wrote.
- **Dashed** means later: a step in the background, an answer coming back, a call that could not be
  followed (that one in ochre).
- **Motion:** the arrow of the current step moves along its length. With reduced motion it stays
  still; nothing else in the design moves.

### 6.6 In each place: public, private, not updated, deleted, no access

Added 18 Nov with the accounts design (`accounts-design.md` §4). The prototype's review bar has a
**Place** row for them.

- **Private, signed in.** The bar shows the organisation and the project ("Acme Labs / immich") and a
  **Private** mark. Copy link stays; Share is absent, since private projects have no share links.
  The avatar opens the account menu.
- **No line references on a private project.** archdoc never has the code, so every `file:line`
  shows its file only. The line under the summary reads "each sentence names the file it comes from".
  AI-written text, search and asking all stay.
- **Not updated.** A banner on every screen: "No update in 40 days. This is immich's main as of 9
  Oct…", with *Check its setup →*.
- **Deleted.** A banner on every screen: read-only until a date.
- **No access.** The plain 404, word for word a page that doesn't exist. It shows no project name, no
  Private mark and no search.

A private project's address is `app.archdoc.dev/o/acme-labs/immich`, and the link keeps the branch as
GitHub does: `…/o/acme-labs/immich/tree/release/architecture/containers` (decisions, 18 Nov). Copy
link's message names the branch: "Link copied · release · Architecture › Apps and services".

---

## 7. What changed

Against `views-design.md` (2 Nov), revision 7 of the spec, and the App design of rounds 3 to 7.

| Was | Now | Why |
|---|---|---|
| Six menu entries, filled (`views-design.md` §6, decision 5); the App design had regrouped them to ten | **Nine entries in four groups**, single words with icons | Scenarios and Features each need a section: "the features list can get long". A menu of single words was the one thing kept from the first explorations |
| *Overview* | **Home**, which changes with the visit | A reason to come back. Reverses revision 4's "No 'since you last looked' here" for return visits |
| *What changed* | **Changes** | Single words |
| *Did it build what I asked?* | **Plan**. The question stays as the page's title | Single words. It stays a checker (decided 11 Nov) |
| *Map*: C4, the data lenses, a scenario on the map, Compare, saved views | **Architecture**: C4 only. **Data** apart | C4 was being diluted (§4) |
| *What it does*: Features, Scenarios, How it's used, every flow | **Features**, **Scenarios**, **Usage**, each an entry. Every flow is in Reference | One question each |
| *How it's used* | **Usage** | Single words |
| The Classic C4 switch on the Map's canvas | Only in Architecture, on the five C4 diagrams | It means nothing on a diagram that is not C4 |
| The dynamic diagram reached only from a scenario's "Show on the map" | Its own tab in Architecture, with a scenario picker; linked both ways with the played scenario | Round 7's finding |
| A scenario's page: the sequence and the steps together, "the same story twice" | **One story, three ways, one playhead**: played, as a sequence, as steps | Round 7's finding; and playing it "adds dynamism" (the user, 14 Nov) |
| A feature's slice in three bands: its own, borrowed, used everywhere | A feature's parts lit on *Apps and services* | The highlight, reused. The three bands are not drawn here (§8) |
| Impact: a panel listing what an element touches (`platform-surface.md` §6.4) | **The one-part view**: what it touches, what depends on it, what breaks without it, on the diagram, with the reason for each | "people will [see] exactly how each box interact with others" (14 Nov) |
| Coverage as a page, *About these docs*, reached from the trust sentence | **The honesty map** as well: the same picture, by what archdoc knows | The guarantee, made visible |
| The trust sentence at the foot of the Overview | A link beside the thesis, "How much can you trust it?", and one at the end of the tour | It opens the honesty map |
| Lists and tabs only | **Keys** for the player, **a link** to the exact view, **finding a part** by name | Usability (16 Nov) |
| The Review: three points on the Overview, a full page, and in place (decision 4) | Three points as part 4 of the tour; a count in a box's panel | The full page and the points in place are not redrawn (§8) |

**Unchanged:** the design system; the marks; the walkthrough around a diagram (*What it shows*, then
*What to notice*); features, scenarios and their names; the Classic C4 look itself; everything in the
App design that this page does not redraw (§8).

---

## 8. Drawn, placeholder, not drawn

**Drawn and working in the prototype**

- The nine-entry menu, and its narrow form.
- Home: the tour of a first visit; the return visit.
- Architecture: five C4 diagrams, the Classic C4 look, Download, a box's panel.
- Scenarios: the list; a scenario played, as a sequence, as steps.
- Features: the list; a feature's view.
- Changes: the list; a change where it landed.
- Usage: four faces.
- The one-part view, three questions.
- The honesty map, two tabs.
- Search; the link; finding a part; the keys.
- The branch switcher, and the five places of §6.6 (18 Nov).

**A placeholder, carried over**

- **Data:** the two existing diagrams. No lifecycle; *How data moves* is still the upload numbered
  again, not what leaves and what is personal.
- **Plan** and **Reference:** simple pages.
- **Ask:** the box opens; the answer as one page is not drawn.
- **Features:** twelve of the seventeen have no line in the sample data.
- **"Yours"** on the return visit: one sentence, not a feature.

**Not drawn in this page; the App design still holds for them**

Settings; Share's contents; the breadcrumb switcher; the system level and
Home's cards; Generating; notifications; the §4.8 states; the phone width; the
dark theme; the partial read (the status pill, Update, the state without AI and the failed AI step are
drawn in `design/Enhance with AI.dc.html`); the 21-line script; *Not
drawn* in About these docs; the Review's own page and its points in place; a feature's three bands and
its coverage list; Compare and saved views; every flow's own page; component, table and document
pages.

**Drawn in another page:** sign-in, accounts, organisations, a project's setup and settings, and the
trust page are in the `Accounts` page since 18 Nov (`accounts-design.md`). The **Enhance with AI** button, its five
states, Where AI runs, the state without AI's notes and the status pill's popover are in the
`Enhance with AI` page since 24 Nov (`local-version.md` §14).

**Discussed and held or parked:** `app-design-history.md` §4 and §5.

### 8.1 Built without a design round — for the next one (27 Nov)

Built from a conversation, not drawn on the canvas. Each works and is tested; each is first-draft UI,
listed so the next design round can take it up. The user liked the card's icons on sight.

**Drawn 28 Nov**, from the code at engine `f711f3c`: 1–2 in `Projects on this machine`, 3 and 6 in
`Enhance with AI`, 4 in `Accounts`, 5 and the Overview in `Nav F`; each *To improve* answered in the
drawing, and the code's consistency pass on `UI consistency` (`design/App Findings.md`, *From the code*).

**1. The Projects card's actions, as icons** (engine, `web/app/src/screens/Projects.tsx`). *Open →*
and *Update* stay as words, the two things done most. *Show in folder*, *Share with your team*,
*Start over…* and *Remove from the list* became four small icons at the card's right, drawn as the
top bar's are (a 16-unit grid, a 1.6 stroke): a folder, two people, a circular arrow, a cross. Muted
until hovered; outlined while their panel is open; each named on hover (`title`) and to a screen
reader. The actions sit at the card's foot, so the cards of a row line up. The alternative offered —
a ⋯ menu like the top bar's, each item with a line saying what it does — was declined for the icons.
*To improve:* the names show only on hover, so on a touch screen the icons are unexplained; a
card with a panel open no longer lines up with its row; the four icons are archdoc's own drawing, not
from a set; and whether *Remove from the list* and *Start over* belong beside the everyday two.
*Built 28 Nov, from the design (Projects on this machine):* the hosted card's look — a serif name at
20px, the folder in mono, the actions as links over a rule — two cards a row in the 880 column; a
card's panel opens under its row, the row's width, a notch at its icon, the card's border in ink and
the icon outlined on a pale fill; on a touch screen and at phone width the icons show their names. A
project gone missing offers *Find it…* (Add a project) and Remove alone.

**2. Start over** (engine; it replaced *Remove archdoc's files*, built and dropped the same day).
The circular arrow opens a panel under the card: "Starts box-office over, as on its first day: archdoc
reads it again, free and offline, and opens it — version 1, no AI." Then what goes to the Trash, in a
folder named "box-office — archdoc files": `.archdoc/` (its version history, the model and any AI
explanations) and how many files archdoc wrote in `docs/architecture/`. What the person wrote — a
chapter written in, `rules.yaml`, a saved layout — is named one by one behind an unticked box. Then
*Start over* and *Cancel*; the project opens on its first day. Where there is no Trash, it says so and
offers no button. *To improve:* the panel is plain text and bullets in the share panel's box; the wait
while the project is read again shows only "Starting over…" on the button; nothing says afterwards
where the files went (the panel said so before); and the box for a person's files, unticked, may
surprise someone who meant "everything".
*Built 28 Nov, from the design:* "Start box-office over"; the Trash's folder as a small-caps label; what
goes as rows, path and what it is ("`.archdoc/` · its 2 versions, the model and the AI's
explanations"); the person's files in a pale box, "Also what you wrote — N files", with a line naming
them ticked or not; *Start over* in ink, *Cancel* a link. While it runs, a box with what is happening,
the seconds and a moving bar; afterwards the project stays on Projects, its card saying "Started
over." and where the files went, its line "version 1, from the code alone · opened just now".

**3. Remove the AI's work** (engine, `web/app/src/shell/Enhance.tsx`). A link under *Where AI runs*
in the *Enhanced* popover — "Remove the AI's work… Back to the facts alone, free; Enhance asks anew" —
and on the popover shown when AI is not set up, since it asks no model. It opens a confirmation:
"Removes what AI wrote here: the descriptions of 4 parts, what 16 parts do and the whole system…, and
the answers Ask and Did it build what I asked? remember", then that it is free, that the facts and
every version stay, that What was sent to AI keeps its record, and that enhancing again is paid again.
*Cancel* · *Remove the AI's work*. The button then reads *Enhance with AI* again. Local only (the
`update` capability). *To improve:* a destructive action as a link in small text; no undo (the Trash
is Start over's, not this one's); and Changes shows the version it records as descriptions gone,
with nothing saying why.
*Built 28 Nov, from the design (Enhance with AI):* a row of its own under *Where AI runs*, above a rule:
an ink, underlined link. The confirmation, with ◇: a pale box, "Removes what AI wrote here", then three
marked lines — ✓ free, ✓ the facts and every version stay, ! no undo, with the switch as the way to only
set it aside; *Remove the AI's work* in ink; a toast afterwards: "Removed. These docs are from the code
alone; Enhance asks anew." The switch goes back on.

**4. The Setup page while the first publish is built** (platform, `web/src/accounts/project.tsx`).
Before the first version, Setup no longer reads "Waiting for the first publish…" once CI's publish has
arrived. A quiet notice, *The first publish arrived · building it*, says "From main at b81f33f, just
now" and the build's step: waiting for the worker; "Building the documentation from it…"; "Explaining
it with AI: what each part does, then the features and scenarios. This takes a minute or two; the
documentation opens here when it's done." A build that failed: *The first publish arrived, but its
build failed*, with the reason. A refused publish: *The last publish was refused*, with the platform's
message (another project has the repository, the branch doesn't publish…). Built because the first
real run from GitHub showed "Waiting…" for 1 min 40 s after the publish had arrived. *To improve:* no
progress bar or elapsed time; the steps are words, not the three-step strip a first run could show;
and the refused notice is the same box as the others. Since (28 Nov): a moving bar while it is built;
before anything has arrived, "No publish has arrived yet." and what to do, with no bar — the user saw
the bar move with no CI running and took it for a fault (archdoc sees a publish arrive, not CI start). Since (10 Dec): the bar starts with the run again — honestly: the workflow's *started* job tells
archdoc the run began (decisions, 10 Dec), and the box reads *The run started · reading the code in your
CI*, with the strip Started ✓ · Reading the code · Arrived · Building · Opens here and *See the run →*. A
run whose generate failed: the notice *The run sent nothing: its generate job failed*; nothing for 30
minutes: the dashed box *A run started, but nothing arrived.* Nothing at all: *No run has started yet.*
The Versions page shows a run under way above its lists, in the same boxes.
*Built 28 Nov, from the design (Accounts, Setup):* nothing yet is a box with a dashed edge and no bar;
arrived and building keep the moving bar, 3px of ink along the box's bottom edge, with a four-step
strip under the text — Arrived ✓ · Waiting for the worker · Building · Opens here, then Arrived ✓ ·
Picked up ✓ · Building · Opens here: done filled with ✓, the current step bold on a solid ring, those
to come muted on a dashed one. `aria-busy`; the bar stands still for reduced motion. The code's own
messages kept; a failed build and a refused publish stay notices.

**5. Coverage — What archdoc knows in the menu, in three tabs** (engine, 28 Nov;
`web/app/src/screens/trust/Trust.tsx`, `screens/Coverage.tsx`). The menu's *In detail* group gained
*Coverage*, beside Reference, with a circle a share of it filled: What archdoc knows, renamed, and
reached from the menu now as well as from Home — the user's call, against §3.1's ten entries. Three
tabs, each the same Apps and services diagram marked its own way, with one sentence in the band:
*What was read* (proven, hatched where read in part; below, every application's code and file), *What
the AI wrote* (as before), and *What wasn't read* (each box tagged "2 folders not read · 7 in part · ?
3", hatched; under the picture what has no box; then the report). The report: a row of jumps, then
serif section headings with counts — not read at all (by folder: files, language, why, three names),
read in part, couldn't follow, what the AI didn't write (whether it was asked or failed, parts not
written about, an explanation of an earlier architecture, parts with no description, and the
sentences its check took out or rewrote, quoted before and after), left out on purpose (closed),
beyond what reading code can tell. On Immich the first sentence: "archdoc read 5 applications: 1,761
files of code. It couldn't read the Kotlin, C and Java in mobile/android/app, the SQL in
server/src/queries and the Swift in mobile/ios, and 9 more. 33 files were read only in part and 10
calls go to an address known only at run time." *To improve:* the name; the tags on a crowded
diagram; whether quoting a rewritten sentence's first words reassures a reader or alarms them; Home's
link and its trust sentence as one. Since (28 Nov): the diagram is shown on asking, What the AI wrote
lists its words part by part, the tabs align with the page, and the ⋯ menu dropped the version and
What archdoc knows; the check's rewrites no longer keep a fact's label, "(code:19)", in their words.

**6. Show the AI's work, and the platform's Enhance box as the local one** (engine, 28 Nov;
`web/app/src/shell/Enhance.tsx`, `aiview.tsx`, `aiwork.ts`). In the *Enhanced* popover, under What it
wrote, a bordered row with a switch: **Show the AI's work**, and one line — on, "Off, these docs read as
from the code alone. What AI wrote is kept, and back at once — nothing is asked again."; off, "Hidden:
…; on shows it again, free." Off, the top bar's button reads *AI hidden*, and the pages read as from the
code alone (where an explanation stood, one notice: "The AI's work is hidden: … Enhance with AI, at the
top, shows it again."). Kept per project in the browser; every model, local and hosted. On the
platform the box now matches the local one: "Enhanced with AI by Haiku, online · Nov 27 · $0.012";
What it wrote counted (descriptions, parts, the whole system); the switch; *What was sent to AI →*, a
second view listing each stage — grouping, what it is for, the features, the key scenarios, the check
— with its model, tokens and cost; *Close*; and, for Admins and Owners of a private project only,
*Enhance again…*, which confirms first ("Ask AI anew for this version?") with what it sends and what
it costs. A public visitor or a Member sees no Enhance again. *To improve:* the switch is drawn here,
not from the design system; *AI hidden* uses the enhanced face, so hidden and shown look alike but for
the words; What was sent to AI on the platform is a view in the popover, not the local page.
*Built 28 Nov, from the design (Enhance with AI):* *AI hidden* has its own face, a dashed muted ◇. The
switch is square — a 32×18 track, an 11px knob, ink when on — in a bordered row, "Show the AI's work ·
on/off". Hidden, Home says so where What is it for? stood, in the notice look with *Show it*, and its
tag reads "Read from the code alone · the AI's work is hidden"; a component's page says its description
is kept, never "isn't enhanced". A toast when it is hidden or shown again. Where AI runs' note: "A key is
looked for in the order shown…".

**7. One look for each thing done twice — built 28 Nov** (engine and platform; `UI consistency.dc.html`,
`decisions.md` 28 Nov). Three layouts, one measure each: a reading page is one centred column of 1080,
its question 30 below the bar (92 from the menu at 1440, measured on every page); a diagram view the
whole width, a 48 toolbar — tabs or breadcrumb at its left, tools at its right — and a 16 gutter
round the canvas (Overview's tools moved right; a scenario and a change are diagram views — a feature was, until item 8);
a page with no side menu, Projects and the account pages, one column of 880. Coverage takes the common
header. Underlined tabs switch what a page shows; the small-caps toggle is an option on it; the pills
are gone. Sections serif 22 with a mono count; labels one token, phrased as questions above a title;
standalone links unlined, those in a sentence faintly; one text box with the lens; › between places;
every dismissal the bordered button at the right, one notice at a time.

**8. Built as drawn, from a side-by-side pass — 28 Nov** (engine and platform; Nav F, Features as
processes, Accounts; `decisions.md` 28 Nov). Every screen was set beside its design at 1440, light, and
each difference listed before anything changed; the user chose which to build. Built: the wordmark in
Spectral 19 with a divider; a selected row tinted with a magenta edge; a canvas's panel only once
something is selected; a part's toolbar starting *Architecture › api*; "◇ What to notice." beneath
Overview and Architecture too; Overview's canvas its drawing's size and *↓ Download*. Home: the step you
are on numbered in ink, three questions to ask, each part's sentence serif 21, the features as rows over
rules, *All N features →*, the review as rows. A **parts map** — names only, lit and dimmed, zoom and
drag — on Home, a feature's page and Usage. Features as rows inset 14 with *N examples* in magenta;
Scenarios a group per feature, the feature at the left; Usage's list unboxed, its entry a box with a
serif title and the parts it touches; Coverage's hint beside its diagram button. A feature's page is a
reading page, as Features as processes draws it. Projects and the account pages: content 880 wide at
280; the organisation switcher a tile, a name and a role; account rows plain inside their box.
*Kept, by the user's choice:* the dotted underline under what AI wrote; the page's name in the
breadcrumb; the canvas's own controls on the canvas; the citation chips under Home's first sentence;
couldn't-follow as boxes; Changes as built; two project cards a row; what is built but not drawn —
the minimap, the zoom buttons, Legend, the status bar, *Automatic layout*, Compare, Saved views — until
the design is updated. *Not built:* Projects' *Settings* button — nothing is behind it yet.

---

## 9. Sample content invented for the drawing

Immich's thesis, features, scenario steps for the upload, review points, changes and plan come from
the earlier rounds (`platform-surface.md` §16.2, `design/App Findings.md`). Everything below was
written for this page and is **not** from a run:

- The steps of *Signing in with OAuth* and *An admin deletes a user*.
- Every sequence diagram's messages, and what each step "stands for".
- Which parts each feature uses, and which feature each change landed in.
- For each of the seven parts: what stops, what degrades, the reasons, how it depends, and the lines
  cited.
- The four listed gaps of the honesty map and their lines; "4,812 of 4,951 files" and "139 Kotlin and
  Swift files" are from round 3's guesses.
- Usage: the six screens, six API calls, five admin commands and four upload commands, with their
  facts; "300 routes", "14 commands" and "4 commands" follow the App design's counts.
- The suggested questions, the "pick up where you left off" cards and the "Yours" sentence.

One drawing choice: the columns of *Apps and services* are spaced wider than in the shared sample
layout, so an arrow's words fit between two boxes.

---

## 10. Settled before building — 17 Nov

The ten inconsistencies this design left open, settled by the user on 17 Nov as recommended
(`app-build-plan.md` §2):

1. **Nine entries against rule 15's seven:** the rule is reworded — no group holds more than three
   entries, and no menu more than four groups.
2. **The plan strip's ochre edge:** a dark ink edge, like the band. Ochre stays for *Couldn't be
   resolved*.
3. **Home's first visit is long:** kept, with the tour strip; judged in S4 on real repositories.
4. **"What breaks":** one set of words, *Stops* · *Degrades* · *Not affected*; the *Degrades* group's
   heading says "still works, with something late or missing".
5. **Its mark:** *Proven*, a rule over proven facts (rule 24), with its "Worked out from…" line, and a
   line that whether a call always runs is not known.
6. **The Classic C4 switch:** "archdoc's look" · "Classic C4".
7. **Two "Command line" tabs:** kept, with the tool's name beneath.
8. **"An archdoc view":** the on-screen term.
9. **The link's shapes** (§6.2): the route scheme.
10. **The Review's own page:** Home › What an architect would point out — no menu entry; reached from
    the tour's part 4 and a box's panel.

---

## 11. What each view rests on — a first reading

Not a plan. It says only whether a view needs facts archdoc has, the interpretation
(`platform-plan.md` §9.6, S1), or fact work not yet done.

| View | Rests on |
|---|---|
| Architecture, the C4 diagrams | Facts, as today, at C4's standard (revision 7). Areas, descriptions and *What to notice* are the interpretation's |
| The dynamic diagram; a scenario played; as a sequence; as steps | The interpretation's scenarios, each step standing for proven steps of flows; the job chain in the facts (1 Nov) |
| A feature's view; the small maps | The interpretation's features, traced to the parts they reach |
| A change, where it landed | The diff, as today, placed in a feature: that placement needs concepts that stay the same between runs (`diagrams-proposal.md` §3.4), not yet built |
| One part: what it touches, what depends on it | The container graph: facts, proven |
| One part: what breaks without it | Built per way in, by two rules over the facts: a part's tables in its one database, its jobs in its one queue store (`app-build-plan.md` S3.5b). A call to an address set at run time cannot be tied, and is said to be unknown. Whether a call always runs is not known either (`diagrams-proposal.md` §4.14, §12 question 12, parked) |
| The honesty map | The coverage report and the unresolved state, both built; drawn on the diagram |
| Usage: Screens | Pages and the routes each calls (1 Nov). What a screen shows still needs its markup read |
| Usage: API, Command line | Routes, the OpenAPI document, commands and what they change |
| Home on a return visit | What changed since this visitor last looked, as today |
| The link; finding a part; the keys | Nothing new |
