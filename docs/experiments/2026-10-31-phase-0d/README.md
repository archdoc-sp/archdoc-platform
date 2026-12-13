# Phase 0d — the same answers, for cents — 31 Oct 2026

`../../diagrams-proposal.md` §4.16. Phase 0c's question asked again, built the way §9 says brings the cost
down. Rules seed the groupings. Claude Haiku 5.5 names and merges the seeds. Claude Sonnet 5.5 writes the
thesis, the scenarios and the review from a summary. A variant also gives Sonnet code that archdoc picks by
rule. It ran on Immich, spring-petclinic-microservices and small-script: thirteen calls, $0.316 in all.

| File | What it is |
|---|---|
| `seeds.py` | The rules: table seeds (a table with its audit table); component seeds (each component of the largest container, when it has 20 or more); entry-point seeds (routes and pages by first path segment, jobs by handling class, commands by file). Also what each entry point reaches and which jobs queue which, from the flows |
| `run0d.py` | Stage 1, stage 2 and the code variant. No caching: each call is sent once. Mechanical mistakes are fixed in code and recorded, not sent back for repair. A dry run sends nothing; a cap ($0.50) stops before spending passes it |
| `analyze0d.py` | Cost per first read against §9's targets, stability between two stage-1 runs, agreement with the hand-made answers of `../2026-10-30-immich-target/`, each beside phase 0c's figures |
| `results/` | Each call: the input size, the usage and cost, the model's answer, the answer after the fixes, what was fixed, and for the code variant the exact files and lines sent |
| `analysis.txt` | `analyze0d.py`'s output |

**The code rule** (`pick_code`) runs in three steps:

1. It learns the call that hands work on from the sites archdoc followed: a call on a collaborator the class
   holds, at three or more sites in two or more files. In Immich that is `this.jobRepository.queue`.
2. It shows the code wherever that call appears and archdoc did not follow it: where the facts stop.
3. It then adds the hand-offs archdoc followed, and the handler of each large system's widest flow, within a
   budget of characters.

**To run again**, the folder needs phase 0c's `digest.py` and the models that 0c's `readmodel.go` writes,
laid out as in the scratchpad: `../p0c/digest.py` and `../model-<subject>.json`, relative to this folder.

1. `run0d.py --dry-run` first, always.
2. Then the plan in `run0d.py`'s `PLAN`, one call at a time: `run0d.py stage1 --subject immich --run A`, then
   `run0d.py stage2 --subject immich --run A --mode code`.
