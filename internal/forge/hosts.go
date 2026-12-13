package forge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The hosts whose public repositories the website reads: their own sites, never a self-managed one.
const (
	GitHub    = "github.com"
	GitLab    = "gitlab.com"
	Bitbucket = "bitbucket.org"
)

// Repo is a public repository on one of the hosts. On GitLab, Owner is the whole namespace — a
// group and its subgroups, "group/sub"; on Bitbucket, the workspace.
type Repo struct {
	Host, Owner, Name string
}

// Path is the repository within its host: "owner/name", "group/sub/name" on GitLab.
func (r Repo) Path() string { return r.Owner + "/" + r.Name }

// URL is the repository's address, as git clones it and as its host shows it.
func (r Repo) URL() string { return "https://" + r.Host + "/" + r.Path() }

func (r Repo) String() string { return r.Host + "/" + r.Path() }

// HostName is the host as people name it.
func (r Repo) HostName() string {
	switch r.Host {
	case GitLab:
		return "GitLab"
	case Bitbucket:
		return "Bitbucket"
	}
	return "GitHub"
}

// Site is the owner as the website addresses the repository, /{Site}/{Name}: GitHub's alone, as
// GitHub's own links are — no GitHub owner holds a dot, so none is taken for a host —, and on the
// others after their host, so the address is the host's link without its scheme:
// /gitlab.com/group/sub/name, /bitbucket.org/workspace/name.
func (r Repo) Site() string {
	if r.Host == GitHub {
		return r.Owner
	}
	return r.Host + "/" + r.Owner
}

// FromSite is the repository a website address names, its owner as Site writes it — exactly that,
// and nothing that only parses near it.
func FromSite(owner, name string) (Repo, error) {
	link := "https://github.com/" + owner + "/" + name
	if h, _, _ := strings.Cut(owner, "/"); h == GitLab || h == Bitbucket {
		link = "https://" + owner + "/" + name
	}
	r, t, err := ParseTarget(link)
	if err != nil {
		return Repo{}, err
	}
	if t != (Target{}) || r.Site() != owner || r.Name != name {
		return Repo{}, fmt.Errorf("%q is not a repository's address", owner+"/"+name)
	}
	return r, nil
}

// Target is what a link names inside its repository: nothing — the default branch —, a tree — a
// branch or a tag, perhaps followed by a path into it; which part is the name only the
// repository's refs can say, since a branch name may hold slashes — or one commit.
type Target struct {
	Tree   string // "feature/login/src/app.ts", from …/tree/…, …/-/tree/…, …/src/…
	Commit string // a full commit hash, from …/commit/…, …/-/commit/…, …/commits/…
}

var commitHash = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ErrUnsupported is a link that is not to a repository on GitHub, GitLab or Bitbucket.
var ErrUnsupported = errors.New("only public repositories on GitHub, GitLab and Bitbucket can be read")

// unsupported says which link it was, and is ErrUnsupported.
type unsupported string

func (u unsupported) Error() string        { return string(u) }
func (u unsupported) Is(target error) bool { return target == ErrUnsupported }

// Parse reads a pasted link — https://github.com/owner/name, https://gitlab.com/group/name,
// https://bitbucket.org/workspace/name —, with or without the scheme, "www.", ".git" or a path
// into the repository after it.
func Parse(link string) (Repo, error) {
	r, _, err := ParseTarget(link)
	return r, err
}

// ParseTarget reads a pasted link, and what it names inside the repository, each host's links as
// that host writes them.
func ParseTarget(link string) (Repo, Target, error) {
	s := strings.TrimSpace(link)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return Repo{}, Target{}, unsupported(fmt.Sprintf("%q is not a link to a repository", link))
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if parts[0] == "" {
		parts = nil
	}
	switch host {
	case GitHub:
		return gitHubLink(link, parts)
	case GitLab:
		return gitLabLink(link, parts)
	case Bitbucket:
		return bitbucketLink(link, parts, u.Query())
	}
	return Repo{}, Target{}, unsupported(fmt.Sprintf("%q is not on GitHub, GitLab or Bitbucket", link))
}

// commitTarget is a commit link's target: all 40 characters of the hash, or a refusal.
func commitTarget(s string) (Target, error) {
	c := strings.ToLower(s)
	if !commitHash.MatchString(c) {
		return Target{}, fmt.Errorf("%q is not a whole commit: a commit link names all 40 characters of it", s)
	}
	return Target{Commit: c}, nil
}

var (
	gitHubOwner = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	gitHubName  = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

// gitHubLink: github.com/owner/name, then /tree/<x>, /blob/<x> or /commit/<hash>.
func gitHubLink(link string, parts []string) (Repo, Target, error) {
	if len(parts) < 2 {
		return Repo{}, Target{}, fmt.Errorf("%q names no repository: it should be github.com/owner/name", link)
	}
	r := Repo{Host: GitHub, Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}
	if !gitHubOwner.MatchString(r.Owner) || !gitHubName.MatchString(r.Name) || r.Name == "." || r.Name == ".." {
		return Repo{}, Target{}, fmt.Errorf("%q is not a GitHub owner and repository name", r.Path())
	}
	var t Target
	var err error
	if len(parts) >= 4 {
		switch parts[2] {
		case "tree", "blob":
			t.Tree = strings.Join(parts[3:], "/")
		case "commit":
			t, err = commitTarget(parts[3])
		}
	}
	return r, t, err
}

// A GitLab path's segment: letters, digits, '_', '-' and '.', never starting with '-'. GitLab nests
// groups twenty deep, under a top-level group: at most 21 segments before the project's.
var gitLabSegment = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.-]{0,254}$`)

const gitLabDepth = 22

// gitLabLink: gitlab.com/group/sub/name, then /-/tree/<x>, /-/blob/<x> or /-/commit/<hash> —
// GitLab's "-" ends the project's path, since a group may hold any depth of subgroups.
func gitLabLink(link string, parts []string) (Repo, Target, error) {
	path, rest := parts, []string(nil)
	if i := slices.Index(parts, "-"); i >= 0 {
		path, rest = parts[:i], parts[i+1:]
	}
	if len(path) < 2 {
		return Repo{}, Target{}, fmt.Errorf("%q names no project: it should be gitlab.com/group/project", link)
	}
	path = slices.Clone(path)
	path[len(path)-1] = strings.TrimSuffix(path[len(path)-1], ".git")
	if len(path) > gitLabDepth {
		return Repo{}, Target{}, fmt.Errorf("%q is deeper than GitLab nests groups", link)
	}
	for _, s := range path {
		if !gitLabSegment.MatchString(s) || s == "." || s == ".." {
			return Repo{}, Target{}, fmt.Errorf("%q is not a GitLab group and project", strings.Join(path, "/"))
		}
	}
	r := Repo{Host: GitLab, Owner: strings.Join(path[:len(path)-1], "/"), Name: path[len(path)-1]}
	var t Target
	var err error
	if len(rest) >= 2 {
		switch rest[0] {
		case "tree", "blob":
			t.Tree = strings.Join(rest[1:], "/")
		case "commit":
			t, err = commitTarget(rest[1])
		}
	}
	return r, t, err
}

var (
	bitbucketWorkspace = regexp.MustCompile(`^[A-Za-z0-9_-]{1,62}$`)
	bitbucketName      = regexp.MustCompile(`^[A-Za-z0-9._-]{1,62}$`)
)

// bitbucketLink: bitbucket.org/workspace/name, then /src/<x> — a branch or tag and a path, or a
// commit and a path with ?at=<branch> —, /branch/<x> or /commits/<hash>.
func bitbucketLink(link string, parts []string, q url.Values) (Repo, Target, error) {
	if len(parts) < 2 {
		return Repo{}, Target{}, fmt.Errorf("%q names no repository: it should be bitbucket.org/workspace/repository", link)
	}
	r := Repo{Host: Bitbucket, Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}
	if !bitbucketWorkspace.MatchString(r.Owner) || !bitbucketName.MatchString(r.Name) || r.Name == "." || r.Name == ".." {
		return Repo{}, Target{}, fmt.Errorf("%q is not a Bitbucket workspace and repository", r.Path())
	}
	var t Target
	var err error
	if len(parts) >= 4 {
		switch parts[2] {
		case "src":
			switch at := q.Get("at"); {
			case at != "":
				at = strings.TrimPrefix(strings.TrimPrefix(at, "refs/heads/"), "refs/tags/")
				t.Tree = at
			case commitHash.MatchString(strings.ToLower(parts[3])):
				t.Commit = strings.ToLower(parts[3])
			default:
				t.Tree = strings.Join(parts[3:], "/")
			}
		case "branch":
			t.Tree = strings.Join(parts[3:], "/")
		case "commits":
			t, err = commitTarget(parts[3])
		}
	}
	return r, t, err
}

// ErrNotFound is a repository the host does not show to anonymous visitors: missing, or private.
var ErrNotFound = errors.New("there is no public repository there — it does not exist, or it is private; a private repository is published from its own CI")

// ErrRateLimited is a host refusing to answer more questions for now — GitHub's API, unauthenticated,
// answers about sixty an hour from one address.
var ErrRateLimited = errors.New("the host's rate limit is reached; it resets within the hour")

// apiBase is where each host's REST API is asked; a test points one at a stand-in.
var apiBase = map[string]string{GitHub: "https://api.github.com", GitLab: "https://gitlab.com/api/v4", Bitbucket: "https://api.bitbucket.org/2.0"}

// repository asks the host's API about a repository, unauthenticated. The caller closes the body.
func repository(ctx context.Context, r Repo) (*http.Response, error) {
	var path string
	switch r.Host {
	case GitLab:
		path = "/projects/" + url.PathEscape(r.Path()) // one segment: the namespace's slashes escaped
	case Bitbucket:
		path = "/repositories/" + r.Path()
	default:
		path = "/repos/" + r.Path()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", apiBase[r.Host]+path, nil)
	if err != nil {
		return nil, err
	}
	if r.Host == GitHub {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	req.Header.Set("User-Agent", "archdoc-platform")
	return http.DefaultClient.Do(req)
}

// Size is the repository's size as its host reports it, in bytes — of the whole history, so above
// what a shallow clone fetches. ok is false when the host would not say — a rate limit, or GitLab,
// which tells no anonymous visitor a project's size: the limit is then enforced during the clone
// alone. A 404 is ErrNotFound.
func Size(ctx context.Context, r Repo) (size int64, ok bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	resp, err := repository(ctx, r)
	if err != nil {
		return 0, false, nil
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return 0, false, ErrNotFound
	case resp.StatusCode != http.StatusOK || r.Host == GitLab:
		return 0, false, nil
	}
	var body struct {
		Size int64 `json:"size"` // GitHub's in KB, Bitbucket's in bytes
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, false, nil
	}
	if r.Host == GitHub {
		return body.Size << 10, true, nil
	}
	return body.Size, true, nil
}

// Public reports whether the host shows the repository's code to anyone. Only a definite answer
// makes it false; any other — an outage, a refusal — is an error, from which nothing is concluded.
//
// GitHub's API answers 404 alike for a repository made private and one deleted, and follows a
// renamed or transferred one to where it went. GitLab and Bitbucket are asked what archdoc reads,
// the code itself: their ref advertisement answers 401 or 404 for a repository anyone can no
// longer fetch — a project made private or internal, or one whose code alone its members may read,
// which their APIs may still show.
func Public(ctx context.Context, r Repo) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if r.Host != GitHub {
		resp, err := advertise(ctx, r)
		if err != nil {
			return false, err
		}
		defer resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			return true, nil
		case http.StatusNotFound, http.StatusUnauthorized:
			return false, nil
		case http.StatusTooManyRequests:
			return false, ErrRateLimited
		}
		return false, fmt.Errorf("%s answered %s about %s", r.HostName(), resp.Status, r.Path())
	}
	resp, err := repository(ctx, r)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	switch {
	case resp.StatusCode == http.StatusOK:
		return true, nil
	case resp.StatusCode == http.StatusNotFound:
		return false, nil
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0":
		return false, ErrRateLimited
	}
	return false, fmt.Errorf("GitHub answered %s about %s", resp.Status, r.Path())
}
