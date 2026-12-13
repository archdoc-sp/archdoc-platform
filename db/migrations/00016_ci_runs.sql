-- What CI said of a run before its record arrived (decisions, 10 Dec): archdoc sees a publish arrive,
-- never CI start — so the workflow's started job tells it, with a token of its own, that a run began,
-- and the publish job, when generate failed and kept nothing, that the run sent none. The setup page
-- shows the run from its start, its moving bar honest. One row per run of the provider — a re-run is
-- another — kept a week: only the latest is ever shown.

-- +goose Up
CREATE TABLE ci_runs (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    -- The provider's own id of the run: GitHub's run and attempt, GitLab's pipeline, Bitbucket's.
    run_key    text NOT NULL,
    -- When archdoc first heard of it.
    at         timestamptz NOT NULL,
    -- When the run said it sent no record: its generate failed.
    failed_at  timestamptz,
    branch     text NOT NULL DEFAULT '',
    commit_sha text NOT NULL DEFAULT '',
    sent_by    text NOT NULL DEFAULT '',
    -- The run's page at the provider, from the token's claims; '' where they give none to build it.
    link       text NOT NULL DEFAULT '',
    UNIQUE (project_id, run_key)
);

CREATE INDEX ci_runs_latest ON ci_runs (project_id, at DESC);

-- +goose Down
DROP TABLE ci_runs;
