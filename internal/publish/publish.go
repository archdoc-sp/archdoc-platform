// Package publish is where a private repository's documentation arrives (platform-plan §8.5): the
// customer's CI sends the record archdoc made of its own checkout, with a token its provider issued for
// that run. The token proves which repository and branch it comes from; the project it names must be
// bound to that repository, or — unbound — name it, which binds it. The record is read strictly, sealed
// with the organisation's key, and a job builds the version from it.
//
// Every refusal says what happened and what to do, printed in the CI log; one that can be tied to a
// project is also kept for its Versions page, and the first in a row is emailed to its Admins and
// Owners.
package publish

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/limit"
	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

// Sizes, from the largest records measured: Immich's is 2.5 MB, 0.23 MB gzipped.
const (
	MaxSent   = 8 << 20  // the gzipped body
	MaxRecord = 25 << 20 // the record, decompressed
)

// Config is what the API gives the endpoint.
type Config struct {
	// Audience is what a token must be made for: archdoc's own, which the setup page writes.
	Audience string
	// Extra issuers, for the tests and local development only.
	Extra  []Issuer
	Vault  *vault.Vault
	Mail   mail.Sender
	AppURL string
	Now    func() time.Time
	Log    *slog.Logger
	// HTTP fetches the issuers' keys; nil is a client of its own.
	HTTP *http.Client
	// PerProject is how many publishes one project takes in ten minutes; 0 is 30.
	PerProject int
}

// Publisher takes publishes.
type Publisher struct {
	cfg    Config
	db     *pgxpool.Pool
	q      *queries.Queries
	tokens *tokens
	river  *river.Client[pgx.Tx]
	// So many publishes to one project in ten minutes.
	perProject *limit.PerAddress
}

// New is the endpoint over db.
func New(db *pgxpool.Pool, cfg Config) (*Publisher, error) {
	if cfg.Audience == "" {
		return nil, errors.New("publish: no audience")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	client, err := river.NewClient(riverpgxv5.New(db), &river.Config{})
	if err != nil {
		return nil, err
	}
	return &Publisher{cfg: cfg, db: db, q: queries.New(db), river: client,
		tokens:     &tokens{audience: cfg.Audience, extra: cfg.Extra, now: cfg.Now, client: cfg.HTTP, providers: map[string]*oidc.Provider{}},
		perProject: &limit.PerAddress{N: cmp.Or(cfg.PerProject, 30), Window: 10 * time.Minute}}, nil
}

// Routes adds POST /publish?project=prj_…, and the two notices a run sends without a record:
// /publish/started and /publish/failed.
func (p *Publisher) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /publish", p.publish)
	mux.HandleFunc("POST /publish/started", p.notice)
	mux.HandleFunc("POST /publish/failed", p.notice)
}

// Answer is what the CI is told, and prints.
type Answer struct {
	Outcome string `json:"outcome"` // accepted, same, refused; noted, for a notice
	Refusal string `json:"refusal,omitempty"`
	Message string `json:"message"`
	Todo    string `json:"what_to_do,omitempty"`
	Run     int64  `json:"run,omitempty"`
	Project string `json:"project,omitempty"`
}

func reply(w http.ResponseWriter, code int, a Answer) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(a)
}

func (p *Publisher) publish(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := r.URL.Query().Get("project")
	refuse := func(no *Refusal, pr *queries.ProjectByPublicIDRow, ci CI) {
		// Never the token or the record: only what was decided, and about what.
		p.cfg.Log.Info("publish refused", "project", projectID, "refusal", no.Code, "repository", ci.Path, "branch", ci.Branch)
		if pr != nil && !no.LogOnly {
			p.keepRefusal(context.WithoutCancel(ctx), *pr, no, ci)
		}
		reply(w, no.Status, Answer{Outcome: "refused", Refusal: no.Code, Message: no.Message, Todo: no.Todo, Project: projectID})
	}

	// 1. Size, before anything is read.
	if r.ContentLength > MaxSent {
		refuse(tooLarge(megabytes(r.ContentLength)+" gzipped", megabytes(MaxSent)+" gzipped"), nil, CI{})
		return
	}
	pr, ci, ok := p.admit(w, r, projectID, "", refuse)
	if !ok {
		return
	}
	// 5. The record: decompressed within its limit, then read as strictly as the engine reads one.
	zr, err := gzip.NewReader(io.LimitReader(r.Body, MaxSent+1))
	if err != nil {
		refuse(unreadable("it isn’t gzipped"), &pr, ci)
		return
	}
	b, err := io.ReadAll(io.LimitReader(zr, MaxRecord+1))
	if err != nil {
		refuse(unreadable("its gzip is broken"), &pr, ci)
		return
	}
	if len(b) > MaxRecord {
		refuse(tooLarge("over "+megabytes(MaxRecord), megabytes(MaxRecord)), &pr, ci)
		return
	}
	rec, err := archdoc.ReadRecord(bytes.NewReader(b))
	switch {
	case errors.Is(err, archdoc.ErrRecordTooOld):
		refuse(tooOld(), &pr, ci)
		return
	case errors.Is(err, archdoc.ErrRecordTooNew):
		refuse(tooNew(), &pr, ci)
		return
	case err != nil:
		refuse(unreadable(firstLine(err.Error())), &pr, ci)
		return
	}
	// The record names its commit, perhaps abbreviated; the token, where it gives one, in full — and it
	// must be the same commit: a record of another run is not this run's to send.
	commit := rec.Commit
	if ci.Commit != "" {
		if len(rec.Commit) < 7 || !strings.HasPrefix(strings.ToLower(ci.Commit), strings.ToLower(rec.Commit)) {
			refuse(unreadable(fmt.Sprintf("it is of commit %s, and this run is of %s", short(rec.Commit), short(ci.Commit))), &pr, ci)
			return
		}
		commit = strings.ToLower(ci.Commit)
	}
	run, sameRun, err := p.take(ctx, pr, ci, rec, commit)
	if err != nil {
		p.fail(w, "take", err)
		return
	}
	if sameRun {
		p.keep(ctx, pr, "same", nil, fmt.Sprintf("%s at %s was published before: nothing new to build.", ci.Branch, short(commit)), ci, commit, &run)
		reply(w, http.StatusOK, Answer{Outcome: "same", Run: run, Project: pr.PublicID,
			Message: fmt.Sprintf("%s at %s was published before: nothing new to build.", ci.Branch, short(commit))})
		return
	}
	p.cfg.Log.Info("publish accepted", "project", pr.PublicID, "run", run, "branch", ci.Branch, "commit", short(commit))
	reply(w, http.StatusAccepted, Answer{Outcome: "accepted", Run: run, Project: pr.PublicID,
		Message: fmt.Sprintf("Received %s at %s. archdoc builds its documentation now: %s/o/%s/%s", ci.Branch, short(commit), p.cfg.AppURL, pr.OrganisationSlug, pr.Slug)})
}

// notice takes what a run says without a record (decisions, 10 Dec): that it started — from a job of
// its own at the start of the run — or that it sent none, its generate having failed. archdoc can't
// see CI start, only what CI sends; this is what lets the setup page show a run from its start. The
// same checks as a publish, the token spent the same way; a refusal is only the CI's to print — the
// publish that follows is refused the same way, and that one is kept — and it binds nothing.
func (p *Publisher) notice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	projectID := r.URL.Query().Get("project")
	failed := strings.HasSuffix(r.URL.Path, "/failed")
	refuse := func(no *Refusal, _ *queries.ProjectByPublicIDRow, ci CI) {
		p.cfg.Log.Info("notice refused", "project", projectID, "refusal", no.Code, "repository", ci.Path, "branch", ci.Branch)
		reply(w, no.Status, Answer{Outcome: "refused", Refusal: no.Code, Message: no.Message, Todo: no.Todo, Project: projectID})
	}
	pr, ci, ok := p.admit(w, r, projectID, " notice", refuse)
	if !ok {
		return
	}
	now := p.cfg.Now()
	// A token that names no run — none of the three's does today — is still one run: its own.
	key := cmp.Or(ci.RunKey, "token:"+ci.TokenID)
	params := queries.NoteCIRunParams{ProjectID: pr.ID, RunKey: key, At: now, Branch: ci.Branch, CommitSha: strings.ToLower(ci.Commit),
		SentBy: ci.SentBy, Link: ci.RunLink}
	if failed {
		params.FailedAt = &now
	}
	if err := p.q.NoteCIRun(ctx, params); err != nil {
		p.fail(w, "notice", err)
		return
	}
	if err := p.q.PruneCIRuns(ctx, queries.PruneCIRunsParams{ProjectID: pr.ID, Before: now.Add(-7 * 24 * time.Hour)}); err != nil {
		p.cfg.Log.Error("could not prune the project's runs", "error", err.Error())
	}
	at := ci.Branch
	if ci.Commit != "" {
		at += " at " + short(ci.Commit)
	}
	// Before its first publish the project's setup page waits for it; after, its Versions page.
	page := fmt.Sprintf("%s/o/%s/%s/setup", p.cfg.AppURL, pr.OrganisationSlug, pr.Slug)
	if pr.RepoID != nil {
		page = fmt.Sprintf("%s/o/%s/%s/versions", p.cfg.AppURL, pr.OrganisationSlug, pr.Slug)
	}
	message := fmt.Sprintf("Noted: the run of %s started. The project's page shows it until its record arrives: %s", at, page)
	if failed {
		message = fmt.Sprintf("Noted: the run of %s sent no record. The project's page says so: %s", at, page)
	}
	p.cfg.Log.Info("notice noted", "project", pr.PublicID, "failed", failed, "branch", ci.Branch, "commit", short(ci.Commit))
	reply(w, http.StatusOK, Answer{Outcome: "noted", Message: message, Project: pr.PublicID})
}

// admit runs the checks every request from CI passes, in §8.5's order — a token, its issuer, signature
// and audience; the project it names; its rate; the repository, and binding's rule; the token's expiry
// and single use; the project not deleted; the branch — and refuses, through refuse, the first that
// fails. kind keeps a rate of its own: "" for publishes, " notice" for notices.
func (p *Publisher) admit(w http.ResponseWriter, r *http.Request, projectID, kind string,
	refuse func(*Refusal, *queries.ProjectByPublicIDRow, CI)) (pr queries.ProjectByPublicIDRow, ci CI, ok bool) {
	ctx := r.Context()
	raw, err := bearer(r)
	if err != nil {
		refuse(&Refusal{"token", http.StatusUnauthorized, "The publish carried no token.",
			"Ask the CI for an OIDC token, as the setup page’s workflow does, and send it in Authorization.", true}, nil, CI{})
		return pr, ci, false
	}
	// 2. The token: its issuer, its signature, its audience.
	ci, no := p.tokens.verify(ctx, raw)
	if no != nil {
		refuse(no, nil, CI{})
		return pr, ci, false
	}
	// 3. The project — needed from here on, to show a refusal to the project it was meant for.
	pr, err = p.q.ProjectByPublicID(ctx, projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		refuse(noProject(projectID), nil, ci)
		return pr, ci, false
	}
	if err != nil {
		p.fail(w, "project", err)
		return pr, ci, false
	}
	if !p.perProject.AllowKey(pr.PublicID + kind) {
		refuse(tooMany(), nil, ci)
		return pr, ci, false
	}
	// A token from another repository proves nothing about this project's: only from here does a
	// refusal reach the project's page.
	bound := pr.RepoID != nil
	same := ci.Provider == string(pr.Provider) && ((bound && *pr.RepoID == ci.RepoID) ||
		(!bound && (strings.EqualFold(ci.Path, pr.RepoOwner+"/"+pr.RepoName) || (ci.Provider == "bitbucket" && strings.EqualFold(ci.Path, pr.RepoOwner)))))
	if !same {
		refuse(anotherRepository(repoName(pr), sentFrom(ci)), &pr, ci)
		return pr, ci, false
	}
	// One repository, one project: an unbound project can't take a repository another one has.
	if !bound {
		if other, err := p.q.ProjectBoundTo(ctx, queries.ProjectBoundToParams{Provider: pr.Provider, RepoID: &ci.RepoID}); err == nil && other.ID != pr.ID {
			refuse(repositoryTaken(sentFrom(ci)), &pr, ci)
			return pr, ci, false
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			p.fail(w, "binding", err)
			return pr, ci, false
		}
	}
	// The token's expiry, and its single use.
	if !p.cfg.Now().Before(ci.Expires) {
		refuse(expired(), &pr, ci)
		return pr, ci, false
	}
	if n, err := p.q.SpendToken(ctx, queries.SpendTokenParams{Issuer: ci.Issuer, TokenID: ci.TokenID, ExpiresAt: ci.Expires}); err != nil {
		p.fail(w, "token", err)
		return pr, ci, false
	} else if n == 0 {
		refuse(replayed(), &pr, ci)
		return pr, ci, false
	}
	if pr.DeletedAt != nil {
		refuse(deletedProject(pr.Name), &pr, ci)
		return pr, ci, false
	}
	// 4. The branch: the default — the first publish's — or one the project names. Never a tag or a
	// pull request.
	if ci.Branch == "" {
		refuse(notABranch(ci.Ref), &pr, ci)
		return pr, ci, false
	}
	repo, err := p.q.PrivateRepository(ctx, &pr.ID)
	hasRepo := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		p.fail(w, "repository", err)
		return pr, ci, false
	}
	def := ci.Branch
	if hasRepo && repo.DefaultBranch != nil {
		def = *repo.DefaultBranch
	}
	if ci.Branch != def && !contains(pr.OtherBranches, ci.Branch) {
		refuse(branchRefused(ci.Branch, def), &pr, ci)
		return pr, ci, false
	}
	return pr, ci, true
}

// take binds the project if it is not yet, and keeps the record sealed with a run to build it — or
// finds this commit of this branch taken before.
func (p *Publisher) take(ctx context.Context, pr queries.ProjectByPublicIDRow, ci CI, rec *archdoc.Record, commit string) (int64, bool, error) {
	key, err := p.cfg.Vault.Key(ctx, pr.OrganisationID)
	if err != nil {
		return 0, false, err
	}
	body, err := json.Marshal(rec)
	if err != nil {
		return 0, false, err
	}
	sealed, err := vault.SealZipped(key, body, vault.RecordOf(pr.ID))
	if err != nil {
		return 0, false, err
	}
	now := p.cfg.Now()
	var run int64
	same := false
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		q := p.q.WithTx(tx)
		if pr.RepoID == nil {
			if _, err := q.BindProject(ctx, queries.BindProjectParams{ID: pr.ID, RepoID: &ci.RepoID, Now: &now}); err != nil {
				return err
			}
			kind := map[string]string{"github": "id", "gitlab": "id", "bitbucket": "UUID"}[ci.Provider]
			if err := q.AddAudit(ctx, queries.AddAuditParams{OrganisationID: pr.OrganisationID, ActorName: "CI", Kind: "projects",
				Action: "bound " + pr.Name + " to its repository", Detail: repoName(pr) + " · " + kind + " " + ci.RepoID + " · by its first publish", Now: now}); err != nil {
				return err
			}
		}
		branch := ci.Branch
		repo, err := q.EnsurePrivateRepository(ctx, queries.EnsurePrivateRepositoryParams{Host: hostOf(ci.Provider), Owner: pr.RepoOwner, Name: pr.RepoName,
			ProjectID: &pr.ID, DefaultBranch: &branch})
		if err != nil {
			return err
		}
		if err := q.LockRepository(ctx, repo.ID); err != nil {
			return err
		}
		ref := ""
		if repo.DefaultBranch != nil && ci.Branch != *repo.DefaultBranch {
			ref = "heads/" + ci.Branch
		}
		if id, err := q.RunAtCommit(ctx, queries.RunAtCommitParams{RepositoryID: repo.ID, Ref: ref, CommitSha: &commit}); err == nil {
			run, same = id, true
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		engine := rec.Engine
		if run, err = q.InsertPrivateRun(ctx, queries.InsertPrivateRunParams{RepositoryID: repo.ID, Ref: ref, CommitSha: &commit,
			Engine: &engine, SealedRecord: sealed, Now: now}); err != nil {
			return err
		}
		if _, err := q.AddPublish(ctx, queries.AddPublishParams{ProjectID: pr.ID, At: now, Outcome: queries.PublishOutcomeAccepted,
			Message: "Received; building.", Branch: ci.Branch, CommitSha: commit, SentBy: ci.SentBy, RunID: &run}); err != nil {
			return err
		}
		_, err = p.river.InsertTx(ctx, tx, jobs.Build{RunID: run}, nil)
		return err
	})
	return run, same, err
}

// keep records a publish on its project's page.
func (p *Publisher) keep(ctx context.Context, pr queries.ProjectByPublicIDRow, outcome string, refusal *string, message string, ci CI, commit string, run *int64) {
	if _, err := p.q.AddPublish(ctx, queries.AddPublishParams{ProjectID: pr.ID, At: p.cfg.Now(), Outcome: queries.PublishOutcome(outcome),
		Refusal: refusal, Message: message, Branch: ci.Branch, CommitSha: commit, SentBy: ci.SentBy, RunID: run}); err != nil {
		p.cfg.Log.Error("could not keep the publish", "error", err.Error())
	}
}

// keepRefusal shows a refusal on its project's page, and, when the publish before it was not refused
// too, emails the project's Admins and Owners.
func (p *Publisher) keepRefusal(ctx context.Context, pr queries.ProjectByPublicIDRow, no *Refusal, ci CI) {
	last, err := p.q.LastPublish(ctx, pr.ID)
	first := err != nil || last != queries.PublishOutcomeRefused
	code := no.Code
	p.keep(ctx, pr, "refused", &code, no.Message+" "+no.Todo, ci, ci.Commit, nil)
	if !first || p.cfg.Mail == nil {
		return
	}
	managers, err := p.q.TellAboutProject(ctx, queries.TellAboutProjectParams{OrganisationID: pr.OrganisationID, ProjectID: pr.ID, Kind: "refused"})
	if err != nil {
		p.cfg.Log.Error("could not find who to tell", "error", err.Error())
		return
	}
	link := fmt.Sprintf("%s/o/%s/%s/versions", p.cfg.AppURL, pr.OrganisationSlug, pr.Slug)
	for _, m := range managers {
		msg := mail.Message{To: m.Email, Subject: "A publish to " + pr.Name + " was refused",
			Text: "A publish to " + pr.Name + ", in " + pr.OrganisationName + ", was refused.\n\n" + no.Message + "\n\nWhat to do: " + no.Todo + "\n\n" +
				"The project's versions: " + link + "\n\n" +
				"You get this as an Admin or Owner of " + pr.OrganisationName + ", once for each run of refusals: the next comes only after a publish succeeds.\n" +
				"Stop these emails: " + p.cfg.AppURL + "/account/emails\n"}
		if err := p.cfg.Mail.Send(ctx, msg); err != nil {
			p.cfg.Log.Error("could not email a refusal", "error", err.Error())
		}
	}
}

func (p *Publisher) fail(w http.ResponseWriter, what string, err error) {
	p.cfg.Log.Error("publish", "step", what, "error", err.Error())
	reply(w, http.StatusInternalServerError, Answer{Outcome: "refused", Refusal: "error", Message: "Something went wrong on archdoc’s side; nothing was stored.",
		Todo: "Run the job again in a few minutes."})
}

func hostOf(provider string) string {
	return map[string]string{"github": "github.com", "gitlab": "gitlab.com", "bitbucket": "bitbucket.org"}[provider]
}

func repoName(pr queries.ProjectByPublicIDRow) string {
	return hostOf(string(pr.Provider)) + "/" + pr.RepoOwner + "/" + pr.RepoName
}

func sentFrom(ci CI) string {
	if ci.Provider == "bitbucket" {
		return "a repository of the Bitbucket workspace " + ci.Path
	}
	return hostOf(ci.Provider) + "/" + ci.Path
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func megabytes(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// Explain queues Explain now for a private version (build.ExplainWorker); afresh, Enhance again.
func (p *Publisher) Explain(ctx context.Context, run int64, afresh bool) error {
	_, err := p.river.Insert(ctx, jobs.Explain{RunID: run, Afresh: afresh}, nil)
	return err
}
