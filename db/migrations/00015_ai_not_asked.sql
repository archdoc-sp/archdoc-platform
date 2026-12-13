-- Enhance with AI is asked for, not automatic (decisions, 28 Nov): a version is read free, and its AI
-- written only when a reader presses the button. Until then it reads as not asked — a third reason a
-- version has no AI, beside the month used up and the day paused. The catch-up after a reset leaves
-- it alone.

-- +goose Up
ALTER TABLE runs DROP CONSTRAINT runs_ai_skipped_check;
ALTER TABLE runs ADD CONSTRAINT runs_ai_skipped_check CHECK (ai_skipped IN ('month', 'paused', 'not_asked'));

-- +goose Down
UPDATE runs SET ai_skipped = NULL WHERE ai_skipped = 'not_asked';
ALTER TABLE runs DROP CONSTRAINT runs_ai_skipped_check;
ALTER TABLE runs ADD CONSTRAINT runs_ai_skipped_check CHECK (ai_skipped IN ('month', 'paused'));
