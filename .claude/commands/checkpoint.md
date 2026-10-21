Review this entire conversation — from the beginning, or since the last `/checkpoint` — and
extract everything worth persisting. Route each item using the table below. **Announce every
file before writing to it.**

This repository is the source for all three (`WORKSPACE.md`). A session here may settle things that
belong to a sibling — route those to `../archdoc` or `../archdoc-website`, by their own tables.

## What to look for

Decisions made and their reasoning · plans changed · steps or exit criteria reached · changes
shipped · test rules and commands · anything confidential said in passing · anything now false in
an auto-loaded file.

## Routing

| Item | Destination |
|---|---|
| Decision — why X over Y — about the platform, the product, or more than one repository | `docs/decisions.md`, dated entry, 3–6 lines |
| Decision **reversed** | Edit the original entry to point at the reversal. Never delete it |
| Anything confidential — business, pricing, infrastructure, security, costs | Here, in the file that owns it. **Never a sibling's** — the engine is public |
| A step or exit criterion reached, or a new open question | `PROGRESS.md` |
| A change shipped | `CHANGELOG.md` — what is different, not why |
| How something is tested, or a new gate | `docs/testing.md` |
| The plan changed — a step, the stack, a need | `docs/platform-plan.md` |
| The direction or the business changed | `docs/hosted-proposal.md` |
| Where repositories live, or where a kind of record goes | `WORKSPACE.md` |
| New invariant, not derivable from the code | `CLAUDE.md`, Hard rules |
| Orientation fact — where something lives, what to load when | `CLAUDE.md`, as a pointer |
| The engine's code, pipeline or output | `../archdoc` — its `PROGRESS.md`, `docs/decisions.md` |
| What a screen of the app shows | `../archdoc/docs/platform-surface.md` |
| The website's pages, content or build | `../archdoc-website` |

## Drain `.claude/NOTES.md` — every time

Every open item gets one of four outcomes; nothing sits there indefinitely.

1. **Promote** — route it by the table above, mark the line `[→ path]`, move it to *Recently resolved*
2. **Close** — mark `[x]`, move it
3. **Drop** — mark `[-]` with the reason, move it
4. **Leave open** — only if it is still genuinely undecided

Nothing marked stays under *Open*. Then delete what was already in *Recently resolved* from a
previous cycle. A promoted note can produce two writes: what was decided, and in
`docs/decisions.md` why.

## Pruning — every time

1. What in `CLAUDE.md` is now false? Remove or correct it.
2. What in `CLAUDE.md` is now redundant — derivable from the code? Delete it.
3. What in `PROGRESS.md` is stale?

`CLAUDE.md` should not grow across a checkpoint unless something was also removed.

## Rules

- Announce before writing, in the form `-> path/to/file — [what]`; list every file first
- Do not duplicate — check whether it is already captured
- Before writing to `../archdoc`, check that nothing confidential goes with it
- Terse: decisions 3–6 lines, progress entries one line
- Skip clarifying questions, small talk and back-and-forth

## Output

A short summary of every file written and every line pruned. Then
`(nothing else worth capturing)` if that is the case.
