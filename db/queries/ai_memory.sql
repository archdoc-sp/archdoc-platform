-- name: AIMemory :one
-- What the AI answered for a repository before: plain for a public one, sealed for a private project.
SELECT memory, sealed_memory FROM ai_memory WHERE repository_id = @repository_id;

-- name: KeepAIMemory :exec
INSERT INTO ai_memory (repository_id, memory, sealed_memory, updated_at)
VALUES (@repository_id, sqlc.narg(memory), sqlc.narg(sealed_memory), now())
ON CONFLICT (repository_id) DO UPDATE
SET memory = EXCLUDED.memory, sealed_memory = EXCLUDED.sealed_memory, updated_at = now();

-- name: QueueExplain :exec
-- Explain now: the version is being written until the worker records it (PrivateExplained clears it).
UPDATE runs SET ai_queued_at = now() WHERE id = @id;

-- name: ExplainStopped :exec
-- Explain now stopped before it recorded anything: the version reads as it was.
UPDATE runs SET ai_queued_at = NULL WHERE id = @id;
