package store_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// shop is a small model built through the engine's own types; line places its citations.
func shop(api string, line int) archdoc.Model {
	cite := archdoc.Provenance{File: "docker-compose.yml", Line: line}
	return archdoc.Model{
		Name:   "shop",
		Source: "docker-compose.yml",
		Nodes: []archdoc.Node{
			{ID: "api", Name: api, Kind: archdoc.Component, Prov: cite},
			{ID: "db", Name: "db", Kind: archdoc.Component, Prov: cite},
		},
		Edges: []archdoc.Edge{{From: "api", To: "db", Label: "reads and writes", Prov: []archdoc.Provenance{cite}}},
	}
}

// encoded is the model as the engine writes model.json.
func encoded(t *testing.T, m archdoc.Model) []byte {
	t.Helper()
	b, err := m.JSON()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// requested is a running run of the shop's repository.
func requested(t *testing.T, s *store.Store) int64 {
	t.Helper()
	ctx := context.Background()
	id, err := s.Request(ctx, "github.com", "acme", "shop")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func complete(t *testing.T, s *store.Store, id int64, model []byte) store.Outcome {
	t.Helper()
	out, err := s.Complete(context.Background(), id, store.Result{
		Commit: "0123abc", Engine: "test", Model: model, SiteKey: "sites/test",
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func newStore(t *testing.T) (*store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	s, err := store.New(pool)
	if err != nil {
		t.Fatal(err)
	}
	return s, pool
}

// A run is never without its job: the request enqueues it in the same transaction, and when the
// job cannot be enqueued, no run is left behind.
func TestARunAndItsJobAreOneTransaction(t *testing.T) {
	ctx := context.Background()
	s, db := newStore(t)

	id, err := s.Request(ctx, "github.com", "acme", "shop")
	if err != nil {
		t.Fatal(err)
	}
	// xmin is the transaction that wrote a row: the run and its job must share one.
	var runTx, jobTx []string
	if err := db.QueryRow(ctx, `SELECT array_agg(xmin::text) FROM runs WHERE id = $1`, id).Scan(&runTx); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT array_agg(xmin::text) FROM river_job WHERE kind = 'generate' AND (args->>'run_id')::bigint = $1`, id).Scan(&jobTx); err != nil {
		t.Fatal(err)
	}
	if len(jobTx) != 1 {
		t.Fatalf("run %d has %d generate jobs, want 1", id, len(jobTx))
	}
	if !slices.Equal(runTx, jobTx) {
		t.Errorf("the run was written in transaction %v, its job in %v", runTx, jobTx)
	}

	if _, err := db.Exec(ctx, `DROP TABLE river_job CASCADE`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Request(ctx, "github.com", "acme", "other"); err == nil {
		t.Fatal("the request succeeded with no job table")
	}
	var runs int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM runs`).Scan(&runs); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Errorf("%d runs after the failed request, want the 1 from before", runs)
	}
}

// A public repository is one row, whatever case it was pasted in: its result is a cache shared by
// everyone who asks.
func TestAPublicRepositoryIsOneRowWhateverItsCase(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	a, err := s.Request(ctx, "github.com", "Immich-App", "Immich")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Request(ctx, "github.com", "immich-app", "immich")
	if err != nil {
		t.Fatal(err)
	}
	ra, _ := s.Run(ctx, a)
	rb, _ := s.Run(ctx, b)
	if ra.RepositoryID != rb.RepositoryID {
		t.Errorf("one repository, two rows: %d and %d", ra.RepositoryID, rb.RepositoryID)
	}
}

// The JSONB is not the bytes the engine wrote, so the stored hash is of those bytes — and the
// stored fingerprint is the engine's own.
func TestAStoredModelKeepsTheHashOfTheEnginesBytes(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	m := shop("api", 3)
	written := encoded(t, m)

	id := requested(t, s)
	complete(t, s, id, written)
	run, err := s.Run(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(run.Model, written) {
		t.Fatal("the JSONB came back as the bytes written; the hash beside it would be unneeded")
	}
	if sum := sha256.Sum256(written); !bytes.Equal(run.ModelSha256, sum[:]) {
		t.Errorf("model_sha256 is %x, want the hash of the bytes written, %x", run.ModelSha256, sum)
	}
	want, _ := archdoc.Fingerprint(m)
	if run.Fingerprint == nil || *run.Fingerprint != want {
		t.Errorf("fingerprint is %v, want the engine's %s", run.Fingerprint, want)
	}
}

// A run that changes nothing records nothing: a moved citation is the same version, and points at
// it; a renamed service is a new one. An architecture that comes back after a change is a new
// version again, as in the engine's history.
func TestARunThatChangesNothingRecordsNothing(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	first := requested(t, s)
	if out := complete(t, s, first, encoded(t, shop("api", 3))); !out.Changed {
		t.Fatal("the first run recorded no version")
	}

	moved := requested(t, s)
	out := complete(t, s, moved, encoded(t, shop("api", 4)))
	if out.Changed || out.Version != first {
		t.Fatalf("a moved citation: %+v, want unchanged, version %d", out, first)
	}
	run, _ := s.Run(ctx, moved)
	if run.Status != queries.RunStatusUnchanged || run.Model != nil || run.SiteKey != nil {
		t.Errorf("the unchanged run recorded something: status %s, model %d bytes, site %v", run.Status, len(run.Model), run.SiteKey)
	}

	renamed := requested(t, s)
	if out := complete(t, s, renamed, encoded(t, shop("gateway", 3))); !out.Changed {
		t.Error("a renamed service was not a new version")
	}
	back := requested(t, s)
	if out := complete(t, s, back, encoded(t, shop("api", 3))); !out.Changed {
		t.Error("the architecture coming back was not a new version")
	}

	versions, err := s.Versions(ctx, run.RepositoryID)
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, v := range versions {
		got = append(got, v.ID)
	}
	if want := []int64{back, renamed, first}; !slices.Equal(got, want) {
		t.Errorf("versions %v, want %v", got, want)
	}
}

// A run finishes once: completing or failing it again is an error, not a second result.
func TestARunFinishesOnce(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	id := requested(t, s)
	complete(t, s, id, encoded(t, shop("api", 3)))
	if _, err := s.Complete(ctx, id, store.Result{Commit: "c", Engine: "e", Model: encoded(t, shop("other", 3)), SiteKey: "k"}); err == nil {
		t.Error("a done run was completed again")
	}
	if err := s.Fail(ctx, id, store.Failed, errors.New("late")); err == nil {
		t.Error("a done run was failed afterwards")
	}
	if err := s.Start(ctx, id); err == nil {
		t.Error("a done run was started again")
	}
}

// The commit a run reads is named while it works; once the run has finished, its record stands.
func TestARunningRunNamesItsCommit(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	id := requested(t, s)
	if err := s.SetCommit(ctx, id, "c1"); err != nil {
		t.Fatal(err)
	}
	if run, err := s.Run(ctx, id); err != nil || run.CommitSha == nil || *run.CommitSha != "c1" {
		t.Errorf("running: commit %v (%v), want c1", run.CommitSha, err)
	}

	complete(t, s, id, encoded(t, shop("api", 3)))
	if err := s.SetCommit(ctx, id, "late"); err != nil {
		t.Fatal(err)
	}
	if run, _ := s.Run(ctx, id); *run.CommitSha != "0123abc" {
		t.Errorf("done: commit %s, want the one it finished with", *run.CommitSha)
	}
}

// A result stored at a commit is reused only for that commit and the engine that made it — and a
// reuse of a run that was itself unchanged points at the version, not at that run.
func TestAStoredResultIsReusedAtItsCommitByItsEngine(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	first := requested(t, s)
	if _, err := s.Complete(ctx, first, store.Result{Commit: "c1", Engine: "v1", Model: encoded(t, shop("api", 3)), SiteKey: "k"}); err != nil {
		t.Fatal(err)
	}
	unchanged := requested(t, s)
	if _, err := s.Complete(ctx, unchanged, store.Result{Commit: "c2", Engine: "v1", Model: encoded(t, shop("api", 4)), SiteKey: "k"}); err != nil {
		t.Fatal(err)
	}
	run, _ := s.Run(ctx, first)

	for _, c := range []struct {
		commit, engine string
		reused         bool
	}{
		{"c1", "v1", true},  // the same commit, the same engine
		{"c2", "v1", true},  // the unchanged run's commit: its version is the first
		{"c1", "v2", false}, // another engine
		{"c3", "v1", false}, // another commit
	} {
		id := requested(t, s)
		out, ok, err := s.Reuse(ctx, store.Job{Run: id, Repository: run.RepositoryID}, c.commit, c.engine)
		if err != nil {
			t.Fatal(err)
		}
		if ok != c.reused {
			t.Errorf("%s by %s: reused %v, want %v", c.commit, c.engine, ok, c.reused)
			continue
		}
		if ok && (out.Version != first || out.Changed) {
			t.Errorf("%s by %s: %+v, want version %d, unchanged", c.commit, c.engine, out, first)
		}
		if !ok {
			s.Fail(ctx, id, store.Failed, errors.New("not reused"))
		}
	}
}

// The seed asks again for a repository whose runs all failed, and for no other.
// The same owner and name on two hosts are two repositories, each found only on its own host; a
// GitLab project's owner is its whole namespace, and its address the host's own.
func TestARepositoryIsFoundOnItsOwnHost(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	hub, err := s.Request(ctx, "github.com", "acme", "shop")
	if err != nil {
		t.Fatal(err)
	}
	lab, err := s.Request(ctx, "gitlab.com", "acme/tools", "shop")
	if err != nil {
		t.Fatal(err)
	}
	bucket, err := s.Request(ctx, "bitbucket.org", "acme", "shop")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int64]bool{}
	for _, id := range []int64{hub, lab, bucket} {
		r, _ := s.Run(ctx, id)
		ids[r.RepositoryID] = true
	}
	if len(ids) != 3 {
		t.Errorf("three hosts' repositories are %d rows", len(ids))
	}
	repo, err := s.PublicRepository(ctx, "gitlab.com", "ACME/Tools", "Shop")
	if err != nil || repo.Host != "gitlab.com" || repo.Owner != "acme/tools" || repo.URL != "https://gitlab.com/acme/tools/shop" {
		t.Errorf("on GitLab: %+v %v", repo, err)
	}
	if _, err := s.PublicRepository(ctx, "gitlab.com", "acme", "shop"); !errors.Is(err, store.ErrNoRepository) {
		t.Errorf("GitHub's acme/shop found on GitLab: %v", err)
	}
	if covered, _ := s.Covered(ctx, "bitbucket.org", "acme", "shop"); !covered {
		t.Error("Bitbucket's run did not cover its repository")
	}
	if covered, _ := s.Covered(ctx, "bitbucket.org", "acme", "other"); covered {
		t.Error("a repository never asked for is covered")
	}
	if j, err := s.ForJob(ctx, lab); err != nil || j.Host != "gitlab.com" || j.Owner != "acme/tools" || j.Name != "shop" {
		t.Errorf("the job: %+v %v", j, err)
	}
	if v, err := s.View(ctx, bucket); err != nil || v.Host != "bitbucket.org" || v.Repository == nil || *v.Repository != "https://bitbucket.org/acme/shop" {
		t.Errorf("the run's view: %+v %v", v, err)
	}
}

func TestCoveredIgnoresFailedRuns(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	id, err := s.Request(ctx, "github.com", "acme", "shop")
	if err != nil {
		t.Fatal(err)
	}
	if covered, _ := s.Covered(ctx, "github.com", "ACME", "Shop"); !covered {
		t.Error("a queued run did not cover its repository")
	}
	s.Fail(ctx, id, store.Failed, errors.New("broken"))
	if covered, _ := s.Covered(ctx, "github.com", "acme", "shop"); covered {
		t.Error("a failed run covered its repository")
	}
}

// A repository is found by its name in any case; its versions are its runs that recorded one,
// newest first, with the file each was read from; its latest run is the latest whatever became of
// it; a version's model is found only through its own repository.
func TestARepositoryHasItsVersions(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	if _, err := s.PublicRepository(ctx, "github.com", "acme", "shop"); !errors.Is(err, store.ErrNoRepository) {
		t.Fatalf("a repository never asked for: %v", err)
	}
	first := requested(t, s)
	complete(t, s, first, encoded(t, shop("api", 3)))
	second := requested(t, s)
	if _, err := s.Complete(ctx, second, store.Result{Commit: "c2", Engine: "test", Model: encoded(t, shop("gateway", 3)), SiteKey: "k2"}); err != nil {
		t.Fatal(err)
	}
	pending := requested(t, s)

	repo, err := s.PublicRepository(ctx, "github.com", "ACME", "Shop")
	if err != nil || repo.Owner != "acme" || repo.URL != "https://github.com/acme/shop" {
		t.Fatalf("by name: %+v %v", repo, err)
	}
	versions, err := s.RepositoryVersions(ctx, repo.ID, "")
	if err != nil || len(versions) != 2 || versions[0].ID != second || versions[0].Source != "docker-compose.yml" {
		t.Errorf("versions: %+v %v", versions, err)
	}
	if id, ok, err := s.LatestRun(ctx, repo.ID, ""); err != nil || !ok || id != pending {
		t.Errorf("latest run: %d %v %v, want %d", id, ok, err, pending)
	}
	if m, err := s.VersionModel(ctx, repo.ID, first); err != nil || m.Nodes[0].Name != "api" {
		t.Errorf("version %d: %+v %v", first, m.Nodes, err)
	}
	if _, err := s.VersionModel(ctx, repo.ID+1, first); err == nil {
		t.Error("a version was found through another repository")
	}
	if _, err := s.VersionModel(ctx, repo.ID, pending); err == nil {
		t.Error("a run that is not a version was read as one")
	}
}

// What the engine says is kept while a run runs, and not after.
func TestProgressIsKeptWhileARunRuns(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	id := requested(t, s)
	if err := s.SetProgress(ctx, id, []byte(`{"doing":"reading NestJS in server"}`)); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.View(ctx, id); !bytes.Contains(v.Progress, []byte("reading NestJS")) {
		t.Errorf("running: %s", v.Progress)
	}
	complete(t, s, id, encoded(t, shop("api", 3)))
	s.SetProgress(ctx, id, []byte(`{"doing":"late"}`))
	if v, _ := s.View(ctx, id); bytes.Contains(v.Progress, []byte("late")) {
		t.Errorf("a finished run's progress changed: %s", v.Progress)
	}
}

// The same architecture read again: by the same engine, the version keeps its site; by another,
// the version shows the newer engine's site, and says which it replaced. A development engine is
// never the same engine.
func TestAnotherEngineRefreshesTheVersionsSite(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	m := encoded(t, shop("api", 3))
	finish := func(engine, site string) store.Outcome {
		t.Helper()
		out, err := s.Complete(ctx, requested(t, s), store.Result{Commit: "c", Engine: engine, Model: m, SiteKey: site})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	first := finish("v1", "runs/1/site/")
	if out := finish("v1", "runs/2/site/"); out.Changed || out.Refreshed {
		t.Errorf("the same engine: %+v", out)
	}
	if out := finish("v2", "runs/3/site/"); out.Changed || !out.Refreshed || out.Replaced != "runs/1/site/" || out.Version != first.Version {
		t.Errorf("another engine: %+v", out)
	}
	if v, _ := s.View(ctx, first.Version); v.SiteKey == nil || *v.SiteKey != "runs/3/site/" {
		t.Errorf("the version's site: %v", v.SiteKey)
	}
	if out := finish("devel", "runs/4/site/"); !out.Refreshed || out.Replaced != "runs/3/site/" {
		t.Errorf("a development engine: %+v", out)
	}
	if out := finish("devel", "runs/5/site/"); !out.Refreshed {
		t.Errorf("a development engine again: %+v", out)
	}
}

// Each line is a history of its own: the same architecture on a branch is that branch's first
// version, not "unchanged" against the default branch's; a commit read on one line is not reused
// for another; and a commit's line knows its commit from the request.
func TestLinesAreHistoriesOfTheirOwn(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	model := encoded(t, shop("api", 4))
	read := func(line, commit string) (int64, store.Outcome) {
		t.Helper()
		id, err := s.RequestLine(ctx, "github.com", "acme", "shop", line)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Start(ctx, id); err != nil {
			t.Fatal(err)
		}
		out, err := s.Complete(ctx, id, store.Result{Commit: commit, Engine: "v1", Model: model, SiteKey: "k"})
		if err != nil {
			t.Fatal(err)
		}
		return id, out
	}
	main, _ := read("", "c1")
	dev, out := read("heads/dev", "c1")
	if !out.Changed || out.Version != dev {
		t.Errorf("a branch's first read: %+v, want a version of its own", out)
	}
	if _, out := read("heads/dev", "c2"); out.Changed || out.Version != dev {
		t.Errorf("the branch again, the same architecture: %+v, want unchanged against %d", out, dev)
	}

	id, err := s.RequestLine(ctx, "github.com", "acme", "shop", "tags/v1")
	if err != nil {
		t.Fatal(err)
	}
	s.Start(ctx, id)
	j, _ := s.ForJob(ctx, id)
	if _, ok, _ := s.Reuse(ctx, j, "c1", "v1"); ok {
		t.Error("a tag reused the default branch's version at the same commit")
	}

	repo, _ := s.PublicRepository(ctx, "github.com", "acme", "shop")
	for line, want := range map[string]int64{"": main, "heads/dev": dev} {
		vs, err := s.RepositoryVersions(ctx, repo.ID, line)
		if err != nil || len(vs) != 1 || vs[0].ID != want {
			t.Errorf("line %q: versions %+v, %v — want only %d", line, vs, err, want)
		}
	}
	lines, _ := s.Lines(ctx, repo.ID)
	if len(lines) != 2 || lines[0].Ref != "" || lines[1].Ref != "heads/dev" {
		t.Errorf("lines %+v, want the default, then heads/dev", lines)
	}

	sha := "0123456789abcdef0123456789abcdef01234567"
	id, err = s.RequestLine(ctx, "github.com", "acme", "shop", "commit/"+sha)
	if err != nil {
		t.Fatal(err)
	}
	if j, _ := s.ForJob(ctx, id); j.Line != "commit/"+sha || j.Commit != sha {
		t.Errorf("a commit's run: %+v", j)
	}
	if _, err := s.RequestLine(ctx, "github.com", "acme", "shop", "branch-without-a-kind"); err == nil {
		t.Error("a line that is no line was recorded")
	}
}

// A run's explanation is kept with what it cost, served as its version's, found again by its
// architecture so it is not paid for twice, and handed to a version that has none by a later run
// that changed nothing.
func TestAnExplanationIsKeptAndFoundAgain(t *testing.T) {
	s, _ := newStore(t)
	ctx := context.Background()
	model := encoded(t, shop("api", 3))
	m := shop("api", 3)
	fp, _ := archdoc.Fingerprint(m)

	first := requested(t, s)
	if err := s.Explained(ctx, first, store.Explanation{Error: "not explained: it would cost more than a run may spend"}); err != nil {
		t.Fatal(err)
	}
	complete(t, s, first, model)
	got, err := s.Interpretation(ctx, first)
	if err != nil || got.Interpretation != nil || got.InterpretationError == nil {
		t.Fatalf("a version not explained: %+v, %v", got, err)
	}
	j, _ := s.ForJob(ctx, first)
	if _, ok, err := s.ExplainedAt(ctx, j.Repository, fp); ok || err != nil {
		t.Errorf("found an explanation where there is none: %v", err)
	}

	// The next run changes nothing, and is explained: the version takes its explanation.
	second := requested(t, s)
	it := []byte(`{"thesis":{"text":"A shop.","cites":["api"],"mark":"written-by-ai"}}`)
	if err := s.Explained(ctx, second, store.Explanation{Interpretation: it, Cost: 0.0102, TokensIn: 30000, TokensOut: 12000, Models: archdoc.Haiku}); err != nil {
		t.Fatal(err)
	}
	if out := complete(t, s, second, model); out.Changed || out.Version != first {
		t.Fatalf("the second run: %+v", out)
	}
	for _, id := range []int64{first, second} {
		got, err := s.Interpretation(ctx, id)
		if err != nil || !bytes.Contains(got.Interpretation, []byte("A shop.")) {
			t.Errorf("run %d serves %s, %v", id, got.Interpretation, err)
		}
	}
	if b, ok, err := s.ExplainedAt(ctx, j.Repository, fp); !ok || err != nil || !bytes.Contains(b, []byte("A shop.")) {
		t.Errorf("the architecture's explanation is not found again: %s, %v", b, err)
	}
	if _, ok, _ := s.ExplainedAt(ctx, j.Repository, "another architecture"); ok {
		t.Error("an explanation found for another architecture")
	}
}

// A private project's versions are never read by run id, as a pasted public repository's are: those
// reads answer only for public repositories, and a private one is read through its project, after
// authorize (platform-plan §8.4). Turned private, the same run is not found.
func TestAPrivateRunIsNotReadByItsID(t *testing.T) {
	s, pool := newStore(t)
	ctx := context.Background()
	id := requested(t, s)
	if err := s.Explained(ctx, id, store.Explanation{Interpretation: []byte(`{"thesis":{"text":"A shop."}}`)}); err != nil {
		t.Fatal(err)
	}
	complete(t, s, id, encoded(t, shop("api", 3)))
	if _, err := s.View(ctx, id); err != nil {
		t.Fatalf("the public run: %v", err)
	}
	if _, err := s.Interpretation(ctx, id); err != nil {
		t.Fatalf("the public run's explanation: %v", err)
	}
	_, err := pool.Exec(ctx, `
		WITH o AS (INSERT INTO organisations (name, slug) VALUES ('Acme Labs', 'acme-labs') RETURNING id),
		     p AS (INSERT INTO projects (public_id, organisation_id, name, slug, provider, repo_owner, repo_name)
		           SELECT 'prj_test', o.id, 'shop', 'shop', 'github', 'acme', 'shop' FROM o RETURNING id)
		UPDATE repositories SET visibility = 'private', project_id = (SELECT id FROM p)
		WHERE id = (SELECT repository_id FROM runs WHERE id = $1)`, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.View(ctx, id); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("a private run by its id: %v, want not found", err)
	}
	if _, err := s.Interpretation(ctx, id); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("a private run's explanation by its id: %v, want not found", err)
	}
	if _, err := s.PublicRepository(ctx, "github.com", "acme", "shop"); !errors.Is(err, store.ErrNoRepository) {
		t.Errorf("a private repository by its name: %v, want none", err)
	}
	// A private repository must belong to a project, and a public one to none.
	if _, err := pool.Exec(ctx, `UPDATE repositories SET project_id = NULL WHERE project_id IS NOT NULL`); err == nil {
		t.Error("a private repository without its project was stored")
	}
}
