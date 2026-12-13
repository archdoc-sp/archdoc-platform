// Package oidctest is a fake OIDC issuer (platform-plan §8.9): a key made here, its discovery document
// and its public keys served, and tokens signed with it in the shape of GitHub's, GitLab's or
// Bitbucket's — forged, expired, replayed and wrong-audience ones too — so publishing is tested
// without a provider. The tests run it on httptest; `go run ./cmd/fakeci` runs it locally.
package oidctest

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

// Issuer signs tokens, and serves what checks them.
type Issuer struct {
	URL string
	key *rsa.PrivateKey
	kid string
}

// New is an issuer at url, with a key of its own.
func New(url string) (*Issuer, error) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	return &Issuer{URL: url, key: k, kid: rand.Text()[:8]}, nil
}

// Start is an issuer on a test server, closed when the test ends.
func Start(t testing.TB) *Issuer {
	t.Helper()
	var iss *Issuer
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { iss.Handler().ServeHTTP(w, r) }))
	t.Cleanup(srv.Close)
	iss, err := New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return iss
}

// Handler serves the discovery document and the public keys.
func (i *Issuer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"issuer": i.URL, "jwks_uri": i.URL + "/.well-known/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"}, "response_types_supported": []string{"id_token"},
			"subject_types_supported": []string{"public"}})
	})
	mux.HandleFunc("GET /.well-known/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &i.key.PublicKey, KeyID: i.kid, Algorithm: "RS256", Use: "sig"}}})
	})
	return mux
}

// Mint signs claims as a token of this issuer: iss, iat and exp are added when missing — exp five
// minutes on, as GitHub's.
func (i *Issuer) Mint(claims map[string]any) string {
	return i.mint(i.key, i.kid, claims)
}

// Forge signs claims as this issuer, with a key that isn't its own.
func (i *Issuer) Forge(claims map[string]any) string {
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	return i.mint(k, i.kid, claims)
}

func (i *Issuer) mint(k *rsa.PrivateKey, kid string, claims map[string]any) string {
	c := map[string]any{"iss": i.URL, "iat": time.Now().Unix(), "nbf": time.Now().Add(-time.Minute).Unix(), "exp": time.Now().Add(5 * time.Minute).Unix()}
	for key, v := range claims {
		c[key] = v
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: k}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid))
	if err != nil {
		panic(err)
	}
	b, _ := json.Marshal(c)
	sig, err := signer.Sign(b)
	if err != nil {
		panic(err)
	}
	out, err := sig.CompactSerialize()
	if err != nil {
		panic(err)
	}
	return out
}

// GitHub is a GitHub Actions token's claims for a push to branch of owner/name, the repository's id
// given; every token one run's, its first attempt.
func GitHub(audience, repo, id, branch, sha string) map[string]any {
	return map[string]any{"aud": audience, "repository": repo, "repository_id": id, "repository_owner": repo[:indexOr(repo, '/')],
		"ref": "refs/heads/" + branch, "ref_type": "branch", "sha": sha, "event_name": "push", "jti": rand.Text(),
		"workflow_ref": repo + "/.github/workflows/archdoc.yml@refs/heads/" + branch, "sub": "repo:" + repo + ":ref:refs/heads/" + branch,
		"run_id": "9123456789", "run_attempt": "1"}
}

// GitLab is a GitLab CI token's claims for a pipeline on branch of a project.
func GitLab(audience, path, id, branch, sha string) map[string]any {
	return map[string]any{"aud": audience, "project_path": path, "project_id": id, "ref": branch, "ref_type": "branch", "sha": sha,
		"jti": rand.Text(), "pipeline_id": "574", "sub": "project_path:" + path + ":ref_type:branch:ref:" + branch}
}

// Bitbucket is a Bitbucket Pipelines token's claims: UUIDs, not names, and no token id. Its issuer
// names the workspace; a fake's cannot, so the workspace is a claim of its own here.
func Bitbucket(audience, workspace, repoUUID, branch string) map[string]any {
	return map[string]any{"aud": audience, "workspace": workspace, "repositoryUuid": repoUUID, "workspaceUuid": "{ws-" + workspace + "}",
		"branchName": branch, "stepUuid": "{" + rand.Text()[:12] + "}", "pipelineUuid": "{p}", "sub": repoUUID + ":{step}"}
}

func indexOr(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return len(s)
}
