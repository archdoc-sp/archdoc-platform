# Enhance with AI on the platform, and "behind" in both places — the prompt

Written 2026-11-24 for the user to send in the Claude Design canvas that holds `Nav F - Sections`
(`design/README.md`). It draws step 3 of `docs/local-version.md` §15.7: the button's faces on the
platform, *Explain now* for Admins and Owners, the "behind" strips in both places, and the AI
allowance's states — the round `.claude/NOTES.md` had parked ("draw the AI allowance's states").

**Before sending it:** push `develop`, so the canvas reads `docs/local-version.md` §15 and the decisions
of 24 Nov.

**After it:** pull the canvas into `design/` and commit; write what it settled into §15.

---

```
Enhance with AI on the platform, and "behind" in both places

This canvas is the archdoc app as Nav F, and "Enhance with AI.dc.html" draws its one button for
everything AI does on the user's own machine. This round brings the same button to the PLATFORM —
where archdoc explains every version CI publishes, and pays — so a reader can tell what AI did with
the version on screen. It also draws how both places say the documentation is BEHIND the code.

READ FIRST, FROM THE REPOSITORY cruzambrociogl/archdoc-platform, BRANCH develop
1. docs/local-version.md §15, all of it. It is the source for this round. §14.9 is the button as
   settled in the last round.
2. docs/decisions.md, the entries of 24 Nov.
3. docs/platform-plan.md §8.6b (the AI allowance) and §8.6 (a publish's refusals, in their words).
4. design/App Findings.md, sections "Enhance with AI" and "Banners".
5. Nav F's review bar, Place: "Private, AI used up" and "Private, AI paused" — what the accounts round
   drew for the allowance.

WHAT CHANGES
- The platform's button had two faces, "◇ Enhanced · Haiku" and "being written", and nothing to do.
  Now it says what AI did with each version, why it didn't when it didn't, and lets Admins and Owners
  ask for it.
- The platform now writes what the local app writes: descriptions, what each part does, and the
  whole system. A part's page on the platform has its AI description.
- "Behind" is a status strip in both places, in the banners' look.

DRAW, IN THIS ORDER
1. The button on the platform, a private project, each face:
   a. "◇ Enhanced · Haiku".
   b. Being written — the version just published, the explanation running.
   c. Not enhanced — Acme Labs' AI for November is used up; back on 1 December.
   d. Not enhanced — AI is paused for the day across the platform; back tomorrow.
   e. Enhancing failed.
   And a public project's, faces a, b and d.
2. What it opens, by who is reading:
   - Everyone: what it wrote — descriptions of 40 parts, what 38 parts do, the whole system — by
     which model and when; or why not, in one sentence. Nothing to press.
   - Admins and Owners, in addition: the month's AI in one line ("$1.20 of Acme Labs' $3 this
     month"); "Explain now" on a version skipped or failed, and "Enhance again" on an enhanced one,
     each saying its estimate before anything is sent, counted against the month. When the month is
     used up, Explain now is absent and the line says when it comes back.
   - No "Where AI runs" on the platform: archdoc chooses the model, and says which.
3. Behind, on this machine: the code moved past the version on screen. A status strip under the
   bar: "The code moved on: you're on a1b2c3d; these docs are from 9c3e7d1." with Update — free, a
   few seconds. Then, after the update, the button's "4 left" (Enhance with AI.dc.html, face d).
4. Behind, on the platform:
   - For Admins and Owners, a warning strip when the line's last publish failed: "main's last publish
     failed on 24 Nov: the token is from another repository." with "Check its setup →".
   - A public repository pasted on the website whose branch moved on since: a status strip saying
     so, and that asking documents the latest.
   - The newer-version notice and the 40-day stale banner stay as they are.
5. A part's page on the platform with its AI description and its mark's hint ("Written by AI ·
   Haiku, on the platform · 24 Nov").

HOLD TO
- The button as §14.9 settled it: last in the bar; ◇ on what AI wrote; the line-drawn ✦ only where
  the button acts — on the platform, only for Admins and Owners' "Explain now".
- The banners' three kinds: notice, status strip, warning strip (ochre). One notice at a time.
- The role names exactly: Owner, Admin, Member, Guest. The words: Enhance with AI, Enhanced with AI,
  Written by AI, Explain now, Enhance again, Update.
- Every state that can send says what it sends and what it should cost before sending. Absent, not
  disabled. Plain words first. Magenta only for links, selection and the current step.
- The phone width and the dark theme, for the button, what it opens and the strips.

CONTENT
- Acme Labs (accounts-data.js): Ana Ruiz, Owner; Chen Li, Member. Its private immich, from
  nav-data.js. A public immich on the website.
- Amounts: $1.20 of $3 this month; an explanation of a new version about 1¢, estimate.
- Don't invent silently. List every guess under "What I had to guess".

FILES
- Extend "Enhance with AI.dc.html": its review bar's Place "The platform" gains who is reading
  (Owner, Member, a public reader), the version's AI state (the five faces), and Behind (none, a
  failed publish, a public branch moved on). Nav F stays as it is.
- Keep every file under 256 KB.

WHEN YOU'RE DONE
Add "Enhance with AI on the platform" to App Findings.md, with these sections:
1. What §15 asked that didn't fit on a screen.
2. Where who-is-reading changed what the button says.
3. Words that didn't fit.
4. What you had to guess.
5. The files saved, with their sizes.
```
