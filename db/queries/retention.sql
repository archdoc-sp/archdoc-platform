-- Running it for real (platform-plan §8.7): what is kept, and for how long. Each sweep takes its time
-- from the caller, so every rule is tested against a clock.

-- name: PruneSessions :execrows
-- Sessions past their end, or unused for 14 days.
DELETE FROM sessions WHERE expires_at <= @now OR last_seen_at <= @idle_since;

-- name: PruneEmailLinks :execrows
-- Sign-in links used or expired.
DELETE FROM email_links WHERE used_at IS NOT NULL OR expires_at <= @now;

-- name: PruneInvites :execrows
-- Invites accepted, revoked or expired: who accepted stays in the audit log, and a Guest's address
-- with the Guest.
DELETE FROM invites WHERE accepted_at IS NOT NULL OR revoked_at IS NOT NULL OR expires_at <= @now;

-- name: PruneAudit :execrows
-- The audit log keeps 12 months.
DELETE FROM audit WHERE at < @before;

-- name: PruneSeenTokens :execrows
-- A spent token's id, kept until the token would have expired.
DELETE FROM seen_tokens WHERE expires_at < @now;

-- name: ProjectsToPurge :many
-- Projects deleted more than 30 days ago: their read-only month is over.
SELECT id FROM projects WHERE deleted_at IS NOT NULL AND deleted_at <= @before::timestamptz ORDER BY id;

-- name: PurgeProject :exec
-- A project gone, with every version: its repository, its runs, its publishes, its Guests and invites.
DELETE FROM projects WHERE id = @id;

-- name: LiveProjects :many
-- Which of these projects still exist: the private bucket keeps nothing of one that doesn't.
SELECT id FROM projects WHERE id = ANY(@ids::bigint[]);

-- name: StaleProjects :many
-- Projects whose newest version is older than before, and not yet told about: each once, at 40 days.
WITH latest AS (
    SELECT DISTINCT ON (r.repository_id) r.repository_id, r.id, r.finished_at, r.ref
    FROM runs r WHERE r.status = 'done'
    ORDER BY r.repository_id, r.finished_at DESC, r.id DESC
)
SELECT p.id, p.name, p.slug, p.organisation_id, o.name AS organisation_name, o.slug AS organisation_slug,
    latest.id AS run_id, latest.finished_at, latest.ref, COALESCE(repo.default_branch, '')::text AS default_branch
FROM projects p
JOIN organisations o ON o.id = p.organisation_id
JOIN repositories repo ON repo.project_id = p.id
JOIN latest ON latest.repository_id = repo.id
WHERE p.deleted_at IS NULL AND latest.finished_at < @before::timestamptz
  AND (p.stale_notified_run IS NULL OR p.stale_notified_run <> latest.id)
ORDER BY p.id;

-- name: MarkStaleNotified :exec
UPDATE projects SET stale_notified_run = @run WHERE id = @id;

-- name: EmailSettings :one
-- Someone's choice of emails; both on when they never chose.
SELECT COALESCE((SELECT es.refused FROM email_settings es WHERE es.user_id = @person), true)::boolean AS refused,
    COALESCE((SELECT es.stale FROM email_settings es WHERE es.user_id = @person), true)::boolean AS stale;

-- name: SetEmailSettings :exec
INSERT INTO email_settings (user_id, refused, stale) VALUES (@user_id, @refused, @stale)
ON CONFLICT (user_id) DO UPDATE SET refused = excluded.refused, stale = excluded.stale;

-- name: MuteProject :exec
INSERT INTO email_muted (user_id, project_id) VALUES (@user_id, @project_id) ON CONFLICT DO NOTHING;

-- name: UnmuteProject :exec
DELETE FROM email_muted WHERE user_id = @user_id AND project_id = @project_id;

-- name: ManagedProjects :many
-- The projects someone manages, as an Admin or Owner: what their emails can be about.
SELECT p.id, p.public_id, p.name, p.slug, p.provider, o.name AS organisation_name, o.slug AS organisation_slug,
    EXISTS (SELECT 1 FROM email_muted em WHERE em.user_id = @user_id AND em.project_id = p.id)::boolean AS muted
FROM projects p
JOIN organisations o ON o.id = p.organisation_id
JOIN memberships m ON m.organisation_id = o.id AND m.user_id = @user_id AND m.role IN ('owner', 'admin')
WHERE p.deleted_at IS NULL
ORDER BY o.name, p.name;

-- name: TellAboutProject :many
-- Who hears of a project — a refusal or a stale project: its organisation's Admins and Owners who left
-- that email on, and didn't stop it for this project.
SELECT u.id, u.name, u.email FROM memberships m JOIN users u ON u.id = m.user_id
WHERE m.organisation_id = @organisation_id AND m.role IN ('owner', 'admin') AND u.email <> ''
  AND NOT EXISTS (SELECT 1 FROM email_muted em WHERE em.user_id = u.id AND em.project_id = @project_id)
  AND COALESCE((SELECT CASE WHEN @kind::text = 'refused' THEN es.refused ELSE es.stale END
                FROM email_settings es WHERE es.user_id = u.id), true)
ORDER BY u.id;

-- name: ExportVersions :many
-- A project's versions, oldest first, each with its sealed record and its site: what an export holds.
SELECT id, ref, commit_sha, site_key, sealed_record, finished_at FROM runs
WHERE repository_id = @repository_id AND status = 'done'
ORDER BY finished_at, id;
