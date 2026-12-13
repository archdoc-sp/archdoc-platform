package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/oidctest"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/recordtest"
	"github.com/cruzambrociogl/archdoc-platform/internal/seal"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

const aud = "archdoc-test"

const commitA = "0123456789abcdef0123456789abcdef01234567"
const commitB = "89abcdef0123456789abcdef0123456789abcdef"

type world struct {
	t                 *testing.T
	db                *pgxpool.Pool
	q                 *queries.Queries
	api               *httptest.Server
	gh, gl, bb, other *oidctest.Issuer
	out               *mail.Outbox
	org               queries.Organisation
	now               time.Time
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, db: testdb.New(t), out: &mail.Outbox{}, now: time.Now()}
	w.q = queries.New(w.db)
	w.gh, w.gl, w.bb, w.other = oidctest.Start(t), oidctest.Start(t), oidctest.Start(t), oidctest.Start(t)
	master, _ := seal.NewKey()
	p, err := New(w.db, Config{Audience: aud, AppURL: "https://app.archdoc.test", Vault: &vault.Vault{Master: master, Q: w.q}, Mail: w.out,
		Extra: []Issuer{{w.gh.URL, "github"}, {w.gl.URL, "gitlab"}, {w.bb.URL, "bitbucket"}},
		Now:   func() time.Time { return w.now }, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	p.Routes(mux)
	w.api = httptest.NewServer(mux)
	t.Cleanup(w.api.Close)
	ctx := context.Background()
	w.org, _ = w.q.CreateOrganisation(ctx, queries.CreateOrganisationParams{Name: "Acme Labs", Slug: "acme-labs", Now: w.now})
	u, _ := w.q.CreateUser(ctx, queries.CreateUserParams{Name: "Ana Ruiz", Email: "ana@acme.dev", Now: w.now})
	w.q.AddMember(ctx, queries.AddMemberParams{OrganisationID: w.org.ID, UserID: u.ID, Role: queries.OrgRoleOwner, Now: w.now})
	return w
}

func (w *world) project(slug, provider, owner, name string) queries.Project {
	p, err := w.q.CreateProject(context.Background(), queries.CreateProjectParams{PublicID: "prj_" + slug, OrganisationID: w.org.ID, Name: slug, Slug: slug,
		Provider: queries.RepoProvider(provider), RepoOwner: owner, RepoName: name, Now: w.now})
	if err != nil {
		w.t.Fatal(err)
	}
	return p
}

type answer struct {
	code int
	Answer
}

func (w *world) send(project, token string, body []byte) answer {
	w.t.Helper()
	req, _ := http.NewRequest(http.MethodPost, w.api.URL+"/publish?project="+project, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/gzip")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	var a answer
	a.code = res.StatusCode
	json.NewDecoder(res.Body).Decode(&a.Answer)
	return a
}

func (a answer) want(t *testing.T, code int, outcome, refusal, what string) answer {
	t.Helper()
	if a.code != code || a.Outcome != outcome || a.Refusal != refusal {
		t.Errorf("%s: %d %s/%s %q — want %d %s/%s", what, a.code, a.Outcome, a.Refusal, a.Message, code, outcome, refusal)
	}
	if outcome == "refused" && (a.Message == "" || a.Todo == "") {
		t.Errorf("%s: a refusal must say what happened and what to do: %+v", what, a.Answer)
	}
	return a
}

func (w *world) publishes(project int64) []queries.ProjectPublishesRow {
	rows, err := w.q.ProjectPublishes(context.Background(), queries.ProjectPublishesParams{ProjectID: project, Most: 100})
	if err != nil {
		w.t.Fatal(err)
	}
	return rows
}

// The first publish from the repository a project names binds it to that repository's id, its branch
// the default; the record is kept sealed — nothing of it in the clear — with a run to build it, in one
// transaction with its job. The same commit again is one version.
func TestAPublishBindsAndIsKeptSealed(t *testing.T) {
	w := newWorld(t)
	pr := w.project("shop", "github", "acme-labs", "shop")
	rec := recordtest.Record(t, commitA, "api", "db")
	a := w.send("prj_shop", w.gh.Mint(oidctest.GitHub(aud, "Acme-Labs/shop", "701458223", "main", commitA)), recordtest.Gzip(rec))
	a.want(t, http.StatusAccepted, "accepted", "", "the first publish")
	if !strings.Contains(a.Message, "/o/acme-labs/shop") {
		t.Errorf("the CI isn't told where to read it: %q", a.Message)
	}
	ctx := context.Background()
	bound, _ := w.q.ProjectByPublicID(ctx, "prj_shop")
	if bound.RepoID == nil || *bound.RepoID != "701458223" || bound.BoundAt == nil {
		t.Fatalf("not bound: %+v", bound)
	}
	repo, err := w.q.PrivateRepository(ctx, &pr.ID)
	if err != nil || repo.DefaultBranch == nil || *repo.DefaultBranch != "main" || repo.Visibility != queries.VisibilityPrivate {
		t.Fatalf("the project's repository: %+v, %v", repo, err)
	}
	var sealed []byte
	var model *[]byte
	var jobs int
	w.db.QueryRow(ctx, `SELECT sealed_record, model FROM runs WHERE id = $1`, a.Run).Scan(&sealed, &model)
	w.db.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = 'build'`).Scan(&jobs)
	if len(sealed) == 0 || model != nil || jobs != 1 {
		t.Fatalf("the run: %d sealed bytes, model %v, %d build jobs", len(sealed), model, jobs)
	}
	if bytes.Contains(sealed, []byte("shop")) || bytes.Contains(sealed, []byte(commitA)) {
		t.Error("the sealed record carries its content in the clear")
	}
	var audit string
	w.db.QueryRow(ctx, `SELECT action || ' · ' || detail FROM audit WHERE kind = 'projects'`).Scan(&audit)
	if audit != "bound shop to its repository · github.com/acme-labs/shop · id 701458223 · by its first publish" {
		t.Errorf("the audit log: %q", audit)
	}

	again := w.send("prj_shop", w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA)), recordtest.Gzip(rec))
	again.want(t, http.StatusOK, "same", "", "the same commit again")
	if again.Run != a.Run {
		t.Errorf("the same commit made run %d, not %d", again.Run, a.Run)
	}
	// Bound, the repository's id is what counts: renamed, it still publishes.
	w.send("prj_shop", w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop-renamed", "701458223", "main", commitB)), recordtest.Gzip(recordtest.Record(t, commitB, "api")))
	if got := w.publishes(pr.ID); len(got) != 3 || got[0].Outcome != queries.PublishOutcomeAccepted || got[1].Outcome != queries.PublishOutcomeSame {
		t.Errorf("the publishes: %+v", got)
	}
}

// Every refusal of §8.5, in its order, each with what to do; the ones that prove nothing about the
// project stay in the CI log, the others reach its page, and the first in a row its Admins' and
// Owners' email.
func TestEveryRefusal(t *testing.T) {
	w := newWorld(t)
	pr := w.project("shop", "github", "acme-labs", "shop")
	rec := recordtest.Record(t, commitA, "api", "db")
	body := recordtest.Gzip(rec)
	tok := func(c map[string]any) string { return w.gh.Mint(c) }
	ours := func() map[string]any { return oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA) }

	// Size, before anything is read.
	big := make([]byte, MaxSent+1)
	w.send("prj_shop", tok(ours()), big).want(t, http.StatusRequestEntityTooLarge, "refused", "too_large", "too large")
	// The token: none, another issuer, forged, made for someone else.
	w.send("prj_shop", "", body).want(t, http.StatusUnauthorized, "refused", "token", "no token")
	w.send("prj_shop", w.other.Mint(ours()), body).want(t, http.StatusUnauthorized, "refused", "issuer", "another issuer")
	w.send("prj_shop", w.gh.Forge(ours()), body).want(t, http.StatusUnauthorized, "refused", "signature", "a token GitHub didn't sign")
	other := ours()
	other["aud"] = "https://vault.example.com"
	w.send("prj_shop", tok(other), body).want(t, http.StatusUnauthorized, "refused", "audience", "a token for someone else")
	w.send("prj_nothing", tok(ours()), body).want(t, http.StatusNotFound, "refused", "project", "no such project")
	if got := w.publishes(pr.ID); len(got) != 0 {
		t.Fatalf("a refusal that proves nothing reached the project's page: %+v", got)
	}
	if n := len(w.out.Sent()); n != 0 {
		t.Fatalf("%d emails for refusals that prove nothing", n)
	}

	// Another repository: on the page, and emailed to the Owner — once in a row.
	w.send("prj_shop", tok(oidctest.GitHub(aud, "mallory/shop", "999", "main", commitA)), body).want(t, http.StatusForbidden, "refused", "repository", "another repository")
	if m, ok := w.out.Last("ana@acme.dev"); !ok || m.Subject != "A publish to shop was refused" || !strings.Contains(m.Text, "/o/acme-labs/shop/versions") {
		t.Errorf("the refusal's email: %+v", m)
	}
	gone := ours()
	gone["exp"] = time.Now().Add(-time.Minute).Unix()
	w.send("prj_shop", tok(gone), body).want(t, http.StatusUnauthorized, "refused", "expired", "an expired token")
	if n := len(w.out.Sent()); n != 1 {
		t.Errorf("%d emails for two refusals in a row, want 1", n)
	}
	once := tok(ours())
	w.send("prj_shop", once, body).want(t, http.StatusAccepted, "accepted", "", "binds")
	w.send("prj_shop", once, body).want(t, http.StatusUnauthorized, "refused", "replayed", "a token used twice")
	if n := len(w.out.Sent()); n != 2 {
		t.Errorf("after a publish succeeded, the next refusal is emailed again: %d emails", n)
	}
	// Bound now: another repository's id, even under the project's name, is refused.
	w.send("prj_shop", tok(oidctest.GitHub(aud, "acme-labs/shop", "123", "main", commitA)), body).want(t, http.StatusForbidden, "refused", "repository", "the name, another id")

	// The branch: the default publishes; another only when named; a tag never.
	feat := oidctest.GitHub(aud, "acme-labs/shop", "701458223", "feature", commitA)
	w.send("prj_shop", tok(feat), body).want(t, http.StatusConflict, "refused", "branch", "another branch")
	tag := ours()
	tag["ref"], tag["ref_type"] = "refs/tags/v1", "tag"
	w.send("prj_shop", tok(tag), body).want(t, http.StatusConflict, "refused", "branch", "a tag")
	w.q.SetOtherBranches(context.Background(), queries.SetOtherBranchesParams{ID: pr.ID, OtherBranches: []string{"feature"}})
	w.send("prj_shop", tok(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "feature", commitA)), body).want(t, http.StatusAccepted, "accepted", "", "a branch named")

	// The record: too old, too new, a field archdoc doesn't write, not gzipped, another commit's.
	edit := func(f func(map[string]any)) []byte { return recordtest.Gzip(recordtest.Edit(t, rec, f)) }
	w.send("prj_shop", tok(ours()), edit(func(m map[string]any) { m["format"] = 0 })).want(t, http.StatusUnprocessableEntity, "refused", "too_old", "too old")
	w.send("prj_shop", tok(ours()), edit(func(m map[string]any) { m["format"] = 99 })).want(t, http.StatusUnprocessableEntity, "refused", "too_new", "too new")
	w.send("prj_shop", tok(ours()), edit(func(m map[string]any) { m["secrets"] = "x" })).want(t, http.StatusUnprocessableEntity, "refused", "unreadable", "an unknown field")
	w.send("prj_shop", tok(ours()), edit(func(m map[string]any) { m["documents"].(map[string]any)["../../etc/passwd"] = "x" })).
		want(t, http.StatusUnprocessableEntity, "refused", "unreadable", "a path for a document")
	w.send("prj_shop", tok(ours()), rec).want(t, http.StatusUnprocessableEntity, "refused", "unreadable", "not gzipped")
	w.send("prj_shop", tok(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitB)), body).
		want(t, http.StatusUnprocessableEntity, "refused", "unreadable", "a record of another commit")
	bomb := recordtest.Gzip(bytes.Repeat([]byte(" "), MaxRecord+10))
	w.send("prj_shop", tok(ours()), bomb).want(t, http.StatusRequestEntityTooLarge, "refused", "too_large", "a gzip bomb")

	// A deleted project takes nothing.
	now := time.Now()
	w.q.DeleteProject(context.Background(), queries.DeleteProjectParams{ID: pr.ID, Now: now})
	w.send("prj_shop", tok(ours()), body).want(t, http.StatusGone, "refused", "deleted", "a deleted project")

	refused := 0
	for _, p := range w.publishes(pr.ID) {
		if p.Outcome == queries.PublishOutcomeRefused {
			refused++
		}
	}
	if refused != 14 {
		t.Errorf("%d refusals on the project's page, want 14", refused)
	}
}

// GitLab's token names its project by path — groups nest — and id; Bitbucket's by UUID alone, its
// workspace from the issuer, and with no token id, so it is known by its hash, and still taken once.
func TestGitLabAndBitbucket(t *testing.T) {
	w := newWorld(t)
	w.project("billing", "gitlab", "acme/platform", "billing-api")
	rec := recordtest.Record(t, commitA, "api")
	w.send("prj_billing", w.gl.Mint(oidctest.GitLab(aud, "acme/platform/billing-api", "58210944", "main", commitA)), recordtest.Gzip(rec)).
		want(t, http.StatusAccepted, "accepted", "", "GitLab")
	w.send("prj_billing", w.gh.Mint(oidctest.GitHub(aud, "acme/platform/billing-api", "58210944", "main", commitA)), recordtest.Gzip(rec)).
		want(t, http.StatusForbidden, "refused", "repository", "a GitHub token for a GitLab project")

	pr := w.project("mobile", "bitbucket", "acme-labs", "mobile-app")
	claims := oidctest.Bitbucket(aud, "acme-labs", "{8c1f2e4a}", "main")
	tok := w.bb.Mint(claims)
	w.send("prj_mobile", tok, recordtest.Gzip(rec)).want(t, http.StatusAccepted, "accepted", "", "Bitbucket")
	bound, _ := w.q.ProjectByPublicID(context.Background(), "prj_mobile")
	if bound.RepoID == nil || *bound.RepoID != "{8c1f2e4a}" {
		t.Errorf("Bitbucket binds by UUID: %v", bound.RepoID)
	}
	w.send("prj_mobile", tok, recordtest.Gzip(rec)).want(t, http.StatusUnauthorized, "refused", "replayed", "a Bitbucket token twice")
	w.send("prj_mobile", w.bb.Mint(oidctest.Bitbucket(aud, "another-workspace", "{other}", "main")), recordtest.Gzip(rec)).
		want(t, http.StatusForbidden, "refused", "repository", "another repository's UUID")
	_ = pr

	// A repository publishes to one project at a time: a second project naming it is refused, plainly.
	w.project("billing-copy", "gitlab", "acme/platform", "billing-api")
	w.send("prj_billing-copy", w.gl.Mint(oidctest.GitLab(aud, "acme/platform/billing-api", "58210944", "main", commitA)), recordtest.Gzip(rec)).
		want(t, http.StatusConflict, "refused", "repository", "a repository another project has")
}

// §8.8 #12 and #13: nothing of a token or a record reaches the log, whatever is decided; and one
// project takes only so many publishes in ten minutes.
func TestLogsCarryNoTokenAndPublishesAreLimited(t *testing.T) {
	var logged bytes.Buffer
	w := newWorld(t)
	master, _ := seal.NewKey()
	p, err := New(w.db, Config{Audience: aud, AppURL: "https://app.archdoc.test", Vault: &vault.Vault{Master: master, Q: w.q}, Mail: w.out,
		Extra: []Issuer{{w.gh.URL, "github"}}, Now: time.Now, Log: slog.New(slog.NewJSONHandler(&logged, nil)), PerProject: 3})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	p.Routes(mux)
	w.api.Config.Handler = mux
	w.project("shop", "github", "acme-labs", "shop")
	rec := recordtest.Record(t, commitA, "secretservice", "db")
	var tokens []string
	send := func(c map[string]any, body []byte) answer {
		tok := w.gh.Mint(c)
		tokens = append(tokens, tok)
		return w.send("prj_shop", tok, body)
	}
	send(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA), recordtest.Gzip(rec)).want(t, http.StatusAccepted, "accepted", "", "taken")
	send(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "feature", commitA), recordtest.Gzip(rec)).want(t, http.StatusConflict, "refused", "branch", "refused")
	send(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA), []byte("not gzip")).want(t, http.StatusUnprocessableEntity, "refused", "unreadable", "unreadable")
	send(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA), recordtest.Gzip(rec)).want(t, http.StatusTooManyRequests, "refused", "rate", "the fourth in ten minutes")
	out := logged.String()
	if out == "" {
		t.Fatal("nothing was logged")
	}
	for _, tok := range tokens {
		if strings.Contains(out, tok) || strings.Contains(out, tok[strings.LastIndex(tok, ".")+1:]) {
			t.Error("a token reached the log")
		}
	}
	if strings.Contains(out, "secretservice") || strings.Contains(out, `"model"`) {
		t.Errorf("the record reached the log:\n%s", out)
	}
}
