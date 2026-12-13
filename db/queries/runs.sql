-- name: InsertRun :one
-- A run of one line of the repository; a commit's line names its commit from the start.
INSERT INTO runs (repository_id, ref, commit_sha)
VALUES (@repository_id, @ref, sqlc.narg(commit_sha))
RETURNING id;

-- name: GetRun :one
SELECT * FROM runs WHERE id = @id;

-- name: StartRun :one
UPDATE runs SET status = 'running', started_at = now()
WHERE id = @id AND status = 'queued'
RETURNING repository_id;

-- name: LatestVersion :one
-- A line's latest version: the run of it whose result was recorded last.
SELECT id, fingerprint, engine, site_key FROM runs
WHERE repository_id = @repository_id AND ref = @ref AND status = 'done'
ORDER BY finished_at DESC, id DESC
LIMIT 1;

-- name: RecordVersion :execrows
UPDATE runs SET status = 'done', finished_at = now(),
    commit_sha = @commit_sha, engine = @engine,
    model = @model, coverage = sqlc.narg(coverage), model_sha256 = @model_sha256,
    fingerprint = @fingerprint, site_key = @site_key
WHERE id = @id AND status = 'running';

-- name: RecordUnchanged :execrows
UPDATE runs SET status = 'unchanged', finished_at = now(),
    commit_sha = @commit_sha, engine = @engine,
    model_sha256 = @model_sha256, fingerprint = @fingerprint, same_as = @same_as
WHERE id = @id AND status = 'running';

-- name: RefreshSite :execrows
-- A version read again by another engine, its architecture the same: its site becomes that
-- engine's. Its number, model and commit stay (decisions, 22 Oct).
UPDATE runs SET site_key = @site_key, engine = @engine
WHERE id = @id AND status = 'done';

-- name: FailRun :execrows
UPDATE runs SET status = 'failed', finished_at = now(), error = @error, failure = @failure
WHERE id = @id AND status IN ('queued', 'running');

-- name: SetPhase :exec
UPDATE runs SET phase = @phase WHERE id = @id AND status = 'running';

-- name: SetProgress :exec
-- What the engine says it is doing, while it reads the code: the latest only.
UPDATE runs SET progress = @progress WHERE id = @id AND status = 'running';

-- name: SetCommit :exec
-- The commit a running run reads, once resolved: the run screen names it while the run works.
UPDATE runs SET commit_sha = @commit_sha WHERE id = @id AND status = 'running';

-- name: Versions :many
-- A repository's versions, newest first: its runs that recorded a model.
SELECT id, commit_sha, engine, fingerprint, finished_at FROM runs
WHERE repository_id = @repository_id AND status = 'done'
ORDER BY finished_at DESC, id DESC;

-- name: RunForJob :one
-- What the worker needs to start a run: its repository and line, and whether it is still queued.
SELECT r.id, r.status, r.repository_id, r.ref, r.commit_sha, repo.host, repo.owner, repo.name
FROM runs r JOIN repositories repo ON repo.id = r.repository_id
WHERE r.id = @id;

-- name: StoredAt :one
-- A result already stored for the line at this commit, by this engine — AC-7 makes it the result a
-- new run would produce. Version is the run that holds it. Only the line's own: a version is part
-- of one history, and another line's would leave this one empty.
SELECT COALESCE(same_as, id)::bigint AS version, model_sha256, fingerprint FROM runs
WHERE repository_id = @repository_id AND ref = @ref AND commit_sha = @commit_sha AND engine = @engine
  AND status IN ('done', 'unchanged')
ORDER BY id DESC
LIMIT 1;

-- name: ViewRun :one
-- A run as the API shows it, with the site of the version it is, once it is one. A run of a
-- repository hidden as gone from its host is not found, nor one of a private project's: those are read
-- only through its project, after authorize (platform-plan §8.4).
SELECT r.id, r.status, r.ref, r.phase, r.failure, r.commit_sha, r.error, r.queued_at, r.started_at, r.progress,
    r.finished_at, repo.host, repo.owner, repo.name, repo.url AS repository, v.id AS version, v.site_key,
    v.commit_sha AS version_commit, v.finished_at AS version_finished_at
FROM runs r
JOIN repositories repo ON repo.id = r.repository_id
LEFT JOIN runs v ON v.id = COALESCE(r.same_as, r.id) AND v.status = 'done'
WHERE r.id = @id AND repo.unseen_since IS NULL AND repo.visibility = 'public';

-- name: RepositoryCovered :one
-- Whether a public repository has a result, or a run on the way to one. Failed runs do not count.
SELECT EXISTS (
    SELECT 1 FROM runs r JOIN repositories repo ON repo.id = r.repository_id
    WHERE repo.host = @host AND lower(repo.owner) = lower(@owner) AND lower(repo.name) = lower(@name)
      AND r.status <> 'failed'
);

-- name: PublicRepository :one
-- A public repository by its host, owner and name, whatever their case: the hosts' names ignore it.
-- One hidden as gone from its host is not found.
SELECT id, host, owner, name, url, default_branch FROM repositories
WHERE host = @host AND visibility = 'public' AND lower(owner) = lower(@owner) AND lower(name) = lower(@name)
  AND unseen_since IS NULL;

-- name: RepositoryVersions :many
-- A line's versions as the app lists them, newest first: when each was recorded and how long
-- reading it took, at which commit, read from which file.
SELECT id, commit_sha, started_at, finished_at, COALESCE(model->>'source', '')::text AS source FROM runs
WHERE repository_id = @repository_id AND ref = @ref AND status = 'done'
ORDER BY finished_at DESC, id DESC;

-- name: LatestRun :one
-- A line's most recent run, whatever became of it: a read on its way, or one that found nothing
-- changed.
SELECT id FROM runs WHERE repository_id = @repository_id AND ref = @ref ORDER BY id DESC LIMIT 1;

-- name: RepositoryLines :many
-- The lines of a repository that have a version, the default first, then the latest recorded.
SELECT ref, count(*)::bigint AS versions, max(finished_at)::timestamptz AS latest FROM runs
WHERE repository_id = @repository_id AND status = 'done'
GROUP BY ref
ORDER BY ref = '' DESC, max(finished_at) DESC;

-- name: VersionModel :one
-- One version's model, as the engine wrote it, if the run is a version of this repository.
SELECT model FROM runs WHERE id = @id AND repository_id = @repository_id AND status = 'done';

-- name: Waiting :one
-- How many runs wait for a worker: what "paste a link" is capped by, from everyone at once.
SELECT count(*) FROM runs WHERE status = 'queued';

-- name: Explained :exec
-- A running run's explanation, or why it has none — not asked for, when no one has yet — and what it
-- cost.
UPDATE runs SET interpretation = sqlc.narg(interpretation), interpretation_error = sqlc.narg(interpretation_error),
    ai_cost = @ai_cost, ai_tokens_in = @ai_tokens_in, ai_tokens_out = @ai_tokens_out, ai_models = sqlc.narg(ai_models),
    ai_skipped = sqlc.narg(ai_skipped)
WHERE id = @id AND status = 'running';

-- name: ExplainedLater :exec
-- A public version's explanation, asked for after it was read (Enhance with AI): written on the version
-- whatever its status, and no longer queued or not asked.
UPDATE runs SET interpretation = sqlc.narg(interpretation), interpretation_error = sqlc.narg(interpretation_error),
    ai_cost = @ai_cost, ai_tokens_in = @ai_tokens_in, ai_tokens_out = @ai_tokens_out, ai_models = sqlc.narg(ai_models),
    ai_skipped = NULL, ai_queued_at = NULL
WHERE id = @id;

-- name: SetRunModel :exec
-- A version's model, its descriptions and what each part does written by Enhance with AI.
UPDATE runs SET model = @model WHERE id = @id;

-- name: ExplainTarget :one
-- The version a public run is — itself, or the one it found the same architecture as — as Enhance with AI
-- explains it: its repository, its model and site, whether it is explained or being explained.
SELECT v.id, v.repository_id, v.status, v.model, v.coverage, v.site_key, (v.interpretation IS NOT NULL)::boolean AS explained, v.ai_queued_at
FROM runs r
JOIN repositories repo ON repo.id = r.repository_id
JOIN runs v ON v.id = COALESCE(r.same_as, r.id)
WHERE r.id = @id AND repo.unseen_since IS NULL AND repo.visibility = 'public';

-- name: ExplainedAt :one
-- The latest explanation of this architecture in the repository: what a run reuses, unpaid.
SELECT interpretation FROM runs
WHERE repository_id = @repository_id AND fingerprint = @fingerprint AND interpretation IS NOT NULL
ORDER BY finished_at DESC, id DESC
LIMIT 1;

-- name: GiveVersionInterpretation :exec
-- A run that changed nothing hands its explanation to the version it is, when that has none.
UPDATE runs SET interpretation = (SELECT r.interpretation FROM runs r WHERE r.id = @run), interpretation_error = NULL
WHERE runs.id = @version AND runs.interpretation IS NULL
    AND (SELECT r.interpretation FROM runs r WHERE r.id = @run) IS NOT NULL;

-- name: RunInterpretation :one
-- A run's explanation as the API serves it: its version's, or its own while it has no version; and
-- why there is none. A public repository's only, as ViewRun.
SELECT COALESCE(v.interpretation, r.interpretation)::jsonb AS interpretation,
    COALESCE(r.interpretation_error, v.interpretation_error) AS interpretation_error,
    COALESCE(v.ai_models, r.ai_models) AS ai_models,
    COALESCE(v.ai_skipped, r.ai_skipped) AS ai_skipped,
    COALESCE(v.ai_queued_at, r.ai_queued_at) AS ai_queued_at,
    COALESCE(v.ai_cost, r.ai_cost) AS ai_cost
FROM runs r
JOIN repositories repo ON repo.id = r.repository_id
LEFT JOIN runs v ON v.id = r.same_as
WHERE r.id = @id AND repo.unseen_since IS NULL AND repo.visibility = 'public';
