# archdoc — the workspace

archdoc is three repositories that work as one. This file is the map: where each lives, which is
the source of what, and where every kind of record goes. It lives here because **the platform
repository is the source**: product direction, the plan across all three, cross-repository
decisions, and everything confidential.

---

## 1. Three repositories, one folder

```
archdoc-workspace/          any name; it holds these three and nothing else
  archdoc/                  the engine — CLI, public library API, the shared app      public
  archdoc-platform/         API, worker, hosted app, dev environment — the source     private
  archdoc-website/          the static site at the root domain                        private
```

**On every machine, the three are siblings.** Each repository finds the others at `../` — the Go
workspace, the website's local engine, the Dev Container's mount and the documents' cross-references
all assume it. From a fresh clone of this repository:

```
scripts/workspace.sh        clones whichever siblings are missing, beside this repository,
                            from the same host and owner as this repository's own remote
```

| Repository | Visibility | Licence |
|---|---|---|
| `archdoc` | Public | FSL — becomes Apache 2.0 two years after each version |
| `archdoc-platform` | Private | Closed |
| `archdoc-website` | Private | Closed |

**Private depends on public, never the reverse.** Nothing public names, imports or needs anything
private.

---

## 2. Confidential goes here — always

Anything that must not be public is written in this repository and nowhere else:

- business — pricing, customers, revenue, competitors, risks, the direction (`docs/hosted-proposal.md`);
- the platform's infrastructure — hosting, costs, security setup, secrets handling, incidents;
- the plan for the platform (`docs/platform-plan.md`), and decisions about any of the above.

The engine is public: its documents may say *that* the platform exists and point here
("`platform-plan.md`, in `archdoc-platform`"), never *what* is in it. The website repository is
private, but holds only the website's own work.

---

## 3. The same records in every repository

Each repository keeps the same set of files, so any session in any of them knows where to look and
where to write:

| File | Holds | Written when |
|---|---|---|
| `CLAUDE.md` | Orientation: what this repository is, its role among the three, hard rules, where things go. Auto-loaded — kept short | A rule or a location changes |
| `PROGRESS.md` | Where it stands and what is next — the plan's steps, gates, open questions | Work is done or planned |
| `CHANGELOG.md` | What changed, per version or per merge to `main` — for readers of the result | A change ships |
| `docs/decisions.md` | Dated decisions: what was chosen over what, and why. Reversed entries point at their reversal; none is deleted | A real choice is made |
| `docs/testing.md` | How it is tested: commands, what must pass, test data, the gates | The tests or their rules change |
| `.claude/NOTES.md` | The inbox — anything unplanned, one line, no filing effort | Any time |
| `.claude/commands/checkpoint.md` | `/checkpoint`: sweeps a session into the files above and drains the inbox | End of a session |

Beyond these, `docs/` holds what each repository needs of its own — the engine's product
definition and surface brief, this repository's plan and direction.

---

## 4. Where a record goes

| A record about… | Goes to |
|---|---|
| Anything confidential (§2) | `archdoc-platform` — always, whatever repository the session is in |
| The product's direction; the plan across repositories; a decision touching more than one | `archdoc-platform/docs/` |
| The engine's own code, pipeline, output, CLI | `archdoc/docs/` and its `PROGRESS.md` |
| The app's screens — the surface every place shares | `archdoc/docs/platform-surface.md`, `surface-spec.md` — public, and what Claude Design reads |
| The website's content, pages, build | `archdoc-website` |
| Something unplanned, not yet placed | the `.claude/NOTES.md` of the repository the session is in |

A session may write to a sibling: all three are on disk, side by side. When a session in the engine
settles something confidential, it writes it here — not in the engine and then moved, since a
public commit cannot be taken back.

---

## 5. Working across them

- **Branches:** `develop` in every repository; `main` advances only by pull request; never
  force-push.
- **Engine versions:** the platform and the website each pin one engine tag; the website never runs
  ahead of the platform (`docs/platform-plan.md` §2).
- **Starting a session:** read the `CLAUDE.md` of the repository you are in; for anything
  product-level, this file and `PROGRESS.md` here.
