package accounts

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

var ana = ghUser{ID: 1001, Login: "ana-ruiz", Name: "Ana Ruiz", Email: "ana@acme.dev", Verified: true}

// GitHub signs a new person in: an account, its personal space, a session; again, the same account,
// whatever their login has become — the identity is GitHub's numeric id.
func TestGitHubSignIn(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	if b.signedIn() {
		t.Fatal("signed in before anything")
	}
	to := b.signInWithGitHub(ana, "/auth/github/start")
	if to != "/o/ana-ruiz" {
		t.Errorf("landed on %q, want the personal space", to)
	}
	me := b.me()
	if me.obj("user")["name"] != "Ana Ruiz" || me.obj("user")["initials"] != "AR" || me.obj("user")["email"] != "ana@acme.dev" {
		t.Errorf("me: %s", me.raw)
	}
	orgs := me.list("organisations")
	if len(orgs) != 1 || orgs[0].(map[string]any)["personal"] != true || orgs[0].(map[string]any)["role"] != "owner" {
		t.Errorf("organisations: %v", orgs)
	}
	first := b.userID()

	renamed := ana
	renamed.Login = "ana-r"
	again := w.browser()
	if to := again.signInWithGitHub(renamed, "/auth/github/start?next=/o/acme"); to != "/o/acme" {
		t.Errorf("landed on %q, want where the sign-in began", to)
	}
	if again.userID() != first {
		t.Error("a renamed GitHub login made a second account")
	}
	if ways := again.me().list("ways"); len(ways) != 1 || ways[0].(map[string]any)["login"] != "ana-r" {
		t.Errorf("ways: %v", ways)
	}
	// Where to go after is a path of the app, never another site.
	if to := w.browser().signInWithGitHub(renamed, "/auth/github/start?next=//evil.example/x"); to != "/o/ana-ruiz" {
		t.Errorf("an outside next was followed: %q", to)
	}
}

// A return this browser did not start signs no one in: no state cookie, another state, a cancelled
// page, a code GitHub will not exchange without its verifier.
func TestForgedCallback(t *testing.T) {
	w := newWorld(t)
	stranger := w.browser()
	code := w.gh.approve(ana, "x")
	if a := stranger.get("/auth/github/callback?code=" + code + "&state=abc"); a.location != "/signin?problem=failed&way=github" || stranger.signedIn() {
		t.Errorf("a callback with no state cookie: %d %q", a.code, a.location)
	}

	b := w.browser()
	start := b.get("/auth/github/start")
	if _, ok := b.cookies[stateCookie]; !ok {
		t.Fatal("no state cookie")
	}
	if a := b.get("/auth/github/callback?code=" + code + "&state=another"); a.location != "/signin?problem=failed&way=github" || b.signedIn() {
		t.Errorf("another state: %q", a.location)
	}
	if _, ok := b.cookies[stateCookie]; ok {
		t.Error("the state cookie outlived its return")
	}

	start = b.get("/auth/github/start")
	state := strings.SplitN(strings.SplitN(start.location, "state=", 2)[1], "&", 2)[0]
	if a := b.get("/auth/github/callback?error=access_denied&state=" + state); a.location != "/signin?problem=cancelled&way=github" {
		t.Errorf("cancelled: %q", a.location)
	}

	// The right state, but a code approved for another challenge: the exchange fails without its verifier.
	start = b.get("/auth/github/start")
	state = strings.SplitN(strings.SplitN(start.location, "state=", 2)[1], "&", 2)[0]
	code = w.gh.approve(ana, "a challenge this browser never made")
	if a := b.get("/auth/github/callback?code=" + code + "&state=" + state); a.location != "/signin?problem=failed&way=github" || b.signedIn() {
		t.Errorf("a code without its verifier: %q", a.location)
	}
}

// An email link: the same answer for any address; its page spends nothing; a GET spends nothing; the
// button signs in once; and never after fifteen minutes.
func TestEmailLink(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	known := b.signInByEmail("ben@acme.dev")
	if known.str("next") != "/o/ben" || !b.signedIn() {
		t.Fatalf("signed in by link: %s", known.raw)
	}
	if b.me().obj("user")["name"] != "ben" {
		t.Errorf("a new account by email is named after its address: %s", b.me().raw)
	}

	other := w.browser()
	w.pass(2 * time.Minute)
	a1 := other.post("/auth/email", map[string]string{"email": "ben@acme.dev"})
	a2 := other.post("/auth/email", map[string]string{"email": "nobody@acme.dev"})
	if a1.code != http.StatusAccepted || a2.code != http.StatusAccepted || a1.body["sent"] != a2.body["sent"] {
		t.Errorf("a known and an unknown address answered apart: %s / %s", a1.raw, a2.raw)
	}
	token := w.tokenIn("ben@acme.dev")
	if a := other.post("/auth/email/peek", map[string]string{"token": token}); a.str("email") != "ben@acme.dev" {
		t.Errorf("peek: %s", a.raw)
	}
	if a := other.get("/auth/email/confirm?token=" + token); a.code != http.StatusMethodNotAllowed {
		t.Errorf("a GET of the confirmation: %d — a mail scanner would spend the link", a.code)
	}
	if other.signedIn() {
		t.Fatal("signed in without pressing the button")
	}
	other.post("/auth/email/confirm", map[string]string{"token": token}).want(t, http.StatusOK, "the button")
	if !other.signedIn() || other.userID() != b.userID() {
		t.Error("the link did not sign into the address's account")
	}
	again := w.browser()
	if a := again.post("/auth/email/confirm", map[string]string{"token": token}); a.code != http.StatusGone || again.signedIn() {
		t.Errorf("a used link: %d", a.code)
	}

	// One a minute per address: the second is not sent, and the answer is the same.
	w.pass(2 * time.Minute)
	n := len(w.out.Sent())
	other.post("/auth/email", map[string]string{"email": "carla@acme.dev"}).want(t, http.StatusAccepted, "first")
	other.post("/auth/email", map[string]string{"email": "carla@acme.dev"}).want(t, http.StatusAccepted, "second")
	if got := len(w.out.Sent()) - n; got != 1 {
		t.Errorf("%d links sent to one address within a minute, want 1", got)
	}
	late := w.tokenIn("carla@acme.dev")
	w.pass(LinkLasts + time.Second)
	if a := other.post("/auth/email/peek", map[string]string{"token": late}); a.code != http.StatusGone {
		t.Errorf("an expired link's page: %d", a.code)
	}
	if a := w.browser().post("/auth/email/confirm", map[string]string{"token": late}); a.code != http.StatusGone {
		t.Errorf("an expired link: %d", a.code)
	}
	if a := other.post("/auth/email", map[string]string{"email": "not an address"}); a.code != http.StatusBadRequest {
		t.Errorf("not an address: %d", a.code)
	}
	// The link's token is after #, which a browser never sends to a server.
	if m, _ := w.out.Last("carla@acme.dev"); !strings.Contains(m.Text, app+"/signin/link#t=") {
		t.Errorf("the link: %s", m.Text)
	}
}

// Linking: never by email. A new GitHub account whose verified email an account has is refused, and
// nothing is created; added from inside a session, it is that account's.
func TestLinkingNeverByEmail(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	b.signInByEmail("ana@acme.dev")
	owner := b.userID()

	stranger := w.browser()
	to := stranger.signInWithGitHub(ana, "/auth/github/start")
	if to != "/signin?problem=exists&way=github&email=ana%40acme.dev" || stranger.signedIn() {
		t.Fatalf("a matching email: %q", to)
	}

	if to := b.signInWithGitHub(ana, "/auth/github/start?add=1"); to != "/account?added=github" {
		t.Fatalf("adding GitHub: %q", to)
	}
	if ways := b.me().list("ways"); len(ways) != 2 {
		t.Fatalf("ways after adding: %v", ways)
	}
	fresh := w.browser()
	fresh.signInWithGitHub(ana, "/auth/github/start")
	if fresh.userID() != owner {
		t.Error("GitHub, once added, signs into another account")
	}

	// GitHub that is already another account's way in is not taken over.
	ben := w.browser()
	ben.signInByEmail("ben@acme.dev")
	if to := ben.signInWithGitHub(ana, "/auth/github/start?add=1"); to != "/account?problem=taken&way=github" {
		t.Errorf("adding someone else's GitHub: %q", to)
	}
	// Adding needs a session.
	if a := w.browser().get("/auth/github/start?add=1"); a.location != "/signin" {
		t.Errorf("adding without a session: %q", a.location)
	}

	// A GitHub address that is not verified proves nothing: no refusal, and no joining either.
	unverified := ghUser{ID: 2002, Login: "imposter", Name: "Imp", Email: "ana@acme.dev", Verified: false}
	imp := w.browser()
	imp.signInWithGitHub(unverified, "/auth/github/start")
	if !imp.signedIn() || imp.userID() == owner {
		t.Error("an unverified address joined an account")
	}
}

// An email link to an address an account already has signs into that account, and adds the address
// as a way in. An invited person lands in the right account this way.
func TestEmailLinkFindsTheAccount(t *testing.T) {
	w := newWorld(t)
	gh := w.browser()
	gh.signInWithGitHub(ana, "/auth/github/start")
	b := w.browser()
	b.signInByEmail("ANA@acme.dev")
	if b.userID() != gh.userID() {
		t.Fatal("an email link to the account's address made another account")
	}
	if ways := b.me().list("ways"); len(ways) != 2 {
		t.Errorf("ways: %v", ways)
	}
}

// Every change is a POST of JSON from the app's own origin.
func TestOnlyFromTheApp(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	b.signInByEmail("ana@acme.dev")

	b.origin = "https://evil.example"
	if a := b.post("/auth/signout", nil); a.code != http.StatusForbidden {
		t.Errorf("another origin's POST: %d", a.code)
	}
	b.origin = ""
	if a := b.post("/auth/signout", nil); a.code != http.StatusForbidden {
		t.Errorf("a POST naming no origin: %d", a.code)
	}
	if !b.signedIn() {
		t.Fatal("signed out by a refused request")
	}
	// A form, which any site can make a browser send, is not JSON.
	req, _ := http.NewRequest(http.MethodPost, w.api.URL+"/orgs", strings.NewReader("name=x"))
	req.Header.Set("Origin", app)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("a form: %d", res.StatusCode)
	}
	// A browser that sends no Origin says where the request came from.
	req, _ = http.NewRequest(http.MethodPost, w.api.URL+"/auth/email", strings.NewReader(`{"email":"x@acme.dev"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusAccepted {
		t.Errorf("same-origin by Sec-Fetch-Site: %d", res.StatusCode)
	}
}

// Sessions end: signing out, 14 days unused, 30 in all, or everywhere at once.
func TestSessionsEnd(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	b.signInByEmail("ana@acme.dev")
	b.post("/auth/signout", nil).want(t, http.StatusOK, "sign out")
	if b.signedIn() {
		t.Error("still signed in after signing out")
	}

	b.signInByEmail("ana@acme.dev")
	w.pass(SessionIdle - time.Hour)
	if !b.signedIn() {
		t.Fatal("ended before 14 idle days")
	}
	w.pass(SessionIdle + time.Hour)
	if b.signedIn() {
		t.Error("alive after 14 idle days")
	}

	w.pass(2 * time.Minute)
	b.signInByEmail("ana@acme.dev")
	for i := 0; i < 4; i++ {
		w.pass(7 * 24 * time.Hour)
		if !b.signedIn() {
			t.Fatalf("ended in use, after %d weeks", i+1)
		}
	}
	w.pass(3 * 24 * time.Hour)
	if b.signedIn() {
		t.Error("alive after 30 days in all")
	}

	w.pass(2 * time.Minute)
	phone, laptop := w.browser(), w.browser()
	phone.signInByEmail("ana@acme.dev")
	w.pass(2 * time.Minute)
	laptop.signInByEmail("ana@acme.dev")
	if n := laptop.me().body["sessions"]; n != float64(2) {
		t.Errorf("sessions: %v", n)
	}
	laptop.post("/auth/signout-everywhere", nil).want(t, http.StatusOK, "everywhere")
	if phone.signedIn() || laptop.signedIn() {
		t.Error("a session outlived signing out everywhere")
	}
}

// A way in can be removed, never the last; an account can be deleted, never while it is an
// organisation's only Owner.
func TestWaysAndDeletingTheAccount(t *testing.T) {
	w := newWorld(t)
	b := w.browser()
	b.signInWithGitHub(ana, "/auth/github/start")
	ways := b.me().list("ways")
	only := int(ways[0].(map[string]any)["id"].(float64))
	if a := b.post("/me/ways/"+itoa(only)+"/remove", nil); a.code != http.StatusConflict {
		t.Errorf("the last way in: %d", a.code)
	}
	b.signInByEmail("ana@acme.dev")
	b.post("/me/ways/"+itoa(only)+"/remove", nil).want(t, http.StatusOK, "a second way in")
	if ways := b.me().list("ways"); len(ways) != 1 || ways[0].(map[string]any)["provider"] != "email" {
		t.Errorf("ways after removing GitHub: %v", ways)
	}
	other := w.browser()
	other.signInByEmail("ben@acme.dev")
	if a := other.post("/me/ways/"+itoa(only+1)+"/remove", nil); a.code != http.StatusNotFound {
		t.Errorf("someone else's way in: %d", a.code)
	}

	b.post("/orgs", map[string]string{"name": "Acme Labs"}).want(t, http.StatusCreated, "an organisation")
	if a := b.post("/me/delete", nil); a.code != http.StatusConflict || !strings.Contains(a.str("error"), "only Owner of Acme Labs") {
		t.Errorf("deleting the only Owner: %d %s", a.code, a.raw)
	}
	b.post("/orgs/acme-labs/delete", map[string]string{"confirm": "Acme Labs"}).want(t, http.StatusOK, "deleting the organisation")
	b.post("/me/delete", nil).want(t, http.StatusOK, "deleting the account")
	if b.signedIn() {
		t.Error("signed in after the account was deleted")
	}
	again := w.browser()
	again.signInByEmail("ana@acme.dev")
	if again.personal() != "ana-2" && again.personal() != "ana" {
		t.Errorf("a new account after deletion: %s", again.me().raw)
	}
}

// §8.8 #3, #5, #7: a session, a sign-in link and an invite are kept only as their SHA-256 — a leaked
// table signs no one in and opens no invite.
func TestTokensAreKeptOnlyAsHashes(t *testing.T) {
	a := newAcme(t)
	session := a.ana.cookies[SessionCookie]
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "farah@acme.dev", "role": "member"}).want(t, http.StatusCreated, "invite")
	invite := a.w.tokenIn("farah@acme.dev")
	a.w.pass(2 * time.Minute)
	a.w.browser().post("/auth/email", map[string]string{"email": "gus@acme.dev"}).want(t, http.StatusAccepted, "a link")
	link := a.w.tokenIn("gus@acme.dev")
	db := a.w.svc.db
	for what, tok := range map[string]string{"session": session, "invite": invite, "link": link} {
		if tok == "" {
			t.Fatalf("no %s token", what)
		}
		var raw, hashed int
		db.QueryRow(context.Background(), `SELECT
			(SELECT count(*) FROM sessions WHERE token_hash = convert_to($1, 'UTF8')) + (SELECT count(*) FROM invites WHERE token_hash = convert_to($1, 'UTF8'))
			  + (SELECT count(*) FROM email_links WHERE token_hash = convert_to($1, 'UTF8')),
			(SELECT count(*) FROM sessions WHERE token_hash = $2) + (SELECT count(*) FROM invites WHERE token_hash = $2)
			  + (SELECT count(*) FROM email_links WHERE token_hash = $2)`, tok, hash(tok)).Scan(&raw, &hashed)
		if raw != 0 || hashed != 1 {
			t.Errorf("the %s token: %d kept as it is, %d as its hash", what, raw, hashed)
		}
		var anywhere int
		db.QueryRow(context.Background(), `SELECT count(*) FROM audit WHERE action LIKE '%' || $1 || '%' OR detail LIKE '%' || $1 || '%'`, tok).Scan(&anywhere)
		if anywhere != 0 {
			t.Errorf("the %s token is in the audit log", what)
		}
	}
}
