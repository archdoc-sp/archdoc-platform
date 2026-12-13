-- A result already stored at a commit is looked up before cloning (platform-plan step 6, point 4).

-- +goose Up
CREATE INDEX runs_at_commit ON runs (repository_id, commit_sha, engine)
    WHERE status IN ('done', 'unchanged');

-- +goose Down
DROP INDEX runs_at_commit;
