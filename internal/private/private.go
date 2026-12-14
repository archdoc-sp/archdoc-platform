// Package private serves a private project's documentation to the people who may read it
// (platform-plan §8.4, §8.7): its versions and what was published to it, every file of its site and its
// explanation — each opened with its organisation's key on the way out, never stored in the clear — and,
// for Admins and Owners, its setup, its branches and the organisation's month of AI. Every read passes
// the one door, accounts.Authorize; anyone without access gets the 404 of nothing there.
package private

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cruzambrociogl/archdoc-platform/internal/accounts"
	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/explained"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/seal"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

// Bucket is the private bucket, read.
type Bucket interface {
	GetBytes(ctx context.Context, key string) ([]byte, error)
	List(ctx context.Context, prefix string) ([]string, error)
}

// Reader serves private projects.
type Reader struct {
	Accounts  *accounts.Service
	Q         *queries.Queries
	Vault     *vault.Vault
	Bucket    Bucket
	Allowance *allowance.Allowance
	// What the setup page writes into a workflow.
	URL        string
	Audience   string
	ActionRef  string
	EngineRepo string // owner/name on GitHub; empty means DefaultEngineRepo
	Log        *slog.Logger
	Now        func() time.Time
	// Explain queues Explain now for a version (the worker's build.ExplainWorker); nil where there is no
	// worker to do it, and then no one is offered it.
	// Afresh is Enhance again, on a version explained already.
	Explain func(ctx context.Context, run int64, afresh bool) error
}

// Routes adds the endpoints, under an organisation's project.
func (rd *Reader) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /orgs/{org}/projects/{project}/versions", rd.versions)
	mux.HandleFunc("GET /orgs/{org}/projects/{project}/runs/{id}/data/{file...}", rd.data)
	mux.HandleFunc("GET /orgs/{org}/projects/{project}/runs/{id}/interpretation", rd.interpretation)
	mux.HandleFunc("GET /orgs/{org}/projects/{project}/setup", rd.setup)
	mux.HandleFunc("POST /orgs/{org}/projects/{project}/branches", rd.Accounts.Post(rd.branches))
	mux.HandleFunc("GET /orgs/{org}/projects/{project}/runs/{id}/ai", rd.ai)
	mux.HandleFunc("POST /orgs/{org}/projects/{project}/runs/{id}/explain", rd.Accounts.Post(rd.explainNow))
	mux.HandleFunc("GET /orgs/{org}/ai", rd.month)
	mux.HandleFunc("GET /orgs/{org}/projects/{project}/export", rd.export)
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func notFound(w http.ResponseWriter) {
	reply(w, http.StatusNotFound, map[string]string{"error": "There’s nothing here."})
}

func (rd *Reader) fail(w http.ResponseWriter, what string, err error) {
	rd.Log.Error(what, "error", err.Error())
	reply(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong on archdoc’s side. Try again in a moment."})
}

// project is the request's project as its person may read it, and its repository — or the answer
// already sent: the 404 of nothing there, for no access as for no project.
func (rd *Reader) project(w http.ResponseWriter, r *http.Request) (accounts.Access, queries.Project, *queries.Repository, bool) {
	p, ok := rd.Accounts.Who(r)
	if !ok {
		notFound(w)
		return accounts.Access{}, queries.Project{}, nil, false
	}
	a, pr, ok, err := rd.Accounts.AuthorizeProject(r.Context(), p, r.PathValue("org"), r.PathValue("project"))
	if err != nil {
		rd.fail(w, "authorize", err)
		return a, pr, nil, false
	}
	if !ok {
		notFound(w)
		return a, pr, nil, false
	}
	repo, err := rd.Q.PrivateRepository(r.Context(), &pr.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, pr, nil, true
	}
	if err != nil {
		rd.fail(w, "repository", err)
		return a, pr, nil, false
	}
	return a, pr, &repo, true
}

// GET …/versions → the project's versions, newest first, each with its branch and whether it is
// explained; and, for Admins and Owners, every publish sent to it, refusals included.
func (rd *Reader) versions(w http.ResponseWriter, r *http.Request) {
	a, pr, repo, ok := rd.project(w, r)
	if !ok {
		return
	}
	out := map[string]any{"project": map[string]any{"name": pr.Name, "slug": pr.Slug, "id": pr.PublicID, "provider": pr.Provider,
		"repository": pr.RepoOwner + "/" + pr.RepoName, "repository_id": pr.RepoID, "bound_at": pr.BoundAt, "deleted_at": pr.DeletedAt,
		"other_branches": pr.OtherBranches},
		"organisation": map[string]any{"slug": a.Org.Slug, "name": a.Org.Name, "role": a.Role}, "versions": []any{}}
	def := ""
	if repo != nil {
		if repo.DefaultBranch != nil {
			def = *repo.DefaultBranch
		}
		rows, err := rd.Q.ProjectVersions(r.Context(), repo.ID)
		if err != nil {
			rd.fail(w, "versions", err)
			return
		}
		n := len(rows)
		vs := make([]map[string]any, 0, n)
		for i, v := range rows {
			branch := strings.TrimPrefix(v.Ref, "heads/")
			if v.Ref == "" {
				branch = def
			}
			vs = append(vs, map[string]any{"id": v.ID, "number": n - i, "ref": v.Ref, "branch": branch, "commit": v.CommitSha,
				"created_at": v.FinishedAt, "started_at": v.StartedAt, "engine": v.Engine, "explained": v.Explained,
				"not_explained": v.InterpretationError, "ai_skipped": v.AiSkipped})
		}
		out["versions"] = vs
	}
	out["default_branch"] = def
	ps, err := rd.Q.ProjectPublishes(r.Context(), queries.ProjectPublishesParams{ProjectID: pr.ID, Most: 50})
	if err != nil {
		rd.fail(w, "publishes", err)
		return
	}
	// Each branch's last publish, refused or not — without why, which is Setup's, for Admins and
	// Owners (local-version §15.8): everyone else is told only that it didn't go through.
	last := map[string]any{}
	for _, p := range ps {
		if _, seen := last[p.Branch]; !seen {
			last[p.Branch] = map[string]any{"at": p.At, "refused": p.Outcome == queries.PublishOutcomeRefused}
		}
	}
	out["last_publish"] = last
	if a.Manages() {
		list := make([]map[string]any, 0, len(ps))
		for _, p := range ps {
			list = append(list, map[string]any{"id": p.ID, "at": p.At, "outcome": p.Outcome, "refusal": p.Refusal, "message": p.Message,
				"branch": p.Branch, "commit": p.CommitSha, "sent_by": p.SentBy, "run": p.RunID, "run_status": p.RunStatus,
				"run_error": p.RunError, "same_as": p.SameAs, "finished_at": p.RunFinishedAt, "started_at": p.RunStartedAt,
				"run_phase": p.RunPhase})
		}
		out["publishes"] = list
		run, err := rd.Q.LatestCIRun(r.Context(), pr.ID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			rd.fail(w, "ci run", err)
			return
		}
		if err == nil {
			var latest *time.Time
			if len(ps) > 0 {
				latest = &ps[0].At
			}
			out["ci_run"] = map[string]any{"at": run.At, "failed_at": run.FailedAt, "branch": run.Branch, "commit": run.CommitSha,
				"sent_by": run.SentBy, "link": run.Link, "state": ciRunState(run, latest, rd.now())}
		}
	}
	reply(w, http.StatusOK, out)
}

// SilentAfter is how long a run CI said started may send nothing before the page stops saying it is
// under way: a cancelled run, or Bitbucket's after a failed step, never says so.
const SilentAfter = 30 * time.Minute

// ciRunState is where the latest run CI told of is (decisions, 10 Dec): "arrived" once a publish came
// after it — the publish says the rest; "failed" when it sent no record; "silent" when nothing came for
// SilentAfter; "running" until then.
func ciRunState(run queries.CiRun, latestPublish *time.Time, now time.Time) string {
	switch {
	case latestPublish != nil && !latestPublish.Before(run.At):
		return "arrived"
	case run.FailedAt != nil:
		return "failed"
	case now.Sub(run.At) > SilentAfter:
		return "silent"
	}
	return "running"
}

func (rd *Reader) now() time.Time {
	if rd.Now != nil {
		return rd.Now()
	}
	return time.Now()
}

// version is the request's run as a version of the project, and the organisation's key — or the
// answer already sent.
func (rd *Reader) version(w http.ResponseWriter, r *http.Request) (accounts.Access, queries.Project, queries.PrivateVersionRow, seal.Key, bool) {
	a, pr, repo, ok := rd.project(w, r)
	if !ok {
		return a, pr, queries.PrivateVersionRow{}, seal.Key{}, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || repo == nil {
		notFound(w)
		return a, pr, queries.PrivateVersionRow{}, seal.Key{}, false
	}
	v, err := rd.Q.PrivateVersion(r.Context(), queries.PrivateVersionParams{ID: id, RepositoryID: repo.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return a, pr, v, seal.Key{}, false
	}
	if err != nil {
		rd.fail(w, "version", err)
		return a, pr, v, seal.Key{}, false
	}
	key, err := rd.Vault.Key(r.Context(), a.Org.ID)
	if err != nil {
		rd.fail(w, "key", err)
		return a, pr, v, key, false
	}
	return a, pr, v, key, true
}

// safeFile is a file name the site may hold: anything the engine names an answer by
// (serve.StaticName: "questions@section=1.json", "scene@level=component~app~cmd_api.json"), never a
// way out of the version's own folder — no "..", no leading slash, no backslash, no control character.
func safeFile(file string) bool {
	if file == "" || strings.HasPrefix(file, "/") || strings.Contains(file, "..") || strings.ContainsRune(file, '\\') {
		return false
	}
	for _, r := range file {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// GET …/runs/{id}/data/{file} → one file of the version's site, opened: what the shared app reads,
// as it reads a public version's. Sandboxed, as those are: opened on its own, it runs nothing.
func (rd *Reader) data(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if !safeFile(file) {
		notFound(w)
		return
	}
	_, _, v, key, ok := rd.version(w, r)
	if !ok {
		return
	}
	if v.SiteKey == nil {
		notFound(w)
		return
	}
	k := *v.SiteKey + "data/" + file
	sealed, err := rd.Bucket.GetBytes(r.Context(), k)
	if errors.Is(err, sites.ErrNotFound) {
		notFound(w)
		return
	}
	if err != nil {
		rd.fail(w, "data", err)
		return
	}
	b, err := seal.Open(key, sealed, vault.FileAt(k))
	if err != nil {
		rd.fail(w, "open", err)
		return
	}
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	// Private: kept by no cache between, and asked for again by the browser.
	h.Set("Cache-Control", "private, no-cache")
	h.Set("Content-Type", sites.ContentType(file))
	h.Set("Content-Length", strconv.Itoa(len(b)))
	w.Write(b)
}

// GET …/runs/{id}/interpretation → the version's explanation, opened; or why there is none.
func (rd *Reader) interpretation(w http.ResponseWriter, r *http.Request) {
	_, pr, v, key, ok := rd.version(w, r)
	if !ok {
		return
	}
	if v.SealedInterpretation == nil {
		why := "not explained"
		if v.InterpretationError != nil {
			why = *v.InterpretationError
		}
		reply(w, http.StatusNotFound, map[string]any{"error": why, "ai_skipped": v.AiSkipped})
		return
	}
	b, err := vault.OpenZipped(key, v.SealedInterpretation, vault.InterpretationOf(pr.ID))
	if err != nil {
		rd.fail(w, "open", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Write(explained.Readable(b))
}

// GET …/setup → for Admins and Owners: the workflow files, the project id, and whether it is bound.
func (rd *Reader) setup(w http.ResponseWriter, r *http.Request) {
	a, pr, repo, ok := rd.project(w, r)
	if !ok {
		return
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, map[string]string{"error": "Admins and Owners set a project up."})
		return
	}
	branch := "main"
	if repo != nil && repo.DefaultBranch != nil {
		branch = *repo.DefaultBranch
	}
	s := Setup{ProjectID: pr.PublicID, Branch: branch, URL: rd.URL, Audience: rd.Audience, ActionRef: pinned(rd.ActionRef), EngineRepo: rd.EngineRepo}
	reply(w, http.StatusOK, map[string]any{"project": pr.PublicID, "provider": pr.Provider, "branch": branch, "bound": pr.RepoID != nil,
		"repository_id": pr.RepoID, "bound_at": pr.BoundAt, "repository": pr.RepoOwner + "/" + pr.RepoName,
		"url": rd.URL, "audience": rd.Audience, "workflows": s.Workflows()})
}

var branchName = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,100}$`)

// POST …/branches {"branches": [...]} → the other branches that publish, beside the default.
func (rd *Reader) branches(w http.ResponseWriter, r *http.Request) {
	a, pr, repo, ok := rd.project(w, r)
	if !ok {
		return
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, map[string]string{"error": "Admins and Owners choose which branches publish."})
		return
	}
	if pr.DeletedAt != nil {
		reply(w, http.StatusConflict, map[string]string{"error": "Nothing can change while " + pr.Name + " is deleted."})
		return
	}
	var in struct {
		Branches []string `json:"branches"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&in); err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "The request could not be read."})
		return
	}
	def := ""
	if repo != nil && repo.DefaultBranch != nil {
		def = *repo.DefaultBranch
	}
	var keep []string
	for _, b := range in.Branches {
		b = strings.TrimSpace(b)
		if b == "" || b == def || slicesContains(keep, b) {
			continue
		}
		if !branchName.MatchString(b) || strings.Contains(b, "..") {
			reply(w, http.StatusBadRequest, map[string]string{"error": "“" + b + "” isn’t a branch name."})
			return
		}
		keep = append(keep, b)
	}
	if len(keep) > 20 {
		reply(w, http.StatusBadRequest, map[string]string{"error": "At most twenty other branches publish."})
		return
	}
	if keep == nil {
		keep = []string{}
	}
	if err := rd.Q.SetOtherBranches(r.Context(), queries.SetOtherBranchesParams{ID: pr.ID, OtherBranches: keep}); err != nil {
		rd.fail(w, "branches", err)
		return
	}
	detail := "only the default branch"
	if len(keep) > 0 {
		detail = "also " + strings.Join(keep, ", ")
	}
	rd.Accounts.Audit(r.Context(), a, "projects", "changed which branches of "+pr.Name+" publish", detail)
	reply(w, http.StatusOK, map[string]any{"branches": keep})
}

// GET /orgs/{org}/ai → the organisation's month of AI, for Admins and Owners: no amount shows to anyone
// else (accounts-design §2).
func (rd *Reader) month(w http.ResponseWriter, r *http.Request) {
	p, ok := rd.Accounts.Who(r)
	if !ok {
		notFound(w)
		return
	}
	a, ok, err := rd.Accounts.Authorize(r.Context(), p, r.PathValue("org"))
	if err != nil {
		rd.fail(w, "authorize", err)
		return
	}
	if !ok {
		notFound(w)
		return
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, map[string]string{"error": "Admins and Owners see what the AI costs."})
		return
	}
	m, err := rd.Allowance.Month(r.Context(), a.Org.ID)
	if err != nil {
		rd.fail(w, "month", err)
		return
	}
	reply(w, http.StatusOK, m)
}

func slicesContains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// GET …/runs/{id}/ai → what the AI did with a version, for Enhance with AI's button on the platform
// (docs/local-version.md §15.5, §15.8): explained, being written, not explained and why, or failed — and,
// for Admins and Owners, the month in one line and whether they may Explain now. What it wrote, the app
// counts from the version's model and explanation.
func (rd *Reader) ai(w http.ResponseWriter, r *http.Request) {
	a, pr, v, _, ok := rd.version(w, r)
	if !ok {
		return
	}
	state := "failed"
	switch {
	case v.AiQueuedAt != nil: // asked for — or, explained already, asked for again
		state = "running"
	case v.SealedInterpretation != nil:
		state = "enhanced"
	case v.AiSkipped != nil:
		state = *v.AiSkipped // "month" or "paused"
	case v.InterpretationError == nil:
		state = "running" // published, its explanation not recorded yet
	}
	out := map[string]any{"state": state, "models": v.AiModels, "at": v.FinishedAt, "why": v.InterpretationError, "cost": explained.Dollars(v.AiCost)}
	if a.Manages() && rd.Allowance != nil {
		month, err := rd.Allowance.Month(r.Context(), pr.OrganisationID)
		if err != nil {
			rd.fail(w, "the month", err)
			return
		}
		out["month"] = map[string]any{"spent": month.Spent, "limit": month.Limit, "used_up": month.UsedUp, "resets": month.Resets,
			"paused_until": month.Paused}
		ans, err := rd.Allowance.Explanation(r.Context(), pr.OrganisationID)
		if err != nil {
			rd.fail(w, "the allowance", err)
			return
		}
		out["can_explain"] = rd.Explain != nil && ans.OK() && (state == "not_asked" || state == "failed" || state == "month" || state == "paused")
		out["can_again"] = rd.Explain != nil && ans.OK() && state == "enhanced"
		if !ans.OK() {
			out["back"] = ans.Back
		}
	}
	reply(w, http.StatusOK, out)
}

// POST …/runs/{id}/explain → Explain now: for Admins and Owners, on a version no one has asked for yet, or the AI skipped or failed on,
// as the month allows; the worker writes its descriptions, parts and the whole system. 202, then the
// version reads as being written until it is done. {"again": true} is Enhance again, on a version
// explained already: everything asked anew, what it writes replacing what is there.
func (rd *Reader) explainNow(w http.ResponseWriter, r *http.Request) {
	a, pr, v, _, ok := rd.version(w, r)
	if !ok {
		return
	}
	var ask struct {
		Again bool `json:"again"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&ask); err != nil && !errors.Is(err, io.EOF) {
			reply(w, http.StatusBadRequest, map[string]string{"error": "the request could not be read"})
			return
		}
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, map[string]string{"error": "An Admin or Owner can explain it now."})
		return
	}
	if rd.Explain == nil {
		reply(w, http.StatusConflict, map[string]string{"error": "explaining isn’t possible here"})
		return
	}
	switch {
	case v.AiQueuedAt != nil:
		reply(w, http.StatusConflict, map[string]string{"error": "this version is being explained already"})
		return
	case v.SealedInterpretation != nil && !ask.Again:
		reply(w, http.StatusConflict, map[string]string{"error": "this version is explained already — Enhance again asks anew"})
		return
	case v.SealedInterpretation == nil && ask.Again:
		ask.Again = false // nothing to ask again: explained as it is
	}
	if rd.Allowance != nil {
		ans, err := rd.Allowance.Explanation(r.Context(), pr.OrganisationID)
		if err != nil {
			rd.fail(w, "the allowance", err)
			return
		}
		if !ans.OK() {
			reply(w, http.StatusConflict, map[string]string{"error": rd.Allowance.Words(ans.Reason, a.Org.Name, ans.Back)})
			return
		}
	}
	if err := rd.Q.QueueExplain(r.Context(), v.ID); err != nil {
		rd.fail(w, "queue", err)
		return
	}
	if err := rd.Explain(r.Context(), v.ID, ask.Again); err != nil {
		rd.fail(w, "queue", err)
		return
	}
	reply(w, http.StatusAccepted, map[string]any{"queued": true})
}
