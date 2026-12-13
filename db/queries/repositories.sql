-- name: EnsurePublicRepository :one
-- The row for a public repository, created on its first request. A request comes after its host
-- has shown the repository, so one hidden as gone is shown again; the update also makes RETURNING
-- answer for a row that already existed.
INSERT INTO repositories (host, owner, name, visibility)
VALUES (@host, @owner, @name, 'public')
ON CONFLICT (host, lower(owner), lower(name)) WHERE visibility = 'public'
DO UPDATE SET host = excluded.host, unseen_since = NULL
RETURNING *;

-- name: LockRepository :exec
-- Held while a run is recorded, so two runs finishing together cannot both become the latest.
SELECT id FROM repositories WHERE id = @id FOR UPDATE;

-- name: DueForCheck :many
-- Public repositories not asked about since before, longest unasked first, at most n — leaving out
-- any with a run on its way, which is reading it now.
SELECT repo.id, repo.host, repo.owner, repo.name FROM repositories repo
WHERE repo.visibility = 'public' AND (repo.checked_at IS NULL OR repo.checked_at < @before::timestamptz)
  AND NOT EXISTS (SELECT 1 FROM runs r WHERE r.repository_id = repo.id AND r.status IN ('queued', 'running'))
ORDER BY repo.checked_at NULLS FIRST, repo.id
LIMIT @n;

-- name: MarkSeen :exec
-- Its host shows the repository: checked now, and shown if it was hidden.
UPDATE repositories SET checked_at = @at, unseen_since = NULL WHERE id = @id;

-- name: MarkUnseen :one
-- Its host does not show the repository: hidden, since the first check that found it gone.
UPDATE repositories SET checked_at = @at, unseen_since = COALESCE(unseen_since, @at)
WHERE id = @id
RETURNING unseen_since::timestamptz;

-- name: RepositoryRuns :many
-- Every run of a repository, whose files are kept under its id.
SELECT id FROM runs WHERE repository_id = @repository_id ORDER BY id;

-- name: DeleteHiddenRepository :execrows
-- A hidden repository and, through the cascade, its runs — unless it was shown again, or a run of
-- it started, since it was found gone.
DELETE FROM repositories repo
WHERE repo.id = @id AND repo.unseen_since IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM runs r WHERE r.repository_id = repo.id AND r.status IN ('queued', 'running'));

-- name: SetDefaultBranch :exec
-- The default branch's name, as a read of the default line found it.
UPDATE repositories SET default_branch = @branch WHERE id = @id;
