-- Explain now (docs/local-version.md §15.5, §15.8): an Admin or Owner asks for a version the AI skipped
-- or failed on. Until the worker has done it, the button says it is being written.

-- +goose Up
ALTER TABLE runs ADD COLUMN ai_queued_at timestamptz;

-- +goose Down
ALTER TABLE runs DROP COLUMN ai_queued_at;
