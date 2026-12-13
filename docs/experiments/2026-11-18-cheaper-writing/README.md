# The writing request on Haiku — 18 Nov 2026

The user found the explanation's cost too high (about 5¢ for Immich's first read, 8¢ as estimated)
and asked what lower models could do. Most of it is the writing request on Sonnet 5.5 (about 4.6¢);
Haiku 5.5 is twenty times cheaper. This measured Haiku writing, with the engine's own pipeline
(`archdoc.Interpret`'s code, engine after `7fad81b`), facts only. Four calls, **$0.0068** in all, under
the 5¢ the user approved. A Sonnet run at low effort on Immich was planned too; the budget guard
stopped it before sending (its cautious estimate was about 6¢), and it was not run.

| File | What it is |
|---|---|
| `results/immich-write-claude-haiku-5-5-medium.json` | Haiku writing from round 3's recorded grouping (stage 1 A), so it read exactly what round 4's Sonnet run S read |
| `results/spring-petclinic-microservices-group.json`, `…-write-…` | Haiku grouping, then Haiku writing, on today's model |
| `results/small-script-group.json`, `…-write-…` | The same, on the small script |

Each result holds the raw answer, the answer after the checks of that day, its tokens and cost.
Compared against Sonnet's recorded answers: round 4's run S on Immich; round 1 (`2026-10-31-phase-0d`)
on the other two, which read older seeds and summaries, so that comparison is by eye.

| | Sonnet (recorded) | Haiku (here) |
|---|---|---|
| Immich, writing | $0.0497 — 15,001 in, 1,971 out | **$0.0029** — 15,001 in, 2,878 out |
| petclinic, grouping + writing | $0.0192 (writing) | **$0.0029** |
| small script, grouping + writing | $0.0082 (writing) | **$0.0010** |
| Immich, a whole first read with Haiku writing | ~5¢ | **~1.1¢** (the grouping, 0.8¢, was already Haiku) |

**What it showed:**

1. **The live path works.** Haiku 5.5 answered both schemas, with no server-side fallback sent, which
   it does not support.
2. **Haiku writes about as well as Sonnet on these three.**
   - Immich: the thesis reaches the same point of view ("chains of background jobs … with a large shared
     platform layer underneath"); the upload scenario follows the chain further than Sonnet's (eight
     steps, to duplicate detection); the review finds real points — the server as the single
     chokepoint, deletion split between a request and a job, files and rows that may drift, models
     downloaded from Hugging Face at run time, plugins running inside the server — and spends none on
     archdoc's own grouping, which Sonnet did in every round.
   - petclinic: an observation Sonnet missed — the gateway fronts only customers and visits, so users
     reach vets and the AI service directly — and the OpenAI data question.
   - small script: the same three points as Sonnet's, said a little more plainly.
3. **Haiku cites carelessly, and writes too much.** On Immich 25 of its citations did not resolve, which
   dropped 5 of its 14 review points, and it wrote 14 where the request asks for 3 to 8. On petclinic
   one scenario gave two steps the same start and was dropped. Sonnet needed no fix in round 4.
4. **Three repairs fix most of it, in code, free** (engine, the same day, each counted):
   - a shortened ID made whole when it matches one fact alone: `job:AssetExtractMetadata`,
     `route:POST /api/assets`, `web/workflow`, `user>app:small-script`. On Immich 17 citations come back
     and 12 of 14 points survive; the two dropped cite only invented area names, which are not facts;
   - two scenario steps that start at the same flow step merged, so petclinic's scenario survives;
   - the review cut at eight points, the first eight kept.

**Not settled by this:** one call each, so how much Haiku varies between runs is not measured; nor
whether the first eight of fourteen points are its best eight.

**Proposed, the user's to decide:** Haiku for both requests by default — about 1¢ for a large first read
and a fraction of a cent for a small one — with Sonnet kept as a setting for whoever wants it.

**Decided the same day** ("yes switch to haiku"): Haiku for both by default; Sonnet through
`InterpretOptions.WriteModel` (decisions, 18 Nov).

## Round 2 — how much Haiku varies, and the notes on each diagram

The user asked to close what was open, and approved up to 6¢. The writing request now also asks for a
note on what to notice in each diagram. Nine runs of the whole pipeline (three each on Immich,
petclinic's microservices and the small script, `results-variance/`), then four that kept the raw
answers to check two repairs: **$0.0568** in all.

| | a run costs | features the same twice | concepts | areas |
|---|---|---|---|---|
| Immich | 1.0–1.2¢ | 0.38–0.46 | 0.70–0.84 | 0.58–0.75 |
| petclinic | 0.33–0.39¢ | 4–5 features each time | 3–4 concepts | — |
| small script | 0.11–0.13¢ | one | — | — |

**What it showed:**

1. **The cost holds:** about 1¢ on Immich, every run.
2. **Concepts and areas are steady; features less so.** The same features come back — photo library,
   sharing, search and map, people and faces, memories, sign-in, notifications, administration,
   processing — cut differently: 12 to 19 of them.
3. **Notes work:** 8–9 on Immich, 5–9 on petclinic, each citing facts.
4. **Two runs in six came back with an empty thesis** (Immich run 1, petclinic run 1), and one each with
   no scenario. The cause was in the engine's port: a Go map sends a schema's fields alphabetically,
   so the thesis was asked for last, after up to twenty notes, and each review point's citations
   before its text. The Python harness had asked for the thesis first. Fixed: the schemas keep their
   written order, and an empty thesis is asked for once more. **Not yet measured** — the budget left
   (0.3¢) did not cover an Immich run.
5. **Two more slips repaired in code:** a scenario's flow given in short (`route:POST /api/assets`),
   and a diagram named by its title. In the four raw runs neither recurred; the small script's empty
   notes in round 2 could not be reproduced, so the title repair is the likely cause, not a proven one.

## Round 3 — the order fix, checked on Immich

Approved: about 3¢. Three whole runs on Immich with the schemas in their written order and the resend on
an empty thesis (`results-verify/`): **$0.0350**.

| run | cost | features | thesis | scenarios | review points kept | notes kept | fixes |
|---|---|---|---|---|---|---|---|
| 1 | 1.00¢ | 13 | 10 cites | 3 | 8 | 3 | 5 |
| 2 | 1.32¢ | 19 | 9 cites | 3 | 8 | 3 | 0 |
| 3 | 1.18¢ | 33 | 6 cites | 2 | 3 | 1 | 43 |

**What it showed:**

1. **The empty thesis is gone:** three of three, on the first request — no resend was needed.
2. **Fewer notes:** one to three a run, where round 2 had eight or nine. Asked for last, after the
   review, Haiku writes fewer; and several cite nothing that resolves.
3. **Run 3 was poor:** 33 features from the grouping, and 19 review citations that did not resolve, which
   dropped seven points. Its raw answers were not kept, so which forms of ID failed is not known.

**Open, for the user:** whether to look further — a run through `archdoc interpret`, whose run log keeps
every request and answer as sent, would show the failing citations; or to accept Haiku's variance.

## Round 4 — what the unresolved citations were, and their repair

The user approved looking further. Three runs on Haiku through `archdoc interpret` itself, on a copy of
Immich in the scratch folder (nothing written into the subject), each kept with every request and answer in
its run log: **$0.0319**. The answers are copied into `results-groups/` (the interpretations).

**What failed** (`results-raw/`, three earlier runs kept raw the same way, $0.0325): after the repairs of
rounds 1–3, nearly every citation still dropped named one of archdoc's own groups — "area:Shared
foundation", "system:Photo and video library", "concept:Photos and videos", or just "Albums" — which the
summary had given no ID to cite. A few named a diagram ("component:svc:immich-server").

**Repaired in the engine:** each concept, area and system in the summary carries an ID, and a group cited by
a name no other shares is taken for it; a diagram's name is taken for the part it draws. Replayed on the
three raw runs: every review point and note kept, where 5–6 points and 1–3 notes had been.

| run (through `archdoc interpret`) | cost | features | thesis cites | review kept | notes kept | citations dropped |
|---|---|---|---|---|---|---|
| 1 | 1.00¢ | 20 | 10 | 7 of 7 | 3 of 3 | 1 |
| 2 | 1.12¢ | 15 | 14 | 8 of 9 | 4 of 4 | 0 |
| 3 | 1.07¢ | 18 | 10 | 7 of 7 | 4 of 4 | 0 |

Two last slips showed in these: run 1's grouping copied each table seed's whole line ("asset (with
asset_audit)"), so all 16 concepts fell back to the rule; runs 2 and 3 named two flows with words after
the ID ("…, then background jobs"), so those scenarios were dropped. Both repaired the same day; replayed,
every concept is placed and two or three scenarios of three are kept — the others go back in their step
numbers, which no repair should guess at.

**Where it stands:** about 1¢ a run; citations hold; features still vary between runs (15–20 here).

