# Accounts and private projects in Claude Design — the prompt

Written 2026-11-18 for the user to send in the Claude Design canvas that holds `Nav F - Sections`
(`design/README.md`). It draws the screens the private path needs (`docs/platform-plan.md` §8),
which the design leaves out (`docs/app-design.md`, "Not drawn in this page").

**Before sending it:** push `develop`, so the canvas reads the current `docs/platform-plan.md` §8 and
`docs/decisions.md`.

---

```
Accounts and private projects

This canvas is the archdoc app as Nav F (Nav F - Sections.dc.html, nav-data.js). It shows one
repository's documentation, for anyone, with no account. This round adds what a team needs to
document its PRIVATE repositories: signing in, organisations, people and roles, and setting a
project up so the team's own CI sends us the documentation.

READ FIRST, FROM THE REPOSITORY cruzambrociogl/archdoc-platform, BRANCH develop
1. docs/platform-plan.md §8, all of it. It is the source for this round:
   - §8.2 how a private repository gets documented, end to end;
   - §8.3 sign-in and linking accounts;
   - §8.4 organisations, roles, invites;
   - §8.5 what the platform receives, and the exact promise about it;
   - §8.6 the CI setup on GitHub, GitLab and Bitbucket;
   - §8.7 what is kept and deleted.
2. docs/decisions.md, the three entries of 18 Nov.
3. docs/app-design.md: what Nav F settled, and §"Not drawn in this page".
4. design/App Findings.md before changing any screen it mentions.

WHAT CHANGED FROM THE OLDER DESIGN
The older App design had "Sign in with GitHub" and "Connect a repository", where archdoc read the
private code itself through a GitHub App. That is gone. Now:
- archdoc never reads private code. The team's CI runs archdoc and sends one file, the record, which
  describes the architecture.
- Sign-in is GitHub, GitLab, Bitbucket, or an email link. There are no passwords. Signing in asks
  only who you are, never for access to repositories.
- Who sees a private project is archdoc's own roles, not the repository's permissions.
Replace the old screens rather than adapting them. Nothing public links to them.

DRAW, IN THIS ORDER
1. Sign in.
   - Four ways: GitHub, GitLab, Bitbucket, and "Email me a sign-in link".
   - "Check your email": after asking for a link.
   - The link's page: one button, "Sign in as ana@acme.dev". The link alone never signs in.
   - "An account with this email already exists": a new provider whose email matches an account.
     It says to sign in the usual way, then add the provider in Account settings. It never merges.
   - The failures: a link that expired or was used, a provider that refused.
2. The signed-in bar: avatar menu (Account settings, the organisations, Sign out) and an
   organisation switcher, personal space first.
3. Account settings.
   - Profile.
   - Sign-in methods: the ones linked, "Add GitLab" and "Add Bitbucket", remove one (never the last).
   - Sign out everywhere.
   - Delete my account. It is refused while you are an organisation's last Owner, and says why.
4. The organisation's projects: Home for a team.
   - Each project with its provider, its last publish ("Updated 2 hours ago") and a stale warning
     ("No update in 40 days").
   - Create a project.
   - The empty state: a new organisation with no project.
5. Create a project, then its setup.
   - Name, provider, repository (owner/name; on Bitbucket the repository's UUID, §8.6).
   - Setup: a tab per provider. The workflow file, written for this project, with a copy button.
     What its two jobs do, in two plain sentences.
   - The promise, in §8.5's words: "your code never leaves your CI; we receive one file that
     describes your architecture, with short excerpts it cites". It links to the trust page, which
     is not drawn here.
   - "Waiting for the first publish…", live. Then the first publish arriving, which opens the docs.
6. A publish that failed, in the project and as the CI log would print it:
   - the token is from another repository;
   - the record was made by an archdoc too old, or too new;
   - it is too large;
   - the branch doesn't publish.
   One plain sentence each, and what to do.
7. People.
   - Members of the organisation with their roles: Owner, Admin, Member.
   - Guests, each on one project.
   - Invite: email, role, and the project for a Guest.
   - Pending invites: resend, revoke.
   - Change a role; remove someone.
   - The last Owner can't leave or be demoted; hand ownership over.
   - Who can see this: Admins and Owners manage, Members and Guests only read.
8. Accepting an invite.
   - The email.
   - The page: "Ana invited you to Acme Labs as a Guest on immich", signing in any way, then landing
     in the project.
   - An invite that expired or was revoked.
9. Project settings.
   - Branches that publish: the default, and others when switched on.
   - Rename.
   - Export every version.
   - Delete. Read-only for 30 days, with a banner on every screen of it, then gone.
10. The audit log: who invited, removed, changed a role, published, deleted, and when.
11. A private project's documentation: Nav F as it is, with a Private mark beside the name and the
    signed-in bar. No access shows the same page as "this doesn't exist", never "forbidden".
12. Three emails, in the style of App Notifications: an invite, a sign-in link, a failed publish.

HOLD TO
- Nav F's design system: fonts, tokens, kinds and their colours. Magenta only for citations, links
  and selection.
- One question per screen. Plain words first. Absent, not disabled.
- The role names exactly: Owner, Admin, Member, Guest. Organisation, project, publish.
- Settings and people stay out of the nine documentation entries. They live under the avatar and the
  organisation, so reading the docs looks the same, signed in or not.
- The phone width and the dark theme for sign-in, the projects list and the setup screen.

CONTENT
- The organisation is "Acme Labs". People: Ana Ruiz (Owner), Ben Ortiz (Admin), Chen Li (Member),
  Dana Park (Guest on immich).
- Projects: immich (GitHub, nav-data.js's content, private), billing-api (GitLab), mobile-app
  (Bitbucket, stale).
- Don't invent silently. List every guess under "What I had to guess".

FILES
- A new page, "Accounts.dc.html", with its own data file, "accounts-data.js". Nav F stays as it is,
  apart from the signed-in bar and the Private mark, if they fit there.
- Keep every file under 256 KB.

WHEN YOU'RE DONE
Add "Accounts and private projects" to App Findings.md, with these sections:
1. What §8 asked that didn't fit on a screen.
2. Where the organisation and the project collided: who sees what, and from where.
3. Words that didn't fit.
4. What you had to guess.
5. The files saved, with their sizes.
```
