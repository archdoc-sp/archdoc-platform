// Package accounts is archdoc's own sign-in and what a person may read (platform-plan §8.3–§8.4):
// GitHub, GitLab or Bitbucket for identity only, and email links for everyone
// else; sessions; organisations, their people and roles, projects and their Guests, invites; one door,
// authorize, which every read of an organisation's data passes; and the audit log.
//
// Its rules, each tested:
//   - every token handed out — a session, an email link, an invite — is random, 256 bits, and kept
//     only as its SHA-256;
//   - every change is a POST of JSON from the app's own origin;
//   - a session says who someone is, never what they may do: roles are read on each request, so a
//     person removed loses access on their next one;
//   - no access looks like nothing there: an organisation or a project someone cannot read answers
//     404, word for word as one that does not exist.
package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/unicode/norm"

	"github.com/cruzambrociogl/archdoc-platform/internal/limit"
	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// How long things last (platform-plan §8.3, §8.4).
const (
	SessionIdle  = 14 * 24 * time.Hour
	SessionMost  = 30 * 24 * time.Hour
	LinkLasts    = 15 * time.Minute
	InviteLasts  = 7 * 24 * time.Hour
	DeletedLasts = 30 * 24 * time.Hour
	// A session's last use is written at most this often, not on every request.
	touchEvery = 10 * time.Minute
	// A sign-in with a provider must come back within this.
	stateLasts = 10 * time.Minute
)

// SessionCookie holds the session: __Host- keeps it to this origin, over HTTPS (or localhost), on
// every path; HttpOnly keeps it from scripts; Lax from other sites' requests that change anything.
const SessionCookie = "__Host-archdoc"

const stateCookie = "__Host-archdoc-signin"

// Config is what the API gives the service.
type Config struct {
	// AppURL is where people use archdoc: http://localhost:5173 in development. Links in emails start
	// with it; a POST must come from its origin; GitHub returns to AppURL/api/auth/github/callback.
	AppURL string
	// Each provider signs people in when its OAuth app is configured; nil, it is not offered.
	GitHub    *Provider
	GitLab    *Provider
	Bitbucket *Provider
	Mail      mail.Sender
	// Purge removes the files of projects whose rows just went — an organisation deleted at once —
	// so nothing of it is left to read; the daily sweep does it too, should this fail. nil: the sweep alone.
	Purge func(ctx context.Context, projects []int64)
	// Now is the clock — time.Now unless a test sets it.
	Now func() time.Time
	Log *slog.Logger
}

// Service is sign-in and access, over the platform's database.
type Service struct {
	cfg    Config
	origin string
	db     *pgxpool.Pool
	q      *queries.Queries
	// Asking for sign-in links: so many an hour from one address on the network.
	linksPerIP *limit.PerAddress
}

// New is the service, or why the configuration cannot work.
func New(db *pgxpool.Pool, cfg Config) (*Service, error) {
	u, err := url.Parse(cfg.AppURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("APP_URL: want the app's origin, such as https://app.archdoc.dev")
	}
	if cfg.Mail == nil {
		return nil, errors.New("accounts: no mail sender")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	cfg.AppURL = u.Scheme + "://" + u.Host
	return &Service{cfg: cfg, origin: cfg.AppURL, db: db, q: queries.New(db), linksPerIP: &limit.PerAddress{N: 20, Window: time.Hour}}, nil
}

// Routes adds the service's endpoints to mux — paths as the API serves them; the app reaches them
// under /api.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/ways", s.ways)
	mux.HandleFunc("GET /auth/{way}/start", s.providerStart)
	mux.HandleFunc("GET /auth/{way}/callback", s.providerCallback)
	mux.HandleFunc("POST /auth/email", s.post(s.emailAsk))
	mux.HandleFunc("POST /auth/email/peek", s.post(s.emailPeek))
	mux.HandleFunc("POST /auth/email/confirm", s.post(s.emailConfirm))
	mux.HandleFunc("POST /auth/signout", s.post(s.signOut))
	mux.HandleFunc("POST /auth/signout-everywhere", s.post(s.signOutEverywhere))

	mux.HandleFunc("GET /me", s.me)
	mux.HandleFunc("POST /me/ways/{id}/remove", s.post(s.removeWay))
	mux.HandleFunc("POST /me/delete", s.post(s.deleteAccount))
	mux.HandleFunc("GET /me/emails", s.emails)
	mux.HandleFunc("POST /me/emails", s.post(s.setEmails))
	mux.HandleFunc("POST /me/emails/projects/{project}", s.post(s.muteProject))

	mux.HandleFunc("POST /orgs", s.post(s.createOrg))
	mux.HandleFunc("GET /orgs/{org}", s.org)
	mux.HandleFunc("POST /orgs/{org}/rename", s.post(s.renameOrg))
	mux.HandleFunc("POST /orgs/{org}/delete", s.post(s.deleteOrg))
	mux.HandleFunc("POST /orgs/{org}/handover", s.post(s.handOver))
	mux.HandleFunc("POST /orgs/{org}/leave", s.post(s.leave))
	mux.HandleFunc("GET /orgs/{org}/people", s.people)
	mux.HandleFunc("POST /orgs/{org}/people/{user}/role", s.post(s.changeRole))
	mux.HandleFunc("POST /orgs/{org}/people/{user}/remove", s.post(s.removeMember))
	mux.HandleFunc("POST /orgs/{org}/guests/{user}/remove", s.post(s.removeGuest))
	mux.HandleFunc("POST /orgs/{org}/invites", s.post(s.invite))
	mux.HandleFunc("POST /orgs/{org}/invites/{id}/resend", s.post(s.resendInvite))
	mux.HandleFunc("POST /orgs/{org}/invites/{id}/revoke", s.post(s.revokeInvite))
	mux.HandleFunc("GET /orgs/{org}/audit", s.auditLog)
	mux.HandleFunc("POST /orgs/{org}/projects", s.post(s.createProject))
	mux.HandleFunc("GET /orgs/{org}/projects/{project}", s.project)
	mux.HandleFunc("POST /orgs/{org}/projects/{project}/rename", s.post(s.renameProject))
	mux.HandleFunc("POST /orgs/{org}/projects/{project}/delete", s.post(s.deleteProject))

	mux.HandleFunc("POST /invites/peek", s.post(s.peekInvite))
	mux.HandleFunc("POST /invites/accept", s.post(s.acceptInvite))
}

// ---- tokens ----

// newToken is a random 256-bit token, as it is handed out, and its SHA-256, as it is kept.
func newToken() (string, []byte) {
	b := make([]byte, 32)
	rand.Read(b)
	t := base64.RawURLEncoding.EncodeToString(b)
	return t, hash(t)
}

func hash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// ---- requests ----

// post wraps a handler that changes something: only from the app's own origin, and only JSON, so no
// other site's page — not a form, not a script — can make a signed-in browser change anything.
func (s *Service) post(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.sameOrigin(r) {
			reply(w, http.StatusForbidden, errorBody("This request didn’t come from archdoc’s own page."))
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
			reply(w, http.StatusUnsupportedMediaType, errorBody("Send JSON."))
			return
		}
		h(w, r)
	}
}

// sameOrigin: the browser's Origin is the app's; or, where a browser sends none, it says the request
// came from the same origin. A request that says neither is refused.
func (s *Service) sameOrigin(r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		return o == s.origin
	}
	return r.Header.Get("Sec-Fetch-Site") == "same-origin"
}

// body reads a small JSON body into v, or answers 400.
func body(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.ContentLength == 0 && r.Body == http.NoBody {
		return true
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(v); err != nil && !errors.Is(err, io.EOF) {
		reply(w, http.StatusBadRequest, errorBody("The request could not be read."))
		return false
	}
	return true
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func errorBody(msg string) map[string]string { return map[string]string{"error": msg} }

// notFound is the one answer for what does not exist and what someone may not read.
func notFound(w http.ResponseWriter) {
	reply(w, http.StatusNotFound, errorBody("There’s nothing here."))
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.cfg.Log.Error(what, "error", err.Error())
	reply(w, http.StatusInternalServerError, errorBody("Something went wrong on archdoc’s side. Try again in a moment."))
}

// ---- sessions ----

// Person is who a request comes from.
type Person struct {
	ID     int64
	Name   string
	Email  string
	Avatar string
	token  []byte
}

// Who is the person a request's session is, or false: no cookie, an unknown one, or one past its end.
func (s *Service) Who(r *http.Request) (Person, bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil || c.Value == "" {
		return Person{}, false
	}
	h := hash(c.Value)
	now := s.cfg.Now()
	row, err := s.q.SessionUser(r.Context(), queries.SessionUserParams{TokenHash: h, Now: now, IdleSince: now.Add(-SessionIdle)})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			s.cfg.Log.Error("session", "error", err.Error())
		}
		return Person{}, false
	}
	if now.Sub(row.LastSeenAt) > touchEvery {
		if err := s.q.TouchSession(r.Context(), queries.TouchSessionParams{TokenHash: h, Now: now}); err != nil {
			s.cfg.Log.Error("session touch", "error", err.Error())
		}
	}
	p := Person{ID: row.UserID, Name: row.Name, Email: row.Email, token: h}
	if row.AvatarUrl != nil {
		p.Avatar = *row.AvatarUrl
	}
	return p, true
}

// startSession signs someone in on this browser.
func (s *Service) startSession(ctx context.Context, w http.ResponseWriter, user int64) error {
	token, h := newToken()
	now := s.cfg.Now()
	if err := s.q.CreateSession(ctx, queries.CreateSessionParams{TokenHash: h, UserID: user, Now: now, ExpiresAt: now.Add(SessionMost)}); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: token, Path: "/", MaxAge: int(SessionMost / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	return nil
}

func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// ---- words ----

var emailShape = regexp.MustCompile(`^[^@\s]{1,64}@[^@\s]+\.[^@\s]+$`)

// cleanEmail is an address as archdoc keeps it — trimmed — or "" when it is not one.
func cleanEmail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 254 || !emailShape.MatchString(s) {
		return ""
	}
	return s
}

// slug is a name as an address: "Acme Labs" → "acme-labs".
func slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFKD.String(strings.ToLower(name)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.TrimSuffix(b.String(), "-")
	if len(out) > 40 {
		out = strings.TrimSuffix(out[:40], "-")
	}
	return out
}

// initials of a name: "Ana Ruiz" → "AR".
func initials(name string) string {
	var out []rune
	for _, f := range strings.Fields(name) {
		out = append(out, unicode.ToUpper([]rune(f)[0]))
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return string(out)
}

// safeNext is where to go after signing in: a path of the app, never another site.
func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.ContainsAny(next, "\\\r\n") {
		return ""
	}
	return next
}

// Post is the rule every change follows — a POST of JSON from the app's own origin — for endpoints
// outside this package.
func (s *Service) Post(h http.HandlerFunc) http.HandlerFunc { return s.post(h) }

// Mail is the sender the service sends with: for the endpoints beside it.
func (s *Service) Mail() mail.Sender { return s.cfg.Mail }

// tell emails a person that their account changed: always sent, whatever they chose (accounts-design
// §3, Emails).
func (s *Service) tell(ctx context.Context, user int64, subject, text string) {
	u, err := s.q.GetUser(ctx, user)
	if err != nil || u.Email == "" {
		return
	}
	msg := mail.Message{To: u.Email, Subject: subject, Text: text + "\n\nNot you? Sign in, and in Account settings remove the ways in you don’t know, then sign out everywhere: " +
		s.cfg.AppURL + "/account\n"}
	if err := s.cfg.Mail.Send(ctx, msg); err != nil {
		s.cfg.Log.Error("could not tell of an account change", "error", err.Error())
	}
}

// purge removes the files of projects just deleted with their organisation.
func (s *Service) purge(ctx context.Context, projects []int64) {
	if s.cfg.Purge != nil && len(projects) > 0 {
		s.cfg.Purge(context.WithoutCancel(ctx), projects)
	}
}

// projectIDs are an organisation's projects, deleted or not.
func (s *Service) projectIDs(ctx context.Context, org int64) []int64 {
	rows, err := s.q.OrganisationProjects(ctx, org)
	if err != nil {
		return nil
	}
	ids := make([]int64, 0, len(rows))
	for _, p := range rows {
		ids = append(ids, p.ID)
	}
	return ids
}
