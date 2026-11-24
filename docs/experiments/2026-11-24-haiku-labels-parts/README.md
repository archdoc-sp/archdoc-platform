# Haiku for descriptions and what each part does — 24 Nov 2026

The platform is to write all three — descriptions, what each part does, the whole system
(`../../local-version.md` §15.4). The whole system moved to Haiku on 18 Nov
(`../2026-11-18-cheaper-writing/`); the other two still asked Sonnet (`semantic.Model`,
`semantic.ExplainModel`). This measured Haiku for both, against Sonnet as the reference, on the same three
repositories, through the engine's own pipeline (`runner.go`: `Generate` with Label and Explain, engine
`2c79b62`), each copy fresh, nothing remembered. Approved by the user at an estimate of 11.3¢;
**spent 13.1¢** — Sonnet on petclinic came to 7.7¢ against 6.4¢ estimated, Haiku on Immich to 4.2¢
against 3.6¢, both from answers sent back for correction.

**Found preparing it, and fixed first** (engine `2c79b62`): Haiku's long-prompt price, per prompt past
100,000 tokens, was applied to whole runs whose many small requests added up past it — Immich's parts were
estimated, and would have been recorded, at 17¢ instead of about 4¢.

| | Haiku | Sonnet |
|---|---|---|
| small script — descriptions, 1 part | **0.05¢** | 0.75¢ |
| petclinic — 14–15 descriptions, 12 parts | **0.42¢** | 7.67¢ |
| Immich — 14 descriptions, 155 parts (165 requests) | **4.21¢** in 6 minutes | not run: about 70¢ |

**What it showed:**

1. **Descriptions and labels read alike.** Petclinic's fourteen are near-interchangeable; Haiku is now and
   then the more exact — "routes incoming user requests to the customers and visits services" where
   Sonnet says "the backend services" (the gateway fronts only those two, as the review found on 18 Nov).
2. **What each part does reads alike, and Haiku guesses less.** Sonnet adds readings the facts don't show
   ("which suggests the clients work with…"); Haiku keeps to what it was given. On Immich every one of the
   155 parts was answered — the video-stream's HLS endpoints, the timeline's building blocks, OAuth's
   flows — in the same shape.
3. **One gap:** Haiku left the *user* undescribed in both small repositories, where Sonnet wrote a line.
   A small thing a prompt line or a code repair can close, as on 18 Nov.
4. **The platform's figure:** a large repository's first read, all three on Haiku, about **5¢** (4.2¢
   here and about 1¢ for the whole system); a later version pays only for parts whose facts changed. On
   Sonnet the same first read is about 80¢ — more than a quarter of an organisation's month (§8.6b).

**Proposed, the user's to decide:** Haiku for descriptions and what each part does, in both places, as the
default; Sonnet stays a choice. Then the platform writes all three, and §8.6b's figures take these.

| File | What it is |
|---|---|
| `results/<model>-<repository>.json` | The enhancement recorded (cost, counts), the descriptions, the edge labels and every part's sentences |
| `runner.go` | The runner: Generate with Label and Explain on one model; `-dry` estimates only |
