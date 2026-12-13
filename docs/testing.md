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
| Sealing: a value round-trips; any changed byte, another key, another purpose or another organisation fails (`internal/seal`) | Tests | B1 |
| Sign-in against a fake GitHub (state, PKCE, a forged or cancelled return) and email links (spent once, by a POST only, never after fifteen minutes, the same answer for any address); sessions ending idle, in all and everywhere; linking never by email; every change only as JSON from the app's origin (`internal/accounts`) | Tests, with a clock | B2 |
| **Outsider tests:** every organisation and project endpoint, asked by someone signed in elsewhere or by no one, answers byte for byte what an organisation that does not exist answers; a Guest's other projects look like none; a removed member's next request finds nothing; a private project's runs are not read by id (`internal/accounts`, `internal/store`) | Tests | B3 |
| What is kept and how long, against a clock: sessions, sign-in links, invites, the audit log, spent token ids, a deleted project purged after 30 days with its files, a deleted organisation's files, a stale project told once to those who want it (`internal/retention`); export; account emails; email settings; tokens kept only as hashes; no token or record in a log; the per-project limit | Tests | B8, B9 |
| Known vulnerabilities and secrets in the history (`task security`; gitleaks from the Mac) | CI's Security job, both repositories | B9 |
| Every publish refusal of §8.5 against a fake OIDC issuer (`internal/oidctest`) — too large, a gzip bomb, no token, another issuer, a forged signature, another audience, expired, used twice, another repository, a repository another project has, another branch, a tag, too old, too new, an unknown field, a path for a document, not gzipped, another commit, a deleted project — and which reach the project's page and email; GitHub's, GitLab's and Bitbucket's token shapes; binding (`internal/publish`) | Tests | B4, B6, B7 |
| The private path whole: published, built and sealed — no file in the clear — read back opened by those who may, the 404 of nothing there for everyone else on every endpoint; unchanged architecture, no version; the allowance against a clock — the month used up, caught up on the 1st, the platform's day, a person's 50 questions, a question too large (`internal/private`) | Tests, with a fake AI | B4, B4b |
| A private project in Chrome: the setup's workflows, a publish by the real `ci/publish.sh` with a fake CI's token, Private in the bar, no Share, files without lines, a refusal on Versions and by email, the same commit again, the month's AI, an outsider seeing nothing (`web/test/private.browser.mjs`, 22 checks) | By hand: `cmd/fakeci`, the API taking its tokens, a worker **with no AI key**, Chrome — see the file's head | B5 |
| Two people in Chrome: an email link from Mailpit, the `__Host-` cookie, an organisation, a project, an invite accepted with another address, the audit log, signing out (`web/test/accounts.browser.mjs`, 24 checks) | By hand: the stack, `task web`, Chrome — see the file's head | B3 |
| One engine version: `go.mod` and the app package name the same engine tag | CI | 8 |

## Test data

Public repositories at pinned commits — Immich, Supabase, Mastodon — as the engine's survey uses
them (`../archdoc/docs/survey-test-subjects.md` §Method). The gallery's repositories double as seed
data (`task setup`, step 6).

## Gates

The exit criteria of `docs/platform-plan.md` §5, tracked in `PROGRESS.md`.
