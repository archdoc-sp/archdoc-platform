package private

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/accounts"
	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/build"
	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/oidctest"
	"github.com/cruzambrociogl/archdoc-platform/internal/publish"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/recordtest"
	"github.com/cruzambrociogl/archdoc-platform/internal/seal"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

const (
	app     = "https://app.archdoc.test"
	aud     = "archdoc-test"
	commitA = "0123456789abcdef0123456789abcdef01234567"
	commitB = "89abcdef0123456789abcdef0123456789abcdef"
	commitC = "fedcba9876543210fedcba9876543210fedcba98"
)

// memory is a bucket in memory.
type memory struct {
	mu    sync.Mutex
	files map[string][]byte
}

func (m *memory) PutBytes(_ context.Context, key string, b []byte, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[key] = append([]byte(nil), b...)
	return nil
}
func (m *memory) GetBytes(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.files[key]
	if !ok {
		return nil, sites.ErrNotFound
	}
	return b, nil
}
func (m *memory) List(_ context.Context, prefix string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for k := range m.files {
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	return out, nil
}

func (m *memory) Remove(_ context.Context, prefix string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k := range m.files {
		if strings.HasPrefix(k, prefix) {
			delete(m.files, k)
		}
	}
	return nil
}

// fakeClaude answers an explanation's requests, and counts them; during, given, runs at each request
// before it is answered — while the build waits on the AI.
func fakeClaude(t *testing.T, during ...func()) *int {
	t.Helper()
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		n++
		mu.Unlock()
		for _, f := range during {
			f()
		}
		answer := `{"concepts":[],"areas":[],"systems":[]}`
		usage := map[string]any{"input_tokens": 200000, "output_tokens": 50000}
		switch {
		case strings.Contains(string(b), "You label software architecture"):
			// The descriptions (all three, docs/local-version.md §15.4): small, as a real one is.
			answer = `{"operations":[{"kind":"set_description","target":"svc:api","to":"","value":"Serves the shop's API."}]}`
			usage = map[string]any{"input_tokens": 1000, "output_tokens": 100}
		case strings.Contains(string(b), "You are writing"):
			answer = `{"thesis":{"text":"A shop: an API in front of a database.","cites":["svc:api"]},"scenarios":[],"review":[{"text":"The API is the only way in.","kind":"observation","cites":["svc:api"]}],"notes":[]}`
		}
		if strings.Contains(string(b), "You are checking what was written") { // the check: nothing to correct
			answer = `{"verdicts":[]}`
		}
		if strings.Contains(string(b), `"stream":true`) { // the engine streams what may answer at length
			streamed(w, answer)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": "msg", "type": "message", "role": "assistant", "model": archdoc.Haiku,
			"stop_reason": "end_turn", "content": []map[string]any{{"type": "text", "text": answer}},
			"usage": usage})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_WORKSPACE_ID", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("HTTP_PROXY", "")
	return &n
}

type world struct {
	t        *testing.T
	db       *pgxpool.Pool
	q        *queries.Queries
	api      *httptest.Server
	gh       *oidctest.Issuer
	bucket   *memory
	builder  *build.Builder
	now      time.Time
	org      queries.Organisation
	project  queries.Project
	owner    string // session tokens
	member   string
	guest    string
	outsider string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, db: testdb.New(t), bucket: &memory{files: map[string][]byte{}}, now: time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)}
	w.q = queries.New(w.db)
	w.gh = oidctest.Start(t)
	clock := func() time.Time { return w.now }
	log := slog.New(slog.NewTextHandler(testLog{t}, nil))
	master, _ := seal.NewKey()
	v := &vault.Vault{Master: master, Q: w.q}
	out := &mail.Outbox{}
	acc, err := accounts.New(w.db, accounts.Config{AppURL: app, Mail: out, Now: clock, Log: log})
	if err != nil {
		t.Fatal(err)
	}
	pub, err := publish.New(w.db, publish.Config{Audience: aud, AppURL: app, Vault: v, Mail: out, Extra: []publish.Issuer{{URL: w.gh.URL, Provider: "github"}},
		Now: func() time.Time { return time.Now() }, Log: log})
	if err != nil {
		t.Fatal(err)
	}
	al := &allowance.Allowance{Q: w.q, Limits: allowance.Default, Now: clock}
	rd := &Reader{Accounts: acc, Q: w.q, Vault: v, Bucket: w.bucket, Allowance: al, URL: app, Audience: aud, ActionRef: "", Log: log, Now: clock}
	w.builder = &build.Builder{DB: w.db, Q: w.q, Vault: v, Bucket: w.bucket, Allowance: al, Explain: &build.Explainer{Cap: 1}, Log: log, Now: clock,
		ContentType: sites.ContentType}
	// Explain now, done at once here: the worker's job, without the queue.
	rd.Explain = func(ctx context.Context, run int64, afresh bool) error { return w.builder.Again(ctx, run, afresh, log) }
	mux := http.NewServeMux()
	acc.Routes(mux)
	pub.Routes(mux)
	rd.Routes(mux)
	w.api = httptest.NewServer(mux)
	t.Cleanup(w.api.Close)

	ctx := context.Background()
	w.org, _ = w.q.CreateOrganisation(ctx, queries.CreateOrganisationParams{Name: "Acme Labs", Slug: "acme-labs", Now: w.now})
	w.q.AddOrganisationAddress(ctx, queries.AddOrganisationAddressParams{Slug: "acme-labs", OrganisationID: w.org.ID})
	w.project, _ = w.q.CreateProject(ctx, queries.CreateProjectParams{PublicID: "prj_shop", OrganisationID: w.org.ID, Name: "shop", Slug: "shop",
		Provider: queries.RepoProviderGithub, RepoOwner: "acme-labs", RepoName: "shop", Now: w.now})
	other, _ := w.q.CreateProject(ctx, queries.CreateProjectParams{PublicID: "prj_other", OrganisationID: w.org.ID, Name: "other", Slug: "other",
		Provider: queries.RepoProviderGithub, RepoOwner: "acme-labs", RepoName: "other", Now: w.now})
	w.owner = w.person("ana", func(u int64) {
		w.q.AddMember(ctx, queries.AddMemberParams{OrganisationID: w.org.ID, UserID: u, Role: queries.OrgRoleOwner, Now: w.now})
	})
	w.member = w.person("chen", func(u int64) {
		w.q.AddMember(ctx, queries.AddMemberParams{OrganisationID: w.org.ID, UserID: u, Role: queries.OrgRoleMember, Now: w.now})
	})
	w.guest = w.person("dana", func(u int64) { w.q.AddGuest(ctx, queries.AddGuestParams{ProjectID: other.ID, UserID: u, Now: w.now}) })
	w.outsider = w.person("eve", func(int64) {})
	return w
}

// person is someone with a session, belonging as join makes them.
func (w *world) person(name string, join func(int64)) string {
	ctx := context.Background()
	u, err := w.q.CreateUser(ctx, queries.CreateUserParams{Name: name, Email: name + "@acme.dev", Now: w.now})
	if err != nil {
		w.t.Fatal(err)
	}
	join(u.ID)
	token := name + "-session-token"
	h := sha256.Sum256([]byte(token))
	if err := w.q.CreateSession(ctx, queries.CreateSessionParams{TokenHash: h[:], UserID: u.ID, Now: w.now, ExpiresAt: w.now.Add(30 * 24 * time.Hour)}); err != nil {
		w.t.Fatal(err)
	}
	return token
}

func (w *world) get(session, path string) (int, []byte) {
	w.t.Helper()
	req, _ := http.NewRequest(http.MethodGet, w.api.URL+path, nil)
	if session != "" {
		req.AddCookie(&http.Cookie{Name: accounts.SessionCookie, Value: session})
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, b
}

// publish sends a record of services at commit on branch, and builds what it queued.
func (w *world) publish(commit, branch string, services ...string) publish.Answer {
	w.t.Helper()
	a := w.send(commit, branch, services...)
	if a.Outcome == "accepted" {
		w.build(a.Run)
	}
	return a
}

// build is the worker's job for one queued run, without the queue.
func (w *world) build(run int64) {
	w.t.Helper()
	worker := &build.Worker{Builder: w.builder}
	if err := worker.Work(context.Background(), &river.Job[jobs.Build]{JobRow: &rivertype.JobRow{Attempt: 1}, Args: jobs.Build{RunID: run}}); err != nil {
		w.t.Fatalf("building run %d: %v", run, err)
	}
}

// send publishes a record of services at commit on branch, and leaves what it queued unbuilt.
func (w *world) send(commit, branch string, services ...string) publish.Answer {
	w.t.Helper()
	body := recordtest.Gzip(recordtest.Record(w.t, commit, services...))
	req, _ := http.NewRequest(http.MethodPost, w.api.URL+"/publish?project=prj_shop", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop", "701458223", branch, commit)))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	var a publish.Answer
	json.NewDecoder(res.Body).Decode(&a)
	return a
}

// The whole private path: a publish built into a version whose every file is sealed in the bucket —
// none of it in the clear — and read back, opened, by those who may: the 404 of nothing there for
// everyone else, on every endpoint. A publish that changes nothing makes no version.
func TestAPublishedVersionIsReadOnlyByThoseWhoMay(t *testing.T) {
	sent := fakeClaude(t)
	w := newWorld(t)
	a := w.publish(commitA, "main", "api", "db")
	if a.Outcome != "accepted" {
		t.Fatalf("the publish: %+v", a)
	}
	if len(w.bucket.files) == 0 {
		t.Fatal("nothing was stored")
	}
	for k, b := range w.bucket.files {
		if !strings.HasPrefix(k, build.Prefix(w.project.ID, a.Run)+"site/") {
			t.Errorf("a file outside the run's prefix: %s", k)
		}
		if bytes.Contains(b, []byte(`"api"`)) || bytes.Contains(b, []byte("<html")) || bytes.Contains(b, []byte("docker-compose")) {
			t.Errorf("%s is in the clear", k)
		}
	}

	base := "/orgs/acme-labs/projects/shop"
	// Read free: published, built, no model asked, the version not asked for yet; then Explain now.
	if *sent != 0 {
		t.Fatalf("the publish asked the AI %d times; it waits for Explain now", *sent)
	}
	if code, b := w.post(w.owner, base+"/runs/"+itoa(a.Run)+"/explain"); code != http.StatusAccepted {
		t.Fatalf("explain now: %d %s", code, b)
	}
	code, body := w.get(w.member, base+"/versions")
	var vs struct {
		Versions []struct {
			ID        int64  `json:"id"`
			Number    int    `json:"number"`
			Branch    string `json:"branch"`
			Commit    string `json:"commit"`
			Explained bool   `json:"explained"`
		} `json:"versions"`
		Publishes []any `json:"publishes"`
	}
	json.Unmarshal(body, &vs)
	if code != 200 || len(vs.Versions) != 1 || vs.Versions[0].Number != 1 || vs.Versions[0].Branch != "main" || vs.Versions[0].Commit != commitA || !vs.Versions[0].Explained {
		t.Fatalf("versions, as a member reads them: %d %s", code, body)
	}
	if vs.Publishes != nil {
		t.Error("a member sees the publishes; only Admins and Owners do")
	}
	if code, body := w.get(w.owner, base+"/versions"); code != 200 || !bytes.Contains(body, []byte(`"publishes":[{`)) {
		t.Errorf("the owner's versions: %d %s", code, body)
	}
	v := vs.Versions[0].ID
	code, summary := w.get(w.member, base+"/runs/"+itoa(v)+"/data/summary.json")
	if code != 200 || !bytes.Contains(summary, []byte(`"shop"`)) {
		t.Fatalf("a file of the site, opened: %d %.200s", code, summary)
	}
	if code, it := w.get(w.member, base+"/runs/"+itoa(v)+"/interpretation"); code != 200 || !bytes.Contains(it, []byte("A shop")) {
		t.Errorf("the explanation, opened: %d %s", code, it)
	}
	// The descriptions, then the whole system's two requests.
	if *sent != 4 { // the descriptions, then the whole system's three: grouped, written, checked
		t.Errorf("%d requests to the AI, want 4", *sent)
	}
	if code, m := w.get(w.member, base+"/runs/"+itoa(v)+"/data/model.json"); code != 200 || !bytes.Contains(m, []byte("Serves the shop")) {
		t.Errorf("the site's model has no AI description: %d %.200s", code, m)
	}

	// Everyone else: what a project that does not exist answers, byte for byte.
	_, none := w.get(w.owner, "/orgs/acme-labs/projects/nothing/versions")
	for _, path := range []string{"/versions", "/runs/" + itoa(v) + "/data/summary.json", "/runs/" + itoa(v) + "/interpretation", "/setup"} {
		for who, s := range map[string]string{"an outsider": w.outsider, "no one": "", "a guest of another project": w.guest} {
			code, b := w.get(s, base+path)
			if code != 404 || !bytes.Equal(b, none) {
				t.Errorf("%s asked by %s: %d %s", path, who, code, b)
			}
		}
	}
	if code, _ := w.get(w.member, base+"/setup"); code != http.StatusForbidden {
		t.Errorf("a member's setup: %d", code)
	}
	if code, _ := w.get(w.member, base+"/runs/"+itoa(v)+"/data/../../etc/passwd"); code != 404 {
		t.Errorf("a path out of the site: %d", code)
	}
	if code, _ := w.get(w.member, base+"/runs/"+itoa(v)+`/data/..\summary.json`); code != 404 {
		t.Errorf("a backslash in a file's name: %d", code)
	}
	// A file named by its question, as the app asks for most of them (serve.StaticName): a team
	// chapter's questions, a view's drawing. Refused by its name once, so every such screen said
	// "There’s nothing here."
	if code, q := w.get(w.member, base+"/runs/"+itoa(v)+"/data/questions@section=1.json"); code != 200 || !bytes.Contains(q, []byte(`"markdown"`)) {
		t.Errorf("a file whose name holds @ and =: %d %.200s", code, q)
	}
	// Another project's run id, through this project: not found.
	if code, _ := w.get(w.member, "/orgs/acme-labs/projects/other/runs/"+itoa(v)+"/data/summary.json"); code != 404 {
		t.Errorf("a run read through another project: %d", code)
	}

	// The same architecture at another commit: no version, and nothing new stored or paid.
	files := len(w.bucket.files)
	b := w.publish(commitB, "main", "api", "db")
	if b.Outcome != "accepted" {
		t.Fatalf("the second publish: %+v", b)
	}
	json.Unmarshal(mustGet(w, w.member, base+"/versions"), &vs)
	if len(vs.Versions) != 1 || len(w.bucket.files) != files || *sent != 4 {
		t.Errorf("an unchanged publish: %d versions, %d files (was %d), %d requests", len(vs.Versions), len(w.bucket.files), files, *sent)
	}
	// A run of no version reads as the version it found unchanged.
	if code, _ := w.get(w.member, base+"/runs/"+itoa(b.Run)+"/data/summary.json"); code != 200 {
		t.Errorf("the unchanged run's documentation: %d", code)
	}
	// A changed architecture is version 2.
	w.publish(commitC, "main", "api", "db", "cache")
	json.Unmarshal(mustGet(w, w.member, base+"/versions"), &vs)
	if len(vs.Versions) != 2 || vs.Versions[0].Number != 2 {
		t.Errorf("a changed architecture: %+v", vs.Versions)
	}
	var log []string
	rows, _ := w.db.Query(context.Background(), `SELECT action FROM audit WHERE kind = 'versions' ORDER BY id`)
	for rows.Next() {
		var s string
		rows.Scan(&s)
		log = append(log, s)
	}
	if strings.Join(log, "|") != "published version 1 of shop|published version 2 of shop" {
		t.Errorf("the audit log: %v", log)
	}
}

// The AI allowance: a used-up month publishes and reads, unexplained, saying why; on the 1st the
// newest version of each line is explained, the default branch first, and counted against the new
// month. The platform's day pauses everyone. Amounts are for Admins and Owners.
// The setup page, before the first version: the publish arrived and waits for the worker; then it is a
// version — built from the record alone, no model asked: the AI waits for Explain now. What it says comes
// from here.
func TestTheSetupPageSeesTheBuildsStep(t *testing.T) {
	sent := fakeClaude(t)
	w := newWorld(t)
	step := func() string {
		var vs struct {
			Versions  []any `json:"versions"`
			Publishes []struct {
				RunStatus *string `json:"run_status"`
				RunPhase  *string `json:"run_phase"`
			} `json:"publishes"`
		}
		json.Unmarshal(mustGet(w, w.owner, "/orgs/acme-labs/projects/shop/versions"), &vs)
		if len(vs.Publishes) == 0 {
			return "no publish"
		}
		p := vs.Publishes[0]
		deref := func(s *string) string {
			if s == nil {
				return "-"
			}
			return *s
		}
		return fmt.Sprintf("%d versions, %s, %s", len(vs.Versions), deref(p.RunStatus), deref(p.RunPhase))
	}

	a := w.send(commitA, "main", "api", "db")
	if a.Outcome != "accepted" {
		t.Fatalf("the publish: %+v", a)
	}
	if got := step(); got != "0 versions, queued, -" {
		t.Errorf("before the worker starts: %s", got)
	}
	w.build(a.Run)
	if got := step(); !strings.HasPrefix(got, "1 versions, done") {
		t.Errorf("once built: %s", got)
	}
	if *sent != 0 {
		t.Errorf("building asked the AI %d times; it waits for Explain now", *sent)
	}
}

// The setup page sees a run from its start (decisions, 10 Dec): running once its started job spoke;
// silent when nothing came for SilentAfter; failed when it said it sent no record; arrived once its
// publish came — the publish says the rest. Only for Admins and Owners, like the publishes.
func TestTheSetupPageSeesARunStart(t *testing.T) {
	w := newWorld(t)
	notice := func(kind string) {
		req, _ := http.NewRequest(http.MethodPost, w.api.URL+"/publish/"+kind+"?project=prj_shop", nil)
		req.Header.Set("Authorization", "Bearer "+w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA)))
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("the %s notice: %v %v", kind, res.StatusCode, err)
		}
		res.Body.Close()
	}
	type run struct {
		State  string `json:"state"`
		Branch string `json:"branch"`
		Commit string `json:"commit"`
		Link   string `json:"link"`
	}
	state := func(who string) *run {
		var vs struct {
			CIRun *run `json:"ci_run"`
		}
		json.Unmarshal(mustGet(w, who, "/orgs/acme-labs/projects/shop/versions"), &vs)
		return vs.CIRun
	}
	if r := state(w.owner); r != nil {
		t.Fatalf("before any run: %+v", r)
	}
	// The publish endpoint's clock is the real one, the reader's the world's: the run is moved to a
	// minute before the world's now.
	notice("started")
	start := w.now
	w.db.Exec(context.Background(), `UPDATE ci_runs SET at = $1`, w.now.Add(-time.Minute))
	if r := state(w.owner); r == nil || r.State != "running" || r.Branch != "main" || r.Commit != commitA || !strings.Contains(r.Link, "/actions/runs/") {
		t.Errorf("once started: %+v", r)
	}
	if r := state(w.member); r != nil {
		t.Errorf("a Member sees CI's runs: %+v", r)
	}
	w.now = start.Add(SilentAfter)
	if r := state(w.owner); r == nil || r.State != "silent" {
		t.Errorf("nothing for %v: %+v", SilentAfter, r)
	}
	// What the failed notice keeps (internal/publish's tests send it): set here, since the run was moved
	// back beyond the week a notice prunes, by the real clock.
	w.db.Exec(context.Background(), `UPDATE ci_runs SET failed_at = $1`, w.now)
	if r := state(w.owner); r == nil || r.State != "failed" {
		t.Errorf("it sent no record: %+v", r)
	}
	// A run after it, whose publish arrives.
	w.now = start
	w.q.NoteCIRun(context.Background(), queries.NoteCIRunParams{ProjectID: w.project.ID, RunKey: "next", At: start, Branch: "main", CommitSha: commitB})
	if a := w.send(commitB, "main", "api"); a.Outcome != "accepted" {
		t.Fatalf("the publish: %+v", a)
	}
	if r := state(w.owner); r == nil || r.State != "arrived" {
		t.Errorf("its publish came: %+v", r)
	}
}

func TestTheAllowance(t *testing.T) {
	sent := fakeClaude(t)
	w := newWorld(t)
	ctx := context.Background()
	al := w.builder.Allowance
	base := "/orgs/acme-labs/projects/shop/runs/"
	// The month nearly spent: $2.95 of $3.
	al.Record(ctx, allowance.Spend{Org: w.org.ID, Project: w.project.ID, Kind: "question", Cost: 2.95})
	a := w.publish(commitA, "main", "api", "db")
	if *sent != 0 {
		t.Fatalf("published, %d requests: the AI waits for Explain now", *sent)
	}
	if code, b := w.post(w.owner, base+itoa(a.Run)+"/explain"); code != http.StatusAccepted || *sent != 4 { // the descriptions, then the whole system's three
		t.Fatalf("explain now, the month not used up yet: %d %s, %d requests", code, b, *sent)
	}
	month := allowance.MonthReport{}
	json.Unmarshal(mustGet(w, w.owner, "/orgs/acme-labs/ai"), &month)
	if !month.UsedUp || month.Spent < 3 || month.Explanations.Count != 1 || month.Questions.Cost != 2.95 || len(month.Projects) != 1 {
		t.Errorf("the month, after the explanation: %+v", month)
	}
	if code, _ := w.get(w.member, "/orgs/acme-labs/ai"); code != http.StatusForbidden {
		t.Errorf("a member sees the month's amounts: %d", code)
	}

	// Used up: published and read, not asked for; Explain now refused, and why.
	b := w.publish(commitB, "main", "api", "db", "cache")
	var vs struct {
		Versions []struct {
			ID           int64   `json:"id"`
			Explained    bool    `json:"explained"`
			NotExplained *string `json:"not_explained"`
			Skipped      *string `json:"ai_skipped"`
		} `json:"versions"`
	}
	json.Unmarshal(mustGet(w, w.member, "/orgs/acme-labs/projects/shop/versions"), &vs)
	latest := vs.Versions[0]
	if latest.Explained || latest.Skipped == nil || *latest.Skipped != "not_asked" || latest.NotExplained != nil {
		t.Fatalf("a version published, not asked for: %+v", latest)
	}
	if code, body := w.post(w.owner, base+itoa(b.Run)+"/explain"); code != http.StatusConflict || !bytes.Contains(body, []byte("used up")) || *sent != 4 {
		t.Errorf("explain now past the month: %d %s, %d requests", code, body, *sent)
	}
	if code, body := w.get(w.member, "/orgs/acme-labs/projects/shop/runs/"+itoa(latest.ID)+"/data/summary.json"); code != 200 || len(body) == 0 {
		t.Errorf("an unexplained version still reads: %d", code)
	}
	// The 1st, 00:00 UTC: catching up explains what the month stopped — a version no one asked for, it
	// leaves alone. Explain now works again, counted against December.
	w.now = time.Date(2026, 12, 1, 0, 0, 1, 0, time.UTC)
	if n, err := w.builder.CatchUp(ctx); n != 0 || err != nil || *sent != 4 {
		t.Fatalf("catching up on the 1st: %d, %v, %d requests — a version not asked for is not caught up", n, err, *sent)
	}
	if code, body := w.post(w.owner, base+itoa(b.Run)+"/explain"); code != http.StatusAccepted || *sent != 8 {
		t.Fatalf("explain now in December: %d %s, %d requests", code, body, *sent)
	}
	json.Unmarshal(mustGet(w, w.member, "/orgs/acme-labs/projects/shop/versions"), &vs)
	if !vs.Versions[0].Explained || vs.Versions[0].Skipped != nil {
		t.Errorf("after explain now: %+v", vs.Versions[0])
	}
	json.Unmarshal(mustGet(w, w.owner, "/orgs/acme-labs/ai"), &month)
	if month.UsedUp || month.Explanations.Count != 1 || !month.Starts.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("December: %+v", month)
	}

	// The platform's day: everyone paused, whatever their own month.
	al.Record(ctx, allowance.Spend{Kind: "explanation", Cost: 10})
	c := w.publish(commitC, "main", "api", "db", "cache", "search")
	if code, body := w.post(w.owner, base+itoa(c.Run)+"/explain"); code != http.StatusConflict || *sent != 8 {
		t.Errorf("explain now past the platform's day: %d %s, %d requests", code, body, *sent)
	}
}

// The questions' limits, each against a clock: too large first, then the person's 50 a day.
func TestQuestionLimits(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	al := w.builder.Allowance
	var person int64
	w.db.QueryRow(ctx, `SELECT id FROM users WHERE name = 'chen'`).Scan(&person)
	if a, _ := al.Question(ctx, w.org.ID, person, 0.031); a.Reason != allowance.TooLarge || !a.Back.IsZero() {
		t.Errorf("a question over 3¢: %+v", a)
	}
	for range 50 {
		al.Record(ctx, allowance.Spend{Org: w.org.ID, Person: person, Kind: "question", Cost: 0.001, FromMemory: false})
	}
	a, _ := al.Question(ctx, w.org.ID, person, 0.01)
	if a.Reason != allowance.Person || !a.Back.Equal(time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("the 51st question of the day: %+v", a)
	}
	if got := al.Words(allowance.Person, "Acme Labs", a.Back); got != "you’ve asked 50 questions today; more tomorrow" {
		t.Errorf("its words: %q", got)
	}
	w.now = w.now.Add(12 * time.Hour)
	if a, _ := al.Question(ctx, w.org.ID, person, 0.01); !a.OK() {
		t.Errorf("the next day, at 00:00 UTC: %+v", a)
	}
}

func mustGet(w *world, session, path string) []byte {
	w.t.Helper()
	code, b := w.get(session, path)
	if code != 200 {
		w.t.Fatalf("%s: %d %s", path, code, b)
	}
	return b
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// testLog shows the services' log under the test, when it fails.
type testLog struct{ t *testing.T }

func (l testLog) Write(b []byte) (int, error) {
	l.t.Log(strings.TrimSpace(string(b)))
	return len(b), nil
}

// Export: every version's record and site, opened, in one archive, for Admins and Owners only; and
// what the private reads answer carries the headers that keep a stranger's text from running.
func TestExportAndHeaders(t *testing.T) {
	fakeClaude(t)
	w := newWorld(t)
	w.publish(commitA, "main", "api", "db")
	w.publish(commitC, "main", "api", "db", "cache")
	base := "/orgs/acme-labs/projects/shop"
	code, b := w.get(w.owner, base+"/export")
	if code != 200 {
		t.Fatalf("export: %d %s", code, b)
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	for _, want := range []string{"README.txt", "version-1/record.json", "version-2/record.json", "version-1/site/index.html", "version-2/site/data/summary.json"} {
		if files[want] == nil {
			t.Errorf("the archive lacks %s", want)
		}
	}
	if f := files["version-2/record.json"]; f != nil {
		r, _ := f.Open()
		rec, _ := io.ReadAll(r)
		if !bytes.Contains(rec, []byte(`"format"`)) || !bytes.Contains(rec, []byte("cache")) {
			t.Errorf("the record, opened: %.200s", rec)
		}
	}
	if code, _ := w.get(w.member, base+"/export"); code != http.StatusForbidden {
		t.Errorf("a member's export: %d", code)
	}
	_, none := w.get(w.owner, "/orgs/acme-labs/projects/nothing/export")
	for _, s := range []string{w.outsider, w.guest, ""} {
		if code, b := w.get(s, base+"/export"); code != 404 || !bytes.Equal(b, none) {
			t.Errorf("an export asked from outside: %d %s", code, b)
		}
	}

	// The headers on a private file: sandboxed, never sniffed, kept by no shared cache.
	var vs struct {
		Versions []struct{ ID int64 } `json:"versions"`
	}
	json.Unmarshal(mustGet(w, w.member, base+"/versions"), &vs)
	req, _ := http.NewRequest(http.MethodGet, w.api.URL+base+"/runs/"+itoa(vs.Versions[0].ID)+"/data/summary.json", nil)
	req.AddCookie(&http.Cookie{Name: accounts.SessionCookie, Value: w.member})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	h := res.Header
	if !strings.Contains(h.Get("Content-Security-Policy"), "sandbox") || h.Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(h.Get("Cache-Control"), "private") {
		t.Errorf("a private file's headers: %v", h)
	}
}

// post sends a change as the website does: JSON, from the app's own origin, with the session.
func (w *world) post(session, path string) (int, []byte) {
	w.t.Helper()
	return w.postBody(session, path, "{}")
}

func (w *world) postBody(session, path, body string) (int, []byte) {
	w.t.Helper()
	req, _ := http.NewRequest(http.MethodPost, w.api.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", app)
	req.AddCookie(&http.Cookie{Name: accounts.SessionCookie, Value: session})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, b
}

// Enhance with AI on the platform (docs/local-version.md §15.5, §15.8): a version the month stopped says
// so to everyone; to Admins and Owners the month too, and — once the AI is back — Explain now, which
// writes all three, its site built again. A Member may not; a version explained already isn't again —
// but for Enhance again, which an Admin or Owner asks for: everything anew, nothing remembered reused.
func TestExplainNow(t *testing.T) {
	sent := fakeClaude(t)
	w := newWorld(t)
	ctx := context.Background()
	w.builder.Allowance.Record(ctx, allowance.Spend{Org: w.org.ID, Project: w.project.ID, Kind: "question", Cost: 3})
	w.publish(commitA, "main", "api", "db")
	if *sent != 0 {
		t.Fatalf("sent %d requests past the month", *sent)
	}
	var vs struct {
		Versions []struct{ ID int64 } `json:"versions"`
	}
	json.Unmarshal(mustGet(w, w.member, "/orgs/acme-labs/projects/shop/versions"), &vs)
	v := itoa(vs.Versions[0].ID)
	base := "/orgs/acme-labs/projects/shop/runs/" + v

	type state struct {
		State      string          `json:"state"`
		Month      json.RawMessage `json:"month"`
		CanExplain *bool           `json:"can_explain"`
		CanAgain   *bool           `json:"can_again"`
		Cost       *float64        `json:"cost"`
	}
	read := func(session string) state {
		t.Helper()
		var s state
		json.Unmarshal(mustGet(w, session, base+"/ai"), &s)
		return s
	}
	if s := read(w.owner); s.State != "not_asked" || s.Month == nil || s.CanExplain == nil || *s.CanExplain {
		t.Errorf("the owner, the month used up: %+v", s)
	}
	if s := read(w.member); s.State != "not_asked" || s.Month != nil || s.CanExplain != nil {
		t.Errorf("a member reads the state alone: %+v", s)
	}

	w.now = time.Date(2026, 12, 1, 0, 0, 1, 0, time.UTC) // the month starts again
	if s := read(w.owner); s.CanExplain == nil || !*s.CanExplain {
		t.Fatalf("the owner may explain it now: %+v", s)
	}
	if code, _ := w.post(w.member, base+"/explain"); code != http.StatusForbidden {
		t.Errorf("a member explained it: %d", code)
	}
	if code, b := w.post(w.owner, base+"/explain"); code != http.StatusAccepted {
		t.Fatalf("explain now: %d %s", code, b)
	}
	if s := read(w.member); s.State != "enhanced" || *sent != 4 {
		t.Errorf("after explain now: %+v, %d requests", s, *sent)
	}
	if code, m := w.get(w.member, base+"/data/model.json"); code != 200 || !bytes.Contains(m, []byte("Serves the shop")) {
		t.Errorf("the site was not built again with its descriptions: %d", code)
	}
	if code, _ := w.post(w.owner, base+"/explain"); code != http.StatusConflict {
		t.Errorf("explained twice: %d", code)
	}

	// Enhance again: offered to the owner alone, with what it cost; asked anew, every request sent again.
	if s := read(w.owner); s.CanAgain == nil || !*s.CanAgain || s.CanExplain == nil || *s.CanExplain || s.Cost == nil || *s.Cost <= 0 {
		t.Errorf("the owner, explained: %+v", s)
	}
	if s := read(w.member); s.CanAgain != nil || s.Cost == nil {
		t.Errorf("a member reads what it cost, and no Enhance again: %+v", s)
	}
	if code, _ := w.postBody(w.member, base+"/explain", `{"again":true}`); code != http.StatusForbidden {
		t.Errorf("a member enhanced it again: %d", code)
	}
	if code, b := w.postBody(w.owner, base+"/explain", `{"again":true}`); code != http.StatusAccepted || *sent != 8 {
		t.Fatalf("enhance again: %d %s, %d requests — nothing remembered may be reused", code, b, *sent)
	}
	if s := read(w.member); s.State != "enhanced" {
		t.Errorf("after enhance again: %+v", s)
	}
}

// streamed answers a request the engine streams — one that may answer at length — as the API does:
// its events, the answer in one delta.
func streamed(w http.ResponseWriter, answer string) {
	w.Header().Set("Content-Type", "text/event-stream")
	event := func(name string, data map[string]any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
	}
	event("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": "msg", "type": "message", "role": "assistant",
		"model": archdoc.Haiku, "content": []any{}, "usage": map[string]any{"input_tokens": 2000, "output_tokens": 1}}})
	event("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
	event("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": answer}})
	event("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
	event("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "end_turn"}, "usage": map[string]any{"output_tokens": 500}})
	event("message_stop", map[string]any{"type": "message_stop"})
}
