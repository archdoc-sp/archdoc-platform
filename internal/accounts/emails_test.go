package accounts

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// A change to an account is always told to it: a way in added or removed, every session signed out,
// the account deleted.
func TestAccountChangesAreTold(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	b.signInByEmail("ana@acme.dev")
	b.signInWithGitHub(ana, "/auth/github/start?add=1")
	if m, ok := w.out.Last("ana@acme.dev"); !ok || m.Subject != "A way into your archdoc account was added" || !strings.Contains(m.Text, "GitHub (ana-ruiz)") {
		t.Errorf("adding GitHub: %+v", m)
	}
	ways := b.me().list("ways")
	gh := int(ways[1].(map[string]any)["id"].(float64))
	b.post("/me/ways/"+itoa(gh)+"/remove", nil).want(t, http.StatusOK, "remove GitHub")
	if m, _ := w.out.Last("ana@acme.dev"); m.Subject != "A way into your archdoc account was removed" {
		t.Errorf("removing GitHub: %+v", m)
	}
	b.post("/auth/signout-everywhere", nil).want(t, http.StatusOK, "everywhere")
	if m, _ := w.out.Last("ana@acme.dev"); m.Subject != "You were signed out of archdoc everywhere" {
		t.Errorf("signing out everywhere: %+v", m)
	}
	b.signInByEmail("ana@acme.dev")
	b.post("/me/delete", nil).want(t, http.StatusOK, "delete")
	if m, _ := w.out.Last("ana@acme.dev"); m.Subject != "Your archdoc account was deleted" {
		t.Errorf("deleting the account: %+v", m)
	}
	// An email link to the address of an account that came another way adds a way in, and says so.
	gh2 := w.browser()
	gh2.signInWithGitHub(ghUser{ID: 3003, Login: "ben-o", Name: "Ben Ortiz", Email: "ben@acme.dev", Verified: true}, "/auth/github/start")
	w.browser().signInByEmail("ben@acme.dev")
	found := false
	for _, m := range w.out.Sent() {
		found = found || (m.To == "ben@acme.dev" && m.Subject == "A way into your archdoc account was added" && strings.Contains(m.Text, "an email link to ben@acme.dev"))
	}
	if !found {
		t.Error("an email link adding a way in wasn't told")
	}
}

// The emails an Admin or Owner chooses: two switches, and a project stopped — only one they manage.
func TestEmailSettings(t *testing.T) {
	a := newAcme(t)
	got := a.ana.get("/me/emails").want(t, http.StatusOK, "settings")
	if got.body["refused"] != true || got.body["stale"] != true || got.body["manages"] != true || len(got.list("projects")) != 2 {
		t.Fatalf("the defaults: %s", got.raw)
	}
	a.ana.post("/me/emails", map[string]bool{"stale": false}).want(t, http.StatusOK, "turn one off")
	id := got.list("projects")[0].(map[string]any)["id"].(string)
	a.ana.post("/me/emails/projects/"+id, map[string]bool{"muted": true}).want(t, http.StatusOK, "stop one project")
	got = a.ana.get("/me/emails")
	if got.body["refused"] != true || got.body["stale"] != false || got.list("projects")[0].(map[string]any)["muted"] != true {
		t.Errorf("after choosing: %s", got.raw)
	}
	chen := a.join(t, "chen@acme.dev", "chen@acme.dev", "member", "")
	if m := chen.get("/me/emails"); m.body["manages"] != false || len(m.list("projects")) != 0 {
		t.Errorf("a member's: %s", m.raw)
	}
	chen.post("/me/emails/projects/"+id, map[string]bool{"muted": true}).want(t, http.StatusNotFound, "a project a member doesn't manage")
	a.ana.post("/me/emails/projects/prj_nothing", map[string]bool{"muted": true}).want(t, http.StatusNotFound, "no such project")
}

// Deleting an organisation removes its projects' files at once — the purge — and a personal space's
// with its account.
func TestDeletingRemovesFiles(t *testing.T) {
	w := newWorld(t)
	var purged []int64
	svc, err := New(testdb.New(t), Config{AppURL: app, Mail: w.out, Now: w.clock, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Purge: func(_ context.Context, ids []int64) { purged = append(purged, ids...) }})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	svc.Routes(mux)
	w.api.Config.Handler = mux
	b := w.browser()
	b.signInByEmail("ana@acme.dev")
	b.post("/orgs", map[string]string{"name": "Acme Labs"}).want(t, http.StatusCreated, "org")
	b.post("/orgs/acme-labs/projects", map[string]string{"name": "immich", "provider": "github", "repository": "a/immich"}).want(t, http.StatusCreated, "p1")
	b.post("/orgs/acme-labs/projects", map[string]string{"name": "billing", "provider": "github", "repository": "a/billing"}).want(t, http.StatusCreated, "p2")
	b.post("/orgs/acme-labs/delete", map[string]string{"confirm": "Acme Labs"}).want(t, http.StatusOK, "delete")
	if len(purged) != 2 {
		t.Errorf("purged %v, want the organisation's two projects", purged)
	}
	b.post("/orgs/"+b.personal()+"/projects", map[string]string{"name": "notes", "provider": "github", "repository": "a/notes"}).want(t, http.StatusCreated, "p3")
	b.post("/me/delete", nil).want(t, http.StatusOK, "delete account")
	if len(purged) != 3 || slices.Contains(purged[:2], purged[2]) {
		t.Errorf("purged %v, want the personal space's project too", purged)
	}
}
