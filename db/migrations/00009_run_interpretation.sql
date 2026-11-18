-- The AI explanation of a run's architecture (platform-plan §9.6, the Explaining phase): kept on the
-- run that made it, with what it cost; a failed one kept apart from the run's own failure, which it
-- never causes. A version's explanation is its own run's, or — for a run that changed nothing — the
-- version's.

-- +goose Up
ALTER TYPE run_phase ADD VALUE IF NOT EXISTS 'explaining';

ALTER TABLE runs ADD COLUMN interpretation jsonb;
-- Why there is none: a failed request, the cap, no key. Never set with interpretation.
ALTER TABLE runs ADD COLUMN interpretation_error text;
-- What the requests cost, in US dollars, and their tokens; zero for one reused, unpaid.
ALTER TABLE runs ADD COLUMN ai_cost numeric(10, 6);
ALTER TABLE runs ADD COLUMN ai_tokens_in integer;
ALTER TABLE runs ADD COLUMN ai_tokens_out integer;
ALTER TABLE runs ADD COLUMN ai_models text;
ALTER TABLE runs ADD CONSTRAINT runs_interpretation CHECK (interpretation IS NULL OR interpretation_error IS NULL);

-- An architecture explained once is not paid for again: found by the repository and fingerprint.
CREATE INDEX runs_explained ON runs (repository_id, fingerprint) WHERE interpretation IS NOT NULL;

-- +goose Down
DROP INDEX runs_explained;
ALTER TABLE runs DROP CONSTRAINT runs_interpretation,
    DROP COLUMN ai_models, DROP COLUMN ai_tokens_out, DROP COLUMN ai_tokens_in, DROP COLUMN ai_cost,
    DROP COLUMN interpretation_error, DROP COLUMN interpretation;
-- An enum keeps its values; a run left in this phase shows the next.
UPDATE runs SET phase = 'storing' WHERE phase = 'explaining';
