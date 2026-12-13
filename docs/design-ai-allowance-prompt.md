# The AI allowance in Claude Design — the prompt

Written 2026-11-18 for the user to send in the Claude Design canvas. It draws the states of the AI
allowance on private projects (`docs/platform-plan.md` §8.6b), which `docs/accounts-design.md` §7 lists
as not drawn. The plan and the decision are already on GitHub (`fc68b78`).

---

```
The AI allowance on private projects

archdoc pays for the AI on private projects until there is a subscription, so it is limited
(decisions.md, 18 Nov, "What AI on private projects may cost archdoc"). Draw what the limits look like.
Add to the Accounts page and to Nav F's private place; change nothing else.

READ FIRST, FROM THE REPOSITORY cruzambrociogl/archdoc-platform, BRANCH develop
1. docs/platform-plan.md §8.6b: the four limits and what happens when each is reached.
2. docs/accounts-design.md: the rules every screen follows, and who sees what (§1, §2).
3. docs/app-design.md and App Findings.md: the state "without AI" Nav F already has. Reuse it; don't
   invent a second one.

THE LIMITS
- An organisation: $3 of AI a calendar month — explanations and questions together.
- A person: 50 questions a day, across their organisations.
- A question: refused when its estimate is above 3¢.
- The whole platform: $10 a day, after which the AI pauses everywhere until the next day.
Reaching any of them stops only the AI. Versions still publish, the documentation still reads, and
answers already given are still served, free.

DRAW, IN THIS ORDER
1. The month's AI, in the organisation's Settings (Admins and Owners only).
   - What was spent this month, against $3, in words first: "$2.41 of $3 this month".
   - Split in two lines: explanations (how many versions explained, what they cost) and questions (how
     many asked, how many answered from memory for free, what the rest cost).
   - When it starts again, as a date: "Starts again on 1 Dec."
   - Per project, a short list: what each spent this month.
   - Members and Guests never see amounts.
2. Used up, on a project's Versions page: a version whose explanation was skipped says so in one plain
   sentence — "Not explained: Acme Labs' AI for November is used up. It starts again on 1 Dec." — and that
   its documentation is complete without it. Admins and Owners get a link to the month's AI.
3. Used up, in the documentation (Nav F, private): the version reads in Nav F's state without AI, with
   that reason in place of the usual one. Everything proven stays.
4. Used up, when asking (Nav F's ask, private): "Acme Labs' questions for November are used up. They
   start again on 1 Dec." Below it, the questions already answered, which still open, free. Show one
   being opened.
5. A person's 50 a day: "You've asked 50 questions today. More tomorrow." Answers already given still
   open.
6. A question too large: before sending, "This question would read too much of the architecture. Ask
   about one part, like immich-server or the albums." Nothing was sent or spent.
7. The platform paused: "archdoc's AI is paused for the rest of today. It comes back tomorrow." It is
   archdoc's limit, not the organisation's: say so, so no one thinks their allowance is spent. Show it
   on the ask and on a version not explained.
8. Close to the limit (Admins and Owners): on the organisation's Projects page, one quiet line when the
   month passes $2.50 — "$2.62 of this month's $3 of AI is spent" — with the link to the month's AI. No
   colour louder than the stale warning.

HOLD TO
- Everything the accounts round settled: the design system, the words (Owner, Admin, Member, Guest;
  publish, versions), absent not disabled, one question per screen, dates not counts.
- "AI", "explanation" and "question", the words already on screen. Not "credits", "tokens", "quota" or
  "usage".
- Money in dollars and cents, never tokens.
- No score or bar that judges: a plain sum is fine; a red meter is not.
- The phone width and the dark theme for the month's AI.

CONTENT
- Acme Labs, November. Spent $2.41 of $3:
  - explanations $0.38, 31 versions explained;
  - questions $2.03, 300 asked, 96 of them answered from memory for free.
- Per project: immich $1.92, billing-api $0.41, mobile-app $0.08.
- For the used-up states, the same month at $3.00.
- List every guess under "What I had to guess".

FILES
- Add the new screens to Accounts.dc.html and its review bar, as parts 16 onward, with their content
  in accounts-data.js.
- Add to Nav F's Place row whatever states 3, 4, 5 and 7 need, as the round did for "Private, not
  updated".
- Keep every file under 256 KB.

WHEN YOU'RE DONE
Add "The AI allowance (18 Nov)" to App Findings.md, after "Accounts and private projects":
1. What §8.6b asked that didn't fit on a screen.
2. Where the organisation's limit and the platform's pause could be confused, and how the screens keep
   them apart.
3. Words that didn't fit.
4. What you had to guess.
5. The files saved, with their sizes.
Update docs/accounts-design.md to match: §7 no longer lists the allowance as not drawn.
```
