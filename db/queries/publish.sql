-- Private repositories through CI (platform-plan §8.5, §8.6b). Times are passed in where a rule
-- depends on them, so the rules are tested against a clock.

-- name: ProjectByPublicID :one
-- The project a workflow names, with its organisation.
SELECT p.*, o.name AS organisation_name, o.slug AS organisation_slug
FROM projects p JOIN organisations o ON o.id = p.organisation_id
WHERE p.public_id = @public_id;

-- name: BindProject :execrows
-- The first publish binds a project to its repository's id at the provider; from then on, only that id.
UPDATE projects SET repo_id = @repo_id, bound_at = @now WHERE id = @id AND repo_id IS NULL;

-- name: EnsurePrivateRepository :one
-- A project's repository row, whose runs are its versions: made at binding, its default branch the
-- branch of the first publish.
INSERT INTO repositories (host, owner, name, visibility, project_id, default_branch)
VALUES (@host, @owner, @name, 'private', @project_id, @default_branch)
ON CONFLICT (project_id) DO UPDATE SET host = excluded.host
RETURNING *;

-- name: PrivateRepository :one
SELECT * FROM repositories WHERE project_id = @project_id;

-- name: SetOtherBranches :exec
UPDATE projects SET other_branches = @other_branches WHERE id = @id;

-- name: SetOrganisationKey :execrows
-- An organisation's data key, made with its first private version — once.
UPDATE organisations SET data_key = @data_key WHERE id = @id AND data_key IS NULL;

-- name: OrganisationKey :one
SELECT data_key FROM organisations WHERE id = @id;

-- name: SpendToken :execrows
-- A token is taken once: its id, remembered until it would have expired.
INSERT INTO seen_tokens (issuer, token_id, expires_at) VALUES (@issuer, @token_id, @expires_at)
ON CONFLICT DO NOTHING;

-- name: RunAtCommit :one
-- A version of this line at this commit already, or one on its way: the same commit sent twice is one.
SELECT id FROM runs
WHERE repository_id = @repository_id AND ref = @ref AND commit_sha = @commit_sha AND status <> 'failed'
ORDER BY id LIMIT 1;

-- name: InsertPrivateRun :one
INSERT INTO runs (repository_id, ref, commit_sha, engine, sealed_record, queued_at)
VALUES (@repository_id, @ref, @commit_sha, @engine, @sealed_record, @now)
RETURNING id;

-- name: PrivateJob :one
-- What a private build needs: the run, its record, its project and organisation.
SELECT r.id, r.status, r.ref, r.commit_sha, r.engine, r.sealed_record, r.repository_id,
    repo.default_branch, p.id AS project_id, p.name AS project_name, p.provider, o.id AS organisation_id,
    o.name AS organisation_name, o.data_key
FROM runs r
JOIN repositories repo ON repo.id = r.repository_id
JOIN projects p ON p.id = repo.project_id
JOIN organisations o ON o.id = p.organisation_id
WHERE r.id = @id;

-- name: NewerRun :one
-- Whether a later publish of the same line came before this one was built: publishes coalesce, the
-- latest winning.
SELECT EXISTS (SELECT 1 FROM runs WHERE repository_id = @repository_id AND ref = @ref AND id > @id AND status <> 'failed');

-- name: RecordPrivateVersion :execrows
UPDATE runs SET status = 'done', finished_at = @now, model_sha256 = @model_sha256, fingerprint = @fingerprint, site_key = @site_key
WHERE id = @id AND status = 'running';

-- name: RecordPrivateUnchanged :execrows
UPDATE runs SET status = 'unchanged', finished_at = @now, model_sha256 = @model_sha256, fingerprint = @fingerprint,
    same_as = @same_as::bigint
WHERE id = @id AND status = 'running';

-- name: SealedExplainedAt :one
-- This architecture's explanation in the project, sealed, if one was made: reused, never paid again.
SELECT sealed_interpretation FROM runs
WHERE repository_id = @repository_id AND fingerprint = @fingerprint AND sealed_interpretation IS NOT NULL
ORDER BY id DESC LIMIT 1;

-- name: PrivateExplained :exec
-- A private version's explanation, or why there is none. Clears ai_skipped when explained.
UPDATE runs SET sealed_interpretation = sqlc.narg(sealed_interpretation), interpretation_error = sqlc.narg(interpretation_error),
    ai_cost = @ai_cost, ai_tokens_in = @ai_tokens_in, ai_tokens_out = @ai_tokens_out, ai_models = sqlc.narg(ai_models),
    ai_skipped = sqlc.narg(ai_skipped), ai_queued_at = NULL
WHERE id = @id;

-- name: VersionNumber :one
-- "Version 14": the run's place among its project's versions, counting from 1.
SELECT count(*) FROM runs WHERE repository_id = @repository_id AND status = 'done' AND id <= @id;

-- name: AddPublish :one
INSERT INTO publishes (project_id, at, outcome, refusal, message, branch, commit_sha, sent_by, run_id)
VALUES (@project_id, @at, @outcome, sqlc.narg(refusal), @message, @branch, @commit_sha, @sent_by, sqlc.narg(run_id))
RETURNING id;

-- name: LastPublish :one
SELECT outcome FROM publishes WHERE project_id = @project_id ORDER BY id DESC LIMIT 1;

-- name: ProjectPublishes :many
-- A project's publishes, newest first, each with what became of its run.
SELECT pb.id, pb.at, pb.outcome, pb.refusal, pb.message, pb.branch, pb.commit_sha, pb.sent_by, pb.run_id,
    r.status AS run_status, r.error AS run_error, r.same_as, r.finished_at AS run_finished_at,
    r.started_at AS run_started_at, r.phase AS run_phase
FROM publishes pb LEFT JOIN runs r ON r.id = pb.run_id
WHERE pb.project_id = @project_id
ORDER BY pb.id DESC
LIMIT @most;

-- name: ProjectVersions :many
-- A private project's versions, newest first: each a run that recorded one.
SELECT r.id, r.ref, r.commit_sha, r.engine, r.started_at, r.finished_at, (r.sealed_interpretation IS NOT NULL)::boolean AS explained,
    r.interpretation_error, r.ai_skipped
FROM runs r
WHERE r.repository_id = @repository_id AND r.status = 'done'
ORDER BY r.finished_at DESC, r.id DESC;

-- name: PrivateVersion :one
-- One version of a project, as its documentation is read: a run that is one, or that found one unchanged.
SELECT v.id, v.ref, v.commit_sha, v.site_key, v.sealed_interpretation, v.interpretation_error, v.ai_skipped, v.finished_at,
    v.ai_models, v.ai_queued_at, v.ai_cost
FROM runs r JOIN runs v ON v.id = COALESCE(r.same_as, r.id) AND v.status = 'done'
WHERE r.id = @id AND r.repository_id = @repository_id;

-- name: SkippedVersions :many
-- The versions waiting to be explained: each line's newest, when the allowance had stopped it, the
-- default branch's first.
SELECT r.id, r.repository_id, r.ref, p.id AS project_id, p.organisation_id
FROM runs r
JOIN repositories repo ON repo.id = r.repository_id
JOIN projects p ON p.id = repo.project_id
WHERE r.ai_skipped IN ('month', 'paused') AND r.status = 'done' AND p.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM runs n WHERE n.repository_id = r.repository_id AND n.ref = r.ref AND n.status = 'done' AND n.id > r.id)
ORDER BY (r.ref = '') DESC, r.finished_at DESC;

-- name: AddSpend :exec
INSERT INTO ai_spend (at, organisation_id, project_id, user_id, kind, run_id, cost, from_memory)
VALUES (@at, sqlc.narg(organisation_id), sqlc.narg(project_id), sqlc.narg(user_id), @kind, sqlc.narg(run_id), @cost, @from_memory);

-- name: OrganisationSpendSince :one
SELECT COALESCE(sum(cost), 0)::float8 FROM ai_spend WHERE organisation_id = @organisation_id AND at >= @since;

-- name: PlatformSpendSince :one
SELECT COALESCE(sum(cost), 0)::float8 FROM ai_spend WHERE at >= @since;

-- name: PersonQuestionsSince :one
SELECT count(*) FROM ai_spend WHERE user_id = @user_id AND kind = 'question' AND at >= @since;

-- name: OrganisationMonth :many
-- An organisation's month by kind: what it cost, how many, how many from memory.
SELECT kind, COALESCE(sum(cost), 0)::float8 AS cost, count(*) AS n, count(*) FILTER (WHERE from_memory) AS from_memory
FROM ai_spend WHERE organisation_id = @organisation_id AND at >= @since
GROUP BY kind ORDER BY kind;

-- name: OrganisationMonthByProject :many
SELECT p.name, p.provider, COALESCE(sum(s.cost), 0)::float8 AS cost
FROM ai_spend s JOIN projects p ON p.id = s.project_id
WHERE s.organisation_id = @organisation_id AND s.at >= @since
GROUP BY p.id, p.name, p.provider
ORDER BY cost DESC, p.name;

-- name: ProjectBoundTo :one
-- The project a repository already publishes to: one at a time.
SELECT p.id, p.name FROM projects p
WHERE p.provider = @provider AND p.repo_id = @repo_id AND p.deleted_at IS NULL;

-- name: NoteCIRun :exec
-- A run CI said started, or sent no record: one row per run, its failure added when it comes.
INSERT INTO ci_runs (project_id, run_key, at, failed_at, branch, commit_sha, sent_by, link)
VALUES (@project_id, @run_key, @at, sqlc.narg(failed_at), @branch, @commit_sha, @sent_by, @link)
ON CONFLICT (project_id, run_key) DO UPDATE SET failed_at = COALESCE(excluded.failed_at, ci_runs.failed_at);

-- name: PruneCIRuns :exec
-- Only the latest run is ever shown: a week of them is plenty.
DELETE FROM ci_runs WHERE project_id = @project_id AND at < @before;

-- name: LatestCIRun :one
SELECT * FROM ci_runs WHERE project_id = @project_id ORDER BY at DESC, id DESC LIMIT 1;
