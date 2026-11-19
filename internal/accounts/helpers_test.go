package accounts

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

const app = "https://app.archdoc.test"

// world is the API's accounts on a database of its own, a fake GitHub, an outbox and a clock.
type world struct {
	t   *testing.T
	api *httptest.Server
	svc *Service
	gh  *fakeGitHub
	out *mail.Outbox

	mu  sync.Mutex
	now time.Time
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, out: &mail.Outbox{}, now: time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)}
	w.gh = newFakeGitHub(t)
	svc, err := New(testdb.New(t), Config{
		AppURL: app,
		GitHub: &Provider{ClientID: "client", ClientSecret: "secret", AuthURL: w.gh.URL + "/login/oauth/authorize",
			TokenURL: w.gh.URL + "/login/oauth/access_token", APIURL: w.gh.URL},
		Mail: w.out,
		Now:  w.clock,
		Log:  slog.New(slog.NewTextHandler(testLog{t}, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	w.svc = svc
	mux := http.NewServeMux()
	svc.Routes(mux)
	w.api = httptest.NewServer(mux)
	t.Cleanup(w.api.Close)
	return w
}

func (w *world) clock() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.now
}

func (w *world) pass(d time.Duration) {
	w.mu.Lock()
	w.now = w.now.Add(d)
	w.mu.Unlock()
}

// testLog shows the service's log under the test it belongs to, and only when it fails.
type testLog struct{ t *testing.T }

func (l testLog) Write(b []byte) (int, error) {
	l.t.Log(strings.TrimSpace(string(b)))
	return len(b), nil
}

// browser keeps cookies as a browser would for the app's origin, and sends what the app's page sends.
type browser struct {
	w       *world
	cookies map[string]string
	origin  string
}

func (w *world) browser() *browser { return &browser{w: w, cookies: map[string]string{}, origin: app} }

type answer struct {
	code     int
	body     map[string]any
	raw      []byte
	location string
}

func (b *browser) do(method, path string, in any) answer {
	b.w.t.Helper()
	var r io.Reader
	if in != nil {
		j, _ := json.Marshal(in)
		r = bytes.NewReader(j)
	}
	req, _ := http.NewRequest(method, b.w.api.URL+path, r)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method == http.MethodPost && b.origin != "" {
		req.Header.Set("Origin", b.origin)
	}
	for k, v := range b.cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		b.w.t.Fatal(err)
	}
	defer res.Body.Close()
	for _, c := range res.Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			if !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" {
				b.w.t.Errorf("cookie %s: want Secure, HttpOnly, Path=/ and no Domain (__Host-)", c.Name)
			}
			b.cookies[c.Name] = c.Value
		}
	}
	a := answer{code: res.StatusCode, location: res.Header.Get("Location")}
	a.raw, _ = io.ReadAll(res.Body)
	json.Unmarshal(a.raw, &a.body)
	return a
}

func (b *browser) get(path string) answer          { return b.do(http.MethodGet, path, nil) }
func (b *browser) post(path string, in any) answer { return b.do(http.MethodPost, path, in) }
func (a answer) str(k string) string               { s, _ := a.body[k].(string); return s }
func (a answer) list(k string) []any               { l, _ := a.body[k].([]any); return l }
func (a answer) obj(k string) map[string]any       { m, _ := a.body[k].(map[string]any); return m }
func (b *browser) signedIn() bool                  { return b.get("/me").body["signed_in"] == true }
func (b *browser) me() answer                      { return b.get("/me") }
func (b *browser) userID() float64                 { id, _ := b.me().obj("user")["id"].(float64); return id }
func (b *browser) personal() string {
	return b.me().list("organisations")[0].(map[string]any)["slug"].(string)
}

func (a answer) want(t *testing.T, code int, what string) answer {
	t.Helper()
	if a.code != code {
		t.Fatalf("%s: answered %d, want %d — %s", what, a.code, code, a.raw)
	}
	return a
}

// ---- signing in ----

var linkToken = regexp.MustCompile(`#t=([A-Za-z0-9_-]+)`)

// tokenIn is the token of the latest link sent to an address.
func (w *world) tokenIn(to string) string {
	w.t.Helper()
	m, ok := w.out.Last(to)
	if !ok {
		w.t.Fatalf("no email to %s", to)
	}
	got := linkToken.FindStringSubmatch(m.Text)
	if got == nil {
		w.t.Fatalf("no link in the email to %s:\n%s", to, m.Text)
	}
	return got[1]
}

// signInByEmail asks for a link, and presses its page's button.
func (b *browser) signInByEmail(email string) answer {
	b.w.t.Helper()
	// Past the limit of one link a minute to an address.
	b.w.pass(2 * time.Minute)
	b.post("/auth/email", map[string]string{"email": email}).want(b.w.t, http.StatusAccepted, "asking for a link")
	return b.post("/auth/email/confirm", map[string]string{"token": b.w.tokenIn(email)}).want(b.w.t, http.StatusOK, "the link's button")
}

// signInWithGitHub goes through GitHub as the person, returning where the app is sent at the end.
func (b *browser) signInWithGitHub(person ghUser, start string) string {
	b.w.t.Helper()
	a := b.get(start)
	if a.code != http.StatusSeeOther {
		b.w.t.Fatalf("start: %d %s", a.code, a.raw)
	}
	u, err := url.Parse(a.location)
	if err != nil || !strings.HasPrefix(a.location, b.w.gh.URL+"/login/oauth/authorize") {
		return a.location
	}
	q := u.Query()
	if q.Get("scope") != "user:email" || q.Get("code_challenge_method") != "S256" || q.Get("redirect_uri") != app+"/api/auth/github/callback" {
		b.w.t.Fatalf("GitHub was asked for %v", q)
	}
	code := b.w.gh.approve(person, q.Get("code_challenge"))
	back := b.get("/auth/github/callback?code=" + code + "&state=" + url.QueryEscape(q.Get("state")))
	if back.code != http.StatusSeeOther {
		b.w.t.Fatalf("callback: %d %s", back.code, back.raw)
	}
	return back.location
}

// ---- a fake GitHub ----

type ghUser struct {
	ID       int64
	Login    string
	Name     string
	Email    string
	Verified bool
}

type fakeGitHub struct {
	*httptest.Server
	mu     sync.Mutex
	codes  map[string]ghGrant
	tokens map[string]ghUser
	n      int
}

type ghGrant struct {
	user      ghUser
	challenge string
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	g := &fakeGitHub{codes: map[string]ghGrant{}, tokens: map[string]ghUser{}}
	mux := http.NewServeMux()
	// The code for a token, once, and only with the verifier whose challenge GitHub was shown (PKCE).
	mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		g.mu.Lock()
		defer g.mu.Unlock()
		grant, ok := g.codes[r.Form.Get("code")]
		delete(g.codes, r.Form.Get("code"))
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if !ok || r.Form.Get("client_secret") != "secret" || base64.RawURLEncoding.EncodeToString(sum[:]) != grant.challenge {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"error": "bad_verification_code"})
			return
		}
		g.n++
		token := "gho_" + grant.user.Login + string(rune('a'+g.n))
		g.tokens[token] = grant.user
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"access_token": token, "token_type": "bearer", "scope": "user:email"})
	})
	who := func(r *http.Request) (ghUser, bool) {
		g.mu.Lock()
		defer g.mu.Unlock()
		u, ok := g.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
		return u, ok
	}
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		u, ok := who(r)
		if !ok {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"id": u.ID, "login": u.Login, "name": u.Name, "avatar_url": "https://avatars.example/" + u.Login})
	})
	mux.HandleFunc("GET /user/emails", func(w http.ResponseWriter, r *http.Request) {
		u, ok := who(r)
		if !ok {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode([]map[string]any{{"email": "noreply@users.example", "primary": false, "verified": true},
			{"email": u.Email, "primary": true, "verified": u.Verified}})
	})
	g.Server = httptest.NewServer(mux)
	t.Cleanup(g.Close)
	return g
}

// approve is the person pressing Authorize on GitHub's page: a code for the app.
func (g *fakeGitHub) approve(u ghUser, challenge string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n++
	code := "code" + string(rune('a'+g.n%26)) + u.Login
	g.codes[code] = ghGrant{user: u, challenge: challenge}
	return code
}
