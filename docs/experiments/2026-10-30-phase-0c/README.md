# Phase 0c — the interpretation, asked of a model — 30 Oct 2026

`../../diagrams-proposal.md` §4.15. archdoc's facts about Immich and spring-petclinic-microservices, sent
to Claude Sonnet 5.5 and Claude Haiku 5.5 (facts only, no code), two runs each, and every answer checked
mechanically against the facts. Eight runs, $0.89 in all. The user chose the cheaper tiers over Opus:
this step runs on every update, so its cost has to be measured, not assumed.

| File | What it is |
|---|---|
| `readmodel.go` | Builds archdoc's model of a repository in memory with the public API (`archdoc.ReadModel`), writing nothing into it |
| `digest.py` | Turns the model into what is sent: an id per fact; names, paths, routes with their summaries, tables, flows, the twelve widest flows step by step; never code |
| `checks.py` | The checks of §3.2: citations resolve, concepts and areas are partitions, scenario ranges are contiguous and cover their flow, systems' entry points exist |
| `run.py` | Sends a digest, checks the answer, and repairs once with the checker's findings; a dry run sends nothing; a cap stops it before spending passes a limit |
| `analyze.py` | Checks and repairs, cost, stability between two runs, agreement with the hand-made answers of `../2026-10-30-immich-target/` |
| `results/` | Each run: the answer, the checks, the usage and cost, the model that served it, and what the first check found |
| `analysis.txt` | `analyze.py`'s output |

To run again: `go run readmodel.go <subject> > model.json` (with a `go.mod` replacing the engine module by
its path); `python3 digest.py model.json digest-<subject>.txt ids-<subject>.json`; then `run.py --dry-run`
first, always. `analyze.py` reads the hand-made answers from the target picture's folder.
