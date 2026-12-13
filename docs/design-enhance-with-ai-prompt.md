# Enhance with AI in Claude Design — the prompt

Written 2026-11-24 for the user to send in the Claude Design canvas that holds `Nav F - Sections`
(`design/README.md`). It draws the one button for everything AI does (`docs/local-version.md` §14,
step 1 of §14.8), which no round has drawn: the AI was added in the build, inside the status pill's
popover.

**Before sending it:** push `develop`, so the canvas reads `docs/local-version.md` §14, the decision of
24 Nov and `docs/experiments/2026-11-24-local-models/`.

**After it:** pull the canvas into `design/` and commit, as `design/README.md` says; write what it
settled into §14; then the engine and the app (§14.8, steps 2–4).

---

```
Enhance with AI — one button

This canvas is the archdoc app as Nav F (Nav F - Sections.dc.html, nav-data.js). This round draws
ONE control: Enhance with AI, the button for everything AI does in the app. It lives mostly in the
LOCAL version — one developer documenting their own code on their own machine, started from a
terminal — and, as a state with nothing to do, on the platform. Nothing else in Nav F is redrawn.

READ FIRST, FROM THE REPOSITORY cruzambrociogl/archdoc-platform, BRANCH develop
1. docs/local-version.md §14, all of it. It is the source for this round. §1 says who the local
   version is for.
2. docs/decisions.md, the entry of 24 Nov, "Enhance with AI".
3. docs/experiments/2026-11-24-local-models/README.md — the figures for online against this machine.
4. docs/app-design.md §3.2 (the top bar), §6.5 (the marks), §8 (what Nav F left to the App design:
   the status pill and Update, the state without AI, the failed AI step).
5. design/App Findings.md: round 4's "Update with AI explanations is behind a link under Update … easy
   to miss" — the problem this round solves — and the failed-AI state of rounds 4–5.

WHAT IT REPLACES
Today the only way into AI is the status pill ("From a1b2c3d · 24 Nov ▾"). Its popover asks "Is this
up to date?" and holds Update, "Enrich with AI…" and "Every version →". A page without AI says so in
one grey line, with a link "Explain it with AI…". Which model answered, and whether a key or a local
model is there at all, can't be seen. Now:
- One button, Enhance with AI, in the top bar, does everything AI does: writing, writing again,
  choosing where AI runs, and showing what was written and by which model.
- Nothing else on a page starts AI. The page notes still say what is missing, and name the button.
- The status pill goes back to one question, "Is this up to date?": Update and Every version.
- "Enrich" is gone; the word is Enhance.

DRAW, IN THIS ORDER
1. The button in Nav F's top bar (wordmark, repository and branch, search or ask, Copy link, Share,
   the status pill). Place it, and draw its faces:
   a. Not enhanced yet — ACCENTED: the one filled button in the bar. "Enhance with AI".
   b. Enhanced — quiet: "◇ Enhanced · Haiku"; and the long case, "◇ Enhanced · gpt-oss:20b".
   c. Running — "Enhancing…", with how far along.
   d. Enhanced, with parts added since that AI hasn't written about.
   e. Failed.
   Its sign: the user asked for ✨. The app's mark for what AI wrote is the diamond ◇ with the words
   Written by AI, on every block a model wrote. Draw the button both ways — the sparkle on the button
   alone, and one sign for both — and say which you'd keep.
2. Home's notice, the first time (face a): "These docs come from the code alone. AI adds what the code
   can't say — what the system is for, its features, key scenarios and a review — with Enhance with
   AI, at the top." No button of its own: it points to the one in the bar. It goes once enhanced.
3. What the button opens, in five states:
   3.1 Ready, never enhanced. What it writes, each with a checkbox: Descriptions · What each part
       does · The whole system: what it's for, its features, key scenarios, a review. What it sends
       and where: "Sends names, paths and the code's own summaries — no code — to Anthropic, on your
       key." What it should cost and take: "About 1¢ · under a minute", marked estimate. The
       local variant: "Nothing leaves this machine. Free · about 5 minutes with gpt-oss:20b."
       Where AI runs (4), one line, changeable. Cancel, Enhance. Nothing is sent before Enhance.
   3.2 Not ready: no key and no local model. Where AI runs (4), open, with the next step for each.
       Enhance is absent, not disabled.
   3.3 Running. What it is doing now — "Writing what each part does · 12 of 40" — and the time so
       far: on this machine a run takes minutes. It follows in the band under the bar, as an update
       does; closing the popover doesn't stop it.
   3.4 Enhanced. "Enhanced with AI by Haiku, online · 24 Nov · $0.011." What it wrote: descriptions
       of 40 parts, what 38 parts do, the whole system. Since then: "4 parts added since aren't
       written about yet." Enhance again…, with the model chosen now. When that model is another:
       "Enhance again with gpt-oss:20b, on this machine — it replaces what Haiku wrote. Haiku's
       answers stay in What left this machine." A link to What left this machine.
   3.5 Failed. One plain sentence of what happened, and what it cost. Three cases:
       "Anthropic refused the key. This try cost nothing."
       "Nothing answered at localhost:11434. Start Ollama, then try again."
       "The local model's context window cut the request. Give it a larger one, then try again."
       Try again.
4. Where AI runs — two choices, never a list of every model:
   - Online — Claude. Recommended. "✓ Key found", or "No key. Set ANTHROPIC_API_KEY in a terminal,
     then run archdoc restart there." archdoc never asks for a key and never stores one: there is no
     field for a key anywhere.
   - On this machine. What archdoc found: "✓ Ollama running · gpt-oss:20b (recommended) ·
     qwen3:14b", the model chosen with a click; a server with no model: "ollama pull gpt-oss:20b";
     nothing found: "Install Ollama (ollama.com), then: ollama pull gpt-oss:20b". LM Studio is found
     the same way.
   - The trade-off, said where it is chosen: Online — about 1¢, names and paths go to Anthropic, the
     best quality, seconds. This machine — free, nothing leaves, rougher (plainer writing, more claims
     the facts don't support, weak on a large project), 1–7 minutes.
   - The choice is remembered for this machine.
5. The mark's hint: pointing at ◇ Written by AI on a block shows "Written by AI · gpt-oss:20b, on this
   machine · 24 Nov".
6. The page notes, with no link. A page without AI: "This version isn't enhanced. Everything here is
   proven from the code; what AI writes is absent. Enhance with AI, at the top, writes it." A part
   with no description: "No description: nothing in the code states one. Enhance with AI, at the top,
   writes it."
7. The status pill's popover without AI: "Is this up to date?", the commit and when, Update, Every
   version.
8. On the platform, the same place, state only: archdoc pays and explains automatically, so there is
   no key, no setup, no cost and nothing to press. Two faces: "◇ Enhanced · Haiku", which opens what
   was written, by which model, and when; and being written, for a version just published.

HOLD TO
- Nav F's design system: fonts, tokens, the marks and their colours. Magenta only for links,
  selection and the current step. The diamond means Written by AI, everywhere.
- One button. Nothing else on a page starts AI.
- Every state that can send says what it sends, where, and what it should cost, before sending.
- Plain words first. Absent, not disabled.
- The names exactly: Enhance with AI (the action), Enhanced with AI (the state), Written by AI (the
  mark), Online — Claude, On this machine, What left this machine, Update, Every version.
- The phone width — the drawer holds the button — and the dark theme, for the button and what it
  opens.

CONTENT
- Immich, from nav-data.js. Online: Haiku, about 1¢, under a minute. On this machine: Ollama with
  gpt-oss:20b and qwen3:14b, about 5 minutes for Immich. Costs and times are marked estimate.
- Don't invent silently. List every guess under "What I had to guess".

FILES
- A new page, "Enhance with AI.dc.html", loading nav-data.js: Nav F's top bar and Home, with a review
  bar that picks the place (this machine, the platform), the button's state, what was found (a key,
  Ollama, nothing), theme and width. Nav F stays as it is.
- Keep every file under 256 KB.

WHEN YOU'RE DONE
Add "Enhance with AI" to App Findings.md, with these sections:
1. What §14 asked that didn't fit on a screen.
2. The sign: what you kept, and why.
3. Words that didn't fit.
4. What you had to guess.
5. The files saved, with their sizes.
```
