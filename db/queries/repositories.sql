-- name: EnsurePublicRepository :one
-- The row for a public repository, created on its first request. The no-op update makes RETURNING
-- answer for a row that already existed.
INSERT INTO repositories (host, owner, name, visibility)
VALUES (@host, @owner, @name, 'public')
ON CONFLICT (host, lower(owner), lower(name)) WHERE visibility = 'public'
DO UPDATE SET host = excluded.host
RETURNING *;

-- name: LockRepository :exec
-- Held while a run is recorded, so two runs finishing together cannot both become the latest.
SELECT id FROM repositories WHERE id = @id FOR UPDATE;
