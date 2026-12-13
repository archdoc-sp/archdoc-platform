# The app's design — screen by screen

> Each screen of `Nav F - Sections`, as drawn on 16 Nov 2026: the question it answers, what it shows
> in order, what can be done on it, and where it leads. **A design, not code** (`app-design.md`, which
> holds the principles, the navigation and what changed). The examples are Immich's; §9 of
> `app-design.md` says which were invented.
>
> Load the section of the screen being built, not the whole file.

| § | Screen | Menu entry |
|---|---|---|
| 1 | The shell | — |
| 2 | Home, a first visit: the tour | Home |
| 3 | Home, a return visit | Home |
| 4 | Architecture: the C4 diagrams | Architecture |
| 5 | A box's panel | Architecture, Data |
| 6 | One part, and three questions about it | Architecture |
| 7 | Data | Data |
| 8 | Features, and one feature | Features |
| 9 | Scenarios, and one scenario read three ways | Scenarios |
| 10 | Usage: four faces | Usage |
| 11 | Changes, and one change | Changes |
| 12 | Plan | Plan |
| 13 | Reference | Reference |
| 14 | What archdoc knows: the honesty map | Home |
| 15 | Search and Ask | — |
| 16 | The pieces screens share | — |

---

## 1. The shell

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ archdoc │ immich-app/immich  [⎇ main ▾] read 2 h ago   [ Search, or ask… ⌘K ]  Copy link  Share │
├───────────────┬──────────────────────────────────────────────┬───────────────┤
│ Home          │                                              │ a box's panel │
│ HOW IT'S BUILT│                                              │ (opened by    │
│ Architecture  │                 the screen                   │  selecting a  │
│ Data          │                                              │  box)         │
│ WHAT IT DOES  │                                              │               │
│ Features      │                                              │               │
│ Scenarios     │                                              │               │
│ Usage         │                                              │               │
│ KEEPING UP    │                                              │               │
│ Changes    2  │                                              │               │
│ Plan          │                                              │               │
│ IN DETAIL     │                                              │               │
│ Reference     │                                              │               │
│ « Narrow menu │                                              │               │
└───────────────┴──────────────────────────────────────────────┴───────────────┘
```

- **The menu** is 176 px wide, or 52 px narrowed to its icons. The current entry has a magenta bar at
  its left edge and the surface colour behind it. The group labels are small capitals; narrowed, they
  become thin rules.
- **The count on Changes** shows only on a return visit, when there is something since the last look.
- **A screen is one of two kinds.** A *page* is a column of text, at most about 1,000 px wide, that
  scrolls. A *canvas* has a toolbar across its top, a dotted ground, and a diagram or a list under a
  heading; a box's panel can open at its right.
- **The branch** is a switcher (since 18 Nov). Its menu, "Branches documented", lists each with
  *default* on the default and when and at which commit it was read. The current one has a check
  and the selection tint. Another branch adds a band under the bar: its name in a mono tag, "You're
  reading release, as of 3 days ago · 51b0a2e. Every view shows this branch; the default is main.",
  and *Back to main*. The menu's foot says how branches get documented: in a private project, "Admins
  choose which publish in Project settings › Branches".
- **In a private project** the bar is: wordmark │ "Acme Labs / immich" with a **Private** mark (a lock,
  small capitals, an ink border) │ the branch │ search │ Copy link, then the avatar. The avatar's menu
  has the name and email, *Acme Labs projects*, *Account settings*, *Sign out*. Banners sit between
  the bar and the screen: *not updated* in ochre with *Check its setup →*, *deleted* in ochre, another
  branch in the panel colour. With no access, the bar keeps only the wordmark and the avatar, and the
  screen is the plain 404 (`app-design.md` §6.6).
- **A canvas's toolbar** holds, left to right: a breadcrumb where the view has no menu entry; the
  view's tabs; then, at the right, Find a part, a link to the view's other form where it has one, the
  Classic C4 switch, and Download. Each appears only where it applies.

---

## 2. Home, a first visit: the tour

**Answers:** what is this?

A strip stays at the top while the page scrolls: **The tour**, its four parts numbered, the current
one underlined in magenta, the ones passed filled in, and "about three minutes" at its right.
Selecting a part scrolls to it.

**1 · What is it?**

- The thesis, in the serif face at 21 px.
- Its mark: "Written by AI from the facts · every sentence opens onto its lines", and a link, **How
  much can you trust it? →**, to the honesty map (§14).
- "Or ask it something:" and three questions. *What happens if machine-learning is down?* opens that
  answer (§6). The other two open Search with the question typed.

**2 · What is it for?**

- One sentence: "A photo library first, with sharing, people and search around it. Pick a feature to
  see which parts of immich it uses."
- At the left, the first five features: a name and a line each. One is selected.
- At the right, a small map of *Apps and services* with only the names on its boxes. The selected
  feature's parts are lit and the rest dimmed; picking another feature changes it at once.
- Under the map: "*Face and people recognition* uses 5 of the 7 parts." and **Open the feature →**.
- Under the list: **All 17 features →**.

**3 · What happens when…?**

- One sentence: "Three stories explain how immich works. Play one and watch it cross the parts, step
  by step."
- A card for each scenario: its question; a dot for each step, solid for *while you wait*, dashed for
  *in the background*, a thin rule between the two; "6 steps · 3 while you wait, 3 in the background";
  and **Play it**, which opens the scenario playing (§9).

**4 · What should you know?**

- "What an architect would point out, reading the same facts."
- The review's first three points, each tagged *Observation* or *Question*.

**The close**

- "That is immich, in four parts."
- The trust sentence, and: "The next time you open it, this page starts with what changed since
  today."
- **See the architecture, as C4 →**, **Every part, in Reference →**, **What archdoc couldn't read →**.

---

## 3. Home, a return visit

**Answers:** what is new since I was last here?

In order:

1. "Since you last looked · 12 Oct", then the sentence: "2 pushes changed the architecture since you
   last looked, both in immich-server."
2. **Each change, a row:** its date; its kind and the feature it landed in ("New capability · Uploads
   and sync"); what changed, in a sentence; the line that shows it; and **See where it landed →**
   (§11).
3. **The plan check, one line:** "The plan 'Add OCR text to smart search' asked for three things. Two
   look built; one wasn't found." with **See the check →** (§12).
4. "Ask about these changes:" and two questions.
5. **Pick up where you left off:** three cards. A scenario and the step it was left on ("You stopped
   at step 4 of 6 · Continue →"), which opens it paused at that step; a feature; a diagram.
6. **The story so far:** the thesis's first two sentences, and **Take the tour again →**.
7. **Yours:** what this reader changed, and that it still holds ("You renamed one feature and saved
   one view. Both still hold after these two pushes.").

---

## 4. Architecture: the C4 diagrams

**Answers:** how is it put together?

**The tabs,** plain name over the C4 term:

| Tab | C4 | Its title |
|---|---|---|
| The outside world | context | System context diagram for Immich |
| Apps and services | containers | Container diagram for Immich |
| Inside immich-server | components | Component diagram for immich-server |
| Where it runs | deployment | Deployment diagram for Immich · docker-compose |
| A scenario | dynamic | Dynamic diagram for Immich: uploading a photo |

**Every tab shows, in order:**

1. A block with the diagram's **title** and plain name, and its **key**: one swatch for each kind of
   box it uses, and what an arrow says.
2. **What it shows:** one sentence, from a template.
3. **The diagram.** Every box has a name, its type and technology in brackets, and a line on what it
   does. Every arrow says what it does and its technology.
4. **What to notice:** one or two sentences, marked with the diamond.

**Nothing is drawn over a C4 diagram.** Selecting a box outlines it in magenta and opens its panel
(§5); selecting it again closes the panel.

**A scenario (dynamic)** adds a row of scenarios to pick from, and **Play it, in Scenarios →**. Its
diagram holds only the parts the scenario crosses. Each arrow carries the numbers of the steps that
use it ("2, 4, 6") above its words. Nothing is dimmed and nothing moves.

**At the right of the toolbar:** Find a part (`app-design.md` §6.3); the look, **archdoc** or
**Classic C4**; **Download**, a menu of SVG, PNG, Mermaid, Structurizr DSL and C4-PlantUML.

**Classic C4** redraws the same diagram in C4's usual blues, with the key following.

---

## 5. A box's panel

Opens at the right, 280 px, when a box is selected in Architecture or Data.

In order:

1. The box's name and its type; a close button.
2. What it does.
3. Where the box holds more: **Open its 11 areas →** on immich-server, **Open its parts →** on the
   system.
4. **Ask about this part**, on any of the seven parts: *What does it touch?*, *What depends on it?*,
   *What breaks if it's down?* Each opens the one-part view on that question (§6).
5. **Features that use it:** each opens that feature.
6. **Scenarios through it:** each opens that scenario, playing.
7. How many review points are about it.

---

## 6. One part, and three questions about it

**Answers:** how does this one part sit among the others?

An archdoc view. Breadcrumb: Architecture › *the part*. Three tabs, one question each. Selecting
another box on the diagram changes the subject and keeps the question.

The band above the diagram holds the question as its title, the answer in one sentence, and "Select
another part on the diagram to ask about it."

### What it touches

- **The sentence:** "immich-mobile calls immich-server directly, and reaches database, redis and
  machine-learning through immich-server." For a part that calls nothing: "database calls nothing. It
  only answers."
- **The diagram:** the subject outlined in magenta; everything downstream lit; a part reached
  indirectly tagged *through immich-server*; the rest dimmed.
- **The list, "How it reaches each one":** a row for each part reached. A direct one gives what the
  arrow says, how the subject depends on it, and the line; it is tagged *direct*. An indirect one says
  through which part; it is tagged *indirect*. Selecting a row makes that part the subject.

### What depends on it

The same, upstream: "immich-server uses database directly. immich-web, immich-mobile, immich-cli and
Photo owner reach it through immich-server."

### What breaks without it

- **The sentence:** "Search by what is in a photo stops. Uploads and face recognition keep working and
  catch up later, because their work is queued." Under it: "Worked out from what waits for an answer
  and what is only queued."
- **The diagram:** the part hatched in grey with a dashed edge and tagged *Down*; each part that calls
  it tagged *depends on it*; the arrows into it in magenta; what never reaches it dimmed.
- **What to notice,** for example: "redis holds no photos, yet an upload cannot finish without it: the
  request itself queues the first job."
- **The list, in four groups:**

| Group | Says | Each row |
|---|---|---|
| **Stops** | "1 of 17 features" | The feature; why; **how it depends** ("waits for the answer") and the line; tagged *stops* |
| **Still works, with something late or missing** | "2 of 17 features" | The same; "queues work and does not wait"; tagged *degrades* |
| **Not affected** | "14 of 17 features" | One sentence: "The other 14 features do not depend on machine-learning." |
| **Scenarios** | the three stories | The scenario; where it stops, or "Runs as usual."; tagged *stops*, *degrades* or *not affected* |

A feature's row opens that feature; a scenario's row opens that scenario.

**How a part depends on another,** in the design's words: *waits for the answer*; *queues work and
does not wait*; *waits for the queue to accept the job*; *a person uses it*.

**When everything stops** (the database, the server): one row, "Every feature", with the reason; the
other groups say "Nothing is left to degrade." and "None."

---

## 7. Data

**Answers:** what does it store, and how does data move?

A canvas with two tabs: **What it stores** (*entities*) and **How data moves** (*data flow*). Each has
its title, its key, *What it shows*, the diagram and *What to notice*, as in Architecture. Find a
part and Download (SVG, PNG, Mermaid) are offered; Classic C4 is not.

- **What it stores:** nine concepts over 45 of the 68 tables, as a conceptual entity diagram.
- **How data moves:** the upload's path between the parts, numbered.

A placeholder: no lifecycle, and *How data moves* is not yet about what leaves and what is personal
(`app-design.md` §8).

---

## 8. Features, and one feature

### The list

**Answers:** what is it for?

1. One sentence: "A photo library first, with sharing, people and search around it, and the jobs that
   keep them current."
2. Its mark: "17 features, named by AI · what each one contains is proven".
3. A tile for each feature: its name and a line. Each opens the feature.
4. Coverage, in a sentence: "Every page, route, command and job is in a feature but 6."

### One feature

An archdoc view. Breadcrumb: Features › *its name*.

1. **The band:** "Feature · an archdoc view, drawn on Apps and services"; the feature's name; what it
   is for; "It uses 5 of the 7 parts. The others are dimmed."
2. **The diagram:** *Apps and services*, the feature's parts lit and the rest dimmed.
3. **One step away:** *Its scenario*, where it has one; *The whole container diagram*, in
   Architecture; *What it stores*, in Data.

---

## 9. Scenarios, and one scenario read three ways

### The list

**Answers:** what happens when someone does the things that matter?

A sentence, then a card for each scenario: its question; its step dots; "6 steps · 3 while you wait,
3 in the background"; the parts it crosses, as small tags; and three ways in: **Play it**,
**Sequence**, **Steps**.

### One scenario

An archdoc view. Breadcrumb: Scenarios › *its name*. Three tabs: **Played on the parts**, **As a
sequence**, **As steps**.

**The band:** "Scenario · written by AI"; the question; "6 steps: 3 while you wait, 3 in the
background. Each one stands for proven steps of its flows."

**The player,** under the band in all three:

- **Play**, which becomes **Pause** while playing and **Replay** at the end. Playing moves one step
  about every two and a half seconds and stops at the last.
- **Previous** and **Next**.
- **A dot for each step,** which can be picked: filled in black once passed, magenta for the current
  one, an outline for those to come; dashed for steps in the background, after a thin rule.
- **A chip:** *while you wait* or *in the background*, dashed for the second.
- **Its keys:** "space plays · ← → step".
- **The current step:** "3 of 6" and its sentence. Left out in *As steps*, which has the sentences.

Changing tab keeps the step.

**Played on the parts**

*Apps and services*. The parts the story has reached so far are lit and those of the current step
outlined in magenta; the rest are dimmed. The current step's arrow is magenta, thicker, and moves
along its length; it carries the step's number and a few words ("Uploads the photo"). Arrows of steps
already passed carry their numbers only ("1, 3"). Arrows not yet used are faint.

**As a sequence**

A UML sequence diagram, with its title and key above it.

- A box and a lifeline for each part the story crosses, in the order of the container diagram.
- A message for each call, with its step's number and what it carries ("Queues metadata extraction
  [Redis]").
- An answer coming back is dashed and has no number ("201 Created").
- What runs later sits in a grey group, **In the background**, its arrows dashed.
- Something a part does on its own is a note on its lifeline.
- The current step's messages are magenta; those to come are at half strength, still readable.

**As steps**

The sentences, under **While you wait** and **In the background**. Each has its number and what it
stands for ("stands for steps 1–4 of the upload's flow", "stands for 3 job flows"). The current one
has a tinted ground. Selecting one makes it the current step.

**Under all three:** *What to notice*; then **One step away**: *Its feature*, and *The same story as a
C4 dynamic diagram* ("In Architecture: numbered arrows, nothing dimmed, ready to export").

---

## 10. Usage: four faces

**Answers:** how is it used?

1. One sentence naming the faces: "Immich is used four ways: on screens, through its API, and from two
   command lines, one on the server for admins and one for uploading."
2. **A tab for each face,** its name over what it holds: *Screens · 55 pages*; *API · 300 routes*;
   *Command line · immich-admin · on the server*; *Command line · immich · for uploading*.
3. **The face's mark,** saying what is proven and what the AI wrote. For Screens: "Written by AI from
   each page's name and the routes it calls. archdoc doesn't read a page's markup yet."
4. **For the API only,** a strip: "The usual order of calls, for a script that uploads:" and the calls,
   numbered.
5. **Two columns, the same on every face.**

**At the left, what you can do.** A row for each entry: its plain name, its address in the
fixed-width face, and a line. One is selected. Under the list: how many are shown of how many, and a
link to Reference.

**At the right, the selected entry,** which stays in view while the list scrolls:

- its name, its address, and its sentence;
- **three facts**, which differ by face (below);
- **The parts it touches:** the small map, its parts lit, and "It touches 4 of the 7 parts. The others
  are dimmed.";
- **Its feature →**, and **What happens next →** where a scenario starts there.

| Face | The list's heading | The entry's address | Its three facts |
|---|---|---|---|
| Screens | What people open | The page's path, `/photos` | *Leads to* · *Calls* · *Shown in* |
| API | What a client can do | The route, `POST /assets` | *Sends* · *Gets back* · *Called by* |
| Command line, on the server | What an admin can run | The command, `immich-admin grant-admin` | *Asks for* · *Prints* · *Changes* |
| Command line, for uploading | What you can run from a terminal | The command, `immich upload` | *Asks for* · *Prints* · *Changes*, or *Calls* |

An entry is named for what it does ("Reset the admin's password"), with the technical name beneath.

*Library* and *Background*, the spec's other two faces (`platform-surface.md` §6.9), are not drawn:
Immich has neither as a face. *Running it*, a script's, is not drawn either.

---

## 11. Changes, and one change

### The list

**Answers:** what changed since I last looked?

The sentence, then a row for each change, as on Home's return visit (§3): date; kind and feature; what
changed; the line; **See where it landed →**.

### One change

An archdoc view. Breadcrumb: Changes › *its name*.

1. **The band:** "Change · 14 Oct · New capability · an archdoc view"; what changed, as the title; "It
   landed in Uploads and sync."; the line.
2. **The diagram:** *Apps and services*. The parts the change touched are lit, the arrow it used is
   lit, and a tag on the box says what happened to it (*New route*, *Now Valkey 9*). The rest is
   dimmed.
3. **One step away:** *Its feature*; *The container diagram as it is now*, in Architecture.

The App design's story of a push, with its groups by meaning, its picker between pushes and its
Advanced timeline, is not redrawn here and still holds.

---

## 12. Plan

**Answers:** did it build what you asked?

A checker, kept as one (decided 11 Nov). The sentence that says whose reading it is ("The plan … asked
for three things. Two look built; one wasn't found."), then a row for each requirement: *Looks built*
or *Not found*, the requirement, and the line or what was looked for.

A simple page here. The App design's fuller version (the groups *Looks built*, *Looks missing*,
*Built, not asked for*, *Couldn't check*, with what archdoc looked for) still holds.

---

## 13. Reference

**Answers:** where is the complete detail?

A count for each kind of thing (parts, components, routes, jobs, tables, commands), and a line saying
every flow is here too. A simple page; the App design's Reference still holds.

---

## 14. What archdoc knows: the honesty map

**Answers:** how much of this picture can I trust?

An archdoc view. Breadcrumb: Home › What archdoc knows. Two tabs.

### What was read

1. **The band:** "How much of this picture can you trust?", then: "archdoc read 4,812 of immich's
   4,951 files. Every box and arrow here is proven from a line. 11 things couldn't be resolved, all in
   immich-server, and one part is only partly read."
2. **Its key:** *Read in full* · *Partly read* (hatched) · *How many things couldn't be resolved* (the
   ochre count) · *A call archdoc saw but couldn't follow* (a dashed ochre arrow).
3. **The diagram:** *Apps and services*, nothing dimmed.
   - A part read in full is drawn as usual.
   - **immich-mobile** is hatched in grey and tagged *Partly read*.
   - **immich-server** carries an ochre count at its corner: "? 11".
   - A dashed ochre arrow, "couldn't be followed", leaves immich-server for a dashed ochre box: "?",
     "an address set at run time".
4. **What to notice:** "The picture is weakest around immich-mobile and the server's notifications.
   Everywhere else, what you see is what the code says."
5. **Two lists.**
   - **What couldn't be resolved**, "11, all in immich-server · the first four": where; what it is,
     and what would settle it ("A job is queued under a name built from a variable. Reading where that
     variable is set would settle it."); the line; tagged in ochre. Then: "The other 7 are listed in
     About these docs."
   - **What wasn't read**, "139 of 4,951 files": the part, what was not read and what was, where;
     tagged in grey.

### What the AI wrote

The same diagram. Every box whose description the AI wrote is tagged *Written by AI*. The band says:
"The boxes and the arrows are proven. What each box says it does was written by AI from its routes and
names, and is marked. The words on the arrows come from a rule, not from AI."

---

## 15. Search and Ask

Opened from the top bar or with ⌘K, over the page, with a scrim behind it.

- One field: "Search diagrams, features, flows, tables — or ask".
- Before typing: the diagrams, the scenarios and every flow, in groups.
- While typing: what matches, in groups (Diagrams, Scenarios, Features, Flows, Tables). Each result
  opens its view: a diagram in Architecture or Data, a scenario playing, a feature's view.
- When what is typed is a question: "Ask: '…'", with "Answered by AI as one page: the conclusion
  first, each claim cited, with the diagrams it needs".
- When nothing matches: "Nothing by that name. Ask it as a question instead."
- Esc, the *esc* button or the scrim closes it.

---

## 16. The pieces screens share

| Piece | What it is | Used in |
|---|---|---|
| **The question line** | Small capitals above a page's opening sentence | Every page |
| **The opening sentence** | The serif face, 21 to 24 px, one or two sentences | Every page |
| **The AI mark** | A small diamond and a line saying what the AI wrote and what is proven | Wherever the AI wrote a block |
| **The band** | A bar with a dark left edge: the kind of view, its question or name, one sentence, a small line | Every archdoc view |
| **The title and key block** | A diagram's title, plain name and key | Architecture, Data, the sequence |
| **The walkthrough** | *What it shows* above a diagram, *What to notice* under it | Every diagram |
| **The small map** | *Apps and services* at about half size, names only, with a highlight | Home, Usage |
| **The player** | §9 | A scenario |
| **Step dots** | A numbered dot for each step; solid, or dashed for later | Scenario cards, the player |
| **A tag on a box** | A small label at its top-left: dark, outlined, or in a mark's colour | Changes, the one-part view, the honesty map |
| **The ochre count** | "? 11" at a box's corner | The honesty map |
| **A list in groups** | A heading with a count, rows of name, sentence and a fixed-width line, and a tag at the right | The one-part view, the honesty map |
| **One step away** | Rows that lead onward, each a name, a line and an arrow | A feature, a scenario, a change, an entry in Usage |
| **The confirmation** | A dark bar at the foot, a few seconds: what was done, and the link | Copy link |
| **Find a part** | `app-design.md` §6.3 | Every diagram |
