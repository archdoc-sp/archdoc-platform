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
