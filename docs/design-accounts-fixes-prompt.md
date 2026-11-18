# Accounts and private projects, fixes — the prompt

Written 2026-11-18 for the user to send in the Claude Design canvas, after the design was checked
against the plan, the decisions and the engine as built (decisions, 18 Nov). It changes only what the
check found; everything else stands.

**Before sending it:** push `develop`, so the canvas reads today's `docs/decisions.md` and
`docs/accounts-design.md`.

---

```
Accounts and private projects: five fixes

The accounts design was checked against platform-plan.md §8, decisions.md (18 Nov) and the engine as
built. It holds. Five things change; touch nothing else. Read decisions.md, the last entry of 18 Nov,
"Accounts design checked", before drawing.

1. THE PRIVATE ADDRESS
A private project now lives at archdoc.dev/acme-labs/immich. That collides with public repositories,
which are addressed /{owner}/{name} as on GitHub: an organisation "facebook" with a project "react"
would take github.com/facebook/react's address. And the app is on app.archdoc.dev; archdoc.dev is the
website.
- A private project's address is app.archdoc.dev/o/acme-labs/immich. "o" for organisation; a public
  repository's stays app.archdoc.dev/{owner}/{name}.
- Change it everywhere it shows: the copied link, the Setup page, the arrival card, the emails, the
  trust page, Nav F's private place, and accounts-data.js.

2. THE BRANCH IN A LINK
A branch is in the link as /@release. Public repositories already carry a branch the way GitHub does,
/tree/release, and the app's views follow the repository's address (app-design.md §6.2).
- Use the same shape for private projects: app.archdoc.dev/o/acme-labs/immich/tree/release, then the
  view: …/tree/release/architecture/containers.
- Change it in the branch menu, the "You're reading release" band, Copy link's message, and
  accounts-data.js.

3. THE TRUST PAGE'S FIELDS
The list of fields that carry the repository's own words was a guess: components[].summary,
jobs[].options, packages[].description, packages[].dependencies, config[].value, with limits of 120
and 80 characters. None of those fields exists. Checked on Immich's and petclinic's real records, the
model carries the repository's own words in four places, every one cut at 300 characters
(MaxExcerpt):
- description — what the root manifest says the project is for ("Monorepo for Immich");
- nodes[].description — what a package's manifest says it is for;
- entries[].summary — a route's own one-line summary, from its decorator or docstring ("Change
  database file paths to align with a new media location");
- unresolved[].what — a call archdoc could not resolve, AS WRITTEN IN THE CODE:
  fetch(new URL(`/api/v1/activate/${licenseKey}`, PUBLIC_IMMICH_PAY_HOST)). This is the one field that
  holds code itself. Say so plainly: short, cut at 300 characters, and only where archdoc could not
  tell where a call goes.
Besides them, the record holds names — of services, routes, tables, columns, classes, methods, packages
— with file paths and line numbers, and archdoc's own sentences. Replace the list and its limits on the
trust page, and in the promise's "with short excerpts it cites" keep the word "excerpts".

4. STALE: 40 DAYS, ONE NUMBER
The banner says "No update in 40 days", the email went "once, at 30 days". The user's choice: 40 days
for both. The email "A project stopped updating" is sent once, at 40 days. Change it in Email settings,
the email itself, and accounts-data.js.

5. GITLAB MEANS GITLAB.COM
Create a project offers "GitLab" and only the refusal says self-managed isn't taken. In the provider
choice, write "GitLab (gitlab.com)", with one line under it: "Self-managed GitLab isn't supported yet."
And the sample record-format window is 1 to 1, not 2 to 3: the engine's record format today is 1 — an
"archdoc too old" record is format 0, "too new" is format 2.

NOT CHANGED, AND DECIDED (decisions, 18 Nov): line references stay hidden on private projects —
file paths only, as drawn.

HOLD TO everything the round settled: the design system, the words (Owner, Admin, Member, Guest;
publish, versions, refused), absent not disabled, one question per screen.

WHEN YOU'RE DONE
Add "Fixes after the check (18 Nov)" to the end of App Findings.md's "Accounts and private projects":
what changed for each of the five, and any place you found it that the list above missed. Update
docs/accounts-design.md to match, and keep every file under 256 KB.
```
