-- A public repository is asked about again once a day (decisions, 23 Oct): one GitHub no longer
-- shows — made private, or deleted — is hidden at once, and deleted with its runs and their files
-- when a check a day later still finds it gone. checked_at is the last check; unseen_since the first
-- that found it gone, cleared when GitHub shows it again or someone pastes it and GitHub agrees.

-- +goose Up
ALTER TABLE repositories ADD COLUMN checked_at timestamptz, ADD COLUMN unseen_since timestamptz;
CREATE INDEX repositories_checked ON repositories (checked_at NULLS FIRST, id) WHERE visibility = 'public';

-- +goose Down
DROP INDEX repositories_checked;
ALTER TABLE repositories DROP COLUMN unseen_since, DROP COLUMN checked_at;
