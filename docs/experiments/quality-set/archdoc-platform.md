Draft — correct it, then change this line to "Checked".

# archdoc-platform

## Features

### Signing in
- **Starts with**: a person on the sign-in page — GitHub, GitLab, Bitbucket, or a link sent to their email
- **Ends with**: a session. The first time, a new account with a personal space of its own. An email link
  proves the address: it signs into the account that has that address, or adds it to the one signed in
- **Fails when**: the email link has expired or was already used; the provider refuses; the sign-in didn't
  start in this browser

### Your account — ways in, signing out everywhere, deleting it
- **Starts with**: a person in Account settings
- **Ends with**: a way in added or removed (never the last); every session ended; or the account gone at
  once. Each change is emailed to them
- **Fails when**: deleting the account while it is the only Owner of an organisation

### Organisations and people — create, rename, invite, change roles, hand over, remove, leave, delete
- **Starts with**: anyone creating an organisation; then its Owners and Admins, in People and Settings
- **Ends with**: the people and their roles as set — Owner, Admin, Member, or a Guest of one project; invites
  emailed, and accepted after signing in any way; every change written to the audit log, which Admins and
  Owners read
- **Fails when**: an invite has expired, was revoked, or was sent again (the old link stops); a change would
  leave the organisation without an Owner

### Projects — create from a repository, choose branches, rename, delete, export
- **Starts with**: an Admin or Owner — *Create a project*, or arriving from *Share with your team* in the local
  app with the repository filled in
- **Ends with**: the project waiting for its first publish, with its setup page — the CI workflow for
  GitHub, GitLab or Bitbucket, and the project's id; the other branches that may publish; a deleted
  project read-only for 30 days, then gone; every version downloadable as one archive

### Publishing a private project's docs from CI
- **Starts with**: the team's CI on a push: one job reads the code offline and keeps the record; the next
  asks the provider for a token made for archdoc and sends the record
- **Ends with**: the first publish ties the project to that repository. The record is sealed with the
  organisation's key, and the site is built from it without the code: a new version, or none if the
  architecture didn't change. Then it is explained, as the AI allowance allows
- **Fails when**: the token is missing, expired, already used, or not made for archdoc; the repository isn't
  the project's, or another project has it; it is a tag, a pull request, or a branch not chosen; the
  record is too large, unreadable, too old, too new, or of another commit; the project was deleted. Each
  refusal is printed in the CI log; one tied to a project shows on its Versions page, and the first in a
  row is emailed to its Admins and Owners

### Documenting a public repository
- **Starts with**: a person pasting a GitHub repository's link — or a branch's, a tag's or a commit's — and
  choosing a branch; again when the page says the branch has moved on since the version shown
- **Ends with**: the repository cloned fresh and read by the engine, its site built and kept, and explained
  as the platform's day allows; readable by anyone. A commit read before is reused, not read again
- **Fails when**: the repository isn't found or is private; it is too large, or takes too long; there is
  nothing archdoc can read

### Reading the docs
- **Starts with**: a member or Guest opening a private project — or anyone, a public one
- **Ends with**: the app open on that version, on the default branch or another; for a private project,
  each file opened with the organisation's key on the way out
- **Fails when**: the person has no access — answered as if nothing were there

### Enhance with AI, within the allowance
- **Starts with**: a private version being built, or an Admin's *Explain now* on a version the AI skipped or
  failed on
- **Ends with**: the descriptions, what each part does, and the whole system explained, sealed; what was
  answered before reused for nothing; the spend counted against the organisation's month, which only
  Admins and Owners see
- **Fails when**: the organisation's month or the platform's day is used up — the version still publishes
  and reads, says it isn't explained, and is caught up later; the AI provider fails

### Catching up when the AI is back
- **Starts with**: a schedule, every hour
- **Ends with**: the versions the allowance stopped, explained — each branch's newest, the default branch
  first — while the allowance allows

### Emails — sign-in links, invites, refused publishes, projects gone quiet, account changes
- **Starts with**: a person asking for a sign-in link; an invite sent or sent again; a refused publish, the
  first in a row; the daily sweep finding a project with no new version for 40 days; a change to
  someone's account. And a person choosing, in Account settings, which of them they get
- **Ends with**: a plain-text email to the person, to the invited address, or to the project's Admins and
  Owners. The refused-publish and gone-quiet emails stop for anyone who turned that kind off or muted the
  project; sign-in links, invites and account changes are always sent

### Retention
- **Starts with**: a schedule, every day
- **Ends with**: sessions expired or unused for 14 days, used or expired sign-in links and invites, audit
  entries over 12 months, and spent token ids, gone; deleted projects removed with their files after 30
  days; files left by deleted organisations removed; and Admins and Owners told, once, of a project with
  no new version for 40 days

### Rechecking public repositories
- **Starts with**: a schedule, every hour, asking about each repository once a day
- **Ends with**: a repository its owner made private or deleted is hidden the first time GitHub doesn't show
  it, and deleted with its files when a check a day later still finds it gone. A rate limit or an outage
  decides nothing

## Scenarios

1. **Lucía's team publishes for the first time** — Publishing a private project's docs from CI. They create
   the project and copy the workflow from its setup page. The first push sends the record, which ties the
   project to their repository; the site is built and explained, and Lucía reads it.
2. **Marco invites a contractor as a Guest** — Organisations and people. The contractor gets the email,
   signs in with GitLab, and sees only that one project.
3. **A fork's CI tries to publish** — Publishing a private project's docs from CI. The token names another
   repository, so the publish is refused. The CI log says why, the refusal shows on the project's Versions
   page, and the Admins and Owners get one email.
4. **The allowance runs out mid-month** — Enhance with AI. The next version publishes and reads without its
   explanation, and says so. When the month turns, the hourly catch-up explains it.
5. **A public repository goes private** — Rechecking public repositories. Its owner makes it private; the
   next check hides it, and a day later it is deleted with its files.

## Not a feature

- the health check (`/healthz`)
- fakeci — a stand-in CI for development (`/.well-known/…`, `/mint`)
- seed — development data
