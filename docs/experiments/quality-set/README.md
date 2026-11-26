# The quality set

The answer key for the quality of what AI writes (`docs/local-version.md` §16.2): for each repository, the
user's own list of its features and example stories. archdoc's output is scored against these, so each
change is measured, not hoped for.

**Written by the user, 25 Nov, from Claude's drafts** — each marked "Checked" on its first line. The
judge refuses a key that is not.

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

## The runner and the judge

`tool/` is a small Go module of its own (`GOWORK=off`), so the platform's dependencies don't change. It
imports the engine from the folder beside this repository, and the Anthropic SDK for the judge.

    cd tool && GOWORK=off go build -o qualityset .
    ./qualityset run    -subject immich -repo <path> [-commit <sha>] -where online [-model claude-haiku-5-5] -out ../runs/<date>-<label> [-dry]
    ./qualityset run    -subject immich -repo <path> -where local -model gpt-oss:20b -out ../runs/<date>-<label>
    ./qualityset judge  -subject immich -run ../runs/<date>-<label> -model <judge> [-dry]
    ./qualityset report -run ../runs/<date>-<label>

- **run** clones the repository's committed state, removes archdoc's memory from `.archdoc/` (keeping
  what a person wrote: `rules.yaml`, `layout.yaml`, `views.yaml`, `plans.json`), and enhances it as Enhance
  with AI does — descriptions, what each part does, the whole system. It saves `<subject>.json`: what the
  AI wrote, the models, the cost, the time, the commit. **Where AI runs is said, never inherited**: online
  runs with an empty configuration folder, so the person's own choice of a local model can't answer in
  Claude's place; local names the model. A run answered by any other model is refused, not saved.
  `-dry` says what would be sent and what it should cost, and sends nothing. `-commit` reads the
  repository at a commit — the baseline's, so two runs compare the engine, not the code.
- **judge** sends the answer key and the run's output to a model, which answers item by item against a
  fixed rubric, held to a schema: each key feature found, partly or not; each output feature that is a
  real process, shaped by the code, plumbing, a duplicate or wrong; each story matched; each scenario's
  concreteness and accuracy; specificity of the thesis, the features and a sample of 15 parts; claims the
  key contradicts. The scores are counts of those verdicts — `<subject>.judged.json` keeps both. It
  refuses a key not marked "Checked". A paid run: asked first, every time.
- **report** prints a run's judged subjects as one table.

## Runs

| Run | What | Cost |
|---|---|---|
| `2026-11-25-baseline-haiku` | The baseline online: Haiku 5.5, judged by Sonnet 5.5 | runs 7¢, judge 11¢ |
| `2026-11-25-baseline-gpt-oss` | The baseline on this machine: gpt-oss:20b, judged by Sonnet 5.5 | runs free (Immich 72 min), judge 12¢ |
| `2026-11-25-baseline-haiku-rejudge` | The noise: the baseline's Haiku outputs for archdoc and Immich, judged again | judge 8¢ |
| `2026-11-25-evidence-haiku` | The evidence step online: Haiku 5.5, judged by Sonnet 5.5 | runs 8¢, judge 12¢ |
| `2026-11-25-evidence-gpt-oss` | The evidence step on this machine: gpt-oss:20b; Immich failed (the grouping answer cut off at 16,000 tokens, saved with its error), so two judged | runs free (Immich 66 min, failed), judge 8¢ |
| `2026-11-25-processes-haiku` | Features as processes online: Haiku 5.5, judged by Sonnet 5.5. Immich's first run was cut off (thinking filled the 16,000-token cap) and ran again with a cap of 32,000 | runs 21¢ with the cut-off one, judge 13¢ |
| `2026-11-25-processes-haiku-hubs` | Immich again, with the tables the schema hangs from left out of the chains | run 7¢, judge 5¢ |
| `2026-11-25-processes-gpt-oss` | Features as processes on this machine: gpt-oss:20b, before the fix for the schema's hubs | runs free (Immich 65 min), judge 17¢ |
| `2026-11-25-left-out-gpt-oss` | gpt-oss:20b again, with the schema's hubs left out and chains it left out joined to their nearest process; its scenarios dropped for naming the feature as the flow, fixed after | runs free (Immich 73 min), judge 17¢ |
| `2026-11-26-scenarios-gpt-oss` | gpt-oss:20b again with the scenarios' fix, every answer kept through a relay: scenarios still lost to flows named wrongly in other ways | runs free (Immich 63 min), judge 17¢ |
| `2026-11-26-depth-haiku` | Depth on Haiku 5.5, judged by Sonnet 5.5: a request per feature, scenarios on flows chosen by rule, the check; the engine with the other session's facts merged | runs 16¢ with archdoc's first, judge 15¢ |
| `2026-11-26-documents-haiku` | The documents carry the explanation, worked examples: Haiku 5.5, judged by Sonnet 5.5, the drafts read too. archdoc's first answer slipped (56 features) and was rerun, its answers kept | runs 21¢, judge 23¢ |

The scores and what the judge found are in `docs/local-version.md` §16.2 (the baseline) §16.3 (evidence) and §16.4 (features as processes).
