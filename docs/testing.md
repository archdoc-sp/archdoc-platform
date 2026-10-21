# Testing — the platform

How the platform is tested, and what must pass before a change lands — built through step 8; the
lines of later steps are the intended shape from `docs/platform-plan.md`. `task test` runs gofmt,
vet and every test, inside the Dev Container.

## What runs, and where

| Check | Runs | From step |
|---|---|---|
| `gofmt`, `go vet` | Locally and in CI | 4 |
| Go tests against Postgres — each test on a fresh database cloned from a migrated template (`internal/testdb`, rebuilt when a migration changes) | The Dev Container's Postgres locally; a Postgres service in CI, against the engine fetched as a module | 5 |
| Migrations up, down to nothing, and up again (`db/migrations_test.go`) | Locally and in CI | 5 |
| `sqlc` generates with no diff (`task gen-check`) | Locally and CI | 5 |
| A stored model's `model_sha256` is the hash of the engine's bytes, its fingerprint the engine's; a run and its job share one transaction; an unchanged run records nothing (`internal/store`) | Tests | 5 |
| What a pasted link names (`internal/github`); a stored result reused only at its commit, by its engine (`internal/store`) | Tests | 6 |
| A clone stops at its size limit, whatever GitHub reported | `ARCHDOC_NETWORK_TESTS=1 go test ./internal/github` — reaches GitHub, so only when asked | 6 |
| The worker's lockdown: no host but GitHub is reachable | The worker itself, at every start | 4 |
| Over the size limit and over the time limit — during the clone and during the engine — each fail clearly and leave no clone, upload or process | By hand, against a worker started with lower limits (`docker compose run -e JOB_TIMEOUT=7500ms worker`); done 21 Oct, `platform-plan.md` step 6. An automated version comes with CI's Compose stack | 6 |
| The end-to-end path: paste a public repository's URL, see its documentation — and Start's refusals, a run's phases, each failed state | Headless Chromium against the web app, the API and the worker; done by hand 21 Oct (`platform-plan.md` step 7). Automated with CI's Compose stack | 7 |
| The web app typechecks and builds (`task web-check`), against the engine `go.mod` pins — one engine version | Locally and CI | 7, 8 |
| A migration that changes existing rows or adds a constraint, against the development database too (`task migrate`) — the tests' databases start empty, so they miss what existing rows break | Locally, before committing | 5 |
| The workspace and production images build — the worker's with the engine's web app | CI | 8 |
| One engine version: `go.mod` and the app package name the same engine tag | CI | 8 |

## Test data

Public repositories at pinned commits — Immich, Supabase, Mastodon — as the engine's survey uses
them (`../archdoc/docs/survey-test-subjects.md` §Method). The gallery's repositories double as seed
data (`task setup`, step 6).

## Gates

The exit criteria of `docs/platform-plan.md` §5, tracked in `PROGRESS.md`.
