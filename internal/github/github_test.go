package github

import (
	"context"
	"errors"
	"fmt"
	"io"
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

// A link names the default branch, a tree — a branch or tag, then perhaps a path — or one whole
// commit; a commit link with part of a hash is refused.
func TestParseTargetReadsWhatALinkNames(t *testing.T) {
	sha := "0123456789abcdef0123456789abcdef01234567"
	for link, want := range map[string]Target{
		"github.com/acme/shop":                                {},
		"https://github.com/acme/shop/issues/4":               {},
		"https://github.com/acme/shop/tree/develop":           {Tree: "develop"},
		"https://github.com/acme/shop/tree/feature/login/src": {Tree: "feature/login/src"},
		"https://github.com/acme/shop/blob/v1.2/README.md":    {Tree: "v1.2/README.md"},
		"https://github.com/acme/shop/commit/" + sha:          {Commit: sha},
	} {
		r, got, err := ParseTarget(link)
		if err != nil || r != (Repo{"acme", "shop"}) || got != want {
			t.Errorf("%s: %v %+v %v, want %+v", link, r, got, err, want)
		}
	}
	if _, _, err := ParseTarget("https://github.com/acme/shop/commit/0123abc"); err == nil {
		t.Error("part of a commit's hash was accepted")
	}
}

// fakeRefs is a stand-in for GitHub's git endpoint: it answers ls-refs with the refs whose names
// start with a prefix the request names, as GitHub filters them.
func fakeRefs(t *testing.T, refs []string) {
	t.Helper()
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/acme/shop.git/git-upload-pack" || r.Header.Get("Git-Protocol") != "version=2" {
			http.NotFound(w, r)
			return
		}
		body := new(strings.Builder)
		io.Copy(body, r.Body)
		for _, line := range refs {
			name := strings.Fields(line)[1]
			for _, p := range strings.Split(body.String(), "ref-prefix ")[1:] {
				if strings.HasPrefix(name, p[:strings.IndexByte(p, '\n')]) {
					fmt.Fprintf(w, "%04x%s\n", len(line)+5, line)
					break
				}
			}
		}
		io.WriteString(w, "0000")
	}))
	t.Cleanup(gh.Close)
	was := gitURL
	gitURL = gh.URL
	t.Cleanup(func() { gitURL = was })
}

// A tree's name is matched against the branches, then the tags, longest first; the default branch
// by name is the default line; an annotated tag is read at the commit it peels to.
func TestLineMatchesGitHubsRefs(t *testing.T) {
	fakeRefs(t, []string{
		"aaaa HEAD symref-target:refs/heads/main",
		"aaaa refs/heads/main",
		"bbbb refs/heads/feature/login",
		"cccc refs/heads/feature",
		"dddd refs/tags/v1.2 peeled:eeee",
	})
	ctx := context.Background()
	repo := Repo{"acme", "shop"}
	for tree, want := range map[string]string{
		"main": "", "main/src/app.ts": "", "feature/login/src": "heads/feature/login", "feature/other": "heads/feature",
		"v1.2/README.md": "tags/v1.2",
	} {
		if got, err := Line(ctx, repo, Target{Tree: tree}); err != nil || got != want {
			t.Errorf("tree %q: %q, %v — want %q", tree, got, err, want)
		}
	}
	var noRef ErrNoRef
	if _, err := Line(ctx, repo, Target{Tree: "nope/x"}); !errors.As(err, &noRef) {
		t.Errorf("an unknown name: %v", err)
	}
	if commit, _, err := At(ctx, repo, "tags/v1.2"); err != nil || commit != "eeee" {
		t.Errorf("an annotated tag is at %q, %v — want the commit it peels to", commit, err)
	}
	if commit, _, err := At(ctx, repo, "heads/feature/login"); err != nil || commit != "bbbb" {
		t.Errorf("a branch is at %q, %v", commit, err)
	}
	if _, _, err := At(ctx, repo, "heads/gone"); !errors.As(err, &noRef) {
		t.Errorf("a branch deleted since: %v", err)
	}
}

// The real GitHub answers ls-refs: the engine's develop branch, named with a path after it.
func TestLineAsksGitHub(t *testing.T) {
	if os.Getenv("ARCHDOC_NETWORK_TESTS") == "" {
		t.Skip("reaches GitHub; set ARCHDOC_NETWORK_TESTS=1")
	}
	ctx := context.Background()
	repo := Repo{"cruzambrociogl", "archdoc"}
	line, err := Line(ctx, repo, Target{Tree: "develop/README.md"})
	if err != nil || line != "heads/develop" {
		t.Fatalf("Line(develop/README.md) = %q, %v", line, err)
	}
	if commit, _, err := At(ctx, repo, line); err != nil || len(commit) != 40 {
		t.Errorf("At(%s) = %q, %v", line, commit, err)
	}
}

// Branches lists every branch, the default first and the rest by name; tags are not branches.
func TestBranchesPutTheDefaultFirst(t *testing.T) {
	fakeRefs(t, []string{
		"aaaa HEAD symref-target:refs/heads/main",
		"cccc refs/heads/feature/login",
		"aaaa refs/heads/main",
		"bbbb refs/heads/develop",
		"dddd refs/tags/v1.2",
	})
	def, branches, err := Branches(context.Background(), Repo{"acme", "shop"})
	if err != nil || def != "main" || strings.Join(branches, " ") != "main develop feature/login" {
		t.Errorf("Branches = %q, %v, %v", def, branches, err)
	}
}
