# Accounts and private projects — the design

> **What this is:** the design of Phase B's screens (`platform-plan.md` §8), as it stands on 18 Nov
> 2026, written so a session building B1–B9 knows every screen and rule without opening the canvas.
>
> **Built so far** (18 Nov): §3's B2–B5 screens and B4b's, in `web/src/accounts/`, and §4's private
> documentation (Private in the bar, no Share, files without lines, another branch at /tree/), but for
> the Emails page, Export and the trust page. What follows is still the design they were built from.
>
> **A design, not code.** It is two pages of the design canvas,
> https://claude.ai/artifact/NegMAjEcWMkh7N7X6oRZJQ:
> - **`Accounts`**, a clickable prototype of every screen around the documentation, on sample content
>   (Acme Labs; its people Ana, Ben, Chen and Dana; its projects immich, billing-api and mobile-app);
> - **`Nav F - Sections`**, the documentation itself (`app-design.md`). Its review bar's Place row
>   shows it private.
>
> Copies are in `../design/` (`Accounts.dc.html`, `accounts-data.js`, `Nav F - Sections.dc.html`).
>
> **Sources.** The brief is `design-accounts-prompt.md`. What the round found, collided with and
> guessed is in `../design/App Findings.md`, "Accounts and private projects". The user's answers are
> in `decisions.md`, 18 Nov.

| Read | For |
|---|---|
| §1 | The rules every screen follows |
| §2 | Who sees what |
| §3 | The screens, by B-step |
| §4 | The private documentation |
| §5 | The eleven refusals |
| §6 | What is a guess, to replace while building |
| §7 | What is not drawn |

---

## 1. The rules every screen follows

- **The design system is Nav F's** (`app-design.md` §2): Spectral headings, Public Sans text,
  JetBrains Mono for ids and code. Magenta only for citations, links and selection.
- **One question per screen**, in small capitals above its answer: "What does Acme Labs document?",
  "Which emails does archdoc send you?".
- **What a role may not do is absent, never disabled.** A Member's People page has no buttons; a
  Guest has no People page at all.
- **The words are fixed:**
  - the roles: Owner, Admin, Member, Guest;
  - organisation and project;
  - **publish** as the verb, **versions** as the noun (decisions, 18 Nov);
  - **refused**, not failed, for a publish turned away;
  - "ways in" for sign-in methods;
  - "your personal space" for the personal organisation.
- **Dates, not counts:** "read-only until 18 Dec", not "for 30 days".
- **Settings and people stay out of the documentation's nine entries.** They live under the avatar
  (the account) and the organisation's own menu: Projects · People · Audit log · Settings.
- **Phone width and the dark theme** are drawn for sign-in, the projects list, setup, the
  organisation's settings and the trust page. The avatar's initials take the page's background colour,
  which reads in both themes.

## 2. Who sees what

| | Owner | Admin | Member | Guest |
|---|---|---|---|---|
| Projects list | all | all | all | the one project |
| A project's Versions, Setup, Settings ("Manage") | ✓ | ✓ | — | — |
| Export every version | ✓ | ✓ (decisions, 18 Nov) | — | — |
| Create a project | ✓ | ✓ | — (an empty organisation says "Ask an Admin") | — |
| People: names and roles | ✓ | ✓ | read only | — |
| Invite, pending invites, change a role, remove | ✓ | ✓ | — | — |
| Audit log | ✓ | ✓ | — | — |
| Organisation settings: its name | ✓ | ✓ | — | — |
| Hand ownership over; delete the organisation | ✓ | — | — | — |
| Emails about refusals and stale projects | ✓ | ✓ | — | — |
| The month's AI, and any amount of money | ✓ | ✓ | — | — |
| Questions already asked on a project, and their answers | all | all | all | **their own only** (decisions, 18 Nov) |

- **Questions are the organisation's, but a Guest sees only their own.** Owners, Admins and Members
  open any question already asked on a project, without the asker's name. A Guest — often someone
  from outside the company — sees only the questions they asked, so the team's own words stay the
  team's. A Guest who asks a question already answered still gets it from memory, free; nothing on
  screen says someone else asked it. (The canvas shows every reader all of them until it is redrawn.)
- **No access looks like nothing there.** A person without access gets the plain 404, word for word
  what a project that doesn't exist shows. It names no repository, no Private mark, no search
  (§8.4).
- **The last Owner** can't leave, can't be demoted, and can't delete their account. Each refusal
  offers "Hand ownership over"; the account's also offers "Delete Acme Labs…". Handing over makes the
  old Owner an Admin.

## 3. The screens, by B-step

Each line names the screen and its review chip in `Accounts`.

**B2 — Sign-in** (review 1–3)
- **Sign in:** GitHub, GitLab, Bitbucket, or an email link.
- **Check your email:** the same answer for any address (§8.8 #5).
- **The link's page:** one button, "Sign in as ana@acme.dev". A POST, so a scanner that fetches the
  link signs no one in.
- **"An account with this email already exists":** it never merges. Sign in as usual, then add the
  provider in Account settings.
- **The failures:** a link that expired or was used; a provider that refused or was cancelled.
- **The signed-in bar:**
  - the org switcher, with the personal space first;
  - the avatar menu: Account settings, the organisations, Sign out.
- **Account settings:**
  - the profile, from the first way in;
  - ways in, with Add GitLab / Add Bitbucket, and Remove, absent on the last one;
  - Sign out everywhere;
  - Emails (→ B8);
  - Delete my account, refused while the last Owner.

**B3 — Organisations, roles, invites** (review 4, 7, 8, 10, 13)
- **Projects:** one card per project, each with:
  - its provider;
  - "Updated 2 hours ago" and its last commit;
  - the stale warning "No update in 40 days. Its CI may have stopped running.";
  - "Read the documentation →" and "Manage".
- **The empty states:** the personal space, a new organisation, and a Member who can't create.
- **People:**
  - members with their roles;
  - Guests, each with its one project and the address they were invited at;
  - pending invites with Resend and Revoke;
  - Change role and Remove;
  - the last-Owner notice, with Hand over.
- **Invite:** email, role, and for a Guest the project. The roles offered are Admin, Member and Guest,
  never Owner.
- **Accepting an invite:**
  - the email;
  - the page "Ana invited you to Acme Labs as a Guest on immich", where any way in works;
  - the landing in the project;
  - an invite that expired or was withdrawn.

  The audit log records who accepted, and with which address.
- **Audit log:** newest first, filtered by People, Projects or Versions. Kept 12 months.
- **Organisation settings:**
  - the name; the address keeps working after a rename;
  - the Owner, with Hand over;
  - Delete Acme Labs: type the name to confirm. Everything goes at once, its key included. After it,
    the switcher holds only the personal space.

**B4 — The publish endpoint** (review 6)
- **The eleven refusals of §5**, each shown three ways:
  - on the project's Versions page, as one plain sentence and "What to do";
  - in the CI log, exactly as printed;
  - in the email.
- **Versions:** "Version 14 · current", each with its commit and build time. A publish that changes
  nothing makes no version, and the page says so.

**B4b — The AI allowance** (review 16, and Nav F's Place row)
- **The month's AI,** under the organisation's Settings, for Admins and Owners: what was spent against
  $3, split into explanations and questions, per project, and when it starts again.
- **A version not explained,** used up or paused, on Versions and in the documentation (Nav F's
  without-AI state, with the reason).
- **The ask's limits:** used up, a person's 50 a day, a question too large, the platform paused.
- **Close to the limit:** one quiet line on Projects past $2.50, for Admins and Owners.
- **A Guest's questions:** only their own (§2).

**B5 — Setup** (review 5)
- **Create a project:** name, provider, repository. The provider choice says **"GitLab (gitlab.com)"**,
  with "Self-managed GitLab isn't supported yet." under it. Bitbucket binds by UUID.
- **Setup:**
  - "Waiting for the first publish…", live; on arrival, "The first publish arrived" opens the
    documentation;
  - tabs per provider, each with its workflow file and a copy button;
  - the two jobs in two sentences;
  - the promise, which links to the trust page (§8.5).
- **Setup after binding:** "Bound to github.com/acme-labs/immich · id 701458223 · since 2 Oct, by its
  first publish".

**B8 — Retention, deletion, export, notices** (review 9, 14)
- **Project settings:**
  - branches that publish: main always; "Publish other branches too" opens a list;
  - rename;
  - export every version;
  - delete. A deleted project is read-only until a date, and a banner on every screen of it says so.
- **Email settings,** under Account settings:
  - **always sent:** sign-in links, invites, and changes to the account;
  - **for Admins and Owners:** two switches, "A publish was refused" (the first in a row) and "A
    project stopped updating" (once, at 40 days — decisions, 18 Nov), and a "Stop for <project>" per project. The
    failed-publish email's "Stop these emails" lands here.
  - **Members and Guests** are told nothing else comes.
- **The three emails** (review 12): an invite, a sign-in link, a refused publish.

**The AI allowance** (platform-plan §8.6b; review 16). archdoc pays until there is a subscription. Four
limits: $3 an organisation a calendar month, 50 questions a person a day, a question refused above 3¢,
$10 a day for the whole platform. Reaching one stops only the AI.
- **The month's AI**, a page under the organisation's Settings, reached from a row there.
  - It answers "What has Acme Labs' AI cost this month?" in words first: "$2.41 of $3 this month".
  - "It starts again on 1 Dec, at $3."
  - **When the AI is back, it catches up** (decisions, 18 Nov): the newest version of each branch is
    explained, main first, never an older version's explanation shown in its place.
  - **Every count is in UTC.** Where "tomorrow" could mislead, the time is shown in the reader's zone: at
    UTC−6 the day ends at 18:00, so the ask says "More at 18:00" and "It comes back at 18:00".
  - Explanations: $0.38, 31 versions explained.
  - Questions: $2.03; 300 asked, 96 answered from memory for free, the other 204 paid.
  - Each project's month.
  - "Limits that aren't Acme Labs'": the person's 50, the 3¢ question and archdoc's own pause.
  - Admins and Owners only; no amount shows to anyone else.
  - Used up, it reads "$3.00 of $3 this month: Acme Labs' AI for November is used up".
- **A version not explained** on Versions, as a quiet notice.
  - **Used up:** "Not explained yet: Acme Labs' AI for November is used up. Version 15 is explained
    when it starts again, on 1 Dec."
  - **Paused:** "Not explained yet: archdoc's AI is paused for the rest of the day. Version 15 is
    explained when it comes back, at 18:00", then "That is archdoc's own
    limit for the day, across everyone, not Acme Labs': its allowance isn't spent."
  - Both say the documentation is complete without it, and link to the month's AI. The list marks the
    version "not explained".
- **Close to the limit:** on Projects, past $2.50, one muted line with no box and no icon, quieter than
  the stale warning: "$2.62 of this month's $3 of AI is spent. The month's AI". Used up, the line says
  so instead.

**B9 — The trust page** (review 15)
- **Public:** read signed in or not.
- **What it says:**
  - the promise;
  - what happens, in four steps;
  - what the record holds: the model, the documents and coverage report, the two answers about the
    repository (rules.yaml, which sections exist), the commit and the remote. What it never holds:
    whole files, function bodies, history, the raw extracted facts;
  - **the four fields that carry the repository's own words**, each cut at 300 characters
    (`MaxExcerpt`): `description` (the root manifest's "what it is for"), `nodes[].description` (each
    package's), `entries[].summary` (a route's one-line summary) and `unresolved[].what`, a call
    archdoc couldn't follow **as written in the code**, the one field that holds code itself. Beside
    them, names (services, routes, tables, columns, classes, methods, packages) with paths and line
    numbers, and archdoc's own sentences. The promise keeps "short excerpts it cites";
  - who reads it, including the AI, through Anthropic's API, paid by archdoc;
  - how long each thing is kept (§8.7);
  - what isn't ours to control: push access, the runner and harden-runner, Bitbucket's audience,
    self-hosted CI.

## 4. The private documentation

`Nav F - Sections`, review row **Place**:

- **Public:** as designed (`app-design.md`).
- **Private, signed in:**
  - the bar shows "Acme Labs / immich" and a **Private** mark;
  - Copy link stays; Share is absent, since a private project has no share links (§8.1);
  - the avatar menu offers Acme Labs projects, Account settings and Sign out.
- **No line references on a private project** (decisions, 18 Nov):
  - every `file:line` citation shows its file only;
  - the line under the summary reads "each sentence names the file it comes from";
  - it is done once, around `renderVals`, so every view follows;
  - decided: they stay hidden (decisions, 18 Nov).
- **AI on private projects is in** (decisions, 18 Nov): the AI-written text, search and asking all
  stay.
- **Private, not updated:** a banner on every screen, "No update in 40 days. This is immich's main as
  of 9 Oct…", with "Check its setup →".
- **Private, deleted:** a banner on every screen, "immich was deleted by Ana Ruiz on 18 Nov…
  read-only until 18 Dec".
- **No access:** the plain 404 (§2).
- **The AI allowance** (Place: *Private, AI used up*, *Private, 50 questions today*, *Private, AI
  paused*, *Private, a question too large*).
  - **A version not explained** (used up, or paused) reads in the App design's **without-AI state**:
    - a band on every screen with the reason;
    - Home's first chapter in the template sentence, "“Self-hosted photo and video management
      solution.” immich is made of seven parts…";
    - the tag "Written from templates, because Acme Labs' AI for November was used up", or "…because
      archdoc's AI was paused that day";
    - no suggested questions.
  - **The ask, when a limit is reached:** the reason on top, with when it comes back. Search still
    works. Under the reason, "Answered before · they open free", where each opens in place, with its
    claims and their files, no lines.
  - **A question too large:** caught as it is typed, before anything is sent: "This question would read
    too much of the architecture. Ask about one part, like immich-server or the albums. Nothing was sent
    or spent." Two narrower questions are offered.
  - Members and Guests see the same words, with no amounts.
- **Branches** (decisions, 18 Nov: switching is allowed). The branch beside the name is a switcher:
  - its menu lists the branches documented, each with when and at which commit;
  - choosing one shows a band "You're reading release, as of 3 days ago · 51b0a2e. Every view shows
    this branch", with "Back to main";
  - the link carries the branch as public repositories do:
    `app.archdoc.dev/o/acme-labs/immich/tree/release`, then the view (decisions, 18 Nov); Copy link's
    message names the branch, "Link copied · release · Architecture › Apps and services";
  - each branch has its own versions; Admins choose which publish in Project settings › Branches.

## 5. The eleven refusals

In §8.5's order of checks: size, the token, the project, the branch, then the engine's `ReadRecord`
(the record's format, then strict decoding). Each has one plain sentence, what to do, and the CI log's
lines. CI sends **the record** (`.archdoc/record.json`, decisions 18 Nov), not the model alone.

| Refusal | Code | Where it shows |
|---|---|---|
| Too large | 413 | page, email, log |
| A CI archdoc doesn't take (another issuer, self-hosted) | 401 | **log only** |
| A token GitHub didn't sign | 401 | **log only** |
| A token meant for someone else (audience) | 401 | **log only** |
| An expired token | 401 | page, email, log |
| A token used twice | 401 | page, email, log |
| Another repository | 403 | page, email, log |
| A branch that doesn't publish | 409 | page, email, log |
| An archdoc too old: the record's format below the window | 422 | page, email, log |
| An archdoc too new: a format the platform doesn't read yet | 422 | page, email, log |
| A record archdoc can't read: an unknown field, a document archdoc doesn't write | 422 | page, email, log |

**Log only:** a token that proves nothing can't be tied to a project, and anyone could send one. So it
never reaches the project's page or anyone's email, and the page explains that it shows only in the
CI log.

## 6. What is a guess, to replace while building

The full list is in `../design/App Findings.md`. These matter most:

- **The workflow files.**
  - The action's home and inputs, the pinned SHA, the GitLab component path, the Bitbucket pipe names.
  - They become real at B5–B7, from the engine's Action (`../archdoc/action.yml`).
- **Limits.**
  - ~~25 MB decompressed, a record of 31 MB refused.~~ Built: 8 MB gzipped, 25 MB decompressed (Immich's
    record is 2.5 MB, 0.23 MB gzipped).
  - ~~The format window, 2 to 3.~~ Known: the engine's record format is 1, so the sample window is 1
    to 1; "too old" is format 0, "too new" format 2.
  - Tokens taken for 5 minutes.
  - ~~The field names on the trust page.~~ Known (decisions, 18 Nov), and drawn: `description`,
    `nodes[].description`, `entries[].summary`, and `unresolved[].what` — code as written — all cut at
    300 characters.
- **Known, not guessed:** every excerpt is at most 300 characters (`MaxExcerpt`, tested in the engine),
  and the trust page says so.
- **The HTTP codes and the CI log's wording.**
- **Ids.** Project ids, repository ids, commits.
- **Addresses: decided, and drawn** (decisions, 18 Nov). The app is on `app.archdoc.dev`; a public
  repository is `/{owner}/{name}`, a private project `/o/{organisation}/{project}` — `/o/` keeps an
  organisation from taking a public repository's address — and another branch `/tree/{branch}`.
- **The trust page's AI line:** that the provider doesn't train on the data. Check it against the
  provider's terms before it's published.

## 7. What is not drawn

- SSO and billing: out by §8.1.
- A subscription for the AI: later (decisions, 18 Nov).
- Rate limits, coalescing, the same commit twice, sealing: no screen needs them; the trust page names
  sealing.
- The answer page of an asked question (`app-design.md` §8). A remembered answer is drawn only in
  compact form, inside the ask (§4).
- Nav F's without-AI state beyond Home: the band and Home's first chapter are drawn; the rest follows the
  App design's rules (App Findings, round 7, §6) without being redrawn.
- Comparing two branches or two versions.
