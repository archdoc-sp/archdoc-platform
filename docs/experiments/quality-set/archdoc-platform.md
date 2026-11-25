Draft — correct it, then change this line to "Checked".

# archdoc-platform

## Features

### Signing in
- **Starts with**: a person on the sign-in page — GitHub, GitLab, Bitbucket, or a link sent by email
- **Ends with**: a session; the person in their organisation
- **Fails when**: the email link has expired or was used; the provider refuses

### Organisations and people — create, invite, change roles, hand over, leave, delete
- **Starts with**: an owner or admin in the organisation's settings
- **Ends with**: the people and their roles as set; invites emailed
- **Fails when**: an invite has expired or was revoked

### Projects — create from a repository, rename, delete
- **Starts with**: an admin
- **Ends with**: the project waiting for its first publish; a deleted one read-only for 30 days, then gone

### Publishing a private project's docs from CI
- **Starts with**: the team's CI, with its token
- **Ends with**: a sealed record kept, the site built, the version readable
- **Fails when**: the token is refused; the repository is not the project's; the record is refused

### Documenting a public repository
- **Starts with**: a person pasting a repository's link
- **Ends with**: its site built from a fresh clone
- **Fails when**: the repository can't be cloned

### Reading the docs
- **Starts with**: a member, a guest, or anyone for a public project
- **Ends with**: the app open on that version
- **Fails when**: the person has no access

### Enhance with AI, within the allowance
- **Starts with**: a build finishing, or an admin's *Explain now*
- **Ends with**: descriptions, parts and the whole system explained; the spend recorded
- **Fails when**: the allowance is used up; the AI provider fails

### Emails
- **Starts with**: an invite, a sign-in link, docs gone stale, a refused publish
- **Ends with**: an email sent, unless the person muted it

### Retention
- **Starts with**: a schedule, every night
- **Ends with**: expired sessions, links and invites gone; deleted projects removed after 30 days

### Catching up and rechecking
- **Starts with**: a schedule
- **Ends with**: older versions enhanced; repositories that moved on flagged

## Scenarios

1. **Lucía's team publishes for the first time** — Publishing from CI. They add the workflow; the first
   push sends the record; the site is built and Lucía reads it.
2. **Marco invites a contractor as a guest** — Organisations and people. The guest signs in through the
   emailed link and sees only that one project.
3. **A fork's CI tries to publish** — Publishing from CI. The publish is refused, and the owner gets an
   email saying why.
4. **The allowance runs out mid-month** — Enhance with AI. The next version is published without AI, and
   says so.

## Not a feature

- the health check
- fakeci (a stand-in CI for development)
- seed (development data)
