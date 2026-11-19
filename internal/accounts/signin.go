package accounts

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// Provider is an OAuth app on a provider, asked who someone is and nothing more: no repository
// scope, and no token kept after sign-in (platform-plan §8.3).
type Provider struct {
	ClientID     string
	ClientSecret string
	// GitHub's own, unless a test's.
	AuthURL  string
	TokenURL string
	APIURL   string
}

// GitHub is GitHub's OAuth app, by its client id and secret.
func GitHub(id, secret string) *Provider {
	return &Provider{ClientID: id, ClientSecret: secret,
		AuthURL: "https://github.com/login/oauth/authorize", TokenURL: "https://github.com/login/oauth/access_token", APIURL: "https://api.github.com"}
}

func (s *Service) oauth(p *Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID: p.ClientID, ClientSecret: p.ClientSecret,
		Endpoint:    oauth2.Endpoint{AuthURL: p.AuthURL, TokenURL: p.TokenURL, AuthStyle: oauth2.AuthStyleInParams},
		RedirectURL: s.cfg.AppURL + "/api/auth/github/callback",
		// Who someone is, and their verified addresses: identity alone.
		Scopes: []string{"user:email"},
	}
}

// GET /auth/ways → the ways in this archdoc offers.
func (s *Service) ways(w http.ResponseWriter, r *http.Request) {
	reply(w, http.StatusOK, map[string]bool{"github": s.cfg.GitHub != nil, "gitlab": false, "bitbucket": false, "email": true})
}

// signin is what a sign-in with a provider carries to its return, in a cookie of this origin: the
// state the provider must send back, the PKCE verifier, where to go after, and whether it adds a way
// in to the account signed in.
type signin struct {
	State    string `json:"s"`
	Verifier string `json:"v"`
	Next     string `json:"n,omitempty"`
	Add      bool   `json:"a,omitempty"`
}

// GET /auth/github/start[?next=/path][&add=1] → GitHub's page, asking who you are.
func (s *Service) githubStart(w http.ResponseWriter, r *http.Request) {
	if s.cfg.GitHub == nil {
		http.Redirect(w, r, "/signin?problem=unavailable&way=github", http.StatusSeeOther)
		return
	}
	st := signin{State: rand.Text(), Verifier: oauth2.GenerateVerifier(), Next: safeNext(r.URL.Query().Get("next")), Add: r.URL.Query().Get("add") == "1"}
	if st.Add {
		if _, ok := s.Who(r); !ok {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
	}
	b, _ := json.Marshal(st)
	http.SetCookie(w, &http.Cookie{Name: stateCookie, Value: base64.RawURLEncoding.EncodeToString(b), Path: "/", MaxAge: int(stateLasts / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, s.oauth(s.cfg.GitHub).AuthCodeURL(st.State, oauth2.S256ChallengeOption(st.Verifier)), http.StatusSeeOther)
}

// GET /auth/github/callback?code=…&state=… → signed in, and on to where the sign-in began; or the
// sign-in page, saying why not.
func (s *Service) githubCallback(w http.ResponseWriter, r *http.Request) {
	problem := func(what string) { http.Redirect(w, r, "/signin?problem="+what+"&way=github", http.StatusSeeOther) }
	if s.cfg.GitHub == nil {
		problem("unavailable")
		return
	}
	var st signin
	c, err := r.Cookie(stateCookie)
	clearCookie(w, stateCookie)
	if err == nil {
		if b, err := base64.RawURLEncoding.DecodeString(c.Value); err == nil {
			json.Unmarshal(b, &st)
		}
	}
	q := r.URL.Query()
	// A return this browser did not start — login CSRF, or a code from somewhere else — signs no one in.
	if st.State == "" || q.Get("state") != st.State {
		problem("failed")
		return
	}
	if q.Get("error") != "" {
		problem("cancelled")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	token, err := s.oauth(s.cfg.GitHub).Exchange(ctx, q.Get("code"), oauth2.VerifierOption(st.Verifier))
	if err != nil {
		s.cfg.Log.Warn("github exchange", "error", err.Error())
		problem("failed")
		return
	}
	who, err := githubWho(ctx, s.cfg.GitHub.APIURL, token.AccessToken)
	if err != nil {
		s.cfg.Log.Warn("github user", "error", err.Error())
		problem("failed")
		return
	}
	var adding *Person
	if st.Add {
		p, ok := s.Who(r)
		if !ok {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
		adding = &p
	}
	to, err := s.arrive(r.Context(), w, queries.WayInGithub, who, adding, st.Next)
	if err != nil {
		s.cfg.Log.Error("sign-in", "error", err.Error())
		problem("failed")
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// external is who a provider says someone is.
type external struct {
	Subject  string
	Login    string
	Name     string
	Email    string
	Verified bool
	Avatar   string
}

// githubWho asks GitHub's API who the token's person is, and their primary address if verified.
func githubWho(ctx context.Context, api, token string) (external, error) {
	get := func(path string, v any) error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(api, "/")+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/vnd.github+json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("GitHub answered %s for %s", res.Status, path)
		}
		return json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(v)
	}
	var u struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := get("/user", &u); err != nil {
		return external{}, err
	}
	if u.ID == 0 {
		return external{}, errors.New("GitHub gave no user id")
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := get("/user/emails", &emails); err != nil {
		return external{}, err
	}
	out := external{Subject: strconv.FormatInt(u.ID, 10), Login: u.Login, Name: u.Name, Avatar: u.AvatarURL}
	if out.Name == "" {
		out.Name = u.Login
	}
	for _, e := range emails {
		if e.Primary {
			out.Email, out.Verified = e.Email, e.Verified
		}
	}
	return out, nil
}

// arrive is where a person who proved who they are goes: into the account that way in already
// belongs to; into a new one; or, adding a way in, back to Account settings. It never joins two
// accounts on a provider's email (platform-plan §8.3, "Linking accounts").
func (s *Service) arrive(ctx context.Context, w http.ResponseWriter, way queries.WayIn, who external, adding *Person, next string) (string, error) {
	now := s.cfg.Now()
	id, err := s.q.IdentityBySubject(ctx, queries.IdentityBySubjectParams{Provider: way, Subject: who.Subject})
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if adding != nil {
		switch {
		case found && id.UserID != adding.ID:
			return "/account?problem=taken&way=" + string(way), nil
		case found:
			err = s.q.RefreshIdentity(ctx, queries.RefreshIdentityParams{ID: id.ID, Login: who.Login, Email: who.Email, EmailVerified: who.Verified})
		default:
			_, err = s.q.CreateIdentity(ctx, queries.CreateIdentityParams{UserID: adding.ID, Provider: way, Subject: who.Subject, Login: who.Login,
				Email: who.Email, EmailVerified: who.Verified, Now: now})
		}
		if err != nil {
			return "", err
		}
		return "/account?added=" + string(way), nil
	}
	if found {
		if err := s.q.RefreshIdentity(ctx, queries.RefreshIdentityParams{ID: id.ID, Login: who.Login, Email: who.Email, EmailVerified: who.Verified}); err != nil {
			return "", err
		}
		if err := s.startSession(ctx, w, id.UserID); err != nil {
			return "", err
		}
		return s.landing(ctx, id.UserID, next)
	}
	// A new way in whose address an account already has: not merged. Sign in as usual, and add it.
	if who.Verified && who.Email != "" {
		if _, err := s.q.UserByVerifiedEmail(ctx, who.Email); err == nil {
			return "/signin?problem=exists&way=" + string(way) + "&email=" + url.QueryEscape(who.Email), nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	user, err := s.createAccount(ctx, way, who)
	if err != nil {
		return "", err
	}
	if err := s.startSession(ctx, w, user); err != nil {
		return "", err
	}
	return s.landing(ctx, user, next)
}

// createAccount makes a person, their way in, and their personal space, which they own.
func (s *Service) createAccount(ctx context.Context, way queries.WayIn, who external) (int64, error) {
	now := s.cfg.Now()
	var user int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var avatar *string
		if who.Avatar != "" {
			avatar = &who.Avatar
		}
		name := who.Name
		if name == "" {
			name, _, _ = strings.Cut(who.Email, "@")
		}
		u, err := q.CreateUser(ctx, queries.CreateUserParams{Name: name, Email: who.Email, AvatarUrl: avatar, Now: now})
		if err != nil {
			return err
		}
		user = u.ID
		if _, err := q.CreateIdentity(ctx, queries.CreateIdentityParams{UserID: u.ID, Provider: way, Subject: who.Subject, Login: who.Login,
			Email: who.Email, EmailVerified: who.Verified, Now: now}); err != nil {
			return err
		}
		base := who.Login
		if base == "" {
			base, _, _ = strings.Cut(who.Email, "@")
		}
		_, err = s.makeOrganisation(ctx, q, name, base, true, u.ID, now)
		return err
	})
	return user, err
}

// makeOrganisation creates an organisation at a free address made from base, its creator its Owner.
func (s *Service) makeOrganisation(ctx context.Context, q *queries.Queries, name, base string, personal bool, owner int64, now time.Time) (queries.Organisation, error) {
	addr, err := freeAddress(ctx, q, base)
	if err != nil {
		return queries.Organisation{}, err
	}
	o, err := q.CreateOrganisation(ctx, queries.CreateOrganisationParams{Name: name, Slug: addr, Personal: personal, Now: now})
	if err != nil {
		return o, err
	}
	if err := q.AddOrganisationAddress(ctx, queries.AddOrganisationAddressParams{Slug: addr, OrganisationID: o.ID}); err != nil {
		return o, err
	}
	return o, q.AddMember(ctx, queries.AddMemberParams{OrganisationID: o.ID, UserID: owner, Role: queries.OrgRoleOwner, Now: now})
}

// Addresses the app keeps for itself, under /o/.
var reservedAddress = map[string]bool{"new": true, "settings": true, "api": true}

// freeAddress is base as an address no organisation has had: "acme-labs", else "acme-labs-2", …
func freeAddress(ctx context.Context, q *queries.Queries, base string) (string, error) {
	b := slug(base)
	if b == "" {
		b = "space"
	}
	for i := 1; ; i++ {
		try := b
		if i > 1 {
			try = fmt.Sprintf("%s-%d", b, i)
		}
		if reservedAddress[try] {
			continue
		}
		taken, err := q.AddressTaken(ctx, try)
		if err != nil || !taken {
			return try, err
		}
	}
}

// landing is where someone goes once signed in: where they were going, else their first
// organisation — their personal space.
func (s *Service) landing(ctx context.Context, user int64, next string) (string, error) {
	if n := safeNext(next); n != "" {
		return n, nil
	}
	orgs, err := s.q.UserOrganisations(ctx, user)
	if err != nil || len(orgs) == 0 {
		return "/account", err
	}
	return "/o/" + orgs[0].Slug, nil
}

// POST /auth/email {"email": …, "next": …} → 202, whatever the address: a link was sent if it could
// be. The answer never says whether an account has the address.
func (s *Service) emailAsk(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
		Next  string `json:"next"`
	}
	if !body(w, r, &in) {
		return
	}
	email := cleanEmail(in.Email)
	if email == "" {
		reply(w, http.StatusBadRequest, errorBody("That doesn’t look like an email address."))
		return
	}
	if !s.linksPerIP.Allow(r) {
		w.Header().Set("Retry-After", "3600")
		reply(w, http.StatusTooManyRequests, errorBody("Too many sign-in links were asked for from here. Try again later."))
		return
	}
	sent := map[string]any{"sent": true, "email": email}
	now := s.cfg.Now()
	// Per address: one a minute, five an hour. Past either, nothing is sent, and the answer is the same.
	lastMinute, err := s.q.RecentEmailLinks(r.Context(), queries.RecentEmailLinksParams{Email: email, Since: now.Add(-time.Minute)})
	if err != nil {
		s.fail(w, "email links", err)
		return
	}
	lastHour, err := s.q.RecentEmailLinks(r.Context(), queries.RecentEmailLinksParams{Email: email, Since: now.Add(-time.Hour)})
	if err != nil {
		s.fail(w, "email links", err)
		return
	}
	if lastMinute > 0 || lastHour >= 5 {
		reply(w, http.StatusAccepted, sent)
		return
	}
	token, h := newToken()
	if err := s.q.CreateEmailLink(r.Context(), queries.CreateEmailLinkParams{TokenHash: h, Email: email, Now: now, ExpiresAt: now.Add(LinkLasts)}); err != nil {
		s.fail(w, "email link", err)
		return
	}
	// The token after #: a browser never sends it to a server, so it is in no log on its way.
	link := s.cfg.AppURL + "/signin/link#t=" + token
	if n := safeNext(in.Next); n != "" {
		link += "&next=" + url.QueryEscape(n)
	}
	msg := mail.Message{To: email, Subject: "Your archdoc sign-in link", Text: "Sign in to archdoc as " + email + ":\n\n" + link + "\n\n" +
		"The link works once, for fifteen minutes. It opens a page with one button, and nothing happens until you press it.\n\n" +
		"Didn’t ask for it? Ignore this email. Nobody can sign in without the link.\n"}
	if err := s.cfg.Mail.Send(r.Context(), msg); err != nil {
		s.cfg.Log.Error("sending a sign-in link", "error", err.Error())
	}
	reply(w, http.StatusAccepted, sent)
}

// POST /auth/email/peek {"token": …} → the address the link signs in as, spending nothing: what
// its page shows on its one button.
func (s *Service) emailPeek(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !body(w, r, &in) {
		return
	}
	email, err := s.q.PeekEmailLink(r.Context(), queries.PeekEmailLinkParams{TokenHash: hash(in.Token), Now: s.cfg.Now()})
	if errors.Is(err, pgx.ErrNoRows) {
		reply(w, http.StatusGone, map[string]string{"error": "This link can’t be used any more.", "state": "gone"})
		return
	}
	if err != nil {
		s.fail(w, "email link", err)
		return
	}
	reply(w, http.StatusOK, map[string]string{"email": email})
}

// POST /auth/email/confirm {"token": …, "next": …} → signed in. The link proves the address: into the
// account that has it — adding it as a way in, if it came another way — else a new account.
func (s *Service) emailConfirm(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
		Next  string `json:"next"`
	}
	if !body(w, r, &in) {
		return
	}
	ctx := r.Context()
	now := s.cfg.Now()
	email, err := s.q.UseEmailLink(ctx, queries.UseEmailLinkParams{TokenHash: hash(in.Token), Now: now})
	if errors.Is(err, pgx.ErrNoRows) {
		reply(w, http.StatusGone, map[string]string{"error": "This link can’t be used any more.", "state": "gone"})
		return
	}
	if err != nil {
		s.fail(w, "email link", err)
		return
	}
	who := external{Subject: strings.ToLower(email), Email: email, Verified: true}
	var user int64
	if id, err := s.q.IdentityBySubject(ctx, queries.IdentityBySubjectParams{Provider: queries.WayInEmail, Subject: who.Subject}); err == nil {
		user = id.UserID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, "email identity", err)
		return
	} else if owner, err := s.q.UserByVerifiedEmail(ctx, email); err == nil {
		user = owner
		if _, err := s.q.CreateIdentity(ctx, queries.CreateIdentityParams{UserID: owner, Provider: queries.WayInEmail, Subject: who.Subject,
			Email: email, EmailVerified: true, Now: now}); err != nil {
			s.fail(w, "email identity", err)
			return
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, "email owner", err)
		return
	} else if user, err = s.createAccount(ctx, queries.WayInEmail, who); err != nil {
		s.fail(w, "account", err)
		return
	}
	if err := s.startSession(ctx, w, user); err != nil {
		s.fail(w, "session", err)
		return
	}
	to, err := s.landing(ctx, user, in.Next)
	if err != nil {
		s.fail(w, "landing", err)
		return
	}
	reply(w, http.StatusOK, map[string]string{"next": to, "email": email})
}

// POST /auth/signout → this session over.
func (s *Service) signOut(w http.ResponseWriter, r *http.Request) {
	if p, ok := s.Who(r); ok {
		if err := s.q.DeleteSession(r.Context(), p.token); err != nil {
			s.fail(w, "sign out", err)
			return
		}
	}
	clearCookie(w, SessionCookie)
	reply(w, http.StatusOK, map[string]bool{"signed_in": false})
}

// POST /auth/signout-everywhere → every session of the account over, this one included.
func (s *Service) signOutEverywhere(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	if err := s.q.DeleteUserSessions(r.Context(), p.ID); err != nil {
		s.fail(w, "sign out everywhere", err)
		return
	}
	clearCookie(w, SessionCookie)
	reply(w, http.StatusOK, map[string]bool{"signed_in": false})
}
