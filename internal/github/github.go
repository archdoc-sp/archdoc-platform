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
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	s := strings.TrimSpace(link)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return Repo{}, fmt.Errorf("%q is not a link to a GitHub repository", link)
	}
	if host := strings.ToLower(u.Hostname()); host != "github.com" && host != "www.github.com" {
		return Repo{}, fmt.Errorf("%q is not on GitHub — only GitHub repositories, for now", link)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return Repo{}, fmt.Errorf("%q names no repository: it should be github.com/owner/name", link)
	}
	r := Repo{Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}
	if !owner.MatchString(r.Owner) || !name.MatchString(r.Name) || r.Name == "." || r.Name == ".." {
		return Repo{}, fmt.Errorf("%q is not a GitHub owner and repository name", r.Owner+"/"+r.Name)
	}
	return r, nil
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

// Head is the default branch and the commit it is at, as `git ls-remote --symref` reports them.
func Head(ctx context.Context, r Repo) (branch, commit string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := git(ctx, "", "ls-remote", "--symref", r.URL(), "HEAD")
	if err != nil {
		if strings.Contains(err.Error(), "could not read Username") || strings.Contains(err.Error(), "not found") {
			return "", "", ErrNotFound
		}
		return "", "", err
	}
	return parseHead(out)
}

// parseHead reads ls-remote's answer: "ref: refs/heads/main\tHEAD" then "<sha>\tHEAD".
func parseHead(out []byte) (branch, commit string, err error) {
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		ref, target, ok := strings.Cut(sc.Text(), "\t")
		if !ok || target != "HEAD" {
			continue
		}
		if b, ok := strings.CutPrefix(ref, "ref: refs/heads/"); ok {
			branch = b
		} else if len(ref) == 40 || len(ref) == 64 {
			commit = ref
		}
	}
	if commit == "" {
		return "", "", errors.New("the repository is empty: its default branch has no commit")
	}
	return branch, commit, nil
}

// Size is the repository's size as GitHub reports it, in bytes — of the whole history, so above
// what a shallow clone fetches. ok is false when GitHub would not say (a rate limit, say): the
// limit is then enforced during the clone alone.
func Size(ctx context.Context, r Repo) (size int64, ok bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/"+r.Owner+"/"+r.Name, nil)
	if err != nil {
		return 0, false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "archdoc-platform")
	resp, err := http.DefaultClient.Do(req)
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

// Clone fetches commit into dir, which must not exist, and checks it out. It is stopped, with
// ErrTooLarge, as soon as dir grows past limit bytes.
func Clone(ctx context.Context, r Repo, commit, dir string, limit int64) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go watch(ctx, cancel, dir, limit)

	steps := [][]string{
		{"init", "--quiet", dir},
		{"-C", dir, "fetch", "--quiet", "--depth=1", "--no-tags", "--no-recurse-submodules", r.URL(), commit},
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
