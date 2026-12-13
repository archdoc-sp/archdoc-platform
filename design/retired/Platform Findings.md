# Platform round — findings

Drawn 19 Oct 2026 against `docs/platform-surface.md`. Files: Platform Components, Platform Repository, Platform Flows, Platform Notifications. Every name follows one invented push: comments on albums, `9c3e7d1`, 18 Oct, v14.

## 1. Where "readable before complete" broke down

**The trust sentence contradicts the paragraph above it.** "Everything here is proven from your code" sits under "A photo app.", which the AI wrote. I kept the brief's sentence and added a second line saying the plain sentences are AI-written and marked. Better: *"Every part and connection here is proven from your code; the plain sentences are written by AI on top of them. 11 things couldn't be resolved."* In the No-AI state the original sentence is true as written.

**Plain-first means interpreted-first.** Once screens open in plain words, most of what is read first is AI text. On Overview's feature list and What changed's items, nearly every line carries the dotted underline, so the mark stops meaning anything. That is the same problem 6.1 solved for component pages. Suggestion: mark at block level ("written by AI from these facts ◇"), and underline only where a block mixes proven and interpreted text.

**"Did it build what I asked?" presents a judgment as a count.** Matching a sentence of the plan to code is interpretation, so "4 of 6 found" is the AI's reading, not a fact. I marked every match as interpreted and added a note, but the verdict sentence still reads as measured. This is the screen where hiding the evidence would do the most harm.

**Evidence closed by default was wrong on three screens.** It works on Overview and Data. On What changed, Impact and Did it build, checking *is* the job, so I left the citations visible (muted, right-aligned). Proposal: 6.15's evidence starts closed on screens that explain and open on screens that review.

**Rule 10 versus the prescribed sentences.** The verdict ("4 of 6 found…") and the status line ("3 changes since you last looked") both start with a number. The question line comes first, so the rule holds in letter only. Also, "3 changes" has no definition. I used *3 pushes that changed the architecture*, but the 18 Oct push alone has four items in four groups. This needs a definition before anything else is built on it.

**The status line's worst-state rule hides change.** Immich always has 11 unresolved calls. If unresolved outranks changed, the card would never say "3 changes". I changed 6.16 so unresolved shows only when the count went up; a standing count belongs in the trust sentence.

**Generating shows a half-proven picture.** "Found so far" draws boxes as they are proven, with dashed boxes for things named but not read yet. It makes the wait readable, but a screenshot of it is a wrong diagram. It may need a visible "in progress" mark on the canvas.

## 2. Screens that answered more than one question

- **What changed** answers both "what changed since I last looked" (three pushes) and "what did this push do" (one). The push picker is the second question. Proposal: Overview's "since you last looked" answers the first, and What changed always opens on one push.
- **Home** shows Immich as a card and again as three lines in the feed. The cards answer "what state is each in?"; the feed answers "what changed?" With one changed repository they repeat each other.
- **Connect a repository** joins "pick repositories" and "what do you keep". The promise should come before the GitHub install, because the install is where trust is decided.
- **Share** holds three answers (link, embed, badge). It is acceptable as a menu, but the link is the question; the embed and badge could sit under "more".
- **Impact** is evidence by nature. Its sentence ("affects login, sign-up and 4 background jobs") is an editorial pick of which flows to name. A deterministic version would name them all, or name the count only.

## 3. On the open questions (§10)

**Q1 — can templates write the Overview paragraph?** Partly. I drew it in the No-AI state. Templates produce a correct, readable structure sentence from the container graph: "immich is made of six parts. Two clients … call immich-server … It stores data in database, queues work in redis, and calls machine-learning." What they cannot produce is the purpose ("A photo app"). They also cannot write the feature list, which falls back to "assets — 23 routes, starting with POST /assets": a number-first list that breaks rule 10 inside the page.

My view is both:
- Templates always write the structure sentence. It is deterministic and C's only option.
- On C, the purpose comes from a manifest description where one exists (`pubspec.yaml`, `package.json`), quoted and cited as proven.
- The AI adds purpose and feature sentences on D and L, marked.
- On C with no description, the Overview leads with the structure sentence and drops "What it does" rather than showing route counts.

**Q3 — Home with one repository.** With one repository, Home is a card plus a feed that repeats What changed. Go straight to that repository's Overview, and turn the "Home" breadcrumb into a repository switcher. Show Home from the second repository on. One exception: while the first repository is still generating, show Generating.

**Q2 — who groups changes.** The engine, in my view. The three notifications must agree word for word, the local app must match, and the "wording only" group needs knowledge that only the engine holds.

**Q4 — default channel.** For this user, the agent. The session is where the work happens, and the plan check is something it can act on at once (see Notifications C). Email covers pushes that did not come from an agent. Pull-request comments only when work arrives as pull requests.

**Q5 — corrections as pull requests.** I kept the pull request in Settings. For a solo owner it is friction, but it is also the guarantee. A one-click "open and merge" for sole admins may be worth testing.

**Q7 — the promise.** Connect a repository shows the wording as a dashed draft, marked as waiting on question 6. The `.env` line is the undecided part.

**Q8 — the gallery.** Six repositories are drawn. Mastodon's card says "partly read"; I think the landing page should keep that, because it is the product's honesty, shown before sign-up.

## 4. What I had to guess

- Commits, versions v11–v14, dates, and every file path and line number for the invented push, the Impact items and the Ask answer. All are illustrative.
- The four jobs that touch `users`: userDeleteCheck, userDeletion, notifySignup, album-comment.notify.
- The web limits for "too big": 50,000 files, 2 GB, 10 minutes.
- That a timed-out run keeps nothing (the n8n state). This is a choice for hosted-proposal question 5, not a given.
- `plausible/analytics` (Elixir) as the "nothing could be read" case, and Mastodon's read/not-read file counts.
- That a share link is pinned to a version by default.
- What happens when the AI cap is reached (fall back to templates, and say so).
- URLs (`archdoc.dev`), the MCP endpoint, the token format, and a local `archdoc mcp` command.
- The mobile app drawn as a Flutter container, as in Surface Screens.
- `album_comment` (singular) sits among plural table names, kept as the brief named it.
- Dark theme drawn for the components and the repository screens; Flows and Notifications are light only.

## 5. Smaller things noticed

- Explore still holds nine of the nav's fourteen entries, so the navigation is still mostly "kind of data". Consider collapsing Explore by default.
- Citation markers in the opening sentence should open the evidence at their row. Only the toggle is drawn.
- The pull-request comment has to change its verb ("this pull request adds"), because nothing is pushed yet. A shared story template needs a tense and subject slot.
- On the Data opening, clustering by name prefix leaves one "library and system" cluster of 34 tables, half the database. Clusters need a better rule before this picture works.
