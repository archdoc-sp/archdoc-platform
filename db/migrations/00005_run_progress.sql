-- What a running run's engine says it is doing, and what it has found so far (platform-surface.md
-- §5.2, 6.17): the Generating screen's lines while the code is read. Only the latest is kept.

-- +goose Up
ALTER TABLE runs ADD COLUMN progress jsonb;

-- +goose Down
ALTER TABLE runs DROP COLUMN progress;
