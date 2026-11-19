-- Running it for real (platform-plan §8.7, B8): the emails a person chooses — a publish refused, a
-- project stopped updating, each stoppable per project — and the one notice of a project gone stale.

-- +goose Up

-- What an Admin or Owner hears of their organisations' projects. No row is the default: both on.
-- Sign-in links, invites and changes to one's account always come.
CREATE TABLE email_settings (
    user_id bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    refused boolean NOT NULL DEFAULT true,
    stale   boolean NOT NULL DEFAULT true
);

-- "Stop for immich": a project someone hears nothing more from.
CREATE TABLE email_muted (
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id bigint NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, project_id)
);

-- A project that stopped updating is told once, at 40 days (decisions, 18 Nov): this is the version it
-- was told about, so the next notice waits for a newer version to go stale in turn.
ALTER TABLE projects ADD COLUMN stale_notified_run bigint;

-- +goose Down
ALTER TABLE projects DROP COLUMN stale_notified_run;
DROP TABLE email_muted;
DROP TABLE email_settings;
