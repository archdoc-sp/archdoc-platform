// Package build makes a private project's version from what its CI published (platform-plan §8.2,
// steps 6–7): the record opened with its organisation's key, the site built from it by the platform's
// engine — no checkout, nothing of the code — and every file of it sealed into the private bucket. A
// record whose architecture is the line's latest makes no version. Then the version is explained, as
// the AI allowance allows (§8.6b); one it stopped is caught up when the AI is back.
package build

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/seal"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

// Bucket is where sealed sites go: the private bucket.
type Bucket interface {
	PutBytes(ctx context.Context, key string, b []byte, contentType string) error
	Remove(ctx context.Context, prefix string) error
}

// Explainer is the AI: nil when no key is set, and then nothing is explained.
type Explainer struct {
	Cap float64 // the most one explanation may spend, in US dollars
}

// Builder is what builds and explains private versions.
type Builder struct {
	DB        *pgxpool.Pool
	Q         *queries.Queries
	Vault     *vault.Vault
	Bucket    Bucket
	Allowance *allowance.Allowance
	Explain   *Explainer
	Log       *slog.Logger
	Now       func() time.Time
	// ContentType names what each file is served as.
	ContentType func(name string) string
}

func (b *Builder) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

// notAsked marks a version whose AI no one has asked for yet: Explain now asks (store.NotAsked's value).
const notAsked = "not_asked"

// Prefix is where a run's sealed files are kept.
func Prefix(project, run int64) string { return fmt.Sprintf("private/%d/runs/%d/", project, run) }

// Worker runs build jobs.
type Worker struct {
	river.WorkerDefaults[jobs.Build]
	*Builder
}

// Timeout: building from a record reads no code; a few minutes is plenty.
func (w *Worker) Timeout(*river.Job[jobs.Build]) time.Duration { return 10 * time.Minute }

// Work builds one published version. A build that fails is recorded as failed — the Versions page
// says why — and not retried: the next publish is the retry.
func (w *Worker) Work(ctx context.Context, job *river.Job[jobs.Build]) error {
	id := job.Args.RunID
	log := w.Log.With("run", id)
	j, err := w.Q.PrivateJob(ctx, id)
	if err != nil {
		return err
	}
	if j.Status != queries.RunStatusQueued {
		if j.Status == queries.RunStatusRunning && job.Attempt > 1 {
			w.fail(ctx, id, j.ProjectID, queries.RunFailureStopped, errors.New("the build stopped partway through; the next publish builds it again"))
		}
		return river.JobCancel(fmt.Errorf("run %d is %s, not queued", id, j.Status))
	}
	// Publishes to one line coalesce: a later one of the same branch, already here, wins.
	if newer, err := w.Q.NewerRun(ctx, queries.NewerRunParams{RepositoryID: j.RepositoryID, Ref: j.Ref, ID: id}); err == nil && newer {
		w.Q.StartRun(ctx, id)
		w.fail(ctx, id, j.ProjectID, queries.RunFailureFailed, errors.New("a later publish of this branch arrived before this one was built, and is built instead"))
		log.Info("superseded")
		return nil
	}
	if _, err := w.Q.StartRun(ctx, id); err != nil {
		return err
	}
	started := w.now()
	version, changed, err := w.build(ctx, j, log)
	if err != nil {
		w.fail(context.WithoutCancel(ctx), id, j.ProjectID, queries.RunFailureFailed, err)
		log.Info("build failed", "error", err.Error())
		return river.JobCancel(err)
	}
	log.Info("built", "changed", changed, "version", version, "took", w.now().Sub(started).Round(time.Millisecond).String())
	return nil
}

func (w *Worker) fail(ctx context.Context, id, project int64, kind queries.RunFailure, cause error) {
	msg := cause.Error()
	if _, err := w.DB.Exec(ctx, `UPDATE runs SET status = 'failed', finished_at = $2, error = $3, failure = $4 WHERE id = $1 AND status IN ('queued', 'running')`,
		id, w.now(), msg, kind); err != nil {
		w.Log.Error("could not record the failure", "run", id, "error", err.Error())
	}
	if err := w.Bucket.Remove(ctx, Prefix(project, id)); err != nil {
		w.Log.Error("could not remove the build's files", "run", id, "error", err.Error())
	}
}

// build is one version: the record opened, the site built and sealed, the version recorded — or, its
// architecture unchanged, nothing new — and explained.
func (w *Worker) build(ctx context.Context, j queries.PrivateJobRow, log *slog.Logger) (int64, bool, error) {
	key, err := w.Vault.Opened(j.OrganisationID, j.DataKey)
	if err != nil {
		return 0, false, fmt.Errorf("the organisation’s key: %w", err)
	}
	rec, err := OpenRecord(key, j.ProjectID, j.SealedRecord)
	if err != nil {
		return 0, false, err
	}
	fingerprint, err := archdoc.Fingerprint(rec.Model)
	if err != nil {
		return 0, false, err
	}
	model, err := rec.Model.JSON()
	if err != nil {
		return 0, false, err
	}
	sum := sha256.Sum256(model)
	now := w.now()
	// What the setup page says while it waits: building, then explaining once the AI is asked.
	w.step(ctx, j.ID, queries.RunPhaseGenerating, log)

	// The line's latest architecture again: no new version, and nothing built.
	latest, err := w.Q.LatestVersion(ctx, queries.LatestVersionParams{RepositoryID: j.RepositoryID, Ref: j.Ref})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}
	if err == nil && latest.Fingerprint != nil && *latest.Fingerprint == fingerprint {
		if _, err := w.Q.RecordPrivateUnchanged(ctx, queries.RecordPrivateUnchangedParams{ID: j.ID, Now: &now, ModelSha256: sum[:],
			Fingerprint: &fingerprint, SameAs: latest.ID}); err != nil {
			return 0, false, err
		}
		return latest.ID, false, nil
	}

	// All three (docs/local-version.md §15.4): the descriptions and what each part does are written on
	// the record's model before its site is built; the whole system after, on the model CI sent, whose
	// fingerprint the version keeps.
	sent := rec.Model
	target := Target{Run: j.ID, Repository: j.RepositoryID, Project: j.ProjectID, Org: j.OrganisationID, OrgName: j.OrganisationName,
		Key: key, Model: sent, Fingerprint: fingerprint}
	rec.Model, target.EnhanceCost = w.Enhance(ctx, target, log)
	prefix, err := w.sealSite(ctx, key, j.ProjectID, j.ID, rec)
	if err != nil {
		return 0, false, err
	}
	// Explained before it is a version, as a pasted repository is: the version reads with its
	// explanation from its first moment, or with why there is none.
	w.Explain1(ctx, target, log)
	n, err := w.Q.RecordPrivateVersion(ctx, queries.RecordPrivateVersionParams{ID: j.ID, Now: &now, ModelSha256: sum[:], Fingerprint: &fingerprint, SiteKey: &prefix})
	if err != nil {
		return 0, false, err
	}
	if n == 0 {
		return 0, false, fmt.Errorf("run %d is not running", j.ID)
	}
	number, _ := w.Q.VersionNumber(ctx, queries.VersionNumberParams{RepositoryID: j.RepositoryID, ID: j.ID})
	branch := strings.TrimPrefix(j.Ref, "heads/")
	if j.Ref == "" && j.DefaultBranch != nil {
		branch = *j.DefaultBranch
	}
	if err := w.Q.AddAudit(ctx, queries.AddAuditParams{OrganisationID: j.OrganisationID, ActorName: "CI", Kind: "versions",
		Action: fmt.Sprintf("published version %d of %s", number, j.ProjectName), Detail: branch + " · " + short(deref(j.CommitSha)), Now: now}); err != nil {
		log.Error("could not log the version", "error", err.Error())
	}
	return j.ID, true, nil
}

// step records what a running build is doing, for the setup page; a build already recorded is left
// as it is (SetPhase touches only a running one), so explaining a version again changes nothing.
func (b *Builder) step(ctx context.Context, run int64, phase queries.RunPhase, log *slog.Logger) {
	if err := b.Q.SetPhase(context.WithoutCancel(ctx), queries.SetPhaseParams{ID: run, Phase: &phase}); err != nil {
		log.Error("could not record the build's step", "error", err.Error())
	}
}

// OpenRecord opens a run's sealed record, and reads it as strictly as the publish did.
func OpenRecord(key seal.Key, project int64, sealed []byte) (*archdoc.Record, error) {
	b, err := vault.OpenZipped(key, sealed, vault.RecordOf(project))
	if err != nil {
		return nil, fmt.Errorf("the record does not open: %w", err)
	}
	return archdoc.ReadRecord(strings.NewReader(string(b)))
}

// Target is one version to explain.
type Target struct {
	Run, Repository, Project, Org int64
	OrgName                       string
	Key                           seal.Key
	Model                         archdoc.Model
	Fingerprint                   string
	// EnhanceCost is what its descriptions and parts cost (Enhance), charged with its explanation: one
	// version's AI is one charge against the month.
	EnhanceCost float64
	// Paid asks a model. Unpaid — a version CI published — only what is free is applied: the descriptions
	// answered before, an explanation of the same architecture; the AI waits for Explain now (decisions,
	// 28 Nov).
	Paid bool
	// Afresh is Enhance again: nothing answered before is applied, and no explanation of the same
	// architecture reused — every part and the whole system asked anew.
	Afresh bool
}

// Explain1 explains one version as the allowance allows, and records what came of it: the explanation
// sealed; one of the same architecture reused, unpaid; or why there is none. It never fails the build.
func (b *Builder) Explain1(ctx context.Context, t Target, log *slog.Logger) {
	record := func(sealedIt []byte, why string, skipped string, e explained) {
		var cost pgtype.Numeric
		cost.Scan(strconv.FormatFloat(e.cost, 'f', 6, 64))
		in, out := int32(min(e.in, 1<<31-1)), int32(min(e.out, 1<<31-1))
		p := func(s string) *string {
			if s == "" {
				return nil
			}
			return &s
		}
		if err := b.Q.PrivateExplained(context.WithoutCancel(ctx), queries.PrivateExplainedParams{ID: t.Run, SealedInterpretation: sealedIt,
			InterpretationError: p(why), AiCost: cost, AiTokensIn: &in, AiTokensOut: &out, AiModels: p(e.models), AiSkipped: p(skipped)}); err != nil {
			log.Error("could not record the explanation", "error", err.Error())
		}
	}
	charge := func(cost float64) {
		if cost > 0 && b.Allowance != nil {
			if err := b.Allowance.Record(context.WithoutCancel(ctx), allowance.Spend{Org: t.Org, Project: t.Project, Kind: "explanation", Run: t.Run, Cost: cost}); err != nil {
				log.Error("could not count what it cost", "error", err.Error())
			}
		}
	}
	if prev, err := b.Q.SealedExplainedAt(ctx, queries.SealedExplainedAtParams{RepositoryID: t.Repository, Fingerprint: &t.Fingerprint}); err == nil && !t.Afresh {
		charge(t.EnhanceCost)
		record(prev, "", "", explained{cost: t.EnhanceCost})
		log.Info("explanation reused: this architecture was explained before")
		return
	}
	if !t.Paid {
		record(nil, "", notAsked, explained{})
		log.Info("not explained: no one has asked yet")
		return
	}
	if b.Explain == nil {
		record(nil, "not explained: no AI is set up on this archdoc", "", explained{})
		return
	}
	if b.Allowance != nil {
		ans, err := b.Allowance.Explanation(ctx, t.Org)
		if err != nil {
			log.Error("could not read the allowance", "error", err.Error())
			return
		}
		if !ans.OK() {
			record(nil, b.Allowance.Words(ans.Reason, t.OrgName, ans.Back), string(ans.Reason), explained{})
			log.Info("not explained: the allowance", "reason", string(ans.Reason))
			return
		}
	}
	it, err := archdoc.Interpret(ctx, t.Model, archdoc.InterpretOptions{Cap: b.Explain.Cap, Consent: func(r archdoc.Request) error {
		log.Info("explaining", "models", r.Model, "estimate", fmt.Sprintf("$%.4f", r.Estimate))
		b.step(ctx, t.Run, queries.RunPhaseExplaining, log)
		return nil
	}})
	e := explained{}
	if it != nil {
		e.cost = it.Cost
		var models []string
		for _, c := range it.Calls {
			e.in += c.InputTokens
			e.out += c.OutputTokens
			if !contains(models, c.Model) {
				models = append(models, c.Model)
			}
		}
		e.models = strings.Join(models, ", ")
	}
	e.cost += t.EnhanceCost
	charge(e.cost)
	if err != nil {
		why := "not explained: the model’s answer could not be used"
		if errors.Is(err, archdoc.ErrOverCap) {
			why = "not explained: it would cost more than one explanation may spend"
		}
		record(nil, why, "", e)
		log.Info("not explained", "error", err.Error())
		return
	}
	body, err := json.Marshal(it)
	if err == nil {
		var sealedIt []byte
		if sealedIt, err = vault.SealZipped(t.Key, body, vault.InterpretationOf(t.Project)); err == nil {
			record(sealedIt, "", "", e)
			log.Info("explained", "features", len(it.Features), "cost", fmt.Sprintf("$%.4f", e.cost))
			return
		}
	}
	record(nil, "not explained: the explanation could not be kept", "", e)
}

type explained struct {
	cost    float64
	in, out int64
	models  string
}

// CatchUpWorker explains, when the AI is back, the versions the allowance stopped.
type CatchUpWorker struct {
	river.WorkerDefaults[jobs.CatchUp]
	*Builder
}

func (w *CatchUpWorker) Work(ctx context.Context, _ *river.Job[jobs.CatchUp]) error {
	n, err := w.CatchUp(ctx)
	if n > 0 {
		w.Log.Info("caught up", "versions", n)
	}
	return err
}

// CatchUp explains each line's newest version the allowance stopped, the default branch first, while
// the allowance allows; how many it explained.
func (b *Builder) CatchUp(ctx context.Context) (int, error) {
	if b.Explain == nil {
		return 0, nil
	}
	waiting, err := b.Q.SkippedVersions(ctx)
	if err != nil {
		return 0, err
	}
	done := 0
	stopped := map[int64]bool{}
	for _, v := range waiting {
		if stopped[v.OrganisationID] {
			continue
		}
		if b.Allowance != nil {
			ans, err := b.Allowance.Explanation(ctx, v.OrganisationID)
			if err != nil {
				return done, err
			}
			if !ans.OK() {
				stopped[v.OrganisationID] = true
				continue
			}
		}
		// All three, as a build writes them: the descriptions and parts too, its site built again.
		if err := b.Again(ctx, v.ID, false, b.Log.With("run", v.ID, "from", "catch-up")); err != nil {
			b.Log.Error("catching up", "run", v.ID, "error", err.Error())
			continue
		}
		done++
	}
	return done, nil
}

func sortedNames(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func short(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Enhance writes a private version's descriptions and what each part does (docs/local-version.md
// §15.4), as the allowance allows, and returns the model to build its site from. What was answered
// before for the project is applied whatever the allowance, for nothing — so a version the AI was not
// allowed for reads as the last one did — and kept again, sealed with the organisation's key: it is
// written about the private code. Its cost is returned, to be charged with the version's explanation
// (Explain1) as one. It never fails the build; what it could not do, it logs.
func (b *Builder) Enhance(ctx context.Context, t Target, log *slog.Logger) (archdoc.Model, float64) {
	var mem archdoc.Memory
	if t.Afresh {
		// Enhance again: nothing remembered; what it answers now is kept in its place.
	} else if row, err := b.Q.AIMemory(ctx, t.Repository); err == nil && row.SealedMemory != nil {
		if plain, err := vault.OpenZipped(t.Key, row.SealedMemory, vault.MemoryOf(t.Project)); err != nil {
			log.Error("could not open the AI memory", "error", err.Error())
		} else if err := json.Unmarshal(plain, &mem); err != nil {
			log.Error("could not read the AI memory", "error", err.Error())
		}
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Error("could not read the AI memory", "error", err.Error())
	}

	allowed := b.Explain != nil && t.Paid
	if allowed && b.Allowance != nil {
		ans, err := b.Allowance.Explanation(ctx, t.Org)
		if err != nil {
			log.Error("could not read the allowance", "error", err.Error())
		}
		allowed = err == nil && ans.OK()
	}
	consent := func(r archdoc.Request) error {
		if !allowed {
			return archdoc.ErrStopped
		}
		if b.Explain.Cap > 0 && r.EstimateKnown && r.Estimate > b.Explain.Cap {
			log.Info("not enhanced: above the cap", "what", r.What, "estimate", fmt.Sprintf("$%.4f", r.Estimate))
			return archdoc.ErrStopped
		}
		log.Info("enhancing", "what", r.What, "models", r.Model, "estimate", fmt.Sprintf("$%.4f", r.Estimate))
		b.step(ctx, t.Run, queries.RunPhaseExplaining, log)
		return nil
	}
	m, kept, e, err := archdoc.EnhanceModel(ctx, t.Model, archdoc.EnhanceOptions{
		Label: &archdoc.LabelOptions{Consent: consent}, Explain: &archdoc.ExplainOptions{Consent: consent, Again: t.Afresh}, Memory: mem})
	if err != nil {
		log.Info("enhancing stopped", "error", err.Error())
	}
	if len(kept.Labels) > 0 || len(kept.Parts) > 0 {
		if plain, err := json.Marshal(kept); err == nil {
			if sealed, err := vault.SealZipped(t.Key, plain, vault.MemoryOf(t.Project)); err != nil {
				log.Error("could not seal the AI memory", "error", err.Error())
			} else if err := b.Q.KeepAIMemory(context.WithoutCancel(ctx), queries.KeepAIMemoryParams{RepositoryID: t.Repository, SealedMemory: sealed}); err != nil {
				log.Error("could not keep the AI memory", "error", err.Error())
			}
		}
	}
	if e.Descriptions > 0 || e.Parts > 0 {
		log.Info("enhanced", "descriptions", e.Descriptions, "parts", e.Parts, "cost", fmt.Sprintf("$%.4f", e.Cost))
	}
	return m, e.Cost
}

// sealSite builds a version's site from its record and seals every file of it into the private bucket,
// at the run's prefix — over what was there, when a version is written again.
func (b *Builder) sealSite(ctx context.Context, key seal.Key, project, run int64, rec *archdoc.Record) (string, error) {
	site, err := archdoc.BuildSiteFromRecord(ctx, rec)
	if err != nil {
		return "", fmt.Errorf("building the site: %w", err)
	}
	prefix := Prefix(project, run) + "site/"
	for _, name := range sortedNames(site.Files) {
		k := prefix + name
		sealed, err := seal.Seal(key, site.Files[name], vault.FileAt(k))
		if err != nil {
			return "", err
		}
		ct := "application/octet-stream"
		if b.ContentType != nil {
			ct = b.ContentType(name)
		}
		if err := b.Bucket.PutBytes(ctx, k, sealed, ct); err != nil {
			return "", fmt.Errorf("storing the site: %w", err)
		}
	}
	return prefix, nil
}

// Again writes one private version's AI anew — its descriptions and parts, its site built again with
// them, and the whole system — for catching up, and for Explain now (docs/local-version.md §15.5);
// afresh, Enhance again, nothing answered before reused. The version keeps the fingerprint of the model
// CI sent.
func (b *Builder) Again(ctx context.Context, run int64, afresh bool, log *slog.Logger) error {
	j, err := b.Q.PrivateJob(ctx, run)
	if err != nil {
		return err
	}
	key, err := b.Vault.Opened(j.OrganisationID, j.DataKey)
	if err != nil {
		return fmt.Errorf("the organisation’s key: %w", err)
	}
	rec, err := OpenRecord(key, j.ProjectID, j.SealedRecord)
	if err != nil {
		return err
	}
	fp, err := archdoc.Fingerprint(rec.Model)
	if err != nil {
		return err
	}
	t := Target{Run: run, Repository: j.RepositoryID, Project: j.ProjectID, Org: j.OrganisationID, OrgName: j.OrganisationName,
		Key: key, Model: rec.Model, Fingerprint: fp, Paid: true, Afresh: afresh}
	rec.Model, t.EnhanceCost = b.Enhance(ctx, t, log)
	if _, err := b.sealSite(ctx, key, j.ProjectID, run, rec); err != nil {
		return err
	}
	b.Explain1(ctx, t, log)
	return nil
}

// ExplainWorker runs Explain now.
type ExplainWorker struct {
	river.WorkerDefaults[jobs.Explain]
	*Builder
}

func (w *ExplainWorker) Work(ctx context.Context, job *river.Job[jobs.Explain]) error {
	log := w.Log.With("run", job.Args.RunID, "from", "explain now", "afresh", job.Args.Afresh)
	if err := w.Again(ctx, job.Args.RunID, job.Args.Afresh, log); err != nil {
		log.Error("explain now failed", "error", err.Error())
		// Not being written any more: the version reads as it was — explained, or not, and why.
		if err := w.Q.ExplainStopped(context.WithoutCancel(ctx), job.Args.RunID); err != nil {
			log.Error("could not record that it stopped", "error", err.Error())
		}
		return river.JobCancel(err)
	}
	return nil
}
