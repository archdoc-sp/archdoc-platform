package recheck_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/forge"
	"github.com/cruzambrociogl/archdoc-platform/internal/recheck"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// files stands in for the sites bucket: what was removed.
type files struct{ removed []string }

func (f *files) Remove(_ context.Context, prefix string) error {
	f.removed = append(f.removed, prefix)
	return nil
}

// gh stands in for the hosts: what each says of a repository by name — public, or an error — and
// whom it was asked about. A repository on GitHub is named alone, one elsewhere after its host:
// "gitlab.com/c".
type gh struct {
	says  map[string]error // nil: public
	gone  map[string]bool
	asked []string
}

func (g *gh) public(_ context.Context, r forge.Repo) (bool, error) {
	n := r.Name
	if r.Host != forge.GitHub {
		n = r.Host + "/" + r.Name
	}
	g.asked = append(g.asked, n)
	if err := g.says[n]; err != nil {
		return false, err
	}
	return !g.gone[n], nil
}

// hostOf is a fixture's name as the store keeps it: "gitlab.com/c" is c on GitLab, "c" c on GitHub.
func hostOf(n string) (host, name string) {
	if h, rest, ok := strings.Cut(n, "/"); ok {
		return h, rest
	}
	return forge.GitHub, n
}

var day0 = time.Date(2026, 10, 23, 9, 0, 0, 0, time.UTC)

// fixture is a store with a documented public repository for each name — a version, so its address
// and its run's page answer — and a round that runs at *clock.
func fixture(t *testing.T, names ...string) (*store.Store, map[string]int64, *recheck.Worker, *files, *gh, *time.Time) {
	t.Helper()
	ctx := context.Background()
	s, err := store.New(testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	model, err := archdoc.Model{Name: "shop", Source: "docker-compose.yml"}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	runs := map[string]int64{}
	for _, n := range names {
		host, name := hostOf(n)
		id, err := s.Request(ctx, host, "acme", name)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Start(ctx, id); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Complete(ctx, id, store.Result{Commit: "0123abc", Engine: "test", Model: model, SiteKey: sites.RunPrefix(id) + "site/"}); err != nil {
			t.Fatal(err)
		}
		runs[n] = id
	}
	f, g, clock := &files{}, &gh{says: map[string]error{}, gone: map[string]bool{}}, day0
	w := &recheck.Worker{Store: s, Files: f, Public: g.public, Batch: 10, Now: func() time.Time { return clock }, Log: slog.New(slog.DiscardHandler)}
	return s, runs, w, f, g, &clock
}

func round(t *testing.T, w *recheck.Worker) {
	t.Helper()
	if err := w.Work(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

// shown reports whether the repository answers at its address and at its run's page.
func shown(t *testing.T, s *store.Store, name string, run int64) bool {
	t.Helper()
	ctx := context.Background()
	host, n := hostOf(name)
	_, err := s.PublicRepository(ctx, host, "acme", n)
	_, viewErr := s.View(ctx, run)
	if (err == nil) != (viewErr == nil) {
		t.Fatalf("%s: its address and its run disagree: %v, %v", name, err, viewErr)
	}
	return err == nil
}

// A repository GitHub stops showing is hidden at once and kept, then deleted — its runs' files and
// its rows — when a check a day later agrees. One still public is untouched; nothing is asked twice
// in a day.
func TestAGoneRepositoryIsHiddenThenDeleted(t *testing.T) {
	s, runs, w, f, g, clock := fixture(t, "shop", "open")
	ctx := context.Background()
	repo, _ := s.PublicRepository(ctx, "github.com", "acme", "shop")
	g.gone["shop"] = true

	round(t, w)
	if shown(t, s, "shop", runs["shop"]) || !shown(t, s, "open", runs["open"]) || len(f.removed) > 0 {
		t.Fatalf("after one 404: shop shown %v, open shown %v, removed %v", shown(t, s, "shop", runs["shop"]), shown(t, s, "open", runs["open"]), f.removed)
	}

	*clock = day0.Add(time.Hour)
	g.asked = nil
	round(t, w)
	if len(g.asked) > 0 {
		t.Errorf("asked again within the day: %v", g.asked)
	}

	*clock = day0.Add(recheck.Every + time.Hour)
	round(t, w)
	if !slices.Equal(f.removed, []string{sites.RunPrefix(runs["shop"])}) {
		t.Errorf("removed %v, want the run's files", f.removed)
	}
	if left, _ := s.RunsOf(ctx, repo.ID); len(left) > 0 {
		t.Errorf("runs left after deleting: %v", left)
	}
	if !shown(t, s, "open", runs["open"]) {
		t.Error("the public repository went too")
	}
}

// A hidden repository GitHub shows again is shown again, and nothing is deleted. Pasting it — which
// asks GitHub first — shows it too, and a later 404 starts the day over.
func TestARepositoryShownAgainIsKept(t *testing.T) {
	s, runs, w, f, g, clock := fixture(t, "shop")
	ctx := context.Background()
	g.gone["shop"] = true
	round(t, w)

	*clock = day0.Add(recheck.Every + time.Hour)
	g.gone["shop"] = false
	round(t, w)
	if !shown(t, s, "shop", runs["shop"]) || len(f.removed) > 0 {
		t.Fatalf("public again: shown %v, removed %v", shown(t, s, "shop", runs["shop"]), f.removed)
	}

	*clock = day0.Add(2*recheck.Every + 2*time.Hour)
	g.gone["shop"] = true
	round(t, w)
	if _, err := s.Request(ctx, "github.com", "acme", "shop"); err != nil {
		t.Fatal(err)
	}
	if !shown(t, s, "shop", runs["shop"]) {
		t.Error("a paste GitHub agreed with did not show it again")
	}
}

// A rate limit ends the round for its host, leaving the rest for the next; an outage concludes nothing; a
// repository being read now is not asked about.
func TestOnlyA404Concludes(t *testing.T) {
	s, runs, w, f, g, _ := fixture(t, "a", "b", "c")
	ctx := context.Background()
	g.says["a"] = forge.ErrRateLimited
	round(t, w)
	if !slices.Equal(g.asked, []string{"a"}) {
		t.Errorf("after a rate limit, asked %v", g.asked)
	}

	g.says["a"], g.gone["c"], g.asked = errors.New("502 Bad Gateway"), true, nil
	round(t, w)
	if !slices.Equal(g.asked, []string{"a", "b", "c"}) {
		t.Errorf("asked %v", g.asked)
	}
	if !shown(t, s, "a", runs["a"]) || !shown(t, s, "b", runs["b"]) || shown(t, s, "c", runs["c"]) || len(f.removed) > 0 {
		t.Errorf("after an outage for a and a 404 for c: a %v, b %v, c %v, removed %v",
			shown(t, s, "a", runs["a"]), shown(t, s, "b", runs["b"]), shown(t, s, "c", runs["c"]), f.removed)
	}

	// a was never answered, so it is due again at once; while a run of it is queued, it is not.
	if _, err := s.Request(ctx, "github.com", "acme", "a"); err != nil {
		t.Fatal(err)
	}
	g.asked = nil
	round(t, w)
	if slices.Contains(g.asked, "a") {
		t.Errorf("asked about a repository being read: %v", g.asked)
	}
}

// GitHub's rate limit stops only GitHub's checks: GitLab's and Bitbucket's repositories are still
// asked about, and one GitLab no longer shows is hidden.
func TestARateLimitStopsOnlyItsHost(t *testing.T) {
	s, runs, w, _, g, _ := fixture(t, "a", "gitlab.com/b", "c", "bitbucket.org/d", "gitlab.com/e")
	g.says["a"] = forge.ErrRateLimited
	g.gone["gitlab.com/e"] = true
	round(t, w)
	if !slices.Equal(g.asked, []string{"a", "gitlab.com/b", "bitbucket.org/d", "gitlab.com/e"}) {
		t.Errorf("after GitHub's rate limit, asked %v", g.asked)
	}
	if !shown(t, s, "gitlab.com/b", runs["gitlab.com/b"]) || shown(t, s, "gitlab.com/e", runs["gitlab.com/e"]) {
		t.Errorf("gitlab.com/b shown %v, gitlab.com/e shown %v", shown(t, s, "gitlab.com/b", runs["gitlab.com/b"]), shown(t, s, "gitlab.com/e", runs["gitlab.com/e"]))
	}
}
