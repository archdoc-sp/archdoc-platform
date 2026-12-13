-- A read that found nothing archdoc reads — no Compose file, no application manifest, no code it
-- reads; a branch holding only a README — is a designed state of its own (decisions, 23 Oct), not
-- "failed": the screen names the branch and offers the repository's others.

-- +goose Up
ALTER TYPE run_failure ADD VALUE IF NOT EXISTS 'nothing';

-- +goose Down
-- An enum keeps its values; the runs that used this one fall back to the general failure.
UPDATE runs SET failure = 'failed' WHERE failure = 'nothing';
