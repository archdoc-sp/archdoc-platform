// Package github is everything the platform asks of GitHub: what a pasted link names, the commit
// its default branch is at, how big GitHub says it is, and a clone of exactly that commit.
//
// The clone is of a stranger's repository, and git itself is an attack surface (platform-plan
// step 6), so it is fetched shallow, at one commit, with no submodules, no LFS, no hooks, no
// symlinks and no configuration but ours — and stopped the moment it outgrows its limit.
package github

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Repo is a repository on GitHub.
type Repo struct {
	Owner, Name string
}

// URL is the repository's address, as git clones it.
func (r Repo) URL() string { return "https://github.com/" + r.Owner + "/" + r.Name }

var (
	owner = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	name  = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

// Parse reads a pasted link — https://github.com/owner/name, with or without the scheme, "www.",
// ".git" or a path into the repository after it.
func Parse(link string) (Repo, error) {
	r, _, err := ParseTarget(link)
	return r, err
}

// Target is what a link names inside its repository: nothing — the default branch —, a tree — a
// branch or a tag, perhaps followed by a path into it; which part is the name only GitHub's refs
// can say, since a branch name may hold slashes — or one commit.
type Target struct {
	Tree   string // "feature/login/src/app.ts", from …/tree/… or …/blob/…
	Commit string // a full commit hash, from …/commit/…
}

var commitHash = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ParseTarget reads a pasted link, and what it names inside the repository.
func ParseTarget(link string) (Repo, Target, error) {
	s := strings.TrimSpace(link)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return Repo{}, Target{}, fmt.Errorf("%q is not a link to a GitHub repository", link)
	}
	if host := strings.ToLower(u.Hostname()); host != "github.com" && host != "www.github.com" {
		return Repo{}, Target{}, fmt.Errorf("%q is not on GitHub — only GitHub repositories, for now", link)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return Repo{}, Target{}, fmt.Errorf("%q names no repository: it should be github.com/owner/name", link)
	}
	r := Repo{Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}
	if !owner.MatchString(r.Owner) || !name.MatchString(r.Name) || r.Name == "." || r.Name == ".." {
		return Repo{}, Target{}, fmt.Errorf("%q is not a GitHub owner and repository name", r.Owner+"/"+r.Name)
	}
	var t Target
	if len(parts) >= 4 {
		switch parts[2] {
		case "tree", "blob":
			t.Tree = strings.Join(parts[3:], "/")
		case "commit":
			t.Commit = strings.ToLower(parts[3])
			if !commitHash.MatchString(t.Commit) {
				return Repo{}, Target{}, fmt.Errorf("%q is not a whole commit: a commit link names all 40 characters of it", parts[3])
			}
		}
	}
	return r, t, nil
}

// ErrNotFound is a repository GitHub does not show to anonymous visitors: missing, or private.
var ErrNotFound = errors.New("GitHub has no public repository there — it does not exist, or it is private; private repositories come with accounts")

// ErrTooLarge is a repository over the size limit.
type ErrTooLarge struct {
	Limit int64 // bytes
	When  string
}

func (e ErrTooLarge) Error() string {
	return fmt.Sprintf("the repository is over the %s limit (%s)", Megabytes(e.Limit), e.When)
}

// Megabytes says a size as people read it: MB, or KB below one.
func Megabytes(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d MB", n>>20)
}

// Head is the default branch and the commit it is at. It reads GitHub's ref advertisement over
// HTTP — what `git ls-remote` reads — so it needs no git, and the API, which has none, can ask too.
// Only the first ref is read: HEAD comes first, and a large repository advertises thousands more.
func Head(ctx context.Context, r Repo) (branch, commit string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", r.URL()+".git/info/refs?service=git-upload-pack", nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "git/2 archdoc-platform")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("asking GitHub: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusUnauthorized:
		return "", "", ErrNotFound
	default:
		return "", "", fmt.Errorf("asking GitHub: %s", resp.Status)
	}
	return parseHead(resp.Body)
}

// parseHead reads the advertisement's pkt-lines — four hex digits of length, then the line — up to
// the first ref: "<sha> HEAD\x00<capabilities>", where symref=HEAD:refs/heads/<branch> names the
// default branch. An empty repository advertises no HEAD.
func parseHead(body io.Reader) (branch, commit string, err error) {
	rd := bufio.NewReader(body)
	for range 3 { // the service line, a flush, the first ref
		var size [4]byte
		if _, err := io.ReadFull(rd, size[:]); err != nil {
			return "", "", fmt.Errorf("reading GitHub's answer: %w", err)
		}
		n, err := strconv.ParseUint(string(size[:]), 16, 16)
		if err != nil {
			return "", "", fmt.Errorf("reading GitHub's answer: a line of length %q", size)
		}
		if n == 0 {
			continue // flush
		}
		if n < 4 {
			return "", "", fmt.Errorf("reading GitHub's answer: a line of length %d", n)
		}
		line := make([]byte, n-4)
		if _, err := io.ReadFull(rd, line); err != nil {
			return "", "", fmt.Errorf("reading GitHub's answer: %w", err)
		}
		if bytes.HasPrefix(line, []byte("# service=")) {
			continue
		}
		ref, caps, _ := bytes.Cut(bytes.TrimSuffix(line, []byte("\n")), []byte{0})
		sha, name, _ := bytes.Cut(ref, []byte(" "))
		if string(name) != "HEAD" {
			return "", "", errors.New("the repository is empty: its default branch has no commit")
		}
		for _, c := range bytes.Fields(caps) {
			if b, ok := bytes.CutPrefix(c, []byte("symref=HEAD:refs/heads/")); ok {
				branch = string(b)
			}
		}
		return branch, string(sha), nil
	}
	return "", "", errors.New("reading GitHub's answer: no refs")
}

// A line is what a run reads, and the versions it adds to — one history per line (decisions,
// 23 Oct): "" the default branch, whatever it is named; "heads/<branch>"; "tags/<tag>"; or
// "commit/<hash>", one commit read on its own.

// ErrNoRef is a branch or tag the repository does not have.
type ErrNoRef struct{ Repo, Name string }

func (e ErrNoRef) Error() string {
	return fmt.Sprintf("GitHub's %s has no branch or tag named %q", e.Repo, e.Name)
}

// Line is the line a link's target belongs to. A tree's name is matched against the repository's
// branches, then its tags, longest first — so feature/login/src names the branch feature/login when
// there is one. The default branch, named, is the default line.
func Line(ctx context.Context, r Repo, t Target) (string, error) {
	switch {
	case t.Commit != "":
		return "commit/" + t.Commit, nil
	case t.Tree == "":
		return "", nil
	}
	segments := strings.Split(strings.Trim(t.Tree, "/"), "/")
	prefixes := []string{"HEAD"}
	var names []string
	for i := len(segments); i > 0; i-- {
		n := strings.Join(segments[:i], "/")
		names = append(names, n)
		prefixes = append(prefixes, "refs/heads/"+n, "refs/tags/"+n)
	}
	refs, err := lsRefs(ctx, r, prefixes)
	if err != nil {
		return "", err
	}
	def := strings.TrimPrefix(refs["HEAD"].symref, "refs/heads/")
	for _, n := range names {
		if _, ok := refs["refs/heads/"+n]; ok {
			if n == def {
				return "", nil
			}
			return "heads/" + n, nil
		}
		if _, ok := refs["refs/tags/"+n]; ok {
			return "tags/" + n, nil
		}
	}
	return "", ErrNoRef{Repo: r.Owner + "/" + r.Name, Name: t.Tree}
}

// At is the commit a line is at now, and, for the default line, the default branch's name.
func At(ctx context.Context, r Repo, line string) (commit, branch string, err error) {
	switch {
	case line == "":
		branch, commit, err = Head(ctx, r)
		return commit, branch, err
	case strings.HasPrefix(line, "commit/"):
		return strings.TrimPrefix(line, "commit/"), "", nil
	}
	refs, err := lsRefs(ctx, r, []string{"refs/" + line})
	if err != nil {
		return "", "", err
	}
	got, ok := refs["refs/"+line]
	if !ok {
		_, n, _ := strings.Cut(line, "/")
		return "", "", ErrNoRef{Repo: r.Owner + "/" + r.Name, Name: n}
	}
	// An annotated tag names a tag object; the commit is what it peels to.
	if got.peeled != "" {
		return got.peeled, "", nil
	}
	return got.oid, "", nil
}

// Branches are the repository's branches, its default first and the rest by name, from one ls-refs
// — quick on any repository, and outside the API's rate limit.
func Branches(ctx context.Context, r Repo) (def string, branches []string, err error) {
	refs, err := lsRefs(ctx, r, []string{"HEAD", "refs/heads/"})
	if err != nil {
		return "", nil, err
	}
	def = strings.TrimPrefix(refs["HEAD"].symref, "refs/heads/")
	for name := range refs {
		if b, ok := strings.CutPrefix(name, "refs/heads/"); ok && b != def {
			branches = append(branches, b)
		}
	}
	sort.Strings(branches)
	if def != "" {
		branches = append([]string{def}, branches...)
	}
	return def, branches, nil
}

// ref is one ref GitHub advertises: the object it names, what an annotated tag peels to, and what a
// symbolic ref — HEAD — points at.
type ref struct{ oid, peeled, symref string }

// lsRefs asks GitHub for the refs starting with any of prefixes, in git's protocol version 2 — the
// command ls-refs, over HTTP, as `git ls-remote` asks. The server filters them, so asking for one
// branch of a repository with thousands is quick, and the API's rate limit is not spent.
func lsRefs(ctx context.Context, r Repo, prefixes []string) (map[string]ref, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var body bytes.Buffer
	pkt := func(s string) { fmt.Fprintf(&body, "%04x%s", len(s)+4, s) }
	pkt("command=ls-refs\n")
	body.WriteString("0001")
	pkt("peel\n")
	pkt("symrefs\n")
	for _, p := range prefixes {
		pkt("ref-prefix " + p + "\n")
	}
	body.WriteString("0000")
	req, err := http.NewRequestWithContext(ctx, "POST", gitURL+"/"+r.Owner+"/"+r.Name+".git/git-upload-pack", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
	req.Header.Set("Accept", "application/x-git-upload-pack-result")
	req.Header.Set("Git-Protocol", "version=2")
	req.Header.Set("User-Agent", "git/2 archdoc-platform")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("asking GitHub: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusUnauthorized:
		return nil, ErrNotFound
	default:
		return nil, fmt.Errorf("asking GitHub: %s", resp.Status)
	}
	return parseRefs(resp.Body)
}

// gitURL is where git is spoken; a test points it at a stand-in.
var gitURL = "https://github.com"

// parseRefs reads ls-refs' answer: a pkt-line per ref — "<oid> <name>", then attributes such as
// symref-target:<ref> and peeled:<oid> — until a flush.
func parseRefs(body io.Reader) (map[string]ref, error) {
	rd := bufio.NewReader(body)
	refs := map[string]ref{}
	for {
		var size [4]byte
		if _, err := io.ReadFull(rd, size[:]); err != nil {
			return nil, fmt.Errorf("reading GitHub's refs: %w", err)
		}
		n, err := strconv.ParseUint(string(size[:]), 16, 16)
		if err != nil {
			return nil, fmt.Errorf("reading GitHub's refs: a line of length %q", size)
		}
		if n == 0 {
			return refs, nil
		}
		if n < 4 {
			return nil, fmt.Errorf("reading GitHub's refs: a line of length %d", n)
		}
		line := make([]byte, n-4)
		if _, err := io.ReadFull(rd, line); err != nil {
			return nil, fmt.Errorf("reading GitHub's refs: %w", err)
		}
		fields := strings.Fields(string(line))
		if len(fields) < 2 {
			continue
		}
		got := ref{oid: fields[0]}
		for _, a := range fields[2:] {
			if v, ok := strings.CutPrefix(a, "symref-target:"); ok {
				got.symref = v
			}
			if v, ok := strings.CutPrefix(a, "peeled:"); ok {
				got.peeled = v
			}
		}
		refs[fields[1]] = got
	}
}

// apiURL is GitHub's REST API; a test points it at a stand-in.
var apiURL = "https://api.github.com"

// repository asks GitHub's API about a repository, unauthenticated. The caller closes the body.
func repository(ctx context.Context, r Repo) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL+"/repos/"+r.Owner+"/"+r.Name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "archdoc-platform")
	return http.DefaultClient.Do(req)
}

// Size is the repository's size as GitHub reports it, in bytes — of the whole history, so above
// what a shallow clone fetches. ok is false when GitHub would not say (a rate limit, say): the
// limit is then enforced during the clone alone.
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
	case resp.StatusCode != http.StatusOK:
		return 0, false, nil
	}
	var body struct {
		Size int64 `json:"size"` // KB
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, false, nil
	}
	return body.Size << 10, true, nil
}

// ErrRateLimited is GitHub refusing to answer more questions for now: unauthenticated, about sixty
// an hour from one address.
var ErrRateLimited = errors.New("GitHub's rate limit is reached; it resets within the hour")

// Public reports whether GitHub shows the repository to anyone. GitHub answers 404 alike for a
// repository made private and one deleted, and that answer alone makes it false; any other — an
// outage, a refusal — is an error, from which nothing is concluded. A renamed or transferred
// repository is followed to where it went, and is public.
func Public(ctx context.Context, r Repo) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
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
	return false, fmt.Errorf("GitHub answered %s about %s/%s", resp.Status, r.Owner, r.Name)
}

// Clone fetches commit into dir, which must not exist, and checks it out. It is stopped, with
// ErrTooLarge, as soon as dir grows past limit bytes.
func Clone(ctx context.Context, r Repo, commit, dir string, limit int64) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go watch(ctx, cancel, dir, limit)

	// The clone names its origin, so the engine knows where its citations open on GitHub.
	steps := [][]string{
		{"init", "--quiet", dir},
		{"-C", dir, "remote", "add", "origin", r.URL()},
		{"-C", dir, "fetch", "--quiet", "--depth=1", "--no-tags", "--no-recurse-submodules", "origin", commit},
		{"-C", dir, "checkout", "--quiet", "--detach", commit},
	}
	for _, args := range steps {
		if _, err := git(ctx, dir, args...); err != nil {
			if cause := context.Cause(ctx); cause != nil && !errors.Is(cause, context.Canceled) {
				return cause
			}
			return err
		}
	}
	// A last measure: the watch samples, and a checkout can finish between two samples.
	if size := du(dir); size > limit {
		return ErrTooLarge{Limit: limit, When: "after checkout"}
	}
	return nil
}

// watch cancels the clone when dir outgrows limit.
func watch(ctx context.Context, cancel context.CancelCauseFunc, dir string, limit int64) {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if du(dir) > limit {
				cancel(ErrTooLarge{Limit: limit, When: "stopped while cloning"})
				return
			}
		}
	}
}

// du is the size of the files under dir, in bytes; symlinks count as themselves.
func du(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if info, err := d.Info(); err == nil && !d.IsDir() {
			n += info.Size()
		}
		return nil
	})
	return n
}

// hardened are the settings every git command runs with, whatever the repository says: no hooks,
// symlinks checked out as plain files, https and nothing else, no submodules, no fsmonitor.
var hardened = []string{
	"-c", "core.hooksPath=/dev/null",
	"-c", "core.symlinks=false",
	"-c", "core.fsmonitor=false",
	"-c", "protocol.allow=never",
	"-c", "protocol.https.allow=always",
	"-c", "submodule.recurse=false",
}

// git runs git with the hardened settings, no system or user configuration, no prompts and no LFS,
// through the proxy when one is set. A repository's own configuration never reaches us: a fresh
// clone carries none, and hooks are not transferred.
func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	all := append([]string{}, hardened...)
	if p := os.Getenv("HTTPS_PROXY"); p != "" {
		all = append(all, "-c", "http.proxy="+p)
	}
	cmd := exec.CommandContext(ctx, "git", append(all, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_LFS_SKIP_SMUDGE=1",
		"GIT_ALLOW_PROTOCOL=https",
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndexByte(msg, '\n'); i >= 0 {
			msg = msg[i+1:]
		}
		return nil, fmt.Errorf("git %s: %s", args[len(args)-1], firstNonEmpty(msg, err.Error()))
	}
	return out, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
