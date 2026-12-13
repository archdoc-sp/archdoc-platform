# Local models explaining the whole system — 24 Nov 2026

The user asked whether a local model (Qwen, DeepSeek) could answer in Claude's place. The engine
gained a local adapter the same day (engine `858887a`): `ARCHDOC_MODEL_URL` and
`ARCHDOC_MODEL` send every request to an OpenAI-compatible server. This measured the hardest job,
the whole system explained (`archdoc.Interpret`: the grouping request, then the writing request), on
the same three repositories as the Haiku experiment of 18 Nov (`../2026-11-18-cheaper-writing/`).
Free: everything ran on the user's machine.

**Setup.** MacBook Pro, M4 Pro, 24 GB. Ollama 0.40.17. Two models the user installed, each given a
40,960-token context window through a named variant (`archdoc-test-gpt-oss-20b`,
`archdoc-test-qwen3-14b`): Ollama's default window on this machine is far smaller, and Immich's
grouping request needs about 25k. Both loaded 100% on the GPU — gpt-oss 12 GB, qwen 15 GB. A 30B
model (qwen3:30b-a3b, 18 GB) was too large for this machine. One run each, through `runner.go`
(Generate on a copy of the subject, then Interpret; nothing written into the subjects).

| | small script | petclinic microservices | Immich |
|---|---|---|---|
| gpt-oss:20b | 57 s | 68 s | 4 min 55 s |
| qwen3:14b | 100 s | 2 min 33 s | 6 min 51 s |
| Haiku (18 Nov, recorded) | seconds, 0.1¢ | seconds, 0.4¢ | seconds, about 1¢ |

**Immich, against Haiku's round-4 run 2:**

| | Haiku | gpt-oss:20b | qwen3:14b |
|---|---|---|---|
| Features | 15, by purpose | 51, mostly one per service ("Asset Service") | 40, many left in their raw form ("immich-server http api-keys") |
| Concepts | 20 | 2 — 37 tables placed twice | 52 — one per table, nothing merged |
| Review points | 8, specific | 7, some unsupported | 3, generic |
| Thesis | accurate | mostly right; "Redis" for Valkey, "single-tenant" | wrong: "a microservices architecture" |

**What it showed:**

1. **Both run on a 24 GB Mac**, at 1–7 minutes a run — usable, not interactive.
2. **Claims the facts do not support**, which the citation check cannot catch: gpt-oss on petclinic
   says "all traffic is routed via the API gateway" (Haiku found the vets service reached directly);
   qwen invents "Patients" and "Appointments" and says visits-service writes nothing; on the small
   script both assert "no retry logic", "the user sees a traceback".
3. **The grouping fails on a large repository.** Fine on the small script and petclinic; on Immich
   neither produces coherent features, concepts and areas.
4. **Citations leak into the prose** — `[svc:genai-service>ext:openai-api]`, "Cited facts: …".
   Cheap to strip in code.
5. **Fewer scenarios survive**: none on petclinic for either, where Haiku kept one of five steps.
6. **gpt-oss:20b is the better of the two** — faster, sharper review. qwen3:14b is weaker throughout.

**Not measured:** what each part does (the per-part explanation) — small, separate requests, the job a
local model should do best; Ask; the plan check.

**Where it leaves the choice:** a local model is free and private, and rougher — worth offering,
labelled so, with gpt-oss:20b recommended for a 24 GB machine. Claude stays the recommended choice
(`../../local-version.md` §14).

| File | What it is |
|---|---|
| `results/<subject>-<model>.json` | The interpretation as the engine returned it, its calls and tokens, and the wall-clock seconds |
| `runner.go` | The runner: Generate, then Interpret, with whatever model the environment names |
