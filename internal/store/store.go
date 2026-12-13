// Package store keeps repositories and their runs, and holds the rules platform-plan step 5 sets
// before anything is built on them:
//
//   - a run and its job are created in one transaction — never one without the other;
//   - a stored model keeps the hash of the bytes the engine wrote, since its JSONB does not;
//   - a run that changes nothing records nothing — versions are decided by the engine's
//     fingerprint, as the engine's own history decides them.
package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// Store is the platform's data, over one pool.
type Store struct {
	db    *pgxpool.Pool
	q     *queries.Queries
	river *river.Client[pgx.Tx]
}

// New is a Store on db. Its River client only inserts jobs; the worker runs them.
func New(db *pgxpool.Pool) (*Store, error) {
	client, err := river.NewClient(riverpgxv5.New(db), &river.Config{})
	if err != nil {
		return nil, err
	}
	return &Store{db: db, q: queries.New(db), river: client}, nil
}

// Request records a run of a public repository's default branch — on host, github.com, gitlab.com
// or bitbucket.org — and enqueues the job that does it, in one transaction. The repository's row is
// created on its first request.
func (s *Store) Request(ctx context.Context, host, owner, name string) (int64, error) {
	return s.RequestLine(ctx, host, owner, name, "")
}

// RequestLine is Request for one line of the repository: "" its default branch, "heads/<branch>",
// "tags/<tag>" or "commit/<hash>" (forge.Line).
func (s *Store) RequestLine(ctx context.Context, host, owner, name, line string) (int64, error) {
	var commit *string
	if c, ok := strings.CutPrefix(line, "commit/"); ok {
		commit = &c
	}
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		repo, err := q.EnsurePublicRepository(ctx, queries.EnsurePublicRepositoryParams{Host: host, Owner: owner, Name: name})
		if err != nil {
			return err
		}
		if id, err = q.InsertRun(ctx, queries.InsertRunParams{RepositoryID: repo.ID, Ref: line, CommitSha: commit}); err != nil {
			return err
		}
		_, err = s.river.InsertTx(ctx, tx, jobs.Generate{RunID: id}, nil)
		return err
	})
	return id, err
}

// Run is a run as stored.
func (s *Store) Run(ctx context.Context, id int64) (queries.Run, error) {
	return s.q.GetRun(ctx, id)
}

// Start marks a queued run as running.
func (s *Store) Start(ctx context.Context, id int64) error {
	_, err := s.q.StartRun(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("run %d is not queued", id)
	}
	return err
}

// Result is what a run produced.
type Result struct {
	Commit string // the commit documented
	Engine string // the engine's build, archdoc.Build().Version
	// Model is model.json exactly as the engine wrote it. Its hash is kept beside the JSONB, which
	// does not keep bytes.
	Model    []byte
	Coverage []byte // optional
	// SiteKey is where the site was uploaded. When the run turns out unchanged it is not kept, and
	// the caller removes what it uploaded.
	SiteKey string
}

// Outcome says what completing a run recorded.
type Outcome struct {
	// Changed is whether the run is a new version; when false, it recorded no model or site.
	Changed bool
	// Version is the run that holds the version: this run when Changed, else the latest one.
	Version int64
	// Refreshed is set when an unchanged run was made by another engine: the version now shows
	// this run's site, and Replaced is the site it showed before, for the caller to delete.
	Refreshed bool
	Replaced  string
}

// Complete records a running run's result. The repository is locked while the latest version is
// compared, so two runs finishing together cannot both become the latest.
func (s *Store) Complete(ctx context.Context, id int64, r Result) (Outcome, error) {
	sum := sha256.Sum256(r.Model)
	var m archdoc.Model
	if err := json.Unmarshal(r.Model, &m); err != nil {
		return Outcome{}, fmt.Errorf("run %d: the model does not decode: %w", id, err)
	}
	fingerprint, err := archdoc.Fingerprint(m)
	if err != nil {
		return Outcome{}, err
	}

	var out Outcome
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		run, err := q.GetRun(ctx, id)
		if err != nil {
			return err
		}
		if err := q.LockRepository(ctx, run.RepositoryID); err != nil {
			return err
		}
		latest, err := q.LatestVersion(ctx, queries.LatestVersionParams{RepositoryID: run.RepositoryID, Ref: run.Ref})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		var n int64
		if err == nil && latest.Fingerprint != nil && *latest.Fingerprint == fingerprint {
			out = Outcome{Changed: false, Version: latest.ID}
			n, err = q.RecordUnchanged(ctx, queries.RecordUnchangedParams{
				ID: id, CommitSha: &r.Commit, Engine: &r.Engine,
				ModelSha256: sum[:], Fingerprint: &fingerprint, SameAs: &latest.ID,
			})
			// Another engine, the same architecture: its site, with whatever that engine draws better,
			// becomes the version's (decisions, 22 Oct). A development engine is never the same
			// engine — its checkout may have changed — so there every unchanged run refreshes it.
			if err == nil && n == 1 && r.SiteKey != "" && (latest.Engine == nil || *latest.Engine != r.Engine || r.Engine == "devel") {
				var refreshed int64
				refreshed, err = q.RefreshSite(ctx, queries.RefreshSiteParams{ID: latest.ID, SiteKey: &r.SiteKey, Engine: &r.Engine})
				if err == nil && refreshed == 1 {
					out.Refreshed = true
					if latest.SiteKey != nil {
						out.Replaced = *latest.SiteKey
					}
				}
			}
		} else {
			out = Outcome{Changed: true, Version: id}
			n, err = q.RecordVersion(ctx, queries.RecordVersionParams{
				ID: id, CommitSha: &r.Commit, Engine: &r.Engine,
				Model: r.Model, Coverage: r.Coverage, ModelSha256: sum[:],
				Fingerprint: &fingerprint, SiteKey: &r.SiteKey,
			})
		}
		if err == nil && n == 0 {
			err = fmt.Errorf("run %d is not running", id)
		}
		// A run that changed nothing gives the version its explanation, when the version has none —
		// one made before explanations, or one whose explaining failed.
		if err == nil && !out.Changed {
			err = q.GiveVersionInterpretation(ctx, queries.GiveVersionInterpretationParams{Run: id, Version: out.Version})
		}
		return err
	})
	return out, err
}

// Explanation is what a run's Explaining phase made: the interpretation, or why there is none, and
// what its requests cost.
type Explanation struct {
	Interpretation []byte // the engine's Interpretation as JSON; nil when there is none
	Error          string // why there is none; empty when there is one
	Cost           float64
	TokensIn       int64
	TokensOut      int64
	Models         string // the models asked; empty when none was
	// Skipped is why none was asked for: NotAsked, when the AI waits for a reader's Enhance with AI.
	Skipped string
}

// NotAsked marks a version whose AI no one has asked for yet: archdoc reads a repository free, and
// writes with AI only when someone presses Enhance with AI.
const NotAsked = "not_asked"

// Explained records a running run's explanation.
func (s *Store) Explained(ctx context.Context, id int64, e Explanation) error {
	var cost pgtype.Numeric
	if err := cost.Scan(strconv.FormatFloat(e.Cost, 'f', 6, 64)); err != nil {
		return err
	}
	tokensIn, tokensOut := int32(min(e.TokensIn, math.MaxInt32)), int32(min(e.TokensOut, math.MaxInt32))
	return s.q.Explained(ctx, queries.ExplainedParams{
		ID: id, Interpretation: e.Interpretation, InterpretationError: nonEmpty(e.Error),
		AiCost: cost, AiTokensIn: &tokensIn, AiTokensOut: &tokensOut, AiModels: nonEmpty(e.Models), AiSkipped: nonEmpty(e.Skipped),
	})
}

// ExplainedLater records a public version's explanation asked for after it was read: whatever its
// status, and no longer queued.
func (s *Store) ExplainedLater(ctx context.Context, id int64, e Explanation) error {
	var cost pgtype.Numeric
	if err := cost.Scan(strconv.FormatFloat(e.Cost, 'f', 6, 64)); err != nil {
		return err
	}
	tokensIn, tokensOut := int32(min(e.TokensIn, math.MaxInt32)), int32(min(e.TokensOut, math.MaxInt32))
	return s.q.ExplainedLater(ctx, queries.ExplainedLaterParams{
		ID: id, Interpretation: e.Interpretation, InterpretationError: nonEmpty(e.Error),
		AiCost: cost, AiTokensIn: &tokensIn, AiTokensOut: &tokensOut, AiModels: nonEmpty(e.Models),
	})
}

// SetModel keeps a version's model as Enhance with AI wrote it.
func (s *Store) SetModel(ctx context.Context, id int64, model []byte) error {
	return s.q.SetRunModel(ctx, queries.SetRunModelParams{ID: id, Model: model})
}

// ExplainTarget is the version a public run is, as Enhance with AI explains it.
func (s *Store) ExplainTarget(ctx context.Context, run int64) (queries.ExplainTargetRow, error) {
	return s.q.ExplainTarget(ctx, run)
}

// QueueExplainRun marks a public version as being explained and queues the job that does it, at once.
func (s *Store) QueueExplainRun(ctx context.Context, version int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := s.q.WithTx(tx).QueueExplain(ctx, version); err != nil {
			return err
		}
		_, err := s.river.InsertTx(ctx, tx, jobs.ExplainRun{RunID: version}, nil)
		return err
	})
}

// ExplainedAt is the latest explanation of this architecture — the model's fingerprint — in the
// repository, if any: what a run reuses instead of paying again.
func (s *Store) ExplainedAt(ctx context.Context, repository int64, fingerprint string) ([]byte, bool, error) {
	b, err := s.q.ExplainedAt(ctx, queries.ExplainedAtParams{RepositoryID: repository, Fingerprint: &fingerprint})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	return b, err == nil, err
}

// Interpretation is a run's explanation as the API serves it — its version's — or why it has none.
// A run of a repository hidden as gone from GitHub is not found.
func (s *Store) Interpretation(ctx context.Context, id int64) (queries.RunInterpretationRow, error) {
	return s.q.RunInterpretation(ctx, id)
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Failure is which of the designed failed states a run is in (platform-surface.md §5.2).
type Failure = queries.RunFailure

const (
	NotFound = queries.RunFailureNotFound // missing, or private
	TooBig   = queries.RunFailureTooBig
	TimedOut = queries.RunFailureTimedOut
	Stopped  = queries.RunFailureStopped // the worker stopped partway
	Nothing  = queries.RunFailureNothing // nothing archdoc reads: no Compose file, no manifest, no code it reads
	Failed   = queries.RunFailureFailed  // anything else
)

// Phase is where a running run is.
type Phase = queries.RunPhase

const (
	Resolving  = queries.RunPhaseResolving
	Cloning    = queries.RunPhaseCloning
	Generating = queries.RunPhaseGenerating
	Explaining = queries.RunPhaseExplaining
	Storing    = queries.RunPhaseStoring
)

// SetPhase records where a running run is.
func (s *Store) SetPhase(ctx context.Context, id int64, p Phase) error {
	return s.q.SetPhase(ctx, queries.SetPhaseParams{ID: id, Phase: &p})
}

// SetProgress records what the engine says it is doing, while a run reads the code.
func (s *Store) SetProgress(ctx context.Context, id int64, progress []byte) error {
	return s.q.SetProgress(ctx, queries.SetProgressParams{ID: id, Progress: progress})
}

// SetCommit records the commit a running run reads, before it has read it.
func (s *Store) SetCommit(ctx context.Context, id int64, commit string) error {
	return s.q.SetCommit(ctx, queries.SetCommitParams{ID: id, CommitSha: &commit})
}

// Fail records why a queued or running run did not finish: the kind, for the screen, and the cause
// in plain words.
func (s *Store) Fail(ctx context.Context, id int64, kind Failure, cause error) error {
	msg := cause.Error()
	n, err := s.q.FailRun(ctx, queries.FailRunParams{ID: id, Error: &msg, Failure: &kind})
	if err == nil && n == 0 {
		err = fmt.Errorf("run %d has already finished", id)
	}
	return err
}

// Versions are a repository's versions, newest first.
func (s *Store) Versions(ctx context.Context, repository int64) ([]queries.VersionsRow, error) {
	return s.q.Versions(ctx, repository)
}

// Job is what the worker reads to start a run.
type Job struct {
	Run, Repository   int64
	Host, Owner, Name string
	// Line is what the run reads (forge.Line); Commit is set from the start for a commit's line.
	Line, Commit string
	Status       queries.RunStatus
}

// ForJob is the run a job names.
func (s *Store) ForJob(ctx context.Context, id int64) (Job, error) {
	r, err := s.q.RunForJob(ctx, id)
	if err != nil {
		return Job{}, err
	}
	j := Job{Run: r.ID, Repository: r.RepositoryID, Host: r.Host, Owner: r.Owner, Name: r.Name, Line: r.Ref, Status: r.Status}
	if r.CommitSha != nil {
		j.Commit = *r.CommitSha
	}
	return j, nil
}

// Reuse records a running run as the result already stored for its line at its commit by its
// engine, when there is one — AC-7 makes that the result it would produce. It reports whether there
// was.
func (s *Store) Reuse(ctx context.Context, j Job, commit, engine string) (Outcome, bool, error) {
	id := j.Run
	stored, err := s.q.StoredAt(ctx, queries.StoredAtParams{RepositoryID: j.Repository, Ref: j.Line, CommitSha: &commit, Engine: &engine})
	if errors.Is(err, pgx.ErrNoRows) {
		return Outcome{}, false, nil
	}
	if err != nil {
		return Outcome{}, false, err
	}
	n, err := s.q.RecordUnchanged(ctx, queries.RecordUnchangedParams{
		ID: id, CommitSha: &commit, Engine: &engine,
		ModelSha256: stored.ModelSha256, Fingerprint: stored.Fingerprint, SameAs: &stored.Version,
	})
	if err == nil && n == 0 {
		err = fmt.Errorf("run %d is not running", id)
	}
	return Outcome{Changed: false, Version: stored.Version}, err == nil, err
}

// View is a run as the API shows it.
func (s *Store) View(ctx context.Context, id int64) (queries.ViewRunRow, error) {
	return s.q.ViewRun(ctx, id)
}

// Covered reports whether a public repository has a result, or a run on the way to one.
func (s *Store) Covered(ctx context.Context, host, owner, name string) (bool, error) {
	return s.q.RepositoryCovered(ctx, queries.RepositoryCoveredParams{Host: host, Owner: owner, Name: name})
}

// Repository is a public repository, on its host.
type Repository struct {
	ID                int64
	Host, Owner, Name string
	URL               string
	// DefaultBranch is the default branch's name as its last read found it; empty before one.
	DefaultBranch string
}

// ErrNoRepository is a repository the platform has never been asked for.
var ErrNoRepository = errors.New("no such repository")

// PublicRepository finds a public repository by its host, owner and name, in any case.
func (s *Store) PublicRepository(ctx context.Context, host, owner, name string) (Repository, error) {
	r, err := s.q.PublicRepository(ctx, queries.PublicRepositoryParams{Host: host, Owner: owner, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return Repository{}, ErrNoRepository
	}
	if err != nil {
		return Repository{}, err
	}
	out := Repository{ID: r.ID, Host: r.Host, Owner: r.Owner, Name: r.Name}
	if r.Url != nil {
		out.URL = *r.Url
	}
	if r.DefaultBranch != nil {
		out.DefaultBranch = *r.DefaultBranch
	}
	return out, nil
}

// DueForCheck are public repositories not asked about since before, longest unasked first, at most
// n; one with a run on its way is left for a later round.
func (s *Store) DueForCheck(ctx context.Context, before time.Time, n int) ([]queries.DueForCheckRow, error) {
	return s.q.DueForCheck(ctx, queries.DueForCheckParams{Before: before, N: int32(n)})
}

// Seen records that its host shows the repository: checked at at, and shown again if it was hidden.
func (s *Store) Seen(ctx context.Context, id int64, at time.Time) error {
	return s.q.MarkSeen(ctx, queries.MarkSeenParams{ID: id, At: &at})
}

// Unseen records that its host does not show the repository: it is hidden from now on. since is the
// first check that found it gone.
func (s *Store) Unseen(ctx context.Context, id int64, at time.Time) (since time.Time, err error) {
	return s.q.MarkUnseen(ctx, queries.MarkUnseenParams{ID: id, At: &at})
}

// RunsOf are the ids of every run of a repository.
func (s *Store) RunsOf(ctx context.Context, repository int64) ([]int64, error) {
	return s.q.RepositoryRuns(ctx, repository)
}

// DeleteHidden deletes a hidden repository and its runs. False when it was shown again, or a run of
// it started, since it was found gone: it is kept.
func (s *Store) DeleteHidden(ctx context.Context, id int64) (bool, error) {
	n, err := s.q.DeleteHiddenRepository(ctx, id)
	return n == 1, err
}

// RepositoryVersions are a line's versions as the app lists them, newest first.
func (s *Store) RepositoryVersions(ctx context.Context, repository int64, line string) ([]queries.RepositoryVersionsRow, error) {
	return s.q.RepositoryVersions(ctx, queries.RepositoryVersionsParams{RepositoryID: repository, Ref: line})
}

// Lines are the lines of a repository that have a version: the default first, then the latest.
func (s *Store) Lines(ctx context.Context, repository int64) ([]queries.RepositoryLinesRow, error) {
	return s.q.RepositoryLines(ctx, repository)
}

// SetDefaultBranch records the default branch's name, as a read of the default line found it.
func (s *Store) SetDefaultBranch(ctx context.Context, repository int64, branch string) error {
	return s.q.SetDefaultBranch(ctx, queries.SetDefaultBranchParams{ID: repository, Branch: &branch})
}

// LatestRun is a line's most recent run; ok is false when it has none.
func (s *Store) LatestRun(ctx context.Context, repository int64, line string) (id int64, ok bool, err error) {
	id, err = s.q.LatestRun(ctx, queries.LatestRunParams{RepositoryID: repository, Ref: line})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// VersionModel is one version's model, if the run is a version of the repository.
func (s *Store) VersionModel(ctx context.Context, repository, version int64) (archdoc.Model, error) {
	b, err := s.q.VersionModel(ctx, queries.VersionModelParams{ID: version, RepositoryID: repository})
	if errors.Is(err, pgx.ErrNoRows) {
		return archdoc.Model{}, fmt.Errorf("no version %d of this repository", version)
	}
	if err != nil {
		return archdoc.Model{}, err
	}
	var m archdoc.Model
	if err := json.Unmarshal(b, &m); err != nil {
		return archdoc.Model{}, fmt.Errorf("version %d: the model does not decode: %w", version, err)
	}
	return m, nil
}

// Waiting is how many runs wait for a worker.
func (s *Store) Waiting(ctx context.Context) (int64, error) {
	return s.q.Waiting(ctx)
}

// AIMemory is what the AI answered for a public repository before (docs/local-version.md §15.4): the
// engine's Memory, as its JSON bytes; nil when there is none.
func (s *Store) AIMemory(ctx context.Context, repository int64) ([]byte, error) {
	row, err := s.q.AIMemory(ctx, repository)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return row.Memory, err
}

// KeepAIMemory replaces a public repository's AI memory.
func (s *Store) KeepAIMemory(ctx context.Context, repository int64, memory []byte) error {
	return s.q.KeepAIMemory(ctx, queries.KeepAIMemoryParams{RepositoryID: repository, Memory: memory})
}
