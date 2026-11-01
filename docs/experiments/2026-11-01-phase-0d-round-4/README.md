# Phase 0d, round 4 — the facts-only read with the job chain in the facts — 1 Nov 2026

`../../diagrams-proposal.md` §4.19. The engine (`../archdoc`, commit `b1ecca4`) now puts Immich's processing
pipeline in the facts. This round asks whether the facts-only read, stage 2 without code, now reaches the
pipeline view. One stage-2 call on Immich cost $0.0455. It reused round 3's stage-1 run A, because the seeds
built from the new model are identical (`../2026-11-01-phase-0d-round-3/results/immich-stage1-A.json`).

| File | What it is |
|---|---|
| `seeds.py` | Round 3's, unchanged |
| `run0d.py` | Round 3's, with two changes made *after* the call; neither is measured yet. `fix2` turns a job's bare name into its id. `chains` adds the deepest chains of jobs to the summary, as trees with ids, each job with the entry points that set it off |
| `results/immich-stage2-A-facts.json` | The call. `refixed` holds `fix2` run again on the same answer, free, with the bare-name fix |

**What it showed:**

- **The thesis:** "Most heavy work runs as chained background jobs". That is about what the facts-only
  read said before, not the pipeline view the code runs reached.
- **The model did see the pipeline.** A review point said "thumbnails queue face detection, video
  encoding, OCR and smart search, and metadata extraction leads back to thumbnails". But it cited bare
  job names (`AssetGenerateThumbnails`), which are not ids. Its citations did not resolve, so the fixes
  dropped the point. With the bare-name fix it survives.

The chain had been a flat list of 38 lines without ids, which the model had to assemble on its own; the
trees are meant to fix that.

**To run again:**

1. Write the model with phase 0c's `readmodel.go`, built against the engine at `b1ecca4`, into this folder
   as `model-immich.json`.
2. Copy round 3's `results/immich-stage1-A.json` into `results/`.
3. Run `run0d.py stage2 --subject immich --run A --mode facts --cap 0.10`. The summary now includes the
   trees.
