-- name: InsertRun :one
INSERT INTO runs (repository_id, commit_sha)
VALUES (@repository_id, sqlc.narg(commit_sha))
RETURNING id;

-- name: GetRun :one
SELECT * FROM runs WHERE id = @id;

-- name: StartRun :one
UPDATE runs SET status = 'running', started_at = now()
WHERE id = @id AND status = 'queued'
RETURNING repository_id;

-- name: LatestVersion :one
-- The repository's latest version: the run whose result was recorded last.
SELECT id, fingerprint FROM runs
WHERE repository_id = @repository_id AND status = 'done'
ORDER BY finished_at DESC, id DESC
LIMIT 1;

-- name: RecordVersion :execrows
UPDATE runs SET status = 'done', finished_at = now(),
    commit_sha = @commit_sha, engine = @engine,
    model = @model, coverage = sqlc.narg(coverage), model_sha256 = @model_sha256,
    fingerprint = @fingerprint, site_key = @site_key
WHERE id = @id AND status = 'running';

-- name: RecordUnchanged :execrows
UPDATE runs SET status = 'unchanged', finished_at = now(),
    commit_sha = @commit_sha, engine = @engine,
    model_sha256 = @model_sha256, fingerprint = @fingerprint, same_as = @same_as
WHERE id = @id AND status = 'running';

-- name: FailRun :execrows
UPDATE runs SET status = 'failed', finished_at = now(), error = @error
WHERE id = @id AND status IN ('queued', 'running');

-- name: Versions :many
-- A repository's versions, newest first: its runs that recorded a model.
SELECT id, commit_sha, engine, fingerprint, finished_at FROM runs
WHERE repository_id = @repository_id AND status = 'done'
ORDER BY finished_at DESC, id DESC;
