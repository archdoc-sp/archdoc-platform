-- The data foundation (platform-plan step 5): repositories, and the runs that document them.
-- Accounts, organisations and billing wait for piece D.

-- +goose Up

-- Public and private from the first table: a public repository's result at a commit is a cache
-- shared by everyone who pastes it; a private one will belong to an organisation. Runs are reached
-- through the repository, so organisations later add a column and a filter, not a re-keying.
CREATE TYPE visibility AS ENUM ('public', 'private');

CREATE TABLE repositories (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    host       text NOT NULL DEFAULT 'github.com',
    owner      text NOT NULL,
    name       text NOT NULL,
    url        text GENERATED ALWAYS AS ('https://' || host || '/' || owner || '/' || name) STORED,
    visibility visibility NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- One row per public repository, whatever the case it was pasted in: GitHub's names ignore case.
-- Private repositories will be unique per organisation, with an index of their own.
CREATE UNIQUE INDEX repositories_public ON repositories (host, lower(owner), lower(name))
    WHERE visibility = 'public';

-- queued → running → done, unchanged or failed.
--   done:      a new version — the model, its hashes, its site.
--   unchanged: the result is an existing version — the latest, when the architecture did not
--              change; the one stored at the same commit, when that was reused. Nothing is recorded
--              but which version it is (same_as) and its hashes — the engine's rule, carried over.
CREATE TYPE run_status AS ENUM ('queued', 'running', 'done', 'unchanged', 'failed');

CREATE TABLE runs (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    repository_id bigint NOT NULL REFERENCES repositories (id) ON DELETE CASCADE,
    status        run_status NOT NULL DEFAULT 'queued',

    -- Known once the worker resolves the default branch, unless the request named a commit.
    commit_sha    text,
    -- The engine's build that produced the result: a stored result is reusable at a commit only for
    -- the engine that made it.
    engine        text,

    queued_at     timestamptz NOT NULL DEFAULT now(),
    started_at    timestamptz,
    finished_at   timestamptz,
    error         text,

    -- The JSONB is the truth for queries, but it does not keep bytes: Postgres reorders keys and
    -- drops whitespace. model_sha256 is the hash of the bytes the engine wrote, which the raw
    -- model.json in object storage still has; fingerprint is the engine's, and decides versions.
    model         jsonb,
    coverage      jsonb,
    model_sha256  bytea CHECK (length(model_sha256) = 32),
    fingerprint   text,
    site_key      text,
    same_as       bigint REFERENCES runs (id),

    CONSTRAINT runs_queued CHECK (status <> 'queued' OR (started_at IS NULL AND finished_at IS NULL)),
    CONSTRAINT runs_running CHECK (status <> 'running' OR (started_at IS NOT NULL AND finished_at IS NULL)),
    CONSTRAINT runs_done CHECK (status <> 'done' OR (
        commit_sha IS NOT NULL AND engine IS NOT NULL AND finished_at IS NOT NULL
        AND model IS NOT NULL AND model_sha256 IS NOT NULL AND fingerprint IS NOT NULL
        AND site_key IS NOT NULL AND same_as IS NULL)),
    CONSTRAINT runs_unchanged CHECK (status <> 'unchanged' OR (
        commit_sha IS NOT NULL AND engine IS NOT NULL AND finished_at IS NOT NULL
        AND model IS NULL AND model_sha256 IS NOT NULL AND fingerprint IS NOT NULL
        AND site_key IS NULL AND same_as IS NOT NULL)),
    CONSTRAINT runs_failed CHECK (status <> 'failed' OR (error IS NOT NULL AND finished_at IS NOT NULL))
);

CREATE INDEX runs_repository ON runs (repository_id, id DESC);

-- +goose Down
DROP TABLE runs;
DROP TYPE run_status;
DROP TABLE repositories;
DROP TYPE visibility;
