-- Private repositories through CI (platform-plan §8.5, §8.6b): a project's branches; a private
-- version, its record sealed with its organisation's key and nothing of it in the clear; every publish,
-- taken or refused; and what the AI costs, counted for its limits.

-- +goose Up

-- The other branches a project publishes, beside its default — the branch of its first publish,
-- kept on its repository (default_branch). Pull requests never publish.
ALTER TABLE projects ADD COLUMN other_branches text[] NOT NULL DEFAULT '{}';

-- A private version keeps nothing of the repository in the clear: its record and its explanation are
-- sealed with the organisation's key, and its site is sealed file by file in the private bucket. The
-- model, the coverage and the explanation's JSONB stay empty; fingerprint and model_sha256 are hashes.
ALTER TABLE runs ADD COLUMN sealed_record bytea;
ALTER TABLE runs ADD COLUMN sealed_interpretation bytea;
-- Not explained because the AI allowance was reached: 'month' (the organisation's) or 'paused' (the
-- platform's day). Caught up when the AI is back, the newest version of each line first.
ALTER TABLE runs ADD COLUMN ai_skipped text CHECK (ai_skipped IN ('month', 'paused'));
ALTER TABLE runs DROP CONSTRAINT runs_done;
ALTER TABLE runs ADD CONSTRAINT runs_done CHECK (status <> 'done' OR (
    commit_sha IS NOT NULL AND engine IS NOT NULL AND finished_at IS NOT NULL
    AND (model IS NOT NULL OR sealed_record IS NOT NULL) AND model_sha256 IS NOT NULL AND fingerprint IS NOT NULL
    AND site_key IS NOT NULL AND same_as IS NULL));
ALTER TABLE runs ADD CONSTRAINT runs_sealed CHECK (sealed_record IS NULL OR (model IS NULL AND coverage IS NULL AND interpretation IS NULL));
CREATE INDEX runs_sealed_explained ON runs (repository_id, fingerprint) WHERE sealed_interpretation IS NOT NULL;
CREATE INDEX runs_ai_skipped ON runs (repository_id) WHERE ai_skipped IS NOT NULL;

-- Every publish a project was sent, as its Versions page lists them: taken (a run building it),
-- the same commit again, or refused, and why. A refusal that cannot be tied to a project — a token
-- that proves nothing — is only in the CI log.
CREATE TYPE publish_outcome AS ENUM ('accepted', 'same', 'refused');

CREATE TABLE publishes (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    at         timestamptz NOT NULL,
    outcome    publish_outcome NOT NULL,
    refusal    text,
    message    text NOT NULL DEFAULT '',
    branch     text NOT NULL DEFAULT '',
    commit_sha text NOT NULL DEFAULT '',
    -- Who sent it: "GitHub Actions, .github/workflows/archdoc.yml".
    sent_by    text NOT NULL DEFAULT '',
    run_id     bigint REFERENCES runs (id) ON DELETE SET NULL,
    CONSTRAINT publishes_refused CHECK ((outcome = 'refused') = (refusal IS NOT NULL))
);

CREATE INDEX publishes_project ON publishes (project_id, id DESC);

-- What the AI cost, request by request, from what each cost — never an estimate. An organisation's
-- month and the platform's day are summed from here, in UTC. A public repository's explanation counts
-- for the platform's day alone.
CREATE TABLE ai_spend (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at              timestamptz NOT NULL,
    organisation_id bigint REFERENCES organisations (id) ON DELETE CASCADE,
    project_id      bigint REFERENCES projects (id) ON DELETE SET NULL,
    user_id         bigint REFERENCES users (id) ON DELETE SET NULL,
    kind            text NOT NULL CHECK (kind IN ('explanation', 'question')),
    run_id          bigint REFERENCES runs (id) ON DELETE SET NULL,
    cost            numeric(10, 6) NOT NULL CHECK (cost >= 0),
    -- A question answered from what was asked before: counted, and free.
    from_memory     boolean NOT NULL DEFAULT false
);

CREATE INDEX ai_spend_organisation ON ai_spend (organisation_id, at);
CREATE INDEX ai_spend_at ON ai_spend (at);
CREATE INDEX ai_spend_person ON ai_spend (user_id, at) WHERE kind = 'question';

-- +goose Down
DROP TABLE ai_spend;
DROP TABLE publishes;
DROP TYPE publish_outcome;
DROP INDEX runs_ai_skipped;
DROP INDEX runs_sealed_explained;
ALTER TABLE runs DROP CONSTRAINT runs_sealed;
DELETE FROM runs WHERE sealed_record IS NOT NULL;
ALTER TABLE runs DROP CONSTRAINT runs_done;
ALTER TABLE runs ADD CONSTRAINT runs_done CHECK (status <> 'done' OR (
    commit_sha IS NOT NULL AND engine IS NOT NULL AND finished_at IS NOT NULL
    AND model IS NOT NULL AND model_sha256 IS NOT NULL AND fingerprint IS NOT NULL
    AND site_key IS NOT NULL AND same_as IS NULL));
ALTER TABLE runs DROP COLUMN ai_skipped, DROP COLUMN sealed_interpretation, DROP COLUMN sealed_record;
ALTER TABLE projects DROP COLUMN other_branches;
