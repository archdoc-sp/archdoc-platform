-- Accounts (platform-plan §8.3–§8.4). Every time is passed in, never now(): the rules on
-- expiry are tested against a clock.

-- name: CreateUser :one
INSERT INTO users (name, email, avatar_url, created_at) VALUES (@name, @email, sqlc.narg(avatar_url), @now)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = @id;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = @id;

-- name: CreateIdentity :one
INSERT INTO identities (user_id, provider, subject, login, email, email_verified, created_at)
VALUES (@user_id, @provider, @subject, @login, @email, @email_verified, @now)
RETURNING *;

-- name: IdentityBySubject :one
-- A way in by the provider's own id for the account — or, for an email link, the address.
SELECT * FROM identities WHERE provider = @provider AND subject = @subject;

-- name: RefreshIdentity :exec
-- What the provider says now of a login and an email, at each sign-in.
UPDATE identities SET login = @login, email = @email, email_verified = @email_verified WHERE id = @id;

-- name: UserByVerifiedEmail :one
-- The account an address belongs to: one of its ways in proves the address. The oldest, should two.
SELECT user_id FROM identities
WHERE lower(email) = lower(@email) AND email_verified
ORDER BY created_at, id
LIMIT 1;

-- name: UserIdentities :many
SELECT * FROM identities WHERE user_id = @user_id ORDER BY created_at, id;

-- name: DeleteIdentity :execrows
-- A way in removed — never the last: an account always has one.
DELETE FROM identities i
WHERE i.id = @id AND i.user_id = @user_id
  AND (SELECT count(*) FROM identities o WHERE o.user_id = @user_id) > 1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, created_at, last_seen_at, expires_at)
VALUES (@token_hash, @user_id, @now, @now, @expires_at);

-- name: SessionUser :one
-- Who a session is, while it lasts: not past its end, and used since idle_since.
SELECT s.user_id, s.last_seen_at, u.name, u.email, u.avatar_url
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = @token_hash AND s.expires_at > @now AND s.last_seen_at > @idle_since;

-- name: TouchSession :exec
UPDATE sessions SET last_seen_at = @now WHERE token_hash = @token_hash;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = @token_hash;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = @user_id;

-- name: CountUserSessions :one
SELECT count(*) FROM sessions WHERE user_id = @user_id AND expires_at > @now AND last_seen_at > @idle_since;

-- name: CreateEmailLink :exec
INSERT INTO email_links (token_hash, email, created_at, expires_at) VALUES (@token_hash, @email, @now, @expires_at);

-- name: RecentEmailLinks :one
-- How many links an address was sent since a time: the limit per address.
SELECT count(*) FROM email_links WHERE lower(email) = lower(@email) AND created_at > @since;

-- name: PeekEmailLink :one
-- The address a link signs in as, while it still can — for its page, which spends nothing.
SELECT email FROM email_links WHERE token_hash = @token_hash AND used_at IS NULL AND expires_at > @now;

-- name: UseEmailLink :one
-- A link spent: once, and only before its end.
UPDATE email_links SET used_at = @now::timestamptz
WHERE token_hash = @token_hash AND used_at IS NULL AND expires_at > @now
RETURNING email;

-- name: CreateOrganisation :one
INSERT INTO organisations (name, slug, personal, created_at) VALUES (@name, @slug, @personal, @now)
RETURNING *;

-- name: AddOrganisationAddress :exec
INSERT INTO organisation_addresses (slug, organisation_id) VALUES (@slug, @organisation_id);

-- name: AddressTaken :one
SELECT EXISTS (SELECT 1 FROM organisation_addresses WHERE slug = @slug);

-- name: OrganisationAt :one
-- An organisation by any address it has had.
SELECT o.* FROM organisation_addresses a JOIN organisations o ON o.id = a.organisation_id WHERE a.slug = @slug;

-- name: RenameOrganisation :exec
UPDATE organisations SET name = @name, slug = @slug WHERE id = @id;

-- name: DeleteOrganisation :exec
DELETE FROM organisations WHERE id = @id;

-- name: OrganisationCounts :one
-- "Four people, three projects, 51 versions."
SELECT
    ((SELECT count(*) FROM memberships m WHERE m.organisation_id = @id)
      + (SELECT count(DISTINCT g.user_id) FROM guests g JOIN projects p ON p.id = g.project_id
         WHERE p.organisation_id = @id
           AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.organisation_id = @id AND m.user_id = g.user_id)))::bigint AS people,
    (SELECT count(*) FROM projects p WHERE p.organisation_id = @id AND p.deleted_at IS NULL) AS projects,
    (SELECT count(*) FROM runs r JOIN repositories repo ON repo.id = r.repository_id
     JOIN projects p ON p.id = repo.project_id WHERE p.organisation_id = @id AND r.status = 'done') AS versions;

-- name: AddMember :exec
INSERT INTO memberships (organisation_id, user_id, role, created_at) VALUES (@organisation_id, @user_id, @role, @now)
ON CONFLICT (organisation_id, user_id) DO NOTHING;

-- name: MemberRole :one
SELECT role FROM memberships WHERE organisation_id = @organisation_id AND user_id = @user_id;

-- name: SetRole :execrows
UPDATE memberships SET role = @role WHERE organisation_id = @organisation_id AND user_id = @user_id;

-- name: RemoveMember :execrows
DELETE FROM memberships WHERE organisation_id = @organisation_id AND user_id = @user_id;

-- name: CountOwners :one
SELECT count(*) FROM memberships WHERE organisation_id = @organisation_id AND role = 'owner';

-- name: LockOrganisation :exec
-- Held while a role changes, so two Owners each handing over or leaving cannot leave none.
SELECT id FROM organisations WHERE id = @id FOR UPDATE;

-- name: ProjectCounts :many
-- How many live projects each organisation someone belongs to shows them: all of its own to a
-- member, the ones they were invited to as a Guest.
SELECT m.organisation_id, count(p.id)::bigint AS projects
FROM memberships m
LEFT JOIN projects p ON p.organisation_id = m.organisation_id AND p.deleted_at IS NULL
WHERE m.user_id = @user_id
GROUP BY m.organisation_id
UNION ALL
SELECT p.organisation_id, count(*)::bigint AS projects
FROM guests g JOIN projects p ON p.id = g.project_id AND p.deleted_at IS NULL
WHERE g.user_id = @user_id
  AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.organisation_id = p.organisation_id AND m.user_id = @user_id)
GROUP BY p.organisation_id;

-- name: UserOrganisations :many
-- Where someone belongs: their memberships, the personal space first, then by name; and, as a Guest,
-- the organisations of the projects they read.
SELECT o.id, o.name, o.slug, o.personal, m.role::text AS role
FROM memberships m JOIN organisations o ON o.id = m.organisation_id
WHERE m.user_id = @user_id
UNION ALL
SELECT DISTINCT o.id, o.name, o.slug, o.personal, 'guest' AS role
FROM guests g JOIN projects p ON p.id = g.project_id JOIN organisations o ON o.id = p.organisation_id
WHERE g.user_id = @user_id
  AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.organisation_id = o.id AND m.user_id = @user_id)
ORDER BY personal DESC, name, id;

-- name: SoleOwnerOf :many
-- The organisations, other than personal spaces, someone is the only Owner of: an account cannot be
-- deleted while there is one.
SELECT o.id, o.name, o.slug FROM organisations o
JOIN memberships m ON m.organisation_id = o.id AND m.user_id = @user_id AND m.role = 'owner'
WHERE NOT o.personal
  AND NOT EXISTS (SELECT 1 FROM memberships x WHERE x.organisation_id = o.id AND x.role = 'owner' AND x.user_id <> @user_id)
ORDER BY o.name;

-- name: PersonalOrganisations :many
SELECT o.id FROM organisations o JOIN memberships m ON m.organisation_id = o.id
WHERE m.user_id = @user_id AND o.personal;

-- name: OrganisationMembers :many
-- Its members, Owners first, then by name — with the way each first signed in.
SELECT u.id, u.name, u.email, u.avatar_url, m.role, m.created_at,
    COALESCE((SELECT i.provider::text FROM identities i WHERE i.user_id = u.id ORDER BY i.created_at, i.id LIMIT 1), '')::text AS first_way
FROM memberships m JOIN users u ON u.id = m.user_id
WHERE m.organisation_id = @organisation_id
ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, u.name, u.id;

-- name: OrganisationGuests :many
SELECT u.id, u.name, u.email, u.avatar_url, g.invited_as, g.created_at, p.name AS project_name, p.slug AS project_slug,
    COALESCE((SELECT i.provider::text FROM identities i WHERE i.user_id = u.id ORDER BY i.created_at, i.id LIMIT 1), '')::text AS first_way
FROM guests g JOIN projects p ON p.id = g.project_id JOIN users u ON u.id = g.user_id
WHERE p.organisation_id = @organisation_id
ORDER BY u.name, u.id, p.name;

-- name: CreateProject :one
INSERT INTO projects (public_id, organisation_id, name, slug, provider, repo_owner, repo_name, created_by, created_at)
VALUES (@public_id, @organisation_id, @name, @slug, @provider, @repo_owner, @repo_name, @created_by, @now)
RETURNING *;

-- name: ProjectSlugTaken :one
SELECT EXISTS (SELECT 1 FROM projects WHERE organisation_id = @organisation_id AND slug = @slug);

-- name: ProjectAt :one
SELECT * FROM projects WHERE organisation_id = @organisation_id AND slug = @slug;

-- name: OrganisationProjects :many
-- Its projects, by name, each with its latest version: when, at which commit, on which line.
SELECT p.*, v.finished_at AS updated_at, v.commit_sha AS last_commit, COALESCE(v.ref, '')::text AS last_ref,
    (SELECT count(*) FROM runs r JOIN repositories repo ON repo.id = r.repository_id
     WHERE repo.project_id = p.id AND r.status = 'done') AS versions
FROM projects p
LEFT JOIN LATERAL (
    SELECT r.finished_at, r.commit_sha, r.ref FROM runs r JOIN repositories repo ON repo.id = r.repository_id
    WHERE repo.project_id = p.id AND r.status = 'done'
    ORDER BY r.finished_at DESC, r.id DESC LIMIT 1
) v ON true
WHERE p.organisation_id = @organisation_id
ORDER BY p.name, p.id;

-- name: IsGuest :one
SELECT EXISTS (SELECT 1 FROM guests WHERE project_id = @project_id AND user_id = @user_id);

-- name: GuestProjectIDs :many
SELECT g.project_id FROM guests g JOIN projects p ON p.id = g.project_id
WHERE g.user_id = @user_id AND p.organisation_id = @organisation_id;

-- name: RenameProject :exec
UPDATE projects SET name = @name, slug = @slug WHERE id = @id;

-- name: DeleteProject :execrows
UPDATE projects SET deleted_at = @now::timestamptz, deleted_by = @deleted_by WHERE id = @id AND deleted_at IS NULL;

-- name: AddGuest :exec
INSERT INTO guests (project_id, user_id, invited_as, created_at) VALUES (@project_id, @user_id, @invited_as, @now)
ON CONFLICT (project_id, user_id) DO NOTHING;

-- name: RemoveGuest :execrows
DELETE FROM guests g USING projects p
WHERE g.project_id = p.id AND p.organisation_id = @organisation_id AND g.user_id = @user_id;

-- name: CreateInvite :one
INSERT INTO invites (organisation_id, email, role, project_id, token_hash, invited_by, created_at, sent_at, expires_at)
VALUES (@organisation_id, @email, @role, sqlc.narg(project_id), @token_hash, @invited_by, @now, @now, @expires_at)
RETURNING *;

-- name: PendingInvites :many
SELECT i.id, i.email, i.role, i.sent_at, i.expires_at, COALESCE(u.name, '')::text AS invited_by_name,
    COALESCE(p.name, '')::text AS project_name
FROM invites i
LEFT JOIN users u ON u.id = i.invited_by
LEFT JOIN projects p ON p.id = i.project_id
WHERE i.organisation_id = @organisation_id AND i.accepted_at IS NULL AND i.revoked_at IS NULL AND i.expires_at > @now
ORDER BY i.sent_at DESC, i.id DESC;

-- name: InviteByToken :one
SELECT i.*, o.name AS organisation_name, o.slug AS organisation_slug, COALESCE(u.name, '')::text AS invited_by_name,
    COALESCE(p.name, '')::text AS project_name, COALESCE(p.slug, '')::text AS project_slug, p.deleted_at AS project_deleted_at
FROM invites i
JOIN organisations o ON o.id = i.organisation_id
LEFT JOIN users u ON u.id = i.invited_by
LEFT JOIN projects p ON p.id = i.project_id
WHERE i.token_hash = @token_hash;

-- name: AcceptInvite :execrows
UPDATE invites SET accepted_by = @user_id::bigint, accepted_at = @now::timestamptz
WHERE id = @id AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > @now;

-- name: ResendInvite :one
-- Sent again with a new token: the old link stops working, and the seven days start again.
UPDATE invites SET token_hash = @token_hash, sent_at = @now, expires_at = @expires_at
WHERE id = @id AND organisation_id = @organisation_id AND accepted_at IS NULL AND revoked_at IS NULL
RETURNING *;

-- name: RevokeInvite :one
UPDATE invites SET revoked_at = @now::timestamptz
WHERE id = @id AND organisation_id = @organisation_id AND accepted_at IS NULL AND revoked_at IS NULL
RETURNING *;

-- name: AddAudit :exec
INSERT INTO audit (organisation_id, actor_id, actor_name, kind, action, detail, at)
VALUES (@organisation_id, sqlc.narg(actor_id), @actor_name, @kind, @action, @detail, @now);

-- name: AuditLog :many
-- Newest first, a page at a time: before the id given (0, the first page), of one kind or all ('').
SELECT a.id, a.actor_id, a.actor_name, a.kind, a.action, a.detail, a.at FROM audit a
WHERE a.organisation_id = @organisation_id
  AND (@kind::text = '' OR a.kind = @kind::text)
  AND (@before::bigint = 0 OR a.id < @before::bigint)
ORDER BY a.id DESC
LIMIT @most;
