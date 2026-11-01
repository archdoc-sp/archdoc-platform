# Phase 0d, round 4 — the facts-only read with the job chain in the facts — 1 Nov 2026

`../../diagrams-proposal.md` §4.19. The engine (`../archdoc`, commit `b1ecca4`) now puts Immich's processing
pipeline in the facts. This round asks whether the facts-only read, stage 2 without code, now reaches the
pipeline view. It took two stage-2 calls on Immich, $0.0913 in all. Both reused round 3's stage-1 run A, because
the seeds built from the new model are identical (`../2026-11-01-phase-0d-round-3/results/immich-stage1-A.json`).
The second call, run T, came after the summary changed.

| File | What it is |
|---|---|
| `seeds.py` | Round 3's, unchanged |
| `run0d.py` | Round 3's, with two changes made after the first call and used by the second. `fix2` turns a job's bare name into its id. `chains` adds the deepest chains of jobs to the summary, as trees with ids, each job with the entry points that set it off |
| `results/immich-stage2-A-facts.json` | The first call, with the chain as a flat list. `refixed` holds `fix2` run again on the same answer, free, with the bare-name fix |
| `results/immich-stage2-T-facts.json` | The second call, with the trees in the summary |

**What it showed:**

- **The thesis:** "Most heavy work runs as chained background jobs". That is about what the facts-only
  read said before, not the pipeline view the code runs reached.
- **The model did see the pipeline.** A review point said "thumbnails queue face detection, video
  encoding, OCR and smart search, and metadata extraction leads back to thumbnails". But it cited bare
  job names (`AssetGenerateThumbnails`), which are not ids. Its citations did not resolve, so the fixes
  dropped the point. With the bare-name fix it survives.

The chain had been a flat list of 38 lines without ids, which the model had to assemble on its own; the
trees are meant to fix that.

**With the trees (run T):**

- **The thesis reached the shape:** "Most behaviour is a thin controller-to-service-to-repository path that
  writes tables and then queues background jobs. Upload, thumbnails, faces, OCR, search and notifications are
  chains of those queued jobs."
- **The pipeline is a review point, cited to the jobs**, and needed no fix: "a long chain of jobs, from library
  sync through sidecar, metadata, thumbnails, faces and recognition. A failure partway leaves an asset half
  processed."

One call each, so variation between runs is not measured.

**To run again:**

1. Write the model with phase 0c's `readmodel.go`, built against the engine at `b1ecca4`, into this folder
   as `model-immich.json`.
2. Copy round 3's `results/immich-stage1-A.json` into `results/`.
3. Copy it again as `results/immich-stage1-T.json`, then run
   `run0d.py stage2 --subject immich --run T --mode facts --cap 0.12`. The summary includes the trees.
