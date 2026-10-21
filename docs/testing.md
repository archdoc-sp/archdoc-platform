# Testing — the platform

How the platform is tested, and what must pass before a change lands. Nothing is built yet, so this
is the intended shape from `docs/platform-plan.md`; each line becomes a command when its step is
built.

## What runs, and where

| Check | Runs | From step |
|---|---|---|
| `gofmt`, `go vet` | Locally and in CI | 4 |
| Go tests against Postgres — each test on a fresh database cloned from a template | The Dev Container's Postgres locally; a Postgres service in CI | 5 |
| Migrations up and down cleanly | Locally and in CI | 5 |
| `sqlc` generates with no diff | CI | 5 |
| The stored fingerprint equals the hash of the engine's bytes | Tests | 5 |
| The worker's lockdown: over the size limit and over the time limit each fail clearly and leave nothing; no host but GitHub is reachable | Tests against the Compose worker | 6 |
| The end-to-end path: paste a public repository's URL, see its documentation | Locally, through the browser | 7 |
| Web typecheck and build; the workspace and production images build | CI | 7, 8 |
| One engine version: `go.mod` and the app package name the same engine tag | CI | 8 |

## Test data

Public repositories at pinned commits — Immich, Supabase, Mastodon — as the engine's survey uses
them (`../archdoc/docs/survey-test-subjects.md` §Method). The gallery's repositories double as seed
data (`task setup`, step 4).

## Gates

The exit criteria of `docs/platform-plan.md` §5, tracked in `PROGRESS.md`.
