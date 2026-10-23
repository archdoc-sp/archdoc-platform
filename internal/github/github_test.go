package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseReadsWhatPeoplePaste(t *testing.T) {
	want := Repo{Owner: "immich-app", Name: "immich"}
	for _, link := range []string{
		"https://github.com/immich-app/immich",
		"https://github.com/immich-app/immich/",
		"https://github.com/immich-app/immich.git",
		"http://www.github.com/immich-app/immich",
		"github.com/immich-app/immich",
		"  https://github.com/immich-app/immich/tree/main/server  ",
	} {
		got, err := Parse(link)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", link, got, err, want)
		}
	}
}

func TestParseRefusesWhatIsNotAGitHubRepository(t *testing.T) {
	for _, link := range []string{
		"",
		"https://gitlab.com/immich-app/immich",
		"https://github.com/immich-app",
		"https://github.com/",
		"ftp://github.com/immich-app/immich",
		"https://github.com/-bad/immich",
		"https://github.com/immich-app/..",
		"https://github.com/immich-app/im mich",
		"https://github.com.evil.example/immich-app/immich",
	} {
		if got, err := Parse(link); err == nil {
			t.Errorf("Parse(%q) = %+v, want an error", link, got)
		}
	}
}

func TestParseHeadReadsTheDefaultBranchAndItsCommit(t *testing.T) {
	sha := "2f1f8b1e6b1c2c6ff9d26bc1a4c8d1f3b0c9e7aa"
	body := pkt("# service=git-upload-pack\n") + "0000" +
		pkt(sha+" HEAD\x00multi_ack thin-pack symref=HEAD:refs/heads/main agent=git/github\n") +
		pkt(sha+" refs/heads/main\n") + "0000"
	branch, commit, err := parseHead(strings.NewReader(body))
	if err != nil || branch != "main" || commit != sha {
		t.Errorf("parseHead = %q, %q, %v", branch, commit, err)
	}

	empty := pkt("# service=git-upload-pack\n") + "0000" +
		pkt(strings.Repeat("0", 40)+" capabilities^{}\x00multi_ack agent=git/github\n") + "0000"
	if _, _, err := parseHead(strings.NewReader(empty)); err == nil {
		t.Error("an empty repository parsed as having a commit")
	}
	if _, _, err := parseHead(strings.NewReader("zz")); err == nil {
		t.Error("garbage parsed")
	}
}

// pkt is one pkt-line: its length in four hex digits, the length included, then the line.
func pkt(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }

// Head finds Immich's default branch, and a missing repository is ErrNotFound. Reaches GitHub.
func TestHeadAsksGitHub(t *testing.T) {
	if os.Getenv("ARCHDOC_NETWORK_TESTS") == "" {
		t.Skip("reaches GitHub; set ARCHDOC_NETWORK_TESTS=1")
	}
	ctx := context.Background()
	branch, commit, err := Head(ctx, Repo{Owner: "immich-app", Name: "immich"})
	if err != nil || branch != "main" || len(commit) != 40 {
		t.Errorf("Head(immich) = %q, %q, %v", branch, commit, err)
	}
	if _, _, err := Head(ctx, Repo{Owner: "immich-app", Name: "no-such-repository-here"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Head(missing) = %v, want ErrNotFound", err)
	}
}

// The clone stops once it outgrows its limit, whatever GitHub reported. It reaches GitHub, so it
// runs only when asked: ARCHDOC_NETWORK_TESTS=1.
func TestCloneStopsAtTheLimit(t *testing.T) {
	if os.Getenv("ARCHDOC_NETWORK_TESTS") == "" {
		t.Skip("reaches GitHub; set ARCHDOC_NETWORK_TESTS=1")
	}
	ctx := context.Background()
	r := Repo{Owner: "immich-app", Name: "immich"}
	_, commit, err := Head(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	err = Clone(ctx, r, commit, filepath.Join(t.TempDir(), "repo"), 256<<10)
	var tooLarge ErrTooLarge
	if !errors.As(err, &tooLarge) {
		t.Fatalf("Clone with a 256 KB limit = %v, want ErrTooLarge", err)
	}
	t.Log(err)
}

// Public concludes "not public" from GitHub's 404 alone. A rate limit says so; any other answer
// is an error, from which a caller concludes nothing.
func TestPublicConcludesOnlyFromA404(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/acme/open":
			w.Write([]byte(`{"size": 1}`))
		case "/repos/acme/closed":
			http.NotFound(w, r)
		case "/repos/acme/limited":
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
		case "/repos/acme/too-many":
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer gh.Close()
	defer func(was string) { apiURL = was }(apiURL)
	apiURL = gh.URL

	ctx := context.Background()
	for name, want := range map[string]struct {
		public bool
		err    error
	}{"open": {true, nil}, "closed": {false, nil}, "limited": {false, ErrRateLimited}, "too-many": {false, ErrRateLimited}} {
		public, err := Public(ctx, Repo{Owner: "acme", Name: name})
		if public != want.public || !errors.Is(err, want.err) {
			t.Errorf("%s: %v, %v; want %v, %v", name, public, err, want.public, want.err)
		}
	}
	if public, err := Public(ctx, Repo{Owner: "acme", Name: "down"}); public || err == nil {
		t.Errorf("an outage: %v, %v — want an error, and nothing concluded", public, err)
	}
}
