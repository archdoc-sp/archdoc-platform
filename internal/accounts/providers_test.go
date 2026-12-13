package accounts

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// fakeProvider is GitLab's or Bitbucket's OAuth and user API, as much as sign-in uses.
type fakeProvider struct {
	*httptest.Server
	mu        sync.Mutex
	codes     map[string]string // code → challenge
	basicAuth bool              // Bitbucket: the client's secret in the header
	pkce      bool
	t         *testing.T
}

func newFakeProvider(t *testing.T, kind string) *fakeProvider {
	f := &fakeProvider{codes: map[string]string{}, t: t, basicAuth: kind == "bitbucket", pkce: kind == "gitlab"}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		user, pass, basic := r.BasicAuth()
		if f.basicAuth && (!basic || user != "client" || pass != "secret") || !f.basicAuth && r.Form.Get("client_secret") != "secret" {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
			return
		}
		f.mu.Lock()
		challenge, ok := f.codes[r.Form.Get("code")]
		delete(f.codes, r.Form.Get("code"))
		f.mu.Unlock()
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if !ok || (f.pkce && base64.RawURLEncoding.EncodeToString(sum[:]) != challenge) {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"access_token": "tok", "token_type": "bearer"})
	})
	authed := func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer tok" }
	mux.HandleFunc("GET /oauth/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"sub": "7001", "name": "Ben Ortiz", "nickname": "bortiz", "email": "ben@acme.dev", "email_verified": true})
	})
	mux.HandleFunc("GET /2.0/user", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"uuid": "{5b1c-uuid}", "display_name": "Chen Li", "nickname": "chenli",
			"links": map[string]any{"avatar": map[string]string{"href": "https://avatars.example/chen"}}})
	})
	mux.HandleFunc("GET /2.0/user/emails", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"email": "old@acme.dev", "is_primary": false, "is_confirmed": true},
			{"email": "chen@acme.dev", "is_primary": true, "is_confirmed": true}}})
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

// GitLab and Bitbucket sign people in as GitHub does: each its own identity, keyed on the provider's
// id; GitLab with PKCE, Bitbucket with the secret in the header and no scopes asked for.
func TestGitLabAndBitbucketSignIn(t *testing.T) {
	gl, bb := newFakeProvider(t, "gitlab"), newFakeProvider(t, "bitbucket")
	w := newWorld(t)
	svc, err := New(testdb.New(t), Config{AppURL: app, Mail: w.out, Now: w.clock, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		GitLab:    GitLab("client", "secret").WithURLs(gl.URL+"/authorize", gl.URL+"/token", gl.URL),
		Bitbucket: Bitbucket("client", "secret").WithURLs(bb.URL+"/authorize", bb.URL+"/token", bb.URL)})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	svc.Routes(mux)
	w.api.Config.Handler = mux

	if ways := w.browser().get("/auth/ways"); ways.body["gitlab"] != true || ways.body["bitbucket"] != true || ways.body["github"] != false {
		t.Errorf("ways: %s", ways.raw)
	}
	through := func(f *fakeProvider, way string) (*browser, url.Values) {
		b := w.browser()
		a := b.get("/auth/" + way + "/start")
		u, err := url.Parse(a.location)
		if err != nil || !strings.HasPrefix(a.location, f.URL+"/authorize") {
			t.Fatalf("%s start: %q", way, a.location)
		}
		q := u.Query()
		if q.Get("redirect_uri") != app+"/api/auth/"+way+"/callback" {
			t.Errorf("%s redirect: %s", way, q.Get("redirect_uri"))
		}
		f.mu.Lock()
		f.codes["c-"+way] = q.Get("code_challenge")
		f.mu.Unlock()
		back := b.get("/auth/" + way + "/callback?code=c-" + way + "&state=" + url.QueryEscape(q.Get("state")))
		if back.code != http.StatusSeeOther || strings.HasPrefix(back.location, "/signin") {
			t.Fatalf("%s callback: %d %q", way, back.code, back.location)
		}
		return b, q
	}
	ben, q := through(gl, "gitlab")
	if q.Get("scope") != "openid profile email" || q.Get("code_challenge_method") != "S256" {
		t.Errorf("GitLab was asked for %v", q)
	}
	if me := ben.me(); me.obj("user")["name"] != "Ben Ortiz" || me.list("ways")[0].(map[string]any)["provider"] != "gitlab" {
		t.Errorf("GitLab's person: %s", me.raw)
	}
	chen, q := through(bb, "bitbucket")
	if q.Has("scope") || q.Has("code_challenge") {
		t.Errorf("Bitbucket was asked for scopes or PKCE it doesn't take: %v", q)
	}
	me := chen.me()
	if me.obj("user")["email"] != "chen@acme.dev" || me.list("ways")[0].(map[string]any)["login"] != "chenli" {
		t.Errorf("Bitbucket's person: %s", me.raw)
	}
	// A return begun with one provider and brought to another signs no one in.
	b := w.browser()
	start := b.get("/auth/gitlab/start")
	state, _ := url.Parse(start.location)
	if a := b.get("/auth/bitbucket/callback?code=c-x&state=" + url.QueryEscape(state.Query().Get("state"))); a.location != "/signin?problem=failed&way=bitbucket" {
		t.Errorf("a GitLab state at Bitbucket's return: %q", a.location)
	}
	// A way not configured is said so.
	if a := w.browser().get("/auth/github/start"); a.location != "/signin?problem=unavailable&way=github" {
		t.Errorf("GitHub, not configured: %q", a.location)
	}
}
