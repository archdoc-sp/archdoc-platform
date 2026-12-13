# Phase 0d, round 2 — systems from seeds that span kinds — 1 Nov 2026

`../../diagrams-proposal.md` §4.17. Round 1 (`../2026-10-31-phase-0d/`) left one weakness: systems varied, and
one run drew them by container ("Web app", "Photo API server"). This round changes three things and keeps
the rest. It ran on Immich only: four calls, $0.070 in all.

| File | What it is |
|---|---|
| `seeds.py` | Round 1's rules, plus the joins across kinds (`joined`): routes and jobs handled by the same component, unless the component is a layer; pages with the routes that name the same resource, across a proven "calls the API of" edge. A role (`admin`) keeps its routes apart |
| `run0d.py` | Round 1's harness, plus one sentence in stage 1's prompt (never name a system for where it runs or how it starts), the seed lines saying why a seed is joined, and `drawn_by`, the check that flags a system drawn by container or by kind |
| `analyze0d.py` | The seeds alone against the hand-made systems (purity, and the seeds as systems), stability between three stage-1 runs, agreement with the hand-made answers, the flags, and the cost, each beside round 1's figures |
| `results/` | Each call, as in round 1. The stage-1 files also hold `drawn_by` and, where it differed, `drawn_by_first_check` |
| `analysis.txt` | `analyze0d.py`'s output |

**The check was narrowed after the run.** As first written, it flagged any system that held half of a
kind's seeds. Run C's "Accounts and sign-in" was flagged that way for five commands among its routes and
pages, which is a grouping by purpose. The check now flags only a system made of that one kind. The flags
were recomputed from the saved answers, and the first check's flags are kept in each file.

**To run again**, lay the folder out as round 1's README says (`../p0c/digest.py`, `../model-<subject>.json`),
and for `analyze0d.py` round 1's `seeds.py` at `../p0d/seeds.py`. Run `run0d.py --dry-run` first, then the plan
in `PLAN` one call at a time. The cap defaults to $0.10 for the round.
