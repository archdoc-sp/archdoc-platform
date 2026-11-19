package retention

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// memory is a bucket in memory.
type memory struct {
	mu    sync.Mutex
	files map[string]bool
}

func (m *memory) Prefixes(_ context.Context, prefix string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := map[string]bool{}
	var out []string
	for k := range m.files {
		if rest, ok := strings.CutPrefix(k, prefix); ok {
			if i := strings.Index(rest, "/"); i >= 0 && !seen[rest[:i]] {
				seen[rest[:i]] = true
				out = append(out, prefix+rest[:i+1])
			}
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

func (m *memory) has(prefix string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k := range m.files {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

type world struct {
	t      *testing.T
	db     *pgxpool.Pool
	q      *queries.Queries
	bucket *memory
	out    *mail.Outbox
	now    time.Time
	s      *Sweeper
	org    queries.Organisation
	owner  queries.User
}

func newWorld(t *testing.T) *world {
	w := &world{t: t, db: testdb.New(t), bucket: &memory{files: map[string]bool{}}, out: &mail.Outbox{}, now: time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)}
	w.q = queries.New(w.db)
	w.s = &Sweeper{Q: w.q, Bucket: w.bucket, Mail: w.out, AppURL: "https://app.archdoc.test", Now: func() time.Time { return w.now },
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx := context.Background()
	w.org, _ = w.q.CreateOrganisation(ctx, queries.CreateOrganisationParams{Name: "Acme Labs", Slug: "acme-labs", Now: w.now})
	w.owner = w.user("ana", queries.OrgRoleOwner)
	return w
}

func (w *world) user(name string, role queries.OrgRole) queries.User {
	ctx := context.Background()
	u, err := w.q.CreateUser(ctx, queries.CreateUserParams{Name: name, Email: name + "@acme.dev", Now: w.now})
	if err != nil {
		w.t.Fatal(err)
	}
	w.q.AddMember(ctx, queries.AddMemberParams{OrganisationID: w.org.ID, UserID: u.ID, Role: role, Now: w.now})
	return u
}

// project is a project with one version, finished at done, and its files in the bucket.
func (w *world) project(slug string, done time.Time) queries.Project {
	ctx := context.Background()
	p, err := w.q.CreateProject(ctx, queries.CreateProjectParams{PublicID: "prj_" + slug, OrganisationID: w.org.ID, Name: slug, Slug: slug,
		Provider: queries.RepoProviderGithub, RepoOwner: "acme", RepoName: slug, Now: w.now})
	if err != nil {
		w.t.Fatal(err)
	}
	main := "main"
	repo, err := w.q.EnsurePrivateRepository(ctx, queries.EnsurePrivateRepositoryParams{Host: "github.com", Owner: "acme", Name: slug, ProjectID: &p.ID, DefaultBranch: &main})
	if err != nil {
		w.t.Fatal(err)
	}
	w.version(repo.ID, p.ID, done)
	return p
}

func (w *world) version(repo, project int64, done time.Time) int64 {
	var id int64
	err := w.db.QueryRow(context.Background(), `INSERT INTO runs (repository_id, status, commit_sha, engine, queued_at, started_at, finished_at,
		sealed_record, model_sha256, fingerprint, site_key) VALUES ($1, 'done', 'abc', 'test', $2, $2, $2, '\x00', $3, $4, 'k') RETURNING id`,
		repo, done, make([]byte, 32), rand.Text()).Scan(&id)
	if err != nil {
		w.t.Fatal(err)
	}
	w.bucket.files[ProjectPrefix(project)+"runs/1/site/index.html"] = true
	return id
}

func (w *world) count(table string) int {
	var n int
	w.db.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n)
	return n
}

// Each thing is kept as long as §8.7 says, and not a moment longer.
func TestWhatIsKeptAndHowLong(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	h := func(s string) []byte { b := make([]byte, 32); copy(b, s); return b }
	day := 24 * time.Hour
	// Sessions: one past its end, one unused 15 days, one alive.
	w.q.CreateSession(ctx, queries.CreateSessionParams{TokenHash: h("ended"), UserID: w.owner.ID, Now: w.now.Add(-31 * day), ExpiresAt: w.now.Add(-day)})
	w.q.CreateSession(ctx, queries.CreateSessionParams{TokenHash: h("idle"), UserID: w.owner.ID, Now: w.now.Add(-15 * day), ExpiresAt: w.now.Add(15 * day)})
	w.q.CreateSession(ctx, queries.CreateSessionParams{TokenHash: h("alive"), UserID: w.owner.ID, Now: w.now.Add(-time.Hour), ExpiresAt: w.now.Add(29 * day)})
	// Sign-in links: used, expired, fresh.
	w.q.CreateEmailLink(ctx, queries.CreateEmailLinkParams{TokenHash: h("used"), Email: "a@x", Now: w.now, ExpiresAt: w.now.Add(time.Minute)})
	w.q.UseEmailLink(ctx, queries.UseEmailLinkParams{TokenHash: h("used"), Now: w.now})
	w.q.CreateEmailLink(ctx, queries.CreateEmailLinkParams{TokenHash: h("old"), Email: "a@x", Now: w.now.Add(-time.Hour), ExpiresAt: w.now.Add(-45 * time.Minute)})
	w.q.CreateEmailLink(ctx, queries.CreateEmailLinkParams{TokenHash: h("fresh"), Email: "a@x", Now: w.now, ExpiresAt: w.now.Add(15 * time.Minute)})
	// Invites: revoked, expired, pending.
	inv := func(token string, expires time.Time) queries.Invite {
		i, err := w.q.CreateInvite(ctx, queries.CreateInviteParams{OrganisationID: w.org.ID, Email: token + "@x", Role: queries.InviteRoleMember,
			TokenHash: h(token), InvitedBy: &w.owner.ID, Now: w.now, ExpiresAt: expires})
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	revoked := inv("revoked", w.now.Add(7*day))
	w.q.RevokeInvite(ctx, queries.RevokeInviteParams{ID: revoked.ID, OrganisationID: w.org.ID, Now: w.now})
	inv("expired", w.now.Add(-day))
	inv("pending", w.now.Add(3*day))
	// The audit log: 13 months old, and last month.
	w.q.AddAudit(ctx, queries.AddAuditParams{OrganisationID: w.org.ID, ActorName: "Ana", Kind: "people", Action: "old", Now: w.now.Add(-400 * day)})
	w.q.AddAudit(ctx, queries.AddAuditParams{OrganisationID: w.org.ID, ActorName: "Ana", Kind: "people", Action: "recent", Now: w.now.Add(-30 * day)})
	// Spent token ids: one whose token has expired, one whose hasn't.
	w.q.SpendToken(ctx, queries.SpendTokenParams{Issuer: "i", TokenID: "gone", ExpiresAt: w.now.Add(-time.Minute)})
	w.q.SpendToken(ctx, queries.SpendTokenParams{Issuer: "i", TokenID: "live", ExpiresAt: w.now.Add(time.Minute)})

	got, err := w.s.Sweep(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sessions != 2 || got.Links != 2 || got.Invites != 2 || got.Audit != 1 || got.Tokens != 1 {
		t.Errorf("swept %+v", got)
	}
	if w.count("sessions") != 1 || w.count("email_links") != 1 || w.count("invites") != 1 || w.count("audit") != 1 || w.count("seen_tokens") != 1 {
		t.Errorf("kept: %d sessions, %d links, %d invites, %d audit, %d tokens",
			w.count("sessions"), w.count("email_links"), w.count("invites"), w.count("audit"), w.count("seen_tokens"))
	}
}

// A deleted project is read-only for 30 days, then gone with every version and file; and files whose
// project is gone — a deleted organisation's — are removed.
func TestDeletedProjectsAndOrphans(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	day := 24 * time.Hour
	old := w.project("old", w.now.Add(-60*day))
	recent := w.project("recent", w.now.Add(-60*day))
	live := w.project("live", w.now.Add(-day))
	w.q.DeleteProject(ctx, queries.DeleteProjectParams{ID: old.ID, Now: w.now.Add(-31 * day)})
	w.q.DeleteProject(ctx, queries.DeleteProjectParams{ID: recent.ID, Now: w.now.Add(-29 * day)})
	w.bucket.files["private/999/runs/5/site/index.html"] = true // a project deleted with its organisation

	got, err := w.s.Sweep(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Projects != 1 || got.Orphans != 1 {
		t.Errorf("swept %+v", got)
	}
	if _, err := w.q.ProjectAt(ctx, queries.ProjectAtParams{OrganisationID: w.org.ID, Slug: "old"}); err == nil {
		t.Error("a project deleted 31 days ago is still there")
	}
	if w.bucket.has(ProjectPrefix(old.ID)) || w.bucket.has("private/999/") {
		t.Error("files of a project that's gone are still in the bucket")
	}
	if !w.bucket.has(ProjectPrefix(recent.ID)) || !w.bucket.has(ProjectPrefix(live.ID)) {
		t.Error("files of a project in its read-only month, or alive, were removed")
	}
	var runs int
	w.db.QueryRow(ctx, `SELECT count(*) FROM runs r JOIN repositories repo ON repo.id = r.repository_id WHERE repo.project_id = $1`, old.ID).Scan(&runs)
	if runs != 0 || w.count("repositories") != 2 {
		t.Errorf("a purged project left %d runs, %d repositories in all", runs, w.count("repositories"))
	}
}

// A project with no new version for 40 days is told so once, to the Admins and Owners who want it.
// A newer version that goes stale in turn is told again.
func TestStaleProjectsAreToldOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	day := 24 * time.Hour
	admin := w.user("ben", queries.OrgRoleAdmin)
	muted := w.user("chen", queries.OrgRoleAdmin)
	off := w.user("dana", queries.OrgRoleOwner)
	w.user("eli", queries.OrgRoleMember)
	p := w.project("immich", w.now.Add(-41*day))
	w.project("fresh", w.now.Add(-39*day))
	w.q.MuteProject(ctx, queries.MuteProjectParams{UserID: muted.ID, ProjectID: p.ID})
	w.q.SetEmailSettings(ctx, queries.SetEmailSettingsParams{UserID: off.ID, Refused: true, Stale: false})

	got, err := w.s.Sweep(ctx)
	if err != nil || got.Stale != 1 {
		t.Fatalf("swept %+v, %v", got, err)
	}
	var to []string
	for _, m := range w.out.Sent() {
		to = append(to, m.To)
	}
	if strings.Join(to, ",") != "ana@acme.dev,ben@acme.dev" {
		t.Errorf("told %v: want the Owner and the Admin who want it — not the one who stopped it for immich, the one who turned it off, nor the Member", to)
	}
	m, _ := w.out.Last(admin.Email)
	if m.Subject != "immich hasn’t had an update in 40 days" || !strings.Contains(m.Text, "/o/acme-labs/immich/setup") || !strings.Contains(m.Text, "/account/emails") {
		t.Errorf("the notice: %s\n%s", m.Subject, m.Text)
	}
	if got, _ := w.s.Sweep(ctx); got.Stale != 0 || len(w.out.Sent()) != 2 {
		t.Errorf("told again: %+v, %d emails", got, len(w.out.Sent()))
	}
	repo, _ := w.q.PrivateRepository(ctx, &p.ID)
	w.version(repo.ID, p.ID, w.now.Add(-day))
	w.now = w.now.Add(41 * day)
	if got, _ := w.s.Sweep(ctx); got.Stale != 2 {
		t.Errorf("a newer version gone stale: %+v", got)
	}
}
