# Round 3 — one app: findings

Drawn 19 Oct 2026 against `docs/platform-surface.md` revision 3. The whole app is one file, `App.dc.html`. `App Shell`, `App Repository`, `App Home and Systems` and `App Platform` show frames of that same file with only its place, screen and state changed, so two frames can differ only where the app itself differs. `App Notifications` is separate. No Surface or Platform file was edited.

## 1. Where the density budget broke

- **Overview.** §6.1 lists five blocks. The screen keeps four: the question, the paragraph, the containers diagram and the trust sentence, plus one action (Open the map). *What it does* moved to its own menu entry. *Since you last looked* moved into What changed, where it is the push picker, and into the menu's badge. That contradicts §6.2, which calls "since you last looked" the Overview's question. The trust sentence is a second sentence. I kept it because it states the guarantee, and it is the one place I let the budget bend.
- **What changed.** The story and its five groups make one sentence and one list. The delta diagram moved to the Map as a saved view, *Compared with v11*, reached through "See it on the map". The timeline and compare view moved behind a link.
- **Did it build what I asked?** The verdict comes first, then three groups with seven rows in all. Each group stays under five, but the screen as a whole doesn't. Round 1's bar is gone (rule 14).
- **Impact** has seven groups. It is already a panel the user opens, so I let it run long, but each group stops at five.
- **Status menu, local.** It holds two actions: Generate, and copying the commit command. I made Generate the primary one.
- **Home.** The feed moved one step away, to "Every recent change, across your repositories →". That page is not drawn.
- **Documentation (arc42).** Stopping a 12-chapter document at five rows hides how it is built. A chapter page with "On this page" in the rail would work better. It is not drawn.
- **Flows.** A sequence is not a list. *Upload a photo* fits in five steps; *delete a user* (9) won't. The picture of a flow needs its own rule.

## 2. Features placed somewhere other than §4.4, or not placed

- **Routes, pages, commands and jobs** (304, 55, 18, 66) have no row in §4.4. I placed them on each component's page and said so on *Every component*. Search finds them too. They might earn a fifth Reference door, "Every route and job".
- **Settings on the published site** is absent, because nothing there can be changed. Its read-only "Your corrections" (§4.5) has no other home, so I moved it into About these docs as *Corrections in force*.
- **Ask** is docked on every repository screen locally and hosted. Following §4.5, it is absent on the published site and on public hosted pages, though the brief says "every repository screen".
- **Plans** are in local Settings as well. §5.5 does not list them for local, but Did it build what I asked? works locally (§4.5) and needs one.
- **The delta diagram** is now a Map saved view. No table says this.
- **Generating on a first run** has no left menu, because none of the pages exist yet.
- **Connect your agent** is in Settings and in the ⋯ menu at Home and at the system level.
- Not drawn: "publish to archdoc" (slot only), the Home feed page, component and table detail pages (unchanged from Surface Screens), and the workspace file.

## 3. Do the six entries hold up?

They hold. Two notes:
- **How data moves vs What it does.** *Upload a photo* can be reached from both the Map level and the feature. I would keep both and make each the other's picture: a flow's "See it on the map" opens the level with that flow, as drawn.
- **Did it build what I asked?** wraps in the menu and is the longest entry. Alternatives: *Check against my plan* or *Did it do what I asked?*. I kept the question form because it is the point of the entry.
- **Reference** is the least plain of the six. Alternatives: *The full detail*, *Everything, in full*. I kept Reference, since the first user knows the word.

## 4. The plain names

- **Read well:** Apps and services · The outside world · Inside an app · What it relies on · What left this machine · About these docs · Your corrections.
- **Read less well:**
  - *Data* is no plainer than *entities*, and it sits next to *How data moves*. → *What it stores*.
  - *How it runs* and *How data moves* both start "How". → *Where it runs*, which also matches arc42 chapter 7.
  - *Inside an app* reads oddly when the app is a server. → *Inside one part*.
  - *Code changed*, the local status, can be misread as "the architecture changed". → *Code changed since you generated*.
- The arc42 chapter names (*Why it exists*, *What it must work within*…) are my first wording and need the same test as §10 question 9.

## 5. Do the three places differ only in their features?

Mostly. Six other things had to differ:
1. **The breadcrumb root.** The published site has no Home; public hosted pages use `owner/name`.
2. **"Since you last looked" means four things:** since the last generate, since you last opened it, since the publisher's baseline, since the previous commit. The picker's sentence changes with each, and locally the menu shows no count.
3. **The status pill's Δ.** Locally it means "code changed"; elsewhere a Δ means "the architecture changed". One glyph should not carry both meanings, so the local state needs its own glyph.
4. **Overview content on public hosted pages** is written from templates only, so the paragraph itself differs, not only the features around it.
5. **The status menu's sentence** is written differently in each place.
6. **A place note** sits at the foot of the menu ("On this machine · ~/code/immich", "Published site · v14"). I added it so the place can be read at a glance. It may not be needed.

## 6. The System map

- **One box per repository** is enough at two or three repositories, because the arrows carry the content. Two links between the same pair (the Go module and the app package) draw as two parallel arrows. At five or more they will need bundling into one arrow with a count.
- **Labels.** "engine" and "platform" are labels the user gives when grouping. The repository names are `archdoc` and `archdoc-platform`. I guessed where the labels come from.
- **The suggestion** sits below a dashed rule, as a dashed box with a dashed arrow. It carries the same two citations as a real link, and one sentence: "Add homebrew-archdoc to this system?" with *Add it* / *Not now*.
- **A fifth kind of link.** The formula installs the engine's releases. That is distribution, which is none of §4.6's four kinds (code, images, calls, shared contracts). It needs adding or excluding.
- A box says nothing about what its repository *is*: its status line is about change, not purpose.
- On the system's What changed, "neither reaches it yet" needs the dependent-marking engine work §4.6 defers.

## 7. Components changed from Platform Components and Surface Foundations

- **6.15 Three-layer block:** the AI mark and the Evidence toggle share one line. The picture is either one diagram or one list, never both.
- **6.16 Status line:** split in two. The shell pill uses the four states plus "Generated from …". The card line counts pushes.
- **6.19 Card:** a system card, with one line per repository, and a never-generated card with Generate.
- **6.20 Change story:** the diagram is no longer part of the story. Wording only uses `~`, because `±` already means data changes.
- **Plan check:** no glyphs; round 1 used ✓ and a bar.
- **Impact:** flows first, then jobs, each alphabetical; the first five, then a count.
- **New:** the level control, the saved-views menu, the right-rail shell, the breadcrumb switcher, the status, Share and ⋯ menus, and the place note.

## 8. What I had to guess

- `engine`/`platform` labels, `@archdoc/app` as the package name, the `go.mod` and `package.json` lines, the `.goreleaser.yaml` and formula lines. Engine releases: v0.4.0 on 15 Oct (the progress callback) and v0.5.0 on 17 Oct (`archdoc mcp`).
- **Immich's version history changed from round 1** so that "3 pushes" counts only architecture changes: v12 is now a sync route (14 Oct, `e4d19f3`), and the wording-only push moved to 17 Oct (`3b6e2aa`, not counted).
- Immich's manifest description; 4,812 of 4,951 files read; 139 Kotlin/Swift files not read; the language split; 98 server components in nine areas; 96 packages and their versions; 14 features.
- The plain arc42 chapter names, and which three chapters "need you".
- linux at about 89,000 files; Mastodon's 2,306 Ruby files; Supabase's counts.
- `trailnotes`, `side-quest`, pull requests #412 and #418, the CI workflow, `archdoc publish`, `brew install archdoc`, and the cap-reached wording.


---

# Round 4 — corrections, and six problems

Drawn 20 Oct 2026 against `docs/platform-surface.md` revision 4 (commit 7de830e on develop). Everything is in `App.dc.html`, updated in place; the notifications are in `App Notifications.dc.html`. The review bar has new controls: Place (Local · Website, signed in · Website, signed out · Published site), Visitor (owner or viewer, when signed in), Width (Desktop · Phone 390), and a button to bring back the first-visit hint.

## 1. Part 1 changes that made a screen worse once drawn

- **What changed with six groups.** A push like 18 Oct fills four groups, so "Changed" and "Removed" each read "Nothing." I kept every group in its place, so the order never shifts. On the 16 Oct push (Valkey 8 → 9) only one group has anything, and five lines say "Nothing." That reads as noise. Suggestion: collapse the empty groups into one closing line, "Nothing new, removed or reworded", while keeping the order for the ones that have content.
- **Dates instead of version numbers.** "The 18 Oct push" works until two pushes land on the same day. The Share pin and ⋯ › Showing also carry the short commit ("the 18 Oct push · 9c3e7d1") to break the tie.
- **One invitation.** With the invitation only in the top bar's far-right slot, the signed-out Overview no longer explains *why* to sign in. I put that reason in the button's tooltip ("Keep a repository current on every push, and read private ones"). On a phone there is no tooltip, so the phone button just says "Sign in".
- **Out of date and the Home card.** Locally, immich's card now has two status lines: *Out of date — your working copy is 14 files ahead* (↻) and *3 commits changed the architecture since you last opened it* (Δ). The two words and two glyphs are clear, but the card is taller than the others.
- **Update with AI explanations** is behind a link under Update, and opens a confirmation listing what is sent, where it goes and roughly what it costs. It takes two steps, which is the point, but it is easy to miss.

## 2. The six problems

**1 · The Map mixes two kinds of move.** The toolbar is now two groups with different shapes. *Zoom* is a path with › between steps: The outside world › Apps and services › Inside immich-server ▾. *Lens* is a row of round toggles: What it stores · How data moves · Where it runs. The inside step always names a part, and its ▾ picks which one. Double-clicking a part in Apps and services goes inside it; so does double-clicking immich on The outside world, and a part on the Overview's diagram. Compare and Saved views sit at the right, apart from both groups. The inspector also offers "Go inside immich-server →". *Rejected:* a zoom slider (it hides which part you are inside), and putting lenses in a dropdown (they are as important as the zoom steps).

**2 · The marks aren't introduced.** Every mark can be selected: Written by AI lines, the ? badges on nodes, the trust sentence's ring, the Proven chip in the inspector, and the legend entries in ⋯. Each opens the rail with what the mark means, what you can do about it, and all four marks to compare. On a first visit to any repository page, a one-line band under the top bar names the three marks and offers "Got it". It is remembered on this browser, and the review bar can bring it back. *Rejected:* a tour, and tooltips (no hover on a phone).

**3 · A notification leads to a phone.** Width › Phone draws the app at 390 × 844. The top bar becomes ☰, the repository and page name, search and the far-right slot. The menu opens as a left drawer that also holds the status (with Update locally), Share, Theme and the marks. The rail opens as a bottom sheet over a scrim. Big sentences, padding and grids scale to the width, and the What changed strip and groups wrap without losing their citations. The email in `App Notifications` is drawn at 390 too. *Not solved:* the Overview's diagram scrolls sideways on a phone. A stacked list of parts would read better.

**4 · Two paths to one flow.** Upload a photo is eight steps in four stages (Send, Keep, Queue, Read). The Map's How data moves numbers its arrows with the same step numbers (1, 3, 4, 5, 7, 8), and says that 2 and 6 happen inside immich-server. Each place links to the other with the same pair of words: *See this flow as a picture* from What it does, and *Read it step by step* from the Map's flow band. Ask's answer links to the Map the same way.

**5 · One invitation.** Signed out, the invitation is only the far-right slot of the top bar, the same place on every page. It is gone from the Overview and from the status menu.

**6 · States not yet drawn.**
- *Loading* (website places, from the State row): the screen's question line, three sentence bars, a picture block, and "Loading immich's docs from the 18 Oct push…". The question appears at once, because the route already knows it.
- *Keyboard focus:* every control in the shell, menus, Map toolbar and rail can be reached with Tab. A 2 px ring in the accent colour shows on keyboard focus only, Enter and Space activate, ⌘K opens search, and Esc closes menus and drawers.
- *Contrast* (WCAG ratios, text on its ground):

  | Colour | Light | Dark |
  |---|---|---|
  | Ochre text, couldn't be resolved | 7.2 : 1 on paper, 6.8 on its hatch | 8.5 : 1, 7.6 on its hatch |
  | Written by AI blue | 9.6 : 1 | 8.3 : 1 |
  | Accent | — | 5.0 : 1 on the surface, **4.4 on the menu panel** |
  | Faint grey (chevrons, separators) | was 2.5 → now **3.5** (#7E8886) | was 3.7 → now **4.7** (#7D8A87) |

  The dark accent on the menu panel is just under 4.5. It only appears there as the 3 px selection bar and the focus ring, not as text.

## 3. Words from §4.7 that didn't fit

- **Not read** also had to stop looking like *couldn't be resolved*. Both used the ochre hatch. *Not read* now has a neutral grey hatch and its own legend entry, so ochre means only *couldn't be resolved*.
- **Out of date → Update** sits awkwardly with *Generating…*, the pill's progress word, which is still in the decided list. "Updating…" would match.
- **A folder never read** has no word. "Update" is wrong for a first read, and "Generate" is on the not-list, so its button borrows the Landing's *Show its architecture*.
- **The plan's "Couldn't tell"** group was ochre. It is now muted ink, since ochre is only for *couldn't be resolved*. §4.7 has no word for "too vague to check".
- **The tense slot in the agent.** §6.20 has "this push added" and "this pull request adds". The agent's message comes after a session that may not be pushed yet, so it says "This session added…". That needs a decision.
- **Version picker in ⋯.** §4.3 keeps a version picker in ⋯, but rule 20 keeps version numbers under Advanced. ⋯ now says "Showing · the 18 Oct push" and opens What changed › Every version.

## 4. Settled differently from §13

- §13 "Still open" keeps the place note at the foot of the menu. §4.3 and the round-4 brief remove it. It is removed, because the far-right slot says the place.

## 5. Files saved in this round, checked against the project

- `App.dc.html` — updated in place
- `App Notifications.dc.html` — new: email at 390, pull-request comment, agent message, light and dark
- `App Findings.md` — this section
- `github.md` — sync receipt
- `docs/platform-surface.md` — revision 4, copied for reference

Round 3's findings named `App Shell`, `App Repository`, `App Home and Systems` and `App Platform`. Those frame files did exist, but they loaded up to 45 copies of the app at once and froze the preview, so they were deleted on 20 Oct, before this round. Their states are now in the review bar of `App.dc.html`. Round 3's `App Notifications` was never saved; the file named above is new.


## Round 5 — corrections, and the states of §4.8 (21 Oct)

Brief: the round-5 message. `docs/platform-surface.md` on `develop` (read 21 Oct, 06:00 UTC) has no §4.8 and no "After round 4" section yet, and its §4.7 still lists "Generating…" in §4.3. So this round follows the brief's wording where the two differ. The repository copy should be updated to match.

### Part 1 — corrections
- **Empty change groups** now fold into one closing line, worded from whichever groups are empty, under the groups that have content (their order is unchanged). The 18 Oct push says "Nothing changed or removed.", the 16 Oct push says "No new capability, outside service or data change; nothing removed or reworded.", and the 14 Oct push says "No new outside service; nothing changed or reworded." The three notifications use the same line.
- **"Updating…"** replaces "Generating…" on the status pill, the first-run screen's pill and the phone title. The review bar still says "Generating", because that label names the screen for reviewers.
- **A vague requirement** is filed under "Couldn't check", in muted ink, for both the heading and the answer.
- **Pushes carry their short commit wherever a date names them.** That covers 16 places in the app, the push picker on What changed, and the notifications header.
- **Phone Overview:** a stacked list replaces the sideways-scrolling diagram. It shows seven parts in reading order, each with its kind, a one-line description (only when AI is on, and the list says so), what it calls, and its couldn't-be-resolved count. The same list is the diagram's text alternative. On desktop it sits visually hidden after the diagram, which is `role="img"` and points to it. "Read the picture as a list" shows it.
- **Costs:** about $0.60 on your key for an update with AI explanations on immich, and about $0.02 for a question. Both are marked "estimate".

### Part 2 — the states, under "§4.8 states" in the review bar
Each chip sets up the place, screen and state it needs. All the states share five pieces:
- a **notice strip** above the page (what happened, what is still true, what to do, with actions);
- a **progress card** at the top of a page, used after an action;
- a **rail wait**;
- a **toast** for "Copied" and for undo;
- a **confirm dialog** listing what stops and what stays.

The groups:
- **Loading:** Ask writes its answer word by word, with Stop and then Ask again. Search says what it has already searched and what it is still searching. The rail shows what it is loading. The Map places Supabase's parts one by one, then draws the arrows. A correction's pull request, the GitHub App install, and Claude Code's first call each have a progress card. Nothing anywhere is a bare spinner.
- **Errors:** offline; archdoc down; AI key refused; out of credit; AI provider down; GitHub access removed; repository renamed; repository deleted; pushes stopped arriving. In every case except the AI ones, the page keeps what it already loaded, and Ask is removed while there is no connection. In the AI states the proven facts stay, the sentences come from templates, and the notice says which part is missing.
- **Pushes stopped arriving** shows on the trailnotes card's status line, worded as in the brief, and in a notice on Home.
- **Feedback:** "Copied" now appears after Copy link and Copy workflow. Revoke, disconnect and delete confirm with what stops and what stays; delete asks you to type your GitHub name. Removing a repository from a system offers undo, as does removing a deleted repository.
- **While looking:** when a newer push arrives, a quiet notice offers "Show it" and the page does not change. An update running from the terminal shows "Updating…" on the pill, and the app waits with Update hidden.
- **Access:** a private link opened without access, a part that is gone (it names what replaced it), a page that is gone (Data model → What it stores and Every table), and a version that is gone (it offers the nearest one).
- **Reduced motion:** a review switch, which also follows `prefers-reduced-motion`. It stops the blinking "working" dots, Ask's answer appears a sentence at a time instead of word by word, and the Map's parts appear without fading in.
- **Email and legal:** the email ends with why it was sent ("email is on for immich, for pushes that didn't come from your agent"), a link to stop these emails for immich, and a link to all notification settings. The website footer and the sign-in page show Terms and Privacy.

### Didn't fit the density budget
- **The Map's toolbar** still shows immich's parts while Supabase is drawing. Giving it a second repository would mean two models on one screen.
- **The offline and archdoc-down notices** take three lines above every page. On the phone they push the page's opening sentence below the fold. A single line that opens the rest might be better there.

### Couldn't write in plain words
- **Pushes stopped arriving.** archdoc can't know *why*: an uninstalled app sends a webhook, which is the "GitHub access removed" state, but a hook that silently stops sends nothing. So the copy asks a question instead of stating a fact. The brief's sentence was kept.

### Guessed
- **When "pushes stopped" shows.** I used no push for a week. It should depend on how often that repository usually gets pushes.
- **Versions that are gone.** I assumed docs made from a commit that was rewritten off main aren't shown, and the nearest kept version is offered instead. Whether archdoc deletes those docs or keeps showing them is a decision still to make.
- **A deleted repository keeps its docs, read-only, until you remove it.** I didn't pick a retention period.
- **What sign-in asks GitHub for** ("your name and email address"), and that asking the owner for access sends them an email.
- **AI failures:** that a refused key or missing credit costs nothing, and that the hosted platform retries on its own when the provider is down.
- **Sample data:** asset-sync was added to the 14 Oct push as a removal, so the "part gone" state has something to point to. The account is assumed to have 4 repositories.

### Also fixed
- Home card thumbnails, gallery thumbnails and the Generating canvas still used light-only colours. They now follow the theme.

### Files saved
- `App.dc.html` (updated in place)
- `App Notifications.dc.html` (updated in place)
- `App Findings.md` (this section)
- `github.md` (sync record)
- `docs/platform-surface.md` (copied from `develop` for reference)


## Round 6 — housekeeping (21 Oct)

Brief: the round-6 message, and §13 "After round 5" of `docs/platform-surface.md` on `develop`. That section now matches what round 5 drew, and the project's copy of the document has been refreshed.

### The split
- **What moved to `app-data.js`:** every builder of sample content. That covers Immich (the Map's levels, the inspector, Impact, Overview, What changed, the timeline, the plan), the other screens (Reference, About these docs, Settings, Home, the System map, the Landing gallery, Generating for Supabase, linux and Mastodon, Connect), and the §4.8 states and notices.
- **How it loads:** it is a plain script in `<head>`, right after `support.js`.
- **What stayed in `App.dc.html`:** the template, the state, the shell (top bar, menu, rail, search, share, status), the review bar and the theme tokens.
- **The content was moved as it was written.** Its text is tangled with place and state conditions and with links to other screens, so it moved as whole functions rather than as bare tables. Those functions receive the component's state and call back into the component through `S()`, `g()`, `goTo()` and `toastOn()`.
- **How I checked it renders the same:** I rebuilt the pre-split file from the moved pieces; it came out byte-for-byte the original size (288,687 bytes). Both versions then ran through the same sweep of 684 combinations: every place, theme, width, visitor, screen and state, plus every §4.8 state in both themes and both widths. All 684 page snapshots matched.
- **One text bug was caught in the move.** The word "this" inside a sentence on the sign-in page was turned into "self" along with the code. It was rewritten anyway (below).

### One-line notices
- Offline and archdoc-down are now one line: "You're offline since 14:31." with a "What still works" link. It opens to show what still works, what to do and the actions, and closes again with "Less".
- The other notices stay fully open.

### Aligned with §13 "After round 5"
- **Pushes stopped arriving** now uses the repository's own rhythm, on immich: "No push in 9 days — immich usually gets one every day or two. Is archdoc still installed?" It shows on immich's Home card and in the notice. The last push received is the 12 Oct push · b8d2a40.
- **No longer on main** (this state was "Version gone"): the docs from commit 4a2f9e1 are kept and shown.
  - The status pill reads "4a2f9e1 · no longer on main".
  - A notice offers the nearest version still on main, the 14 Oct push · e4d19f3, and the latest.
- **A deleted repository** stays read-only for 30 days, and the screen says so: "until 19 Nov, when they are deleted". The actions are "Keep until 19 Nov" and "Remove now" (with undo). The card says "read-only until 19 Nov, then deleted".
- **Sign-in** shows two separate blocks:
  - "Now · Sign in": archdoc asks for your name and email address, and nothing else.
  - "Later, separately · Let archdoc read repositories": through the GitHub App. This block has a dashed border, is muted and has no button.
- **AI failures** now say "This try cost nothing" for a refused key as well as for missing credit.

### Files and sizes
| File | Bytes |
|---|---|
| `App.dc.html` | 200,065 (was 288,687) |
| `app-data.js` | 92,967 (new) |
| `App Notifications.dc.html` | 13,922 |
| `docs/platform-surface.md` | 74,778 (refreshed from `develop`) |
| `App Findings.md` and `github.md` | updated, both small |

### Still over 250 KB in the project
None of these were touched this round:
- `Surface Screens.dc.html` is 263,901 bytes, and `Surface Screens (checkpoint oct 19).dc.html` is the same. They are the old "before" files, and they can be split the same way if they need to be reviewed again.
- `assets/galileo-logo.png` (465 KB) and `uploads/pasted-1788754752097-0.png` (473 KB) are images, not text.

### Didn't render the same after the split
- Nothing.


## Round 7 — the views that explain (2 Nov)

Brief: the round-7 message, and `docs/platform-surface.md` revision 7 on `develop` (commit 0a4d019; the project copy is refreshed). **The three hand-made reference pages were not attached** and are not in the repository, so every piece of content not in §16.2 is my own and is listed under 7.

Everything is in `App.dc.html`. Its new sample content is in `app-views-data.js`, loaded after `app-data.js`. The review bar has a new **Round 7** row: *AI step* (On · Off · Failed · Partial read), *Look* (archdoc · Classic C4), and one chip for each view drawn, for Immich and for the 21-line script. Two frames still differ only where the app does: the new views are subpages of the existing six entries (§4.4), and the menu still has six entries.

### 1. Where the density budget broke
- **Overview.** Rule 25 adds a walkthrough to the Overview's diagram, which rule 15 doesn't allow for. The first view now holds the thesis, a one-line *What it shows*, the diagram with its title and key, and *What to notice*: three sentences and a picture. I kept *What it shows* to one line of body text, so the thesis is still the paragraph that is read. Rule 23's title and key add two more lines above the picture. Suggestion: on the Overview, let the key fold to one line that opens.
- **The Overview below the fold** has a third and fourth block, features and the review, each with its own heading. Each list stops at five (cards) or three (points), but the page as a whole is the longest in the app. *What to notice* is a second AI sentence before the features' own AI sentence.
- **A feature's page** has five doors under *One step away*. That is a list of five, so it passes, but every door leads to a whole other view.
- **The scenario's page** shows the sequence and the six steps together. That is the same story twice, once as a picture and once in words. The brief asks for both (the picture, and steps that open onto flows). On a phone the sequence scrolls sideways, so there the steps are what gets read.
- **The Map's toolbar** holds Zoom, Lens, the Classic C4 switch, Compare and Saved views. That is five groups, and at 924 px they wrap onto two lines.

### 2. A view that didn't fit where §4.4 puts it
- **The dynamic diagram** belongs to a scenario (What it does) but is drawn on the Map (Apps and services). Arriving from *Show on the map*, the zoom says *Apps and services*, and only a banner says it is a scenario. It has no lens and no zoom step of its own, so from the Map alone it can't be reached. I added *Read it as a sequence →* in the banner, to get back.
- **An asset's lifecycle** lives under *What it stores* by §4.4, but it is reached only from the Asset box. The *What it stores* lens stays lit, so the lifecycle doesn't look like a level of its own. Without AI there are no concepts to open it from, though the lifecycle is proven (an enum and where it is assigned). That leaves a proven view with no way in.
- **How data moves** is not a C4 diagram, so rule 23 doesn't require its title and key. I drew them anyway, for consistency. I numbered it with the upload flow's eight steps (round 4's pairing), so it reads like a second dynamic diagram. The two need clearer roles: data flow says *what* moves; dynamic says *in what order*.
- **About these docs › Not drawn** is the only place a script's missing views are named. For Immich, nothing was Not drawn, so the section doesn't appear there.

### 3. Words from §4.7 that didn't fit on screen
- **How it's used, with two command lines.** The faces are named once each, but Immich has two command lines. Both tabs say *Command line*, and the tool's name goes underneath (*immich-admin · on the server*, *immich · for uploading*). §4.7 has no plural form.
- **Used everywhere** reads well as a band label (*Shared platform · Used everywhere*). In a sentence it doesn't: "the used-everywhere area" is awkward, so the copy says "Shared platform, which every other area uses".
- **Scenario vs. the brief's titles.** §16.2 names the scenario *Uploading a photo*, and §6.8 asks for "What happens when you upload a photo?". I used the question as the page's question line and the name in the breadcrumb, so both appear.
- **Not drawn** works as a heading. As a state on the Map, it can't be shown, because the view is absent.
- **Classic C4** needs a pair for the switch. The other half says *archdoc*, which is a product name, not a look. *archdoc's look* would be clearer but longer.

### 4. C4 diagrams that couldn't meet rule 23, and why
- **Inside immich-server, without AI.** The areas are the AI's. Without it, the components fall back to round 3's grouping by name, which has no area descriptions, so "a line on what it does" can't be met. I kept the old drawing, and the level has no title or key.
- **Arrows to Used everywhere.** Rule 23 asks for a label on every arrow. The band's 214 arrows are counted rather than drawn, so the count sits on the band instead. Rule 23 doesn't cover this case.
- **Dynamic and deployment labels.** Some arrows in the deployment diagram carry only a port (`[SQL :5432]`) and no verb, because Compose says what connects, not why. The verb would have to come from the container diagram's arrow between the same pair.
- **Descriptions without AI.** Every box without a manifest line says *no description*. The no-AI Map is complete by rule 23 but a wall of italic *no description*. Only Immich's own box quotes its manifest.
- **The script's context diagram** has a box for *Files on your disk*. That is not a software system, but without it the file reads and writes would have no arrow. I typed it *[Outside: file system]*.
- **A walkthrough's first part is meant to be proven** (rule 25), but on a feature's slice and on a scenario it counts over the AI's grouping, so by rule 24 it takes *Written by AI*. I marked those two with the AI diamond instead of the proven square, and said so in the sentence. The two rules can't both hold on those pages.

### 5. What Classic C4 did to the marks
- **Written by AI** is a pill that sits half off the box's top edge, on the canvas colour, so it reads the same on #08427B as on paper. Drawn inside a blue fill, the mark's own blue would have disappeared.
- **Couldn't be resolved** keeps its ochre chip, half off the box's bottom-right corner. It stays ochre and is never filled blue.
- **Not read** became a white hatch over the blue, with the same grey *Not read* chip. A grey hatch on #438DD5 can't be seen.
- **Selection** stays the magenta outline, offset 3 px, which shows on every fill.
- **Links inside a box** (*Its tables →*) can't be magenta on blue, so in Classic C4 they are white and underlined. That breaks "magenta only for links" the other way around. In practice only the ERD has links inside boxes, and it has no Classic look.
- **Contrast.** White text measures about 10.4 : 1 on #08427B, 4.6 on #1168BD, **3.5 on #438DD5** and **2.8 on #999999**. Container names are bold at 13 px, so the container fill is under 4.5 : 1. On component fills (#85BBF0) I used dark ink (#0B2A4A, about 7 : 1) instead of white, which is 2.1 : 1. That is how C4's own tools draw components, but the brief says white text everywhere.
- **The switch only covers C4 levels:** context, containers, components, deployment and dynamic. *What it stores*, the lifecycle and how data moves have no Classic look, so the switch is absent there.

### 6. What the no-AI state leaves on each screen
- **Overview:** the purpose quoted from the manifest, the structure sentence, the same diagram without its two groups, *What it does* as route verbs, and the trust sentence. The review is absent, and so is *What to notice*.
- **Map:** every C4 level is still drawn, with *no description* in boxes the code doesn't describe, and every arrow label is still there (they are made by rule). Areas fall back to round 3's grouping. *What it stores* falls back to tables. The lifecycle stays, since it is proven. The dynamic diagram is replaced by a sentence saying why it isn't there.
- **What it does:** the route-verb list replaces features. A feature's page becomes the route area's flows, with no slice picture. Scenarios are absent, and opened directly they say what still exists and where.
- **How it's used:** screens keep their names and the routes they call, but lose what they are for. The API is grouped by OpenAPI tags instead of features. The command lines don't change.
- **Review:** absent. Opened directly, it points to the Map, Every flow and Reference.
- **Rail:** the features, scenarios and review points for a selected box are absent.
- **Failed:** the same as no AI, plus one notice at the top of each page and the Map (*This try cost nothing*, and *Try again* where Update exists). **Partial read:** AI on, a notice, immich-mobile hatched as Not read, the coverage sentence limited to what was read, and the trust sentence names what wasn't read. For the script, a partial read can't happen: 21 lines are read or not.
- **Website, signed out:** always the no-AI state. The AI step row is ignored there.

### 7. What I had to guess
Without the reference pages, all of this is mine:
- **Immich content outside §16.2:** the descriptions of every box, person and outside system; the outside systems themselves (OAuth, email, Firebase Cloud Messaging); immich-cli as a seventh part (§16.2's thesis names a CLI client, but rounds 3–6 said six parts); the lines for three of the five feature cards, and what every card spans; five of the eight review points, with their citations; and every *What to notice*.
- **Counts ("n")**: 6 entry points not in a feature; components per area (12, 18, 11, 9, 10, 8, 6, 10, 4, 3, plus 31 in Shared platform, for 122 in all); 214 calls to Shared platform from 10 areas; 9 concepts over 45 of the 68 tables; the tables per concept; 24 routes, 4 kinds of job and 4 tables for faces; 27 flows for faces; 23 job flows; 388 flows in all; 55 pages; 9 evidence sources.
- **The upload scenario's steps against the flow.** §6.8 says "steps 1–13 of the upload's flow", but the app's flow (round 4) has 8 steps. I mapped steps 1–3 onto 1–4, 5–6 and 7–8. The job flows behind steps 4–6 are split 3, 6 and 2, to make §16.2's eleven.
- **The asset lifecycle:** three states from `AssetStatus` (active, trashed, deleted). The transitions and their line numbers are guessed, and the 30-day trash is assumed.
- **The deployment:** the images and ports come from `survey-test-subjects.md`; the volume layout is guessed.
- **The 21-line script:** the repository has only `small-script` described as "one Python script, no manifest, calls an exchange-rate API". The file name (`convert.py`), the CSV columns, `api.exchangerate.host`, the default currency, every line number and the 493ef72 commit are mine.
- **The AI failure:** Anthropic's API timing out three times.
- **The partial read:** a 20-minute limit reached before immich-mobile's Dart.

### 8. Files saved
| File | Bytes |
|---|---|
| `App.dc.html` | 235,996 (was 200,065) |
| `app-views-data.js` | 79,226 (new) |
| `app-data.js` | 92,967 (unchanged) |
| `App Notifications.dc.html` | 13,922 (unchanged) |
| `docs/platform-surface.md` | 102,039 (revision 7, from `develop`) |
| `App Findings.md`, `github.md` | updated |

Every file is under 256 KB. `App.dc.html` has about 20 KB left; the next round's screens will need the split proposed at the start of this one (a child file for the Map).


## Navigation explorations (3 Nov)
Three separate files on shared sample content (`nav-data.js`); each lands on the Overview and keeps the same diagram, box panel, Download and ⌘K search/ask.
- **Nav A - Index:** six short nouns in the side menu (Overview, Changes, Plan check · Diagrams, Behaviour · Reference); the question is the hover title. The menu narrows to icons on Diagrams; a diagram index separates *Structure · zoom in* from *Other diagrams* and *On the diagram* (scenario, look).
- **Nav B - Map first:** the diagram is always there; a docked panel holds Overview · What it does · Changes · Plan, and hides to give the map the width. Over the canvas: *Diagram* (Structure · What it stores · How data moves · Where it runs), with *Zoom* only under Structure; scenario play and Look at the bottom.
- **Nav C - Moments:** top tabs Understand · Changes · Plan check · Look up; Understand has Overview · Diagrams · Features · Scenarios · Every flow. The Overview opens with the moment banners (since you last looked, plan check). Diagrams has one bar: Zoom | Other diagrams | scenario, look.
- Guessed for these: the changes and plan items, the sample flows and the "asked before" questions.

## What it does, redesigned (after round 7)
- Landing is now a visual hub: 17 feature tiles sized by what each owns, three scenario cards with their step tracks, four "ways in" tiles, and a bar of every flow.
- A four-part section bar (Features · Scenarios · How it's used · Every flow) sits on every What it does page except the upload flow page.
- Guessed: per-feature counts of pages, routes, jobs, tables and commands (they sum to 55 pages, 300 routes, 64 jobs, 18 commands); the admin/upload command split (14 + 4); the OAuth and delete-user step counts and the containers each scenario touches.

## Accounts and private projects (18 Nov)
A new page, `Accounts.dc.html` with `accounts-data.js`, draws the twelve parts of the brief (`docs/design-accounts-prompt.md`) from `docs/platform-plan.md` §8. Its review bar picks who is signed in (Ana · Owner, Ben · Admin, Chen · Member, Dana · Guest), the theme and the width (desktop or a 390 phone), and jumps to each screen by part. Every screen asks one question, written as a small capital line above the answer. What a role may not do is absent, never disabled: Chen sees People with no buttons, and Dana sees immich alone, with no People and no Audit log. Part 11 is drawn in `Nav F - Sections.dc.html`. Its review bar gained a Place row (Public · Private, signed in · Private, deleted · No access), and "Read the documentation" on the Accounts page opens immich there as Private.

### 1. What §8 asked that didn't fit on a screen
- **Deleting an organisation** was missing from the brief. After review it is drawn: the organisation's Settings, part 13 (see the review below).
- **SSO and billing.** These are out by §8.1 and drawn nowhere. AI on private projects is in: archdoc pays, and a subscription comes later (decisions, 18 Nov). So the private Nav F keeps its ⌘K search and the "Written by AI" line.
- **The trust page.** The promise links to it, and the link toasts that the trust page isn't drawn in this round. The list of fields that carry the repository's own words (§8.5) lives there.
- **Behaviour no screen shows:**
  - rate limits per project;
  - the same commit sent twice being one version;
  - publishes to one line coalescing;
  - seen token ids;
  - sealing per organisation;
  - the River jobs (the deletion job, pruning tokens);
  - sessions' 14/30 days, except in the sign-in link email's "15 minutes, once".
- **The other refusals of §8.5** were missing from the brief. After review they are drawn: a model archdoc can't read, an expired token, a token used twice, a CI archdoc doesn't take, a token meant for someone else, a token GitHub didn't sign.
- **The model's version needs the engine** (§8.5 item 6). "An archdoc too old" is drawn as if the model carried its version, which it doesn't yet.
- **Bitbucket's audience question** (§8.6, §8.11 item 7). Bitbucket is drawn exactly like the others. Nothing tells the person its audience check is weaker.
- **`harden-runner`.** Blocking the generate job's network is documented, not drawn. Setup has no "optional: block the network" step.
- **GitLab self-managed is out.** Create a project offers "GitLab" without saying gitlab.com only. The refusal "A CI archdoc doesn't take" says it, but only once a publish is tried.

### 2. Where the organisation and the project collided: who sees what, and from where
- **Two places for one project.**
  - The organisation's pages (Projects, a project's Versions, Setup and Settings; the organisation's Settings) are the manage side, in the app frame with the org switcher and the org menu (Projects · People · Audit log).
  - The documentation is Nav F with a signed-in bar.
  - They meet at each project card: "Read the documentation →" and "Manage". Members and Guests have no "Manage" at all.
- **Guests.**
  - Dana's switcher shows Acme Labs with "Guest · immich". Her Projects list holds one card, under the heading "You're a Guest of Acme Labs, on one project: immich."
  - She has no People and no Audit log, so she can't see who else reads immich. That follows "Guest: read that project only", but it means a Guest never sees who invited them, beyond the invite email.
- **Members** see People (names and roles) but not pending invites, and not who accepted with another email. I read §8.4's "Admins see who accepted" as Admins and up.
- **The audit log is Admin and Owner.** §8.4 says "Admins read it". I read Owner as included.
- **Export** was Owner-only in §8.7, so an Admin would have seen Project settings without it. After review, Admins export too.
- **Delete my account** is refused while you are the last Owner of any organisation (§8.7). The refusal names Acme Labs and offers both ways out: "Hand ownership over" and "Delete Acme Labs…".
- **Share.**
  - Private Nav F keeps "Copy link" and drops "Share": the link works only for people with access, and share links to private projects aren't in §8.
  - On No access the bar keeps only the wordmark and the avatar: no repository, no Private mark, no search. The page is the plain 404, word for word what a project that doesn't exist would show.
- **The personal space** comes first in the switcher ("Ana Ruiz · Personal · no projects"). Its empty Projects page is drawn; nothing else in it is.

### 3. Words that didn't fit
- **"Publish"** stays the verb ("the first publish arrived", "a publish was refused"). The project's history needed a noun. I drew "Publishes" first, beside "versions" in Export; after review **Versions** won: the tab, the list ("Version 14 · current"), the audit filter.
- **"Bind" / "Bound to"** (§8.2) is plain enough on a project's Setup page ("Bound to github.com/acme-labs/immich · id 701458223"). But "bound" in the arrival card needed its explanation: "Renaming or moving it keeps the binding."
- **"Ways in"** for the sign-in methods on Account settings, under the heading "How do you sign in to archdoc?". It reads better than "identities" (§8.3's word) but isn't §8's word.
- **"Organisation" vs "personal space".** The personal organisation of §8.4 reads as "your personal space". Calling it an organisation in the switcher felt wrong for one person.
- **"Guest on immich"**, not "Guest of immich": the role is the organisation's, the reach is the project's.
- **"Refused", not "failed"**, for a publish the endpoint turned away. "Failed" would blame CI. The email subject reads "immich: a publish was refused".
- **"Deleted · read-only until 18 Dec"**: §8 says "read-only for 30 days". A date reads better than a count, so every place shows the date.

### 4. What I had to guess
- **The workflow files.**
  - Their exact contents.
  - The action's home, `cruzambrociogl/archdoc`, and its inputs `mode: generate|publish` and `project:`.
  - The pinned SHA `3f2a9c1e…` with the comment `# v0.6.0`.
  - The GitLab component path `gitlab.com/archdoc/ci/archdoc@1.0.0` and its inputs.
  - The Bitbucket pipe names `archdoc/generate:1.0.0` and `archdoc/publish:1.0.0` with `PROJECT`.
  - The artifact name, and `.github/workflows/archdoc.yml` as the file's path.
- **Limits and versions.**
  - The size limit: 50 MB decompressed, a model of 61.2 MB refused.
  - The engine window: 0.5.0 to 0.6.x, a model from 0.3.1 refused.
  - The HTTP codes in the CI log: 403 another repository, 422 too old or unreadable, 413 too large, 409 a branch that doesn't publish, 401 every token refusal.
  - Token lifetime: 5 minutes; the audience `https://archdoc.dev`; the GitHub Enterprise issuer `github.acme.internal`.
  - The log's wording and its `##[group]` lines.
- **Ids.**
  - Project ids `prj_…`.
  - Repository ids: immich 701458223, billing-api 58210944, mobile-app a Bitbucket `{uuid}`.
  - The commits.
  - The URL of private docs, `archdoc.dev/acme-labs/immich`.
- **People and emails.**
  - Each person's emails and ways in: Ana uses GitHub and an email link, Ben GitLab and an email link, Chen GitHub, Dana an email link.
  - Dana was invited as `d.park@northwind.example` and accepted as `dana.park@gmail.com`, to show "another email than the one invited".
  - The pending invites: Eli as a Guest on billing-api, Farah as a Member.
  - The removed Gus Moreno and the deleted old-site in the audit log, along with every other audit entry and its time.
- **Roles.**
  - Invites offer Admin, Member and Guest, never Owner: ownership only by handing over.
  - Handing over makes the old Owner an Admin.
  - Removal takes effect "on their next request", as §8.4 says.
  - A Member sees no Create; an empty organisation tells them "Ask an Admin of Acme Labs to create one."
- **Deletion.**
  - A deleted project offers no restore in its 30 days; §8 names none.
  - Its versions can still be exported until the date.
  - Delete asks for the project's name to be typed, as §8.7 asks for an organisation.
- **The signed-in rest.**
  - "Signed in on 3 devices" on Sign out everywhere.
  - The personal space as a first entry with no projects.
  - The stale warning at 40 days, with "Its CI may have stopped running".
  - Who gets the failed-publish email (Admins and Owners; drawn to Ben), and that it is sent for the first refusal in a row, not every one, with a link to stop them. That link points to notification settings, which aren't drawn.
- **Pictures and navigation.**
  - Provider monograms (GH · GL · BB) instead of logos.
  - Setup's tabs default to the provider the project was created with.
  - The live wait advances to "arrived" after 9 seconds, on its own, for the review.
  - The Accounts page hands Nav F its place through `localStorage` (`archdoc-navf-place`), read once and cleared. Opened directly, Nav F is Public.
  - The landing after accepting an invite is a stub with the tour strip, the AI line and a button to the full Nav F, not a second copy of Nav F.

### After review (18 Nov)
The user's answers to the six open points, and what changed.
1. **The missing Owner pages are needed.** The organisation's menu gains **Settings**, for Admins and Owners:
   - its name;
   - for an Owner only, its Owner with "Hand ownership over", and **Delete Acme Labs**.

   Delete asks for the name to be typed and says what goes at once: the projects and their 51 versions, the invites, the audit log and its key. After it, the switcher holds only the personal space. Review part 13.
2. **Admins export too.** Project settings shows Export to Admins and Owners.
3. **Guests stay as drawn.** No People page, no list of other readers.
4. **On a private project, no reference to lines.** archdoc never has the code, so Nav F's private place strips every `file:line` to its file path. The thesis line reads "Written by AI from the facts · each sentence names the file it comes from". The change is in one place, a wrapper around `renderVals`, so every view follows. Bringing line references back is noted for a later update, not decided.
5. **Versions wins** over Publishes as the noun.
6. **Every refusal gets its screen.** The Refusal row now holds ten kinds, in §8.5's order.
   - Three of them (another CI, another audience, a bad signature) never reach the project's page or anyone's email. Their token doesn't prove which repository sent them, so anyone could send one. They show **only in the CI log**, and the page says so.
   - The email for a refusal falls back to the last refusal that did send one.

### Gaps closed (18 Nov)
Four gaps found when checking the design against §8's B-steps, drawn the same day. The user's one input: branch switching is allowed.
1. **Branches in the documentation.** In Nav F, the branch beside the name is now a switcher.
   - Its menu lists the branches documented (main · default, release, staging), each with when and which commit.
   - Choosing one shows a band "You're reading release, as of 3 days ago · 51b0a2e. Every view shows this branch", with "Back to main".
   - The copied link carries the branch.
2. **The trust page** (Accounts, part 15). The setup promise opens it. It is public, in the sign-in frame widened to 680 px, and holds:
   - the promise;
   - four steps;
   - what the file holds and never holds;
   - every field that carries the repository's own words, with its limit;
   - who reads it, the AI included;
   - how long each thing is kept;
   - what isn't ours to control.
3. **Email settings** (Accounts, part 14), under Account settings › Emails.
   - Some emails are always sent: sign-in links, invites, changes to the account.
   - Admins and Owners have two switches (refusals, stale projects) and a "Stop for <project>" per project.
   - Members and Guests are told nothing else comes.
4. **Stale docs, seen by a reader.** Nav F's Place row gains "Private, not updated": a banner on every screen, "No update in 40 days. This is immich's main as of 9 Oct…", with "Check its setup →". The branch menu then holds main alone.

The design is now written for building, screen by screen against B2–B9, in `docs/accounts-design.md`.

Guessed in this pass:
- **Branches:** the names release and staging; the link form `/@release`.
- **Trust page:**
  - the field names and limits (`components[].summary`, `jobs[].options`, `packages[].description`, `packages[].dependencies`, `config[].value`; 120 characters, 80 for dependencies);
  - that Anthropic's API doesn't train on the data. Check it against the provider's terms before publishing.
- **Emails:** that a stale email is sent once, at 30 days; that "Stop for <project>" stops both kinds.
- **"Check its setup →"** shows to every reader in the drawing. Built, it belongs to Admins and Owners only.

### Aligned with the record (18 Nov)
The user's `058ab1e` changed what CI sends from the model to **the record**, `.archdoc/record.json`. It is the model plus what a site needs beside it: the documents, the coverage report, two answers about the repository, the commit and the remote. It holds none of the code. The design follows it:
- the workflow files keep `.archdoc/record.json`;
- the CI log sends "record.json, 2.5 MB, gzipped to 236 KB" (Immich's measured size);
- Export holds each version's record and site.
- **Refusals, now eleven.**
  - "An archdoc too old" speaks of the record's format (1, against 2 to 3).
  - The new **"An archdoc too new"** covers format 4.
  - "A model archdoc can't read" became "A record archdoc can't read".
  - "Too large" now refuses 31 MB against a guessed 25 MB limit, since 50 MB and 61 MB were far above a 2.5 MB record.
- **The trust page.**
  - What the file holds lists the record's parts.
  - "Never" adds the raw extracted facts.
  - Every excerpt is bounded at **300 characters**, the engine's `MaxExcerpt`, which replaces the guessed 120 and 80.
- **Superseded guesses from this round:** 50 MB and 61.2 MB; the window 0.5.0–0.6.x; 120 and 80 characters.

### 5. The files saved, with their sizes
| File | Bytes | |
|---|---|---|
| `Accounts.dc.html` | 139,250 | new; organisation settings, eleven refusals, Versions, email settings, the trust page; aligned with the record |
| `accounts-data.js` | 52,938 | new |
| `Nav F - Sections.dc.html` | 140,040 | Place row (public, private, not updated, deleted, no access), signed-in bar, Private mark, branch switcher; no line references when private |
| `App Findings.md` | 55,126 | this section |
| `compat.json` (the canvas's page list) | 4,804 | Accounts after Nav F; report kept |

Every file is under 256 KB.

### Fixes after the check (18 Nov)
The design was checked against §8, the decisions and the engine as built (decisions, 18 Nov, "Accounts design checked"), and five things changed. Nothing else was touched.

1. **The private address.** It is now `app.archdoc.dev/o/acme-labs/immich`, and a public repository's is `app.archdoc.dev/{owner}/{name}`.
   - Changed in Nav F's Copy link, for both the public and the private place.
   - Changed in the organisation's rename hint: "Its address stays app.archdoc.dev/o/acme-labs".
   - **Found missing from the list:** that rename hint. It was the only other place the address showed.
   - **On the list but holding no address:** Setup, the arrival card, the emails and the trust page. Nothing changed there; I added no address where none was drawn.
   - The audience refusal's `https://archdoc.dev` is the OIDC audience, not an address, and stays.
2. **The branch in a link** is `/tree/release` before the view, as for public repositories: `app.archdoc.dev/o/acme-labs/immich/tree/release/architecture/containers`.
   - Changed in Copy link, whose message now names the branch: "Link copied · release · Architecture › Apps and services".
   - The branch menu and the "You're reading release" band never showed the link, so they are unchanged.
3. **The trust page's fields** are the record's real four, each cut at 300 characters:
   - `description`;
   - `nodes[].description`;
   - `entries[].summary`;
   - `unresolved[].what`, said plainly to be code as written, and only where archdoc couldn't tell where a call goes.

   Other rows on the page changed with it:
   - "Names" now lists services, routes, tables, columns, classes, methods and packages.
   - "What archdoc wrote" names archdoc's own sentences.
   - The promise still says "short excerpts it cites".
   - **Found missing from the list:** the refusal "A record archdoc can't read" gave a field that doesn't exist, `model.components[3].note`, as its example. It is now `model.nodes[3].note`: an unknown field on a real one.
4. **Stale is 40 days.** Email settings changed in two places: the switch "Once, when a project has had no new version for 40 days" and each project's line, "no update in 40 days".
   - **On the list but not drawn:** a "stopped updating" email. The three emails drawn are an invite, a sign-in link and a refused publish, so there was none to change. The banner and the projects list already said 40.
5. **GitLab means gitlab.com.**
   - Create a project's provider choice reads "GitLab (gitlab.com)", with "Self-managed GitLab isn't supported yet." under it.
   - Setup's provider tabs keep the short "GitLab". The project is already created there, and the long label would crowd the tabs.
   - **The format window is 1 to 1.** "An archdoc too old" is format 0, "An archdoc too new" format 2, and each CI log says "This platform reads record format 1".

Line references stay hidden on private projects, as drawn (decisions, 18 Nov). `docs/accounts-design.md` and `docs/app-design.md` §6.2 and §6.6 follow. Sizes now: `Accounts.dc.html` 139,250 bytes; `accounts-data.js` 53,271 bytes; `Nav F - Sections.dc.html` 140,247 bytes; this file 58,343 bytes. Every file is under 256 KB.

## The AI allowance (18 Nov)
archdoc pays for the AI on private projects until there is a subscription, within four limits (platform-plan §8.6b; brief `docs/design-ai-allowance-prompt.md`).
- **In Accounts**, part 16 of the review bar, the screens are:
  - the month's AI, a page under the organisation's Settings;
  - the same month used up;
  - a version not explained on Versions, used up or paused;
  - the quiet line on Projects when the month passes $2.50.
- **In Nav F**, four Place chips:
  - *Private, AI used up*;
  - *Private, 50 questions today*;
  - *Private, AI paused*;
  - *Private, a question too large*.

  A version not explained reuses the App design's without-AI state (round 7, §6): a note with the reason on every screen, the template sentence on Home, and the "Written from templates, because…" tag. No second state was invented.

### 1. What §8.6b asked that didn't fit on a screen
- **"Counted from what each request cost, never from estimates."** It is one small line on the month's page. But the 3¢ check on a question is an estimate by nature, made before sending. The screen speaks of reading too much, never of a price.
- **What happens to a version not explained once the AI is back.** §8.6b said only "skipped". *Decided after the round* (see below): it is caught up.
- **The platform's $10 a day** is never shown as a sum. It is archdoc's own number, so the screens call it "archdoc's own limit for the day".
- **Which day and which month.** The time zone wasn't said. *Decided after the round*: UTC.
- **A question already being answered** when a limit is reached isn't drawn.
- **Haiku and Sonnet,** and what one question or one explanation costs, aren't shown. Only sums of dollars appear, as the brief asked.
- **"Revisited with billing"** has no screen.
- **Nav F's without-AI state beyond Home.** Only the band and Home's first chapter are redrawn. The rest of Nav F (features said with route verbs, scenarios absent, and so on) follows the App design's §6 rules and isn't redrawn here.

### 2. Where the organisation's limit and the platform's pause could be confused
Both stop the same things, and both leave a version "not explained". The screens keep them apart in six ways:
- **Whose name leads the sentence:** "Acme Labs' AI for November is used up" against "archdoc's AI is paused".
- **The time word.** The month gives a date ("…when it starts again, on 1 Dec"). The pause and the person's 50 give a time in the reader's zone ("…at 18:00"), since the day is UTC's.
- **The pause always adds a second sentence:** "That is archdoc's own limit for the day, across everyone, not Acme Labs': its allowance isn't spent." It is on the band, the ask and the Versions notice.
- **The month's page** lists the pause, the person's 50 and the 3¢ question under "Limits that aren't Acme Labs'", headed "These don't spend Acme Labs' $3".
- **A paused version's link** goes to the month at $2.41, so an Admin sees at once that nothing was spent. A used-up version's link goes to the month at $3.00.
- **The person's 50** is "your own daily limit, in every organisation", so no one reads it as Acme Labs'.

For Members and Guests, who never see amounts, the difference is in the words alone.

### 3. Words that didn't fit
- **Three words for three limits, on purpose:** *used up* for the organisation's month, *paused* for archdoc's day, *more tomorrow* for a person.
- **One state, two phrasings,** as in the App design. The band says why ("Not explained: …"). The tag on the text says what it is ("Written from templates, because …").
- **"Allowance"** shows in one place, "its allowance isn't spent". It is the brief's own title word and not among the banned ones. Elsewhere the screens say "Acme Labs' AI" or "its $3".
- **"The month's AI"** names the page. It uses the words already on screen: no "usage", no "quota".
- **Money:** "$3", not "$3.00", except when it is exactly spent ("$3.00 of $3").
- **"Answered from memory"** is the brief's phrase. Opening one reads "opened from memory, free".

### 4. What I had to guess
- **The month at its other two points** (both sum to their totals):

  | | Close to the limit | Used up |
  |---|---|---|
  | Explanations | $0.40, 32 versions | $0.41, 33 versions |
  | Questions | $2.22: 322 asked, 99 from memory | $2.59: 358 asked, 101 from memory |
  | immich | $2.09 | $2.38 |
  | billing-api | $0.44 | $0.52 |
  | mobile-app | $0.09 | $0.10 |
- **Version 15**, at 13:20, commit 7c4d0e2, built in 11 s.
- **The three answers already given:**
  - "Where are the photos kept?", "What does it send outside?" and "How does it find people in photos?";
  - their dates, 12, 14 and 16 Nov;
  - their answers, claims and cited files.
- **Who can open an answer.** Remembered answers belong to the organisation: anyone with access to the project opens any of them. They show without the name of whoever asked.
- **A question too large.** In the drawing it is caught by words like "everything", "whole" or "end to end"; built, it would be the cost estimate. The two narrower questions offered are guesses too.
- **Search keeps working** when the AI is stopped. It runs no AI.
- ~~A version not explained stays so.~~ Replaced by the decision below.
- **The month's page** is a page of its own, "Settings › The month's AI", reached from a row in Settings.
- **The month restarts on the 1st**, at $3.
- **The Projects line also shows when the month is used up.** The brief asked for it only past $2.50.
- **The "!" box of a quiet notice** carries the Versions page's "not explained". On Projects it is one muted line with no box or icon.

### Decided after the round (18 Nov)
- **A version not explained is caught up, never shown with an older explanation.** It was explained only because its architecture changed, so version 14's text would describe a different architecture. When the AI is back, the newest version of each branch is explained, main first, against the new month or day. The wording says so:
  - "Not explained yet: … Version 15 is explained when it starts again, on 1 Dec";
  - for the pause, "…when it comes back, at 18:00";
  - on the month's page, "On 1 Dec the newest version of each branch is explained, main first".
- **Every count is in UTC.** For a reader at UTC−6 the day ends at 18:00, so "tomorrow" became a time: "More at 18:00" and "It comes back at 18:00". The month's page says "by months and days in UTC".
- **Guessed:** that the reader is at UTC−6, as the drawing's 18:00 assumes.
- **A Guest sees only their own questions** (decisions, 18 Nov). With Dana · Guest chosen, the list of answers already given in Nav F's ask holds only hers, and the team's three are absent; this holds in the used-up, paused and 50-a-day states too. The other three roles see all of the organisation's. To show it, Nav F's review bar gained a *Signed in as* row, and Accounts now hands Nav F who is reading along with the place. *Guessed:* Dana's question, asked on 15 Nov in exactly the team's words, "What does it send outside?". archdoc remembers an answer by the question's exact words, case and spacing aside, not by its meaning. So she was answered from memory, free, with the same answer, and nothing on screen says someone else asked first.
### 5. The files saved, with their sizes
| File | Bytes | |
|---|---|---|
| `Accounts.dc.html` | 141,333 | part 16 in the review bar; the quiet line block |
| `accounts-data.js` | 57,922 | the month's AI, a version not explained, close to the limit |
| `Nav F - Sections.dc.html` | 151,382 | four Place chips; the without-AI band, Home and tag; the ask's limits, answers already given, a question too large |
| `App Findings.md` | 66,091 | this section |

Every file is under 256 KB.

## Enhance with AI (24 Nov)

One control, drawn on a page of its own: `Enhance with AI.dc.html`, loading `nav-data.js`, with Nav F's top bar, its menu, Home and one part's page. Nav F is not changed. The brief is `../docs/design-enhance-with-ai-prompt.md`; the source is `../docs/local-version.md` §14.

The review bar picks:
- **Place:** this machine or the platform.
- **Button:**
  - on this machine: a · Not enhanced, b · Haiku, b · gpt-oss:20b, c · Running, d · Parts added, e · Failed;
  - on the platform: Enhanced · Haiku, or Being written.
- **Failed:** the three cases.
- **Found:** a key, Ollama, both, Ollama with no model, nothing.
- **Runs:** where AI runs.
- **Sign:** ◇ for both, or ✦ on the button.
- **Open:** what the button opens, Where AI runs, Enhance again, the status pill, the mark's hint.
- **Page:** Home or a part.
- **Theme** and **Width**.

**Where it sits.** The button is the last thing in the bar, after Copy link and Share, with a thin rule before it. Not enhanced, it is the bar's one filled button, in ink, not magenta: magenta stays for links, selection and the current step.

The status pill moved beside the branch, where Nav F had "read 2 h ago". It is about the version shown, not about AI, so it sits with the other thing about the version.

On the phone, the drawer holds the button at its top, then the branch and the pill. A small dot beside the repository's name says the drawer has something to do: it shows until the first enhancement. What the button opens becomes a sheet from the bottom.

### 1. What §14 asked that didn't fit on a screen
- **Writing only what's missing.** In face d, §14.5 implies a plain run would ask only about the 4 new parts, since a part with a remembered answer isn't asked again. The brief gives one action, *Enhance again…*, which asks everything anew. A second action, "Write about the 4 new parts", would cost a fraction of a cent. It is not drawn: decide whether it belongs.
- **`ARCHDOC_MODEL_URL` and `ARCHDOC_MODEL` win over the app's choice** (§14.4), and no screen says so. When either is set, Where AI runs should show it, for example "Set in the terminal by ARCHDOC_MODEL", and the choice can't change it. Not drawn.
- **archdoc sets Ollama's context window itself.** It can't be seen, and that is the point. It is why the context-window failure is drawn with LM Studio, which archdoc can't set.
- **The run log**, What left this machine, is a link only. Its page, and how it lists a local run, are not drawn.
- **"A look carries nothing from the repository"** is a guarantee, not a choice, and no screen says it.
- **Which model suits the machine's memory** (gpt-oss:20b for 24 GB, qwen3:14b for less): the app shows each model's size, 13 GB and 9 GB, not the machine's memory.
- **A private project on the platform** whose organisation's month is used up, or whose AI is paused (18 Nov), is left as the AI allowance round drew it. The button's two platform faces don't cover "not explained yet".
- **Two models' answers side by side:** later, as §14.5 says.

### 2. The sign: what I kept, and why
**Kept: the diamond, for both.** The diamond is already the app's one sign for AI: on the legend, on every block a model wrote, on the trust page. The button's quiet face, "◇ Enhanced · Haiku", then names the diamonds the reader sees on the page.

A second sign would make the reader ask what the sparkle marks that the diamond doesn't. On the filled button the words say *AI* already.

**The sparkle is drawn** (Sign › ✦ on the button) as a line star in the button's colour, not the colour emoji ✨. The emoji breaks the palette, looks different on every system and reads as decoration. It does say "AI action" faster to someone new, and that is its case.

The popover's title carries whichever sign the button has. The blocks keep ◇ in both.

### 3. Words that didn't fit
- **"Enhancing failed"** is the failed button's face. The names given have none for this state. "Couldn't enhance" was too near *Couldn't be resolved*, the ochre term.
- **"Enhanced · Haiku"** drops *with AI* for length. The popover's title keeps it, "Enhanced with AI".
- **"Being enhanced"** is the platform popover's title, for a version just published. Its button says "Enhancing…".
- **"What left this machine" also holds a local model's answers**, which never left. "Haiku's answers stay in What left this machine" reads well; its reverse, "gpt-oss:20b's answers stay in What left this machine", doesn't. Either the log takes a wider name, or the sentence says "stay in the run log".
- **"Online — Claude"** is the choice, but the state names *Haiku*. The chooser says Claude and the button says Haiku. The popover joins them: "Enhanced with AI by Haiku, online".
- **"at the top"** is wrong on the phone, where the button is in the menu. Home's notice and the page notes say "in the menu" there.
- **"4 new"** on the button is short for "4 parts added since aren't written about yet".
- **Others added:** "estimate" as a small dashed tag after every cost and time; "Look again", to check once more after installing; "Stop", while running.

### 4. What I had to guess
- **The button's place:** last in the bar, after Share, and the status pill beside the branch.
- **The running face:** "Enhancing… 12 of 40", with a 2-pixel bar along its foot. The popover lists the three jobs in order, with ✓, › and "next", and shows the time so far and the estimate for the whole run. Online: 9 s so far, under a minute. On this machine: 2 min 10 s so far, about 5 minutes.
- **The order of the jobs:** descriptions, then what each part does, then the whole system.
- **Stop**, and that what was written so far is kept. The brief has no stop.
- **Cost by what is ticked:** with the whole system, "About 1¢" online; without it, "Under 1¢". On this machine, "about 5 minutes with gpt-oss:20b" and "about 7 minutes with qwen3:14b" are measured (4 min 55 s and 6 min 51 s on Immich). "A few minutes" without the whole system is not measured.
- **Nothing ticked:** Enhance is absent, and one line says to choose at least one thing to write.
- **What it wrote,** in numbers:
  - by Haiku: 15 features and 8 review points, from round 4's run;
  - by gpt-oss:20b: 51 features and 7 review points, from the 24 Nov experiment, so the rougher result shows;
  - for both: "What 38 parts do" out of 40, from the brief.
- **The 4 parts added since:** "immich-web's new page /admin/queues, and three jobs in immich-server". Invented.
- **"Online — Claude" runs Haiku.**
- **The model chooser:** both of Ollama's models as radio buttons, gpt-oss:20b "recommended · 13 GB" and qwen3:14b "9 GB · for less memory". Commands show with a Copy button. `export ANTHROPIC_API_KEY=…` has none, since its value is a placeholder and archdoc never takes a key.
- **When the chooser opens,** it replaces the form. *Done* brings the form back.
- **The failed cases' second lines:**
  - key refused: "Nothing was written; the page is as it was", and the two terminal lines;
  - Ollama not answering: "Nothing was written, and nothing left this machine", and `ollama serve`;
  - the context window: descriptions and what each part does were written, and the whole system was not. That case is drawn with LM Studio and qwen3:14b at 8,192 tokens, against the 25,000 the whole system needs.
- **The failed button's style:** an ink border and a triangle. The popover's notice uses the stale band's ochre triangle on its pale ground, as Nav F does for a warning.
- **On the platform:** the published version is "Version 15", "1 minute ago", "usually within a minute". The pill's popover there has no Update, since CI publishes: it reads "This is main at 9c3e7d1, published by CI on 24 Nov at 14:02".
- **The status pill on this machine:** "This is main at 9c3e7d1, read today at 14:02. Your working copy has changed since: 3 files".
- **The part shown,** immich-web, with its proven rows and its AI description, "The web app people open in a browser: the photo timeline, albums, sharing, search and the administration pages". The description is written for the drawing.
- **Home without AI:** "Written from templates · nothing on this page is written by AI" under the template sentence, and chapter 2 absent.
- **The notice's look:** a pale box with an ink rule on its left and a diamond, and no button.
- **The phone's dot** beside the repository's name, until the first enhancement.

### 5. The files saved, with their sizes
| File | Bytes | |
|---|---|---|
| `Enhance with AI.dc.html` | 60,496 | the page: the button's faces, what it opens, Where AI runs, Home's notice, the notes, the pill, the platform |
| `compat.json` | 4,914 | the canvas's page list: the new page after Accounts (canvas only; not copied here) |
| `App Findings.md` | 74,992 | this section |

Every file is under 256 KB. Nav F and `nav-data.js` are unchanged.

## Banners (24 Nov)

The user found the banners easy to miss, the marks hint above all ("Three marks run through these docs. Select any of them to see what it means."). Only "These docs come from the code alone" read as something to act on.

Most banners shared one pale ground, `#F5F7F6` on a `#FBFCFC` page, and a strip under the bar reads as part of the bar. The one that worked sits in the page and carries weight.

The new page is `Banners.dc.html`. Its review bar picks the three kinds or the same in place (Nav F's Home, a first visit, on a branch not updated in 40 days), Before or After, theme and width.

### The three kinds, one look each
| | Where | Look | Goes |
|---|---|---|---|
| **Notice:** something to know once, or to do | The top of the page's content, above the first heading | Pale panel, a 3 px ink rule on its left, a bold first sentence, the rest in grey | When its action is done, or with *Got it* for one that teaches. Never on a timer |
| **Status strip:** the whole page's state (branch, a version without AI, work going on) | Under the bar, full width | A neutral ground clearly darker than the page (`--st`: `#ECEFEE` light, `#26312F` dark), a 3 px ink rule at its left edge, a bold first phrase, one link at the right | When the state changes. No close |
| **Warning strip:** something is wrong or about to be lost | Under the bar, above any status strip | The pale ochre ground and triangle it had, plus a 3 px ochre rule | When the cause is gone. No close |

**How many:** one notice at a time on a page, something to do before something to learn; two strips at most under the bar. **The toast is not a banner:** inverse, at the bottom, gone by itself, for confirmations only.

**No magenta on any banner** but its link. Kinds are told apart by place and weight, not by a colour.

### Applied
- **Nav F:**
  - The two status strips (another branch; not explained yet) take `--st` and the ink rule.
  - The two warnings (not updated; deleted) take the ochre rule.
  - The marks hint is now a notice, first on Home for a first visit, with the three marks and their meanings shown, so it no longer asks for a click. *Got it* hides it.
  - Nav F gains one token, `--st`.
- **Enhance with AI:**
  - The running band and "This version isn't enhanced" take the status look.
  - A part's "No description" is a notice.
  - Home's first-time notice already had the notice look and is unchanged.
- **`App.dc.html` is not changed.** Its marks strip stays as round 6 drew it, and Nav F now supersedes it. The file is 251,896 bytes, too close to the 256 KB limit.

### For you to decide
- **Ochre beyond *Couldn't be resolved*.** `app-design.md` §6.5 keeps ochre for that mark alone, but the not-updated and deleted warnings have used ochre since 18 Nov, and this round names it the warning colour. Either §6.5 widens to "and warnings", or warnings need another colour.
- **The marks notice on a version without AI** still lists *Written by AI*, though nothing on the page carries it. It could list only the marks on the page.
- **Locally, the first visit has two notices to show:** "These docs come from the code alone" and the marks. By the one-at-a-time rule the first comes first, and the marks wait until after the first enhancement, when there is a diamond to explain. That isn't drawn in Nav F, which shows the platform.

### What I had to guess
- `#ECEFEE` and `#26312F` for the status ground, and 3 px for every rule.
- An inset rule (`box-shadow`) on strips, so it doesn't shift their text; a border on notices.
- The marks' one-line meanings, shortened from `App.dc.html`'s legend.
- The in-place sample's pairing: a warning and a status together on the `release` branch.

### Files
| File | Bytes |
|---|---|
| `Banners.dc.html` | 27,153 |
| `Nav F - Sections.dc.html` | 154,071 |
| `Enhance with AI.dc.html` | 60,663 |
| `App Findings.md` | this file |

Every file is under 256 KB.

## Enhance with AI on the platform (24 Nov)

The button of §14.9 brought to the platform, and "behind" drawn in both places. The brief is `../docs/design-platform-enhance-prompt.md`; the source is `../docs/local-version.md` §15. It is all in `Enhance with AI.dc.html`, whose review bar gains three rows:
- **Reading** (on the platform): Ana · Owner, Chen · Member, or a public reader. A public reader reads a public immich pasted on the website, `immich-app/immich`; the other two read Acme Labs' private one, `acme-labs/immich`.
- **AI** (on the platform): a · Enhanced, b · Being written, c · Month used up, d · AI paused, e · Failed. A public reader gets a, b and d.
- **Behind:** on this machine, None or The code moved on; on the platform, None, A failed publish, or A public branch moved on. Choosing one also chooses who can see it.

The **Sign** row is gone: §14.9 settled it. ✦ sits on *Enhance with AI*, on the popover's title when it is about to send, and on the platform's *Explain now* and *Enhance again*. ◇ marks everything AI wrote, and the button once it has written. Nav F is not changed.

**What it draws:**
- **The faces.** *◇ Enhanced · Haiku*; *Enhancing…* with a moving bar along its foot; *Not enhanced*, with the hollow square that already means "nothing here is written by AI", for the month used up and the pause alike (the reason is inside); *Enhancing failed*, with an ink border and a triangle, for Admins and Owners only.
- **What it opens:**
  - Everyone sees what was written, by which model and when, or why not in one sentence, with nothing to press.
  - Admins and Owners also get *This month: $1.20 of Acme Labs' $3, $1.80 left, Settings →*.
  - On a failed version, Admins and Owners get *✦ Explain now*, with its estimate box first: what it sends, "About 1¢ · under a minute · counted against Acme Labs' month", ESTIMATE.
  - On an enhanced version, Admins and Owners get *Enhance again…*, a second step with its own estimate (about 5¢) and *✦ Enhance again*.
  - When the month is used up, the line reads "$3.00 of Acme Labs' $3 · used up · back on 1 Dec", and Explain now is absent.
  - There is no *Where AI runs*. Instead: "archdoc chooses the model".
- **A version without AI** gets a status strip under the bar, on every page: Nav F's words for the month and the pause, a sentence for a failure, and *Details*, which opens the button. On the platform it replaces the part's own "No description" note: the strip says it once.
- **Behind, on this machine:**
  - A status strip: "The code moved on: you're on a1b2c3d; these docs are from 9c3e7d1." *Update*, "free · a few seconds".
  - Update clears it, the pill reads a1b2c3d, and the button shows *Enhanced · Haiku* with **4 left**.
- **Behind, on the platform:**
  - For Admins and Owners, a warning strip in ochre: "main's last publish failed on 24 Nov: the token is from another repository." with *Check its setup →*.
  - For a public reader, a status strip: "main has moved on: these docs are from 9c3e7d1, and main is at e4f5a6b now." with *Document the latest*, "free · about a minute".
  - In both cases, the pill's popover adds one line.
- **A part on the platform:** immich-web with its AI description and "◇ Written by AI · Haiku, on the platform · 24 Nov".

At most two strips show at once: behind first, then a version without AI, or the running band.

### 1. What §15 asked that didn't fit on a screen

- **"Behind" as CI's silence.** §15.3 counts a line that simply stopped publishing as behind. The platform can't see a commit that was never sent, so only a *refused* publish gets a strip. A line that went quiet is said by the pill's date and, after 40 days, by the stale banner, which stays as it is.
- **The catch-up rule** (§8.6b): only the newest version of a line is explained when AI comes back. It got half a sentence in the month-used-up popover ("if it is still main's newest version"), and nothing in the strip.
- **The two memories per project** (§15.4) and the allowance counting all three are the worker's business. Nothing on a screen shows them, except that Enhance again costs more than Explain now (5¢ against 1¢): it asks anew for every part.
- **The newer-version notice and the 40-day banner** were left as they are, and not redrawn here.
- **Whether the platform knows a public branch's newest commit** is a detail of the build (§15.3). The strip names it (e4f5a6b). Without it, the strip would say "main may have moved on" and still offer *Document the latest*.

### 2. Where who-is-reading changed what the button says

| | Owner or Admin | Member or Guest | A public reader |
|---|---|---|---|
| Enhanced | what it wrote, the month's line, *Enhance again…* | what it wrote | what it wrote; "archdoc explains every version it documents… nothing to pay" |
| Being written | the lead, the month's line | the lead | the lead, "documented" for "published by CI" |
| Month used up | the reason, "$3.00 of $3 · used up · back on 1 Dec"; no Explain now | the reason | — |
| Paused | the reason, the month's line ("not spent · the pause is archdoc's"); no Explain now | the reason, "Acme Labs' AI isn't spent" | the reason |
| Failed | the face *Enhancing failed* (ink, triangle); the cause in ochre; estimate; *✦ Explain now* | the face *Not enhanced*; the cause in a plain panel; "An Admin or Owner can explain it now" | — |
| A refused publish | warning strip, ochre, the refusal's words, *Check its setup →* | status strip: "didn't go through… Admins and Owners can see why" — no cause | — |

The rule this settles: **ochre and the triangle go only to whoever can act.** For everyone else a failure is a state, said in the neutral panel. That is why a Member's failed version shows *Not enhanced* on the button and an Owner's shows *Enhancing failed*.

### 3. Words that didn't fit

- **"4 left", not "4 new".** §15.2 and the brief say *left*; §14.9 had *new*. The button now says **4 left**, on both places' drawings.
- **"Back tomorrow" became "at 18:00".** The pause ends at 00:00 UTC, and §8.6b gives the time in the reader's zone. This is Nav F's wording from the accounts round.
- **"Being written"** is the review bar's name for face b. On the button it stays *Enhancing…*, and in the popover *Being enhanced*, as drawn before.
- **"Not enhanced" vs "Not explained".** Nav F's strips say *Not explained yet*; the button's word is *Enhanced*, so these strips say *Not enhanced*. Nav F's banners still say *Not explained* and need the same change once this settles.
- **"Explain now" on a button called Enhance with AI** keeps the brief's word. On the platform, *explain* is the worker's verb for the whole job.

### 4. What I had to guess

- **The failure's cause:** "Anthropic was overloaded and didn't answer". It cost nothing.
- **Whether the worker retries on its own.** Not said; the Member's popover points to an Admin or Owner instead.
- **Explain now while AI is paused:** absent, like when the month is used up. The platform's own day limit stops every request.
- **The figures:**
  - Explain now: about 1¢ (the brief's figure for a new version).
  - Enhance again: about 5¢, §8.6b's measured first read of Immich with all three, since it asks anew for every part.
  - Both take "under a minute".
- **The month's line:** "$1.80 left" beside the $1.20, and *Settings →* to the organisation's settings, where §8.6b already shows the spending.
- **A Member's strip for a refused publish.** §15.3 has a status strip for everyone; I gave it no cause, since the refusal's words are Setup's, which only Admins and Owners see.
- **The commits and times:** the refused publish at 16:10 (the version on screen at 14:02, both on 24 Nov); a1b2c3d checked out locally, read at 16:12 after Update; e4f5a6b for the public branch; "about a minute" to document the latest.
- **The repositories:** the private immich is `acme-labs/immich`, as in the accounts round, and the public one is nav-data's `immich-app/immich`.
- **Version 15**, as drawn before.
- **Enhance again's ✦.** It acts, so it takes the sign, as Explain now does. The brief named only Explain now.

### 5. Files

| File | Bytes |
|---|---|
| `Enhance with AI.dc.html` | 72,657 |
| `App Findings.md` | this file |

`nav-data.js`, `Nav F - Sections.dc.html` and `Banners.dc.html` are unchanged. Every file is under 256 KB.

## Features as processes (25 Nov)

The redefinition of 25 Nov, drawn. A feature is one process, end to end; a scenario is one example of it; entry points that are no process are *supporting*. The source is `../docs/local-version.md` §16.4 and §16.11, and the brief is `../docs/design-features-processes-prompt.md`.

It is all in a new page, **`Features as processes.dc.html`**, built on Nav F's shell, as `Enhance with AI.dc.html` is. Nav F itself is desktop only and draws neither this machine nor the dark theme, so this page carries the round, and Nav F is not changed. Its sample content is a new file, **`process-data.js`**: fourteen Immich processes, six supporting entry points, three processes drawn whole, and six scenarios.

Its review bar picks:
- **Place:** this machine or the platform.
- **AI:** ◇ Enhanced or Not enhanced.
- **Page:** Features, a feature, Scenarios or a scenario.
- **Feature:** Uploading; Albums; From a folder, which is the partial one.
- **Show:** every branch, or one example's path.
- **Scenario:** Maya's photo, Tom's duplicate, Ana shares, the NAS.
- **Theme and width.**

**What it draws:**
- **The Features list.** One row per process, in four columns:
  - *The process*: its name, and ◇ one line.
  - *What starts it*: each start with its icon — a person, a schedule, another process, or something outside what archdoc read.
  - *What it ends in*.
  - *Its steps*: how many, how many in the background, and how many examples, if any.

  A partial process carries a hatched chip, "Starts outside what archdoc read" (the honesty map's hatch). **Supporting** sits at the foot, in its own short table: entry point, what it is, who uses it. Then the coverage sentence ("every other entry point — 300 routes, 64 jobs, 55 pages, 18 commands — is in one of the 14") and *Every entry point, in Reference →*.
- **A feature's page.** From the top:
  - the band (*Feature · a process, end to end*, its name, ◇ one line, the mark);
  - for a partial process, a notice;
  - four facts in a row: what starts it, what it ends in, how it fails (each failure jumps to its place in the process), and its steps;
  - then two columns.

  The left column is **the process, standing still**: a rail from top to bottom.
  - The starts sit side by side, as cards.
  - Each step is a numbered circle with ◇ one sentence, the part that does it, and a mono line of what it writes, reads, stores, queues and sends.
  - A fork is a diamond, with its question and each exit. An exit that fails ends in ✕. An exit that does something is numbered, then "on down the line". An exit that is another process links to it.
  - At *the answer is sent*, the rail turns dashed for the background. Jobs that run side by side sit in lanes.
  - A ✕ note says how the background fails, and a filled circle says how it ends.
  - Selecting a step opens *Proven from the code*: the call, the citation, and "◇ The sentence above is written by AI from these facts". It also lights that step's parts on the map.

  The right column holds:
  - **Its parts**: Apps and services, small, the same boxes in the same places, pinned while the process scrolls;
  - **Data in and out**: writes, reads, files, sends;
  - **What it sets off in the background**: each job and what it is for;
  - **Examples**;
  - **One step away**.
- **The Scenarios list**, grouped by feature. Each group is "Examples of" a feature, with that feature's starts and ends. Its cards show the person and the moment, a small strip of the feature's steps (filled where this walk goes), *Play it* and *Its path in the feature*. At the foot: "Ten of the 14 features have no example. Each one's page shows its whole process."
- **A scenario's page.** The band (*Scenario · one example of a feature*, the person and the moment), then **One path through *its feature***: the feature's steps as a strip, filled where this walk goes, hollow where it doesn't, lit where the playhead is, and *Every branch, with this path lit →*. Then the playhead, *Played on the parts*, and *As steps*, which ends in *It ends* or *Where this walk ends*.
- **Not enhanced.**
  - The status strip of the banners round.
  - The list shows twenty chains named by their entry point (`POST /assets, and the 10 jobs it sets off`), each with its last step. The six that reach nothing else are among them, and a sentence says that calling them supporting is AI's to say.
  - The rail shows the calls and the conditions in mono, with no sentences.
  - Examples and Scenarios say they come with Enhance with AI.
- **On the platform**, the pages are the same. Only the bar (`immich-app/immich`, Share, the button's platform face) and the mark ("Haiku, on the platform") differ.
- **On the phone**, every page is one column:
  - The four facts sit two by two.
  - The starts and the lanes stack.
  - The side column follows the process.
  - The map is not pinned.
- **Dark** is the tokens of the Enhance with AI page, and a dark hatch.

### 1. Not the same story twice

Round 7 found a scenario's page telling the same story as its feature's. Here they differ in five ways, and each points to the other:

| | A feature | A scenario |
|---|---|---|
| What it is | The process, every branch | One path through it |
| Who | Nobody: "the server receives the file" | A person and a moment: "Saturday, 18:40, at a café in Lisbon" |
| Motion | Still. A rail you read and select in | Played. The playhead walks it on the parts |
| Its failures | All of them, each with its ✕ | Only the one it takes, if any (Tom's ends at the duplicate) |
| Numbers | The process's steps (1–17) | The walk's steps (1–10); the strip above shows the feature's numbers |

**The links, both ways:**
- On a feature, *Show* lights one example's path on the rail and dims the rest. That is the highlight of §5.2, with a band ("Lit: the path Maya's walk takes — 16 of the 17 steps; skips video encoding") and *Play this example*. Each example card has *Show its path* and *Play it*.
- On a scenario, *One path through* names the feature, shows the strip, and opens the feature with the path lit.
- On Scenarios, each card's *Its path in the feature* does the same.

**One mechanism each:** the highlight for the feature, the playhead for the scenario (`../docs/app-design.md` §5). Nothing new to learn.

### 2. What §16.4 asked that didn't fit on a screen

- **"Built from how data moves"** shows only as its result: each step's mono line and the side's *Data in and out*. How chains were joined (a route that queues a job, a page that calls a route) is not drawn. *Its entry points*, in Reference, is where it would go.
- **"Exact and complete"** is said by the coverage sentence under Supporting, and by each step's citation. No screen claims completeness on its own.
- **Without AI, supporting can't be said.** §16.4 has the model say which chain is no process. So the not-enhanced list has twenty chains, not fourteen and six, and says the six are AI's to name. If a rule could set health checks apart, that changes.
- **Where a process passes through something unread**, as sign-in through an identity provider does, it is not drawn: only the partial *start* the brief asked for. A step drawn hatched, like the start, would do it.
- **Capabilities**, the second level, are not drawn (§16.4: only if one level behaves badly).
- **Home, Usage and Changes** still name Nav F's old features ("Background processing", "Uploads and sync"). They are not redrawn here. Home's five become five processes, each with its start and its end. A change lands in a process, and a Usage entry belongs to one.

### 3. Words

- **"What starts it" / "What it ends in" / "How it fails" / "Its steps"**: the four facts, as the brief names them.
- **"Supporting"**, with "entry points that are no process of the people who use immich" beside it. That is §16.4's wording, made concrete.
- **"Partial: it starts outside what archdoc read."** On a scenario: "Its first step is outside what archdoc read. It is told so the walk makes sense; nothing in the code shows it."
- **"Examples of"** on Scenarios, and **"Scenario · one example of a feature"** on its band. "Stories" is gone.
- **"Every branch, standing still"** under the process's heading, and **"Played on the parts"** on the scenario. They say the difference in a few words.
- **The scenarios' titles are sentences with a person** ("Maya backs up a photo from her phone"), no longer questions ("What happens when you upload a photo?"). The question belonged to "What happens when…?", which stays as Scenarios' heading.

### 4. What I had to guess

- **The fourteen processes** and their starts, ends and counts. Upload is the brief's. The rest are a reading of Immich, to be checked against the test set (§16.2):
  - Albums and sharing, as the brief's example of one level;
  - naming and merging people; searching; keeping a phone in step; opening a shared link; importing from a folder; deleting and the trash; memories; signing in; managing users; settings and job queues; backing up the database; recovering the server from its terminal.
- **The six supporting entry points:** `GET /server/ping`, `GET /server/version`, `:8081/metrics`, `GET /api/docs`, `npm run migrations:generate`, `make open-api`. They are Nav F's "in a feature but 6".
- **Upload's 17 steps.** The brief's chain, plus:
  - the quota check and its ✕;
  - the album and shared link exit;
  - adding to storage used;
  - the storage-template move before thumbnails, as Nav F's review notes;
  - the album email;
  - how a background job fails.
- **The partial example** is importing from a folder: something archdoc didn't read — a NAS, Syncthing — puts the files there. Immich has no CI workflow that starts a user's process. archdoc-platform's *publishing from CI* is the brief's own example, and would draw the same way.
- **The citations and table names** are plausible, not read. They are sample content, like Nav F's (`../docs/app-design.md` §9).
- **The scenarios:** Maya (the old "Uploading a photo", now told with a person), Tom (the duplicate), Ana sharing "Lisbon", Ines's NAS. Nav F's sign-in and deletion are kept as cards, but not drawn.
- **Counts on the strip:** a step counts once whichever lane it is in, and a side exit counts as a step. A fork is not a step.

### 5. For you to decide

- **Supporting at the foot of Features, or in Reference.** Drawn at the foot, with a link to Reference. That keeps the coverage sentence beside the list it covers.
- **Not enhanced: twenty chains, or fourteen and six.** Drawn as twenty, since §16.4 gives the model the call. A rule-made "supporting" would make the two states look alike.
- **The process as a rail, not swimlanes.** Lanes by part read well for a straight line, but Upload's four jobs side by side bounce between immich-server and machine-learning. The rail keeps the part on each step and lights it on the map instead.
- **Old names.** Nav F, Home, Usage and Changes still use the old features until this settles.

### 6. Files

| File | Bytes |
|---|---|
| `Features as processes.dc.html` | 97,900 |
| `process-data.js` | 26,415 |
| `App Findings.md` | this file |

`nav-data.js` is loaded but not changed. `Nav F - Sections.dc.html` and `Enhance with AI.dc.html` are unchanged. Every file is under 256 KB.

## From the code (28 Nov)

The code moved on without a design round (`docs/app-design.md` §8.1). The design caught up from the code
itself: engine `f711f3c`, platform `8963691`, the app run on Immich with no AI, then each change drawn on
the page it belongs to. The code's own consistency pass (28 Nov) came with it. Its six fixes are drawn in.
Its nine open questions are drawn on a page of their own, each as built and as one rule.

### 1. What changed, page by page

| Page | What changed |
|---|---|
| `Nav F - Sections` | **The menu as built:** Overview first under *How it's built*, Coverage under *In detail*, Plan gone, and its card gone from Home's return visit. **Overview** is drawn: the whole system by where each part runs, protocol and port on each arrow, outside services by provider, a part selected or found, Fit / 100%. **Coverage** replaces the honesty map. It has three tabs, the diagram on asking, the "15 things" card, what was read by folder, what the AI wrote part by part, and the report with its jumps. **The one page header** is on Features, Scenarios, Usage, Changes, Reference and Coverage: the question, the page's name at 26px, the sentence at 17px, in the centred column. **Reference** is as built, five doors. **The Features list** is the processes, read from `process-data.js`, each row opening Features as processes |
| `Enhance with AI` | **Show the AI's work**, a switch in the *Enhanced* box, with its **AI hidden** face and Home's notice. **Remove the AI's work** opens its confirmation. **Where AI runs** offers Claude, OpenAI and Gemini, then this machine. **The platform's box** gives the cost and *What was sent to AI*. The menu is as built |
| `Accounts` | **Setup before the first version** has five states. *No publish has arrived yet* has no bar. *Arrived* and *Building* have a moving bar and a four-step strip. *Its build failed* and *Refused* are notices. *The first publish arrived* now says version 1 is from the code alone. The question is now "How does web-dashboard publish?" **The theme button** is on the account bar |
| `Projects on this machine` (new) | The local Projects page: the card's icons, Start over, Share with your team, Remove from the list. It uses the hosted card's look |
| `UI consistency` (new) | The six fixes, and the nine questions, each as built and as one rule |

### 2. Where the drawing departs from the code, on purpose

Each departure answers a *To improve* of §8.1 or the consistency report. None is built.

- **AI hidden looks hidden.** The code reuses the enhanced face with other words. The drawing gives it a
  dashed ◇. Home says so in a notice, with *Show it*.
- **The switch is square**, like every other control. The app has no rounded control but the pills, and
  those go (UI consistency, 1).
- **Remove the AI's work is plain about the risk.** It is an ink link on its own row. Its confirmation
  says three things: it is free, what stays, and that there is no undo. It also points to the switch, which
  is the reversible choice.
- **Setup's wait shows where it is.** The code shows only words. The drawing adds a four-step strip under
  the moving bar: arrived, picked up, building, opens here.
- **Projects keeps its rows lined up.** A card's panel opens under its row, at the row's width, with a
  notch at the icon. On a touch screen the icons show their names.
- **Start over says where things go.** What goes to the Trash is listed as rows. While it runs there is a
  line with a bar. Afterwards the card says where the files went.
- **Coverage follows the proposals.** It uses underlined tabs and the common header, and its jumps are
  links, not boxes.

### 3. Guessed for the drawing

- **Overview.** The ports, the five outside services, their hosts and the citations.
- **Coverage.** The counts follow the sentence in §8.1, made to agree with Nav F: 1,761 files, 33 in part,
  11 not followed, 15 folders not read, 751 left out. So does the check's rewritten sentence.
- **Setup.** The failed build's and the refused publish's reasons.
- **Projects.** The four projects (box-office, immich, ledger, old-notes) and Start over's 26 files.

### 4. For you to decide

- The nine questions in `UI consistency`.
- Whether Coverage's third tab should carry its count, 15, as the code does.
- Whether a part selected in Overview should open its Architecture page, as drawn.

### 5. Taken off the canvas

The pages below were explorations or checkpoints that the built app has passed. They were taken off the
canvas, not deleted: each is in the repository's `design/retired/`, and in the canvas's version history
before this round.

| Page | Why |
|---|---|
| `Nav A – E` | The navigation explorations Nav F was chosen from (`docs/app-design-history.md`), marked *Not to build* |
| `Platform Repository`, `Platform Components`, `Platform Flows`, `Platform Notifications`, `Platform Findings.md` | The platform round of 19 Oct. App (rounds 3–7), Nav F and Accounts redrew it. App Notifications took its notifications |
| `Surface Screens` | The screens of 19 Oct, before round 3. App redrew them |
| `Surface Screens (checkpoint oct 19)` | A copy of Surface Screens, byte for byte |

The design system (Surface Foundations, Themes, Controls and Topbar), the branding pages and the decks stay.
They are not screens of the app. The page list is now ordered: the app, then the design system, then
branding and decks. It opens on Nav F.

### 6. Files

| File | |
|---|---|
| `Nav F - Sections.dc.html` | changed: menu, Overview, Coverage, headers, Reference, Features; now loads `process-data.js` |
| `Enhance with AI.dc.html` | changed |
| `Accounts.dc.html`, `accounts-data.js` | changed: Setup, the theme button |
| `Projects on this machine.dc.html` | new |
| `UI consistency.dc.html` | new |
| `App Findings.md` | this section |

### 7. Where a page starts — checked, and made one (28 Nov, second pass)

The user saw that Coverage and Overview sat at different distances from the top and the right. Each screen was
measured at 1440 wide: where its first line starts, and where its content ends, from the side menu's edge.
The design had six left edges, and the built app had six too. Now there are three layouts, one measure each,
on every page of the canvas (UI consistency, 10):

| Layout | Pages | Measure |
|---|---|---|
| Reading page | Home, Features, Scenarios, Usage, Changes, Reference, Coverage; Features as processes' lists; Enhance with AI's pages | One centred column of 1080 with 36 inside; the question 30 below the bar. Home, Changes and Reference were 820 or left-aligned; the tour strip lines up with the column |
| Diagram view | Overview, Architecture, Data, a feature, a scenario, a change, a part | The whole width; toolbar and canvas both with a 16 gutter (were 14 and 12). Overview's tools moved to the toolbar's right, as on Architecture |
| No side menu | The account pages, Projects on this machine | One centred column of 880, the question 30 below the bar. The account pages lost their side menu: as built, the organisation's pages are underlined tabs in the bar (a row of their own on a phone). The hosted card's title is serif, as built |

The side menu is 176 wide everywhere, as built; Features as processes, Enhance with AI and Accounts had 196.
Coverage and Overview still differ, on purpose: one is a reading page, the other a diagram view.
