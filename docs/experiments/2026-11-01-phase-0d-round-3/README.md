# Phase 0d, round 3 — the engine's new facts in the seeds, and seeds for areas — 1 Nov 2026

`../../diagrams-proposal.md` §4.18. Round 2 (`../2026-11-01-phase-0d-round-2/`) left two things open, and this
round does both:

- **The command line drawn as one system.** The engine (`../archdoc`, commit `b47360b`) now follows a command a
  class runs, and gives a page a flow to the routes it calls through a generated client.
- **Areas**, the weakest grouping, get seeds of their own.

It ran on Immich only: three stage-1 calls, $0.022 in all.

| File | What it is |
|---|---|
| `seeds.py` | Round 2's rules, plus four. A command joins the one component its flow reaches that handles routes or jobs. A page with no name match joins the routes its flows call, when all of two or more go to one seed. A name join says when the page's calls confirm it. Area seeds put the plumbing in one seed (shared or wiring parts with no entry point, and parts nothing uses), join parts whose entry points are in one seed, and join a part to the only seed that uses it |
| `run0d.py` | Round 2's harness. It reads the models from this folder. The stage-1 prompt says one area seed is already the plumbing. A seed line says which other seeds its pages call |
| `analyze0d.py` | Round 2's measures for systems and concepts. Areas are measured two ways: the model's, merged from the seeds, and areas projected from the model's systems with no model at all |
| `results/` | Each call, as in round 2 |
| `analysis.txt` | `analyze0d.py`'s output |

**To run again:**

1. Write the three models with phase 0c's `readmodel.go` (`../2026-10-30-phase-0c/`), built against the engine
   at `b47360b`, into this folder as `model-<subject>.json`.
2. Lay out the rest as round 1's README says: `../p0c/digest.py`. For `analyze0d.py`, also round 2's `seeds.py`
   at `../p0d2/seeds.py`.
3. Run `run0d.py --dry-run` first, then the plan in `PLAN`. The cap defaults to $0.05 for the round.
