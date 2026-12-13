-- What the Generating screen says (platform-surface.md §5.2): where a running run is, and which of
-- its designed states a failed one is — kinds, not messages, so no screen parses an error.

-- +goose Up
CREATE TYPE run_phase AS ENUM ('resolving', 'cloning', 'generating', 'storing');
CREATE TYPE run_failure AS ENUM ('not_found', 'too_big', 'timed_out', 'stopped', 'failed');

ALTER TABLE runs ADD COLUMN phase run_phase, ADD COLUMN failure run_failure;
-- Runs that failed before kinds existed are classified by their message, as well as it can be.
UPDATE runs SET failure = CASE
    WHEN error LIKE 'GitHub has no public repository%' THEN 'not_found'
    WHEN error LIKE '%over the % limit%' THEN 'too_big'
    WHEN error LIKE '%longer than its % limit' THEN 'timed_out'
    WHEN error LIKE '%stopped partway%' THEN 'stopped'
    ELSE 'failed' END::run_failure
WHERE status = 'failed';
ALTER TABLE runs ADD CONSTRAINT runs_failure CHECK ((status = 'failed') = (failure IS NOT NULL));

-- +goose Down
ALTER TABLE runs DROP CONSTRAINT runs_failure, DROP COLUMN failure, DROP COLUMN phase;
DROP TYPE run_failure;
DROP TYPE run_phase;
