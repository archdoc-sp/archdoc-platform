-- A branch, a tag or one commit, not only the default branch (decisions, 23 Oct). Each run names its
-- line — '' the default branch, whatever it is named; 'heads/<branch>'; 'tags/<tag>'; 'commit/<hash>'
-- — and versions, what changed and what is reused are counted within a line: a branch's history
-- is its own. Every run so far read the default branch. default_branch is its name as the last
-- read of it found, so a link naming it reaches the default line.

-- +goose Up
ALTER TABLE runs ADD COLUMN ref text NOT NULL DEFAULT ''
    CHECK (ref = '' OR ref ~ '^(heads|tags)/.+' OR ref ~ '^commit/[0-9a-f]{40}$');
ALTER TABLE repositories ADD COLUMN default_branch text;

DROP INDEX runs_repository;
CREATE INDEX runs_repository ON runs (repository_id, ref, id DESC);
DROP INDEX runs_at_commit;
CREATE INDEX runs_at_commit ON runs (repository_id, ref, commit_sha, engine)
    WHERE status IN ('done', 'unchanged');

-- +goose Down
DROP INDEX runs_at_commit;
CREATE INDEX runs_at_commit ON runs (repository_id, commit_sha, engine)
    WHERE status IN ('done', 'unchanged');
DROP INDEX runs_repository;
CREATE INDEX runs_repository ON runs (repository_id, id DESC);
ALTER TABLE repositories DROP COLUMN default_branch;
ALTER TABLE runs DROP COLUMN ref;
