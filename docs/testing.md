# Testing — the platform

How the platform is tested, and what must pass before a change lands — built through step 5; the
lines of later steps are the intended shape from `docs/platform-plan.md`. `task test` runs gofmt,
vet and every test, inside the Dev Container.

## What runs, and where

| Check | Runs | From step |
|---|---|---|
| `gofmt`, `go vet` | Locally and in CI | 4 |
| Go tests against Postgres — each test on a fresh database cloned from a migrated template (`internal/testdb`, rebuilt when a migration changes) | The Dev Container's Postgres locally; a Postgres service in CI | 5 |
| Migrations up, down to nothing, and up again (`db/migrations_test.go`) | Locally and in CI | 5 |
| `sqlc` generates with no diff (`task gen-check`) | CI, from step 8 | 5 |
| A stored model's `model_sha256` is the hash of the engine's bytes, its fingerprint the engine's; a run and its job share one transaction; an unchanged run records nothing (`internal/store`) | Tests | 5 |
| The worker's lockdown: over the size limit and over the time limit each fail clearly and leave nothing; no host but GitHub is reachable | Tests against the Compose worker | 6 |
| The end-to-end path: paste a public repository's URL, see its documentation | Locally, through the browser | 7 |
| Web typecheck and build; the workspace and production images build | CI | 7, 8 |
| One engine version: `go.mod` and the app package name the same engine tag | CI | 8 |

## Test data

Public repositories at pinned commits — Immich, Supabase, Mastodon — as the engine's survey uses
them (`../archdoc/docs/survey-test-subjects.md` §Method). The gallery's repositories double as seed
data (`task setup`, step 6).

## Gates

The exit criteria of `docs/platform-plan.md` §5, tracked in `PROGRESS.md`.
