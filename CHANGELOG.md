# Changelog

What changed in the platform, for those who use it: per deployment once it runs, per merge to
`main` until then. Newest first. Decisions and their reasons are in `docs/decisions.md`; this file
says what is different, not why.

## Unreleased

Nothing deployed yet. The repository holds the plan, the direction and the workspace's records.

- **A project's setup page shows a run from its start.** The workflow it writes has a third job,
  *started*, which tells archdoc the run began — no file, no checkout — so the page shows *The run
  started · reading the code in your CI* with its moving bar and a link to the run, instead of waiting
  for the record. A run whose generate failed says it sent nothing, and the page says so; a run that
  says nothing for half an hour is shown as such. A project's Versions page shows a run under way the
  same way. Workflows written before keep working: their run shows when its publish arrives.

- **A project's setup page says what became of its first publish.** Once CI's publish arrives it no
  longer reads "Waiting for the first publish…": it says the publish arrived and what the build is
  doing — waiting for the worker, building the documentation, then explaining it with AI, the minute
  or two that takes longest — or that the build failed, or that the publish was refused, and why.

- **Citations open on GitHub, at the line, in a new tab.** Every read now records where its
  repository is, so a site's citations link to the file at the commit; on the website, versions read
  before that link through the repository's own address.
- **Any branch, tag or commit, not only the default branch.** Paste its GitHub link —
  `…/tree/develop`, `…/tree/v1.2`, `…/commit/<hash>` — and it is read at an address made the same
  way, with a history of its own. The top bar says which one you are reading and lists the others.
  Pasting a repository's link offers its branches, the default chosen.
- **A branch with nothing to read says so.** No Compose file, no manifest, no code archdoc reads —
  a branch holding only a README — gets its own screen, with the repository's other branches one
  click away.
- **A repository its owner makes private, or deletes, leaves archdoc.** Each public repository is
  asked about once a day: one GitHub no longer shows is hidden at once, and deleted — its versions
  and their sites — when a check a day later agrees. Pasted again once public, it is read anew.
