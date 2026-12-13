package forge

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
	want := Repo{Host: GitHub, Owner: "immich-app", Name: "immich"}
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

func TestParseRefusesWhatIsNotARepository(t *testing.T) {
	for _, link := range []string{
		"",
		"https://codeberg.org/immich-app/immich",
		"https://gitlab.example.com/immich-app/immich",
		"https://github.com/immich-app",
		"https://gitlab.com/immich-app",
		"https://gitlab.com/-/immich",
		"https://gitlab.com/group/-bad",
		"https://bitbucket.org/workspace",
		"https://bitbucket.org/work.space/repo",
		"https://github.com/",
		"ftp://github.com/immich-app/immich",
		"https://github.com/-bad/immich",
		"https://github.com/immich-app/..",
		"https://github.com/immich-app/im mich",
		"https://github.com.evil.example/immich-app/immich",
		"https://gitlab.com.evil.example/group/project",
		"https://gitlab.com/a/b/c/d/e/f/g/h/i/j/k/l/m/n/o/p/q/r/s/t/u/v/w",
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
	branch, commit, err := Head(ctx, Repo{Host: GitHub, Owner: "immich-app", Name: "immich"})
	if err != nil || branch != "main" || len(commit) != 40 {
		t.Errorf("Head(immich) = %q, %q, %v", branch, commit, err)
	}
	if _, _, err := Head(ctx, Repo{Host: GitHub, Owner: "immich-app", Name: "no-such-repository-here"}); !errors.Is(err, ErrNotFound) {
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
	r := Repo{Host: GitHub, Owner: "immich-app", Name: "immich"}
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
	stand(t, apiBase, GitHub, gh.URL)

	ctx := context.Background()
	for name, want := range map[string]struct {
		public bool
		err    error
	}{"open": {true, nil}, "closed": {false, nil}, "limited": {false, ErrRateLimited}, "too-many": {false, ErrRateLimited}} {
		public, err := Public(ctx, Repo{Host: GitHub, Owner: "acme", Name: name})
		if public != want.public || !errors.Is(err, want.err) {
			t.Errorf("%s: %v, %v; want %v, %v", name, public, err, want.public, want.err)
		}
	}
	if public, err := Public(ctx, Repo{Host: GitHub, Owner: "acme", Name: "down"}); public || err == nil {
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
		if err != nil || r != (Repo{GitHub, "acme", "shop"}) || got != want {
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
	for _, h := range []string{GitHub, GitLab, Bitbucket} {
		stand(t, gitBase, h, gh.URL)
	}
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
	repo := Repo{GitHub, "acme", "shop"}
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
	repo := Repo{GitHub, "cruzambrociogl", "archdoc"}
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
	def, branches, err := Branches(context.Background(), Repo{GitHub, "acme", "shop"})
	if err != nil || def != "main" || strings.Join(branches, " ") != "main develop feature/login" {
		t.Errorf("Branches = %q, %v, %v", def, branches, err)
	}
}

// stand points one host's base address at a test's stand-in, for the test alone.
func stand(t *testing.T, bases map[string]string, host, url string) {
	t.Helper()
	was := bases[host]
	bases[host] = url
	t.Cleanup(func() { bases[host] = was })
}

// GitLab's links and Bitbucket's are read as each host writes them: GitLab's groups nest, and "-"
// ends the project's path; Bitbucket's src names a branch, or a commit with ?at= naming the branch.
func TestParseTargetReadsEachHostsLinks(t *testing.T) {
	sha := "0123456789abcdef0123456789abcdef01234567"
	for link, want := range map[string]struct {
		repo Repo
		at   Target
	}{
		"gitlab.com/gitlab-org/project-templates/express":                       {Repo{GitLab, "gitlab-org/project-templates", "express"}, Target{}},
		"https://www.gitlab.com/acme/shop.git":                                  {Repo{GitLab, "acme", "shop"}, Target{}},
		"https://gitlab.com/acme/shop/-/tree/feature/login/src":                 {Repo{GitLab, "acme", "shop"}, Target{Tree: "feature/login/src"}},
		"https://gitlab.com/acme/tools/shop/-/blob/v1.2/README.md":              {Repo{GitLab, "acme/tools", "shop"}, Target{Tree: "v1.2/README.md"}},
		"https://gitlab.com/acme/shop/-/commit/" + strings.ToUpper(sha):         {Repo{GitLab, "acme", "shop"}, Target{Commit: sha}},
		"https://gitlab.com/acme/shop/-/merge_requests/4":                       {Repo{GitLab, "acme", "shop"}, Target{}},
		"bitbucket.org/acme/shop":                                               {Repo{Bitbucket, "acme", "shop"}, Target{}},
		"https://bitbucket.org/acme/shop/src/develop/":                          {Repo{Bitbucket, "acme", "shop"}, Target{Tree: "develop"}},
		"https://bitbucket.org/acme/shop/src/feature/login/src/app.ts":          {Repo{Bitbucket, "acme", "shop"}, Target{Tree: "feature/login/src/app.ts"}},
		"https://bitbucket.org/acme/shop/src/" + sha + "/app.ts?at=feature%2Fx": {Repo{Bitbucket, "acme", "shop"}, Target{Tree: "feature/x"}},
		"https://bitbucket.org/acme/shop/src/" + sha + "/?at=refs%2Ftags%2Fv1":  {Repo{Bitbucket, "acme", "shop"}, Target{Tree: "v1"}},
		"https://bitbucket.org/acme/shop/src/" + sha + "/app.ts":                {Repo{Bitbucket, "acme", "shop"}, Target{Commit: sha}},
		"https://bitbucket.org/acme/shop/branch/feature/login":                  {Repo{Bitbucket, "acme", "shop"}, Target{Tree: "feature/login"}},
		"https://bitbucket.org/acme/shop/commits/" + sha:                        {Repo{Bitbucket, "acme", "shop"}, Target{Commit: sha}},
	} {
		r, got, err := ParseTarget(link)
		if err != nil || r != want.repo || got != want.at {
			t.Errorf("%s: %+v %+v %v, want %+v %+v", link, r, got, err, want.repo, want.at)
		}
	}
	for _, link := range []string{"https://gitlab.com/acme/shop/-/commit/0123abc", "https://bitbucket.org/acme/shop/commits/0123abc"} {
		if _, _, err := ParseTarget(link); err == nil {
			t.Errorf("%s: part of a commit's hash was accepted", link)
		}
	}
	if _, err := Parse("https://codeberg.org/acme/shop"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("another host: %v, want ErrUnsupported", err)
	}
}

// A repository's address on the website is its host's link without the scheme — GitHub's without
// its host too —, and FromSite reads back exactly what Site wrote, and nothing near it.
func TestSiteAndFromSiteRoundTrip(t *testing.T) {
	for _, r := range []Repo{{GitHub, "immich-app", "immich"}, {GitLab, "gitlab-org/project-templates", "express"}, {GitLab, "acme", "shop"}, {Bitbucket, "acme", "shop"}} {
		got, err := FromSite(r.Site(), r.Name)
		if err != nil || got != r {
			t.Errorf("FromSite(%q, %q) = %+v, %v; want %+v", r.Site(), r.Name, got, err, r)
		}
	}
	if s := (Repo{GitLab, "a/b", "c"}).Site(); s != "gitlab.com/a/b" {
		t.Errorf("GitLab's site owner = %q", s)
	}
	for _, bad := range [][2]string{
		{"acme/shop", "tree"},      // a GitHub owner holds no slash: this is shop's tree page
		{"gitlab.com", "shop"},     // a project needs a group
		{"bitbucket.org/a/b", "c"}, // a workspace holds no slash
		{"gitlab.com/acme/shop/-", "x"},
		{"codeberg.org/acme", "shop"},
	} {
		if r, err := FromSite(bad[0], bad[1]); err == nil {
			t.Errorf("FromSite(%q, %q) = %+v, want an error", bad[0], bad[1], r)
		}
	}
}

// GitLab's API is asked by the project's whole path, one segment escaped; it tells no anonymous
// visitor a size, so the clone's limit alone holds. Bitbucket's says bytes, GitHub's kilobytes.
func TestSizeAsksEachHostsAPI(t *testing.T) {
	asked := map[string]string{}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.EscapedPath()] = r.Header.Get("User-Agent")
		switch r.URL.EscapedPath() {
		case "/gitlab/projects/acme%2Ftools%2Fshop":
			w.Write([]byte(`{"id": 1}`))
		case "/bitbucket/repositories/acme/shop":
			w.Write([]byte(`{"size": 3000}`))
		case "/github/repos/acme/shop":
			w.Write([]byte(`{"size": 3}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()
	stand(t, apiBase, GitHub, api.URL+"/github")
	stand(t, apiBase, GitLab, api.URL+"/gitlab")
	stand(t, apiBase, Bitbucket, api.URL+"/bitbucket")

	ctx := context.Background()
	for r, want := range map[Repo]struct {
		size int64
		ok   bool
	}{{GitHub, "acme", "shop"}: {3 << 10, true}, {Bitbucket, "acme", "shop"}: {3000, true}, {GitLab, "acme/tools", "shop"}: {0, false}} {
		size, ok, err := Size(ctx, r)
		if err != nil || size != want.size || ok != want.ok {
			t.Errorf("%s: %d, %v, %v; want %d, %v", r, size, ok, err, want.size, want.ok)
		}
	}
	if _, ok := asked["/gitlab/projects/acme%2Ftools%2Fshop"]; !ok {
		t.Errorf("GitLab was not asked by the escaped path: %v", asked)
	}
	for _, r := range []Repo{{GitLab, "acme", "gone"}, {Bitbucket, "acme", "gone"}} {
		if _, _, err := Size(ctx, r); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", r, err)
		}
	}
}

// On GitLab and Bitbucket, public means anyone can fetch the code: the ref advertisement's 401 or
// 404 alone makes it false, a rate limit says so, and any other answer concludes nothing.
func TestPublicOnGitLabAndBitbucketAsksForTheCode(t *testing.T) {
	git := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("service") != "git-upload-pack" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch strings.TrimSuffix(r.URL.Path, ".git/info/refs") {
		case "/acme/open", "/acme/sub/open":
			io.WriteString(w, pkt("# service=git-upload-pack\n")+"0000")
		case "/acme/closed":
			w.WriteHeader(http.StatusUnauthorized)
		case "/acme/gone":
			http.NotFound(w, r)
		case "/acme/limited":
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer git.Close()
	ctx := context.Background()
	for _, host := range []string{GitLab, Bitbucket} {
		stand(t, gitBase, host, git.URL)
		for name, want := range map[string]struct {
			public bool
			err    error
		}{"open": {true, nil}, "closed": {false, nil}, "gone": {false, nil}, "limited": {false, ErrRateLimited}} {
			public, err := Public(ctx, Repo{host, "acme", name})
			if public != want.public || !errors.Is(err, want.err) {
				t.Errorf("%s %s: %v, %v; want %v, %v", host, name, public, err, want.public, want.err)
			}
		}
		if public, err := Public(ctx, Repo{host, "acme", "down"}); public || err == nil {
			t.Errorf("%s, an outage: %v, %v — want an error, and nothing concluded", host, public, err)
		}
	}
	if public, err := Public(ctx, Repo{GitLab, "acme/sub", "open"}); !public || err != nil {
		t.Errorf("a project in a subgroup: %v, %v", public, err)
	}
}

// Every host is asked for its refs the same way: ls-refs, at the repository's own git endpoint.
func TestLineOnGitLabAndBitbucket(t *testing.T) {
	fakeRefs(t, []string{"aaaa HEAD symref-target:refs/heads/main", "aaaa refs/heads/main", "bbbb refs/heads/develop"})
	for _, host := range []string{GitLab, Bitbucket} {
		line, err := Line(context.Background(), Repo{host, "acme", "shop"}, Target{Tree: "develop/src"})
		if err != nil || line != "heads/develop" {
			t.Errorf("%s: %q, %v", host, line, err)
		}
		var noRef ErrNoRef
		if _, err := Line(context.Background(), Repo{host, "acme", "shop"}, Target{Tree: "nope"}); !errors.As(err, &noRef) || !strings.Contains(err.Error(), (Repo{Host: host}).HostName()) {
			t.Errorf("%s, an unknown name: %v", host, err)
		}
	}
}

// The real GitLab and Bitbucket answer as the stand-ins do: a public project's default branch and
// its refs, and a missing one as not found.
func TestGitLabAndBitbucketAnswer(t *testing.T) {
	if os.Getenv("ARCHDOC_NETWORK_TESTS") == "" {
		t.Skip("reaches GitLab and Bitbucket; set ARCHDOC_NETWORK_TESTS=1")
	}
	ctx := context.Background()
	for _, r := range []Repo{{GitLab, "gitlab-org/project-templates", "express"}, {Bitbucket, "atlassian", "atlassian-event"}} {
		branch, commit, err := Head(ctx, r)
		if err != nil || branch == "" || len(commit) != 40 {
			t.Errorf("Head(%s) = %q, %q, %v", r, branch, commit, err)
		}
		if _, branches, err := Branches(ctx, r); err != nil || len(branches) == 0 || branches[0] != branch {
			t.Errorf("Branches(%s) = %v, %v", r, branches, err)
		}
		if public, err := Public(ctx, r); !public || err != nil {
			t.Errorf("Public(%s) = %v, %v", r, public, err)
		}
		gone := Repo{r.Host, r.Owner, "no-such-repository-here"}
		if public, err := Public(ctx, gone); public || err != nil {
			t.Errorf("Public(%s) = %v, %v", gone, public, err)
		}
	}
}

// A clone from GitLab and from Bitbucket, exactly one commit, its origin the host's own address —
// where the engine's citations open.
func TestCloneFromGitLabAndBitbucket(t *testing.T) {
	if os.Getenv("ARCHDOC_NETWORK_TESTS") == "" {
		t.Skip("reaches GitLab and Bitbucket; set ARCHDOC_NETWORK_TESTS=1")
	}
	ctx := context.Background()
	for _, r := range []Repo{{GitLab, "gitlab-org/project-templates", "express"}, {Bitbucket, "atlassian", "atlassian-event"}} {
		size, known, err := Size(ctx, r)
		if err != nil || known != (r.Host == Bitbucket) {
			t.Errorf("Size(%s) = %d, %v, %v", r, size, known, err)
		}
		_, commit, err := Head(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(t.TempDir(), r.Name)
		if err := Clone(ctx, r, commit, dir, 256<<20); err != nil {
			t.Fatalf("Clone(%s) = %v", r, err)
		}
		got, err := git(ctx, dir, "-C", dir, "rev-parse", "HEAD")
		if err != nil || strings.TrimSpace(string(got)) != commit {
			t.Errorf("%s is at %q, %v; want %s", r, got, err, commit)
		}
		origin, _ := git(ctx, dir, "-C", dir, "remote", "get-url", "origin")
		if strings.TrimSpace(string(origin)) != r.URL() {
			t.Errorf("%s's origin is %q", r, origin)
		}
	}
}
