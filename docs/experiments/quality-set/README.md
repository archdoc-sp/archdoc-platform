# The quality set

The answer key for the quality of what AI writes (`docs/local-version.md` §16.2): for each repository, the
user's own list of its features and example stories. archdoc's output is scored against these, so each
change is measured, not hoped for.

**The files are drafts written by Claude from reading the code — the user corrects them.** Cross out
what is wrong, add what is missing, reword. A line kept only because it was in the draft makes the test
set measure Claude's reading instead of the truth. When a file is done, change its first line's
"Draft" to "Checked".

- `archdoc.md`
- `archdoc-platform.md`
- `immich.md` — the least certain: Immich is known here only from its code

## What goes in each file

**Features** (5–15): each one process, start to end — named as a user would ("Uploading a photo"), not
as the code does ("Asset Service"). Small actions on the same thing are one feature ("Albums: create,
share, delete").

- **Starts with**: a person (and where), CI, a schedule, or another process.
- **Ends with**: what is true or visible when it is done.
- **Fails when** (optional): the ways it stops early that matter.

**Scenarios** (3–5): one example of a feature, as a short story — a person and a moment, which feature,
what happens, how it ends. Chosen because they are telling; they don't cover everything.

**Not a feature** (optional): entry points that are plumbing — a health check, a dev tool, seeding.
