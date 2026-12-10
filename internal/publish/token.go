package publish

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// The issuers archdoc takes (platform-plan §8.6): GitHub Actions; GitLab.com — not self-managed; and
// Bitbucket Pipelines, which has an issuer per workspace.
const (
	GitHubIssuer = "https://token.actions.githubusercontent.com"
	GitLabIssuer = "https://gitlab.com"
)

var bitbucketIssuer = regexp.MustCompile(`^https://api\.bitbucket\.org/2\.0/workspaces/([A-Za-z0-9_.-]+)/pipelines-config/identity/oidc$`)

// Issuer is one more issuer to take, as one provider's: for the tests' fake issuer, and a local one in
// development. Never in production.
type Issuer struct {
	URL      string
	Provider string // "github", "gitlab" or "bitbucket": whose claims its tokens carry
}

// CI is who sent a publish, as its token proves it.
type CI struct {
	Provider string // github, gitlab, bitbucket
	Issuer   string
	// RepoID is the repository's id at the provider: numeric on GitHub and GitLab, a UUID on Bitbucket.
	RepoID string
	// Path is the repository as a project names it — owner/name, GitLab's groups nested — or, on
	// Bitbucket, whose token names no repository, its workspace alone.
	Path    string
	Branch  string // "" when the run is not of a branch
	Ref     string // the ref as the token gives it, for saying what was refused
	Commit  string // "" where the token gives none (Bitbucket)
	TokenID string
	Expires time.Time
	SentBy  string
	// RunKey is the provider's own id of the run the token was issued to — GitHub's run and attempt,
	// GitLab's pipeline, Bitbucket's — so the jobs of one run are known as one; "" where it gives none.
	RunKey string
	// RunLink is that run's page at the provider, built from the claims; "" where they can't build it.
	RunLink string
}

// tokens verifies CI tokens against their issuers' published keys, fetched once per issuer.
type tokens struct {
	audience string
	extra    []Issuer
	now      func() time.Time
	client   *http.Client

	mu        sync.Mutex
	providers map[string]*oidc.Provider
}

func (t *tokens) provider(ctx context.Context, iss string) (*oidc.Provider, error) {
	t.mu.Lock()
	p, ok := t.providers[iss]
	t.mu.Unlock()
	if ok {
		return p, nil
	}
	// The provider's keys are fetched later, when a token is verified: the context must outlive this call.
	p, err := oidc.NewProvider(oidc.ClientContext(context.WithoutCancel(ctx), t.httpClient()), iss)
	if err != nil {
		return nil, err
	}
	t.mu.Lock()
	t.providers[iss] = p
	t.mu.Unlock()
	return p, nil
}

func (t *tokens) httpClient() *http.Client {
	if t.client != nil {
		return t.client
	}
	return &http.Client{Timeout: 15 * time.Second}
}

// whose is the provider an issuer is, or "".
func (t *tokens) whose(iss string) string {
	for _, e := range t.extra {
		if e.URL == iss {
			return e.Provider
		}
	}
	switch {
	case iss == GitHubIssuer:
		return "github"
	case iss == GitLabIssuer:
		return "gitlab"
	case bitbucketIssuer.MatchString(iss):
		return "bitbucket"
	}
	return ""
}

// unverifiedIssuer reads a token's iss without trusting it: only to know whose keys to check it with.
func unverifiedIssuer(raw string) string {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return ""
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var c struct {
		Iss string `json:"iss"`
	}
	json.Unmarshal(b, &c)
	return c.Iss
}

// verify checks a token in §8.5's order — its issuer on the allowlist, its signature against that
// issuer's keys, its audience — and reads who sent it. Its expiry is the caller's to check, so an
// expired token from the right repository can still be shown to its project.
func (t *tokens) verify(ctx context.Context, raw string) (CI, *Refusal) {
	iss := unverifiedIssuer(raw)
	provider := t.whose(iss)
	if provider == "" {
		if iss == "" {
			iss = "nowhere"
		}
		return CI{}, notOurIssuer(iss)
	}
	name := map[string]string{"github": "GitHub", "gitlab": "GitLab", "bitbucket": "Bitbucket"}[provider]
	p, err := t.provider(ctx, iss)
	if err != nil {
		return CI{}, &Refusal{"issuer", http.StatusBadGateway, fmt.Sprintf("archdoc couldn’t reach %s to check the token.", name),
			"Run the job again in a few minutes.", true}
	}
	v := p.Verifier(&oidc.Config{SkipClientIDCheck: true, SkipExpiryCheck: true, Now: t.now})
	tok, err := v.Verify(ctx, raw)
	if err != nil {
		return CI{}, notSigned(name)
	}
	if !slices.Contains(tok.Audience, t.audience) {
		return CI{}, notForUs(tok.Audience, t.audience)
	}
	ci := CI{Provider: provider, Issuer: iss, Expires: tok.Expiry}
	var c map[string]any
	if err := tok.Claims(&c); err != nil {
		return CI{}, notSigned(name)
	}
	str := func(k string) string {
		switch v := c[k].(type) {
		case string:
			return v
		case float64:
			return fmt.Sprintf("%.0f", v)
		}
		return ""
	}
	ci.TokenID = str("jti")
	switch provider {
	case "github":
		ci.RepoID, ci.Path, ci.Ref, ci.Commit = str("repository_id"), str("repository"), str("ref"), str("sha")
		if b, ok := strings.CutPrefix(ci.Ref, "refs/heads/"); ok {
			ci.Branch = b
		}
		wf := str("workflow_ref")
		if i := strings.Index(wf, "/.github/"); i >= 0 {
			wf = wf[i+1:]
		}
		ci.SentBy = "GitHub Actions, " + strings.SplitN(wf, "@", 2)[0]
		if id := str("run_id"); id != "" {
			attempt := cmp.Or(str("run_attempt"), "1")
			ci.RunKey = id + "/" + attempt
			ci.RunLink = "https://github.com/" + ci.Path + "/actions/runs/" + id + "/attempts/" + attempt
		}
	case "gitlab":
		ci.RepoID, ci.Path, ci.Ref, ci.Commit = str("project_id"), str("project_path"), str("ref"), str("sha")
		if str("ref_type") == "branch" {
			ci.Branch = ci.Ref
		}
		ci.SentBy = "GitLab CI/CD, pipeline " + str("pipeline_id")
		if id := str("pipeline_id"); id != "" {
			ci.RunKey = id
			ci.RunLink = "https://gitlab.com/" + ci.Path + "/-/pipelines/" + id
		}
	case "bitbucket":
		ci.RepoID, ci.Ref, ci.Branch = str("repositoryUuid"), str("branchName"), str("branchName")
		if m := bitbucketIssuer.FindStringSubmatch(iss); m != nil {
			ci.Path = m[1]
		} else {
			ci.Path = str("workspace")
		}
		ci.SentBy = "Bitbucket Pipelines"
		// Its claims name the pipeline by UUID only: no page to link to.
		ci.RunKey = str("pipelineUuid")
	}
	if ci.RepoID == "" {
		return CI{}, notSigned(name)
	}
	// A token with no id of its own — Bitbucket's — is known by its hash: still taken once.
	if ci.TokenID == "" {
		h := sha256.Sum256([]byte(raw))
		ci.TokenID = "sha256:" + hex.EncodeToString(h[:])
	}
	return ci, nil
}

var errNoToken = errors.New("no token")

// bearer is the token in Authorization.
func bearer(r *http.Request) (string, error) {
	h := r.Header.Get("Authorization")
	t, ok := strings.CutPrefix(h, "Bearer ")
	if !ok {
		t, ok = strings.CutPrefix(h, "bearer ")
	}
	if !ok || strings.TrimSpace(t) == "" {
		return "", errNoToken
	}
	return strings.TrimSpace(t), nil
}
