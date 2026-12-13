# Round 7 in Claude Design — the prompt

Written 2026-11-02 for the user to start round 7 in the Claude Design project (`design/README.md`).
The brief itself is `../archdoc/docs/platform-surface.md` revision 7 (§16, §9 "Round 7").

**Before sending it:**

1. Replace the project's copy of `platform-surface.md` with `../archdoc/docs/platform-surface.md`.
2. Attach the three hand-made pages:
   - `docs/experiments/2026-10-30-immich-target/page.html`
   - `docs/experiments/2026-10-30-more-subjects/petclinic.html`
   - `docs/experiments/2026-10-30-more-subjects/small-script.html`

---

```
Round 7: the views that explain

This project is the archdoc app as round 6 left it:
- App.dc.html: one app. The review bar switches place, visitor, width, screen and the §4.8 states.
- app-data.js: all the sample content.
- App Findings.md: what rounds 3–6 decided.
- App Notifications.dc.html.
I've replaced the project's copy of platform-surface.md with revision 7, and attached three
hand-made reference pages.

WHAT REVISION 7 IS
archdoc's app shows what it proves from the code: parts, connections, flows and tables. Revision 7
adds what it means. That is written by an AI step over those facts, with every claim cited and
marked. It also brings archdoc's C4 diagrams up to the standard a professional expects.

New views:
- Features: the program by purpose.
- Scenarios: the few stories that explain how it works.
- How it's used: by every kind of user.
- The Review: what an architect would point out.

On the Map:
- The C4 levels get titles, keys, and arrows that say what they do.
- Inside a part, areas come first.
- Deployment and the dynamic diagram are drawn.
- What it stores gains concepts and lifecycles.
- A Classic C4 switch.

READ FIRST, IN THIS ORDER
1. §16: what changed, and §16.2, the real Immich content.
2. §1 rules 23–25: C4 checked; the weakest mark; the walkthrough.
3. §4.4 "The views that explain", which says where each view lives, and §4.7, the new words.
4. §6.1 (Overview), §6.6 (the Map), and §6.7–§6.10 (Features, Scenarios, How it's used, the Review).
5. §7, components 6.22–6.26, and §9 "Round 7".
The rest of the spec is what rounds 1–6 drew, and it still holds. Read App Findings.md before
changing any screen it mentions.

DRAW, IN THIS ORDER
1. The Overview: Immich, with AI on.
   - The thesis as the paragraph.
   - The containers diagram, grouped by its point of view (answers now / later, in the background),
     with the arrows still proven.
   - Five feature cards and the coverage sentence.
   - The review's first three points.
   - The trust sentence last.
   Hold the density budget (rule 15).
2. The Map at C4's standard: The outside world, Apps and services, and Inside immich-server by area.
   - Inside immich-server shows its 11 areas, with "Shared platform" drawn once, as Used everywhere.
   - Each diagram has its title ("Container diagram for Immich") and its own key (6.23).
   - Every box has its type, its technology and a line on what it does.
   - Every arrow says what it does ("Reads from and writes to [SQL]", "Queues jobs on [Redis]"),
     never "uses".
   Then draw the same three in Classic C4.
3. A feature in depth: "How does Face and people recognition work?"
   - Its slice, in three bands: its own, borrowed, used everywhere.
   - One step away: its scenarios, what it stores, its screens and API, its review points and its
     flows.
4. A scenario: "What happens when you upload a photo?"
   - A UML sequence of the six steps in §16.2.
   - The background part as asynchronous arrows, under "In the background".
   - Each step opening onto the flow steps it stands for (6.24).
   - Show on the map: the dynamic diagram, on Apps and services.
5. What it stores, as a conceptual ERD in crow's-foot notation (Asset, Person, Album, …).
   - Each concept opens onto its tables.
   - An asset's lifecycle, as a state diagram.
6. How it's used, on Immich: Screens, API and the two command lines, on one shared layout.
7. The Review:
   - the whole review, on its page (Overview › Review);
   - a review point in the right rail, with a box selected on the Map.
8. Where it runs (deployment, from Compose), the dynamic diagram, and how data moves.
9. The 21-line script (see small-script.html):
   - its context, Running it, how data moves, and one scenario;
   - About these docs, listing what is Not drawn and why.

For every screen of this round, draw its states as well:
- no AI: the AI step is off, so show what remains and what is absent;
- the AI step failed;
- a partial read.

HOLD TO
- The design system as round 6 left it: fonts, tokens, kinds and their colours.
  - Magenta only for citations, links and selection.
  - Ochre only for Couldn't be resolved.
  - A grey hatch for Not read.
- Four marks, never a fifth.
  - AI text is marked by the block (rule 13).
  - A claim worked out by a rule takes the weakest mark of what it rests on (rule 24).
  - On a diagram, a box the AI described carries a small Written by AI tag.
- Every diagram has its walkthrough, in two parts (6.22), never blended:
  - "what it shows", from a template, above the picture;
  - "what to notice", from the AI, below it.
- Classic C4 is the same diagram, layout and rules in C4's usual colours: person #08427B, software
  system #1168BD, container #438DD5, component #85BBF0, outside #999999, white text. The marks must
  stay visible on those fills. That is the part to get right.
- One question per screen. Plain names first, with the technical term smaller (rule 16). Meaning
  before the count (rule 18). Absent, not disabled (rule 17). No score or bar for a judgement
  (rule 14).
- The names, exactly as §4.7 gives them, and the same on every screen:
  - Feature, Scenario, Flow, Area, Used everywhere;
  - Review and review point;
  - How it's used, with its faces: Screens, API, Command line, Running it, Library, Background;
  - Classic C4, Not drawn.
- The menu keeps its six entries.

CONTENT
- Use §16.2's Immich content as written: it is the model's real output.
- The attached pages (Immich, eleven Spring services, the 21-line script) show how the content reads
  and what each view should say. Take their content, not their look.
- Don't invent counts silently. Where the spec writes "n", show a plausible number and list it under
  "What I had to guess".

FILES
- App.dc.html is about 200 KB. Keep every file under 256 KB, so it can be copied out.
- Put the new sample content in a data file of its own, app-views-data.js, loaded after
  app-data.js, as round 6 did.
- Add the new screens to App.dc.html and to the review bar, like every other screen, so two frames
  differ only where the app does.
- If App.dc.html can't hold them, say so and propose the split before drawing.

WHEN YOU'RE DONE
Add "Round 7: the views that explain" to App Findings.md, with these sections:
1. Where the density budget broke.
2. A view that didn't fit where §4.4 puts it.
3. Words from §4.7 that didn't fit on screen.
4. C4 diagrams that couldn't meet rule 23, and why.
5. What Classic C4 did to the marks.
6. What the no-AI state leaves on each screen.
7. What you had to guess.
8. The files saved, with their sizes.

A screen that doesn't work once drawn is a finding, not a failure. The tone stays the same: a
precise instrument that opens in plain words.
```
