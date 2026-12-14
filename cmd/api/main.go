// Command api is the platform's HTTP API (platform-plan steps 4 and 6, §8): whether it is up; the
// runs — ask for a public repository on GitHub, GitLab or Bitbucket to be documented, then follow the run to its site; and
// accounts — signing in, organisations, people, roles, invites, projects (internal/accounts).
//
// The API never serves a site as a page. The shared app renders a run's documentation itself,
// reading the site's data files through /runs/{id}/data/ — served sandboxed, never to be run
// (decisions, 22 Oct). The whole site stays at another origin, SITES_URL, which a run's reply names.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/accounts"
	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/config"
	"github.com/cruzambrociogl/archdoc-platform/internal/explained"
	"github.com/cruzambrociogl/archdoc-platform/internal/forge"
	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/limit"
	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/private"
	"github.com/cruzambrociogl/archdoc-platform/internal/publish"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/retention"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("component", "api")
	if err := run(log); err != nil {
		log.Error("stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dsn, err := config.Must("DATABASE_URL")
	if err != nil {
		return err
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	st, err := store.New(db)
	if err != nil {
		return err
	}
	sitesURL, err := config.Must("SITES_URL")
	if err != nil {
		return err
	}
	bucket, err := sites.Open()
	if err != nil {
		return err
	}

	privateBucket, err := sites.OpenPrivate()
	if err != nil {
		return err
	}
	// A deleted organisation's files go at once; the daily sweep removes any left behind.
	purge := func(ctx context.Context, projects []int64) {
		for _, id := range projects {
			if err := privateBucket.Remove(ctx, retention.ProjectPrefix(id)); err != nil {
				log.Error("could not remove a deleted project's files; the sweep will", "project", id, "error", err.Error())
			}
		}
	}
	acc, err := accountsFromEnv(db, log, purge)
	if err != nil {
		return err
	}
	pub, rd, err := privateFromEnv(db, acc, privateBucket, log)
	if err != nil {
		return err
	}
	// What is kept, and how long (platform-plan §8.7): a daily sweep, run here rather than in the
	// worker because it sends email, which the worker's lockdown can't reach. On a queue of its own, which
	// the worker never takes; River runs a periodic job on one instance of the API at a time.
	maintenance, err := maintenanceFromEnv(db, privateBucket, acc, log)
	if err != nil {
		return err
	}
	if err := maintenance.Start(ctx); err != nil {
		return err
	}
	defer func() {
		stopping, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		maintenance.Stop(stopping)
	}()

	mux := http.NewServeMux()
	// Sign-in, organisations, people, roles, invites, projects and the audit log (platform-plan §8.3–§8.4).
	acc.Routes(mux)
	// Private repositories through CI: the publish endpoint, and their documentation read (§8.5, §8.7).
	pub.Routes(mux)
	rd.Routes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status, code := map[string]string{"api": "ok", "database": "ok"}, http.StatusOK
		if err := db.Ping(ctx); err != nil {
			status["database"], code = err.Error(), http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(status)
	})

	// Paste a link is open to anyone: so many a minute from one address, and so many waiting at
	// once from everyone (platform-plan §7). Behind the development server every request comes from
	// one address, so there the first is a limit for all.
	perMinute, err := positive("RUNS_PER_MINUTE", 10)
	if err != nil {
		return err
	}
	mostWaiting, err := positive("RUNS_WAITING", 50)
	if err != nil {
		return err
	}
	perAddress := &limit.PerAddress{N: perMinute, Window: time.Minute}

	// POST /runs {"url": "<a link to a public repository on GitHub, GitLab or Bitbucket>"} → 202 {"id": …}
	mux.HandleFunc("POST /runs", func(w http.ResponseWriter, r *http.Request) {
		if !perAddress.Allow(r) {
			w.Header().Set("Retry-After", "60")
			reply(w, http.StatusTooManyRequests, map[string]string{"error": "too many repositories asked for from here in the last minute; try again in a moment"})
			return
		}
		if n, err := st.Waiting(r.Context()); err == nil && n >= int64(mostWaiting) {
			w.Header().Set("Retry-After", "60")
			reply(w, http.StatusServiceUnavailable, map[string]string{"error": "archdoc has more repositories to read than it can take just now; try again in a few minutes"})
			return
		}
		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
			reply(w, http.StatusBadRequest, map[string]string{"error": `send {"url": "https://github.com/owner/name"}`})
			return
		}
		repo, target, err := forge.ParseTarget(body.URL)
		if err != nil {
			reply(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "failure": "unsupported"})
			return
		}
		// Asked before anything is recorded: Start answers "not found, or private" at once, and a
		// mistyped link leaves no repository behind. The host's API first, which answers in a moment;
		// when it will not say — a rate limit, or GitLab, which tells no stranger a size — the git ref
		// advertisement, which every repository answers, but a large one slowly: linux's can take
		// half a minute.
		_, known, err := forge.Size(r.Context(), repo)
		if !known && err == nil {
			_, _, err = forge.Head(r.Context(), repo)
		}
		// A link into a branch or a tag names one of the repository's refs, matched against the
		// host's (decisions, 23 Oct); a commit's link names its line outright.
		var line string
		if err == nil {
			line, err = forge.Line(r.Context(), repo, target)
		}
		var noRef forge.ErrNoRef
		if errors.As(err, &noRef) {
			reply(w, http.StatusNotFound, map[string]string{"error": err.Error(), "failure": "no_ref"})
			return
		} else if errors.Is(err, forge.ErrNotFound) {
			reply(w, http.StatusNotFound, map[string]string{"error": err.Error(), "failure": "not_found"})
			return
		} else if err != nil {
			log.Error("asking the host", "repository", repo.String(), "error", err.Error())
			reply(w, http.StatusBadGateway, map[string]string{"error": repo.HostName() + " did not answer; try again in a moment"})
			return
		}
		id, err := st.RequestLine(r.Context(), repo.Host, repo.Owner, repo.Name, line)
		if err != nil {
			log.Error("request", "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the run could not be recorded"})
			return
		}
		w.Header().Set("Location", "/runs/"+strconv.FormatInt(id, 10))
		reply(w, http.StatusAccepted, map[string]any{"id": id, "status": "queued"})
	})

	// GET /branches?url=<link> → the repository's branches, its default first, for Start's choice of
	// which to read (decisions, 23 Oct). Asked of the host each time — branches come and go — so it has
	// a limit of its own per address.
	perAddressBranches := &limit.PerAddress{N: 30, Window: time.Minute}
	mux.HandleFunc("GET /branches", func(w http.ResponseWriter, r *http.Request) {
		if !perAddressBranches.Allow(r) {
			w.Header().Set("Retry-After", "60")
			reply(w, http.StatusTooManyRequests, map[string]string{"error": "too many lookups from here in the last minute"})
			return
		}
		repo, err := forge.Parse(r.URL.Query().Get("url"))
		if err != nil {
			reply(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "failure": "unsupported"})
			return
		}
		def, branches, err := forge.Branches(r.Context(), repo)
		if errors.Is(err, forge.ErrNotFound) {
			reply(w, http.StatusNotFound, map[string]string{"error": err.Error(), "failure": "not_found"})
			return
		} else if err != nil {
			log.Error("branches", "repository", repo.String(), "error", err.Error())
			reply(w, http.StatusBadGateway, map[string]string{"error": repo.HostName() + " did not answer; try again in a moment"})
			return
		}
		// Enough to choose from; a repository with more is read by pasting the branch's own link.
		const most = 200
		more := len(branches) > most
		if more {
			branches = branches[:most]
		}
		reply(w, http.StatusOK, map[string]any{"owner": repo.Site(), "name": repo.Name, "host": repo.Host, "default": def, "branches": branches, "more": more})
	})

	// GET /runs/{id} → the run; "site" once it is a version.
	mux.HandleFunc("GET /runs/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		v, err := st.View(r.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		if err != nil {
			log.Error("view", "run", id, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the run could not be read"})
			return
		}
		reply(w, http.StatusOK, runJSON(v, sitesURL))
	})

	// GET /repos/{owner}/{name}[?at=<branch or tag>|?commit=<hash>] → a public repository as the
	// website addresses it — {owner} as forge.Repo.Site writes it, so GitLab's and Bitbucket's carry
	// their host and, escaped, its slashes: /repos/gitlab.com%2Fgroup%2Fsub/name —, at one of its lines — the default branch unless one is named: its
	// versions, newest first — the runs that recorded one — its latest run, whatever became of it, and
	// every line it has a version of.
	mux.HandleFunc("GET /repos/{owner}/{name}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := repository(w, r, st, log)
		if !ok {
			return
		}
		lines, err := st.Lines(r.Context(), repo.ID)
		if err != nil {
			log.Error("lines", "repository", repo.ID, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the repository could not be read"})
			return
		}
		line, ok := lineOf(r, repo, lines)
		// The default branch named before archdoc knew its name — reads before 23 Oct did not keep
		// it: its host is asked once, and the answer kept.
		if !ok && repo.DefaultBranch == "" && r.URL.Query().Get("at") != "" {
			if _, branch, err := forge.At(r.Context(), hosted(repo), ""); err == nil && branch != "" {
				repo.DefaultBranch = branch
				if err := st.SetDefaultBranch(r.Context(), repo.ID, branch); err != nil {
					log.Error("default branch", "repository", repo.ID, "error", err.Error())
				}
				line, ok = lineOf(r, repo, lines)
			}
		}
		if !ok {
			reply(w, http.StatusNotFound, map[string]string{"error": "archdoc has not read that branch, tag or commit of " + repo.Owner + "/" + repo.Name + " yet"})
			return
		}
		rows, err := st.RepositoryVersions(r.Context(), repo.ID, line)
		if err != nil {
			log.Error("versions", "repository", repo.ID, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the repository could not be read"})
			return
		}
		versions := make([]map[string]any, 0, len(rows))
		for _, v := range rows {
			versions = append(versions, map[string]any{"id": v.ID, "created_at": v.FinishedAt, "started_at": v.StartedAt, "commit": v.CommitSha, "source": v.Source})
		}
		read := make([]map[string]any, 0, len(lines))
		for _, l := range lines {
			read = append(read, map[string]any{"ref": l.Ref, "versions": l.Versions, "latest": l.Latest})
		}
		out := map[string]any{"owner": hosted(repo).Site(), "name": repo.Name, "host": repo.Host, "url": repo.URL, "versions": versions,
			"ref": line, "default_branch": repo.DefaultBranch, "lines": read}
		if id, ok, err := st.LatestRun(r.Context(), repo.ID, line); err == nil && ok {
			if v, err := st.View(r.Context(), id); err == nil {
				out["latest_run"] = runJSON(v, sitesURL)
			}
		}
		reply(w, http.StatusOK, out)
	})

	// GET /repos/{owner}/{name}/head?at=… → the commit a line of a public repository is at now, asked of
	// its host — for the strip that says the branch moved on since the version shown (local-version
	// §15.8). Kept ten minutes, so a page opened often asks the host rarely.
	heads := &headCache{at: map[string]headSeen{}}
	mux.HandleFunc("GET /repos/{owner}/{name}/head", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := repository(w, r, st, log)
		if !ok {
			return
		}
		line := r.URL.Query().Get("at")
		if c := r.URL.Query().Get("commit"); c != "" {
			reply(w, http.StatusOK, map[string]any{"commit": c}) // a commit never moves
			return
		}
		if line != "" {
			line = "heads/" + line
		}
		key := hosted(repo).String() + "@" + line
		if commit, ok := heads.get(key); ok {
			reply(w, http.StatusOK, map[string]any{"commit": commit})
			return
		}
		commit, _, err := forge.At(r.Context(), hosted(repo), line)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": hosted(repo).HostName() + " didn’t say where it is now"})
			return
		}
		heads.put(key, commit)
		reply(w, http.StatusOK, map[string]any{"commit": commit})
	})

	// GET /repos/{owner}/{name}/diff?from=…&to=… → what changed between two of its versions, as
	// archdoc serve answers it: the engine compares the two stored models.
	mux.HandleFunc("GET /repos/{owner}/{name}/diff", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := repository(w, r, st, log)
		if !ok {
			return
		}
		from, ferr := strconv.ParseInt(r.URL.Query().Get("from"), 10, 64)
		to, terr := strconv.ParseInt(r.URL.Query().Get("to"), 10, 64)
		if ferr != nil || terr != nil {
			reply(w, http.StatusBadRequest, map[string]string{"error": "name two versions: ?from=…&to=…"})
			return
		}
		before, err := st.VersionModel(r.Context(), repo.ID, from)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		after, err := st.VersionModel(r.Context(), repo.ID, to)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		c := archdoc.Compare(before, after)
		reply(w, http.StatusOK, map[string]any{"from": from, "to": to, "structural": c.Delta.Structural(), "empty": c.Delta.Empty(), "diff": c.Delta})
	})

	// GET /runs/{id}/data/{file...} → the exported data of the version the run is: what the shared
	// app reads through the hosted adapter, as a published site reads it beside its page (decisions,
	// 22 Oct). It is a stranger's repository, served on the app's origin, so each answer is
	// sandboxed: opened on its own, an SVG or a document runs nothing here.
	// GET /runs/{id}/interpretation → the AI's explanation of the run's architecture — its version's —
	// every claim with the facts it cites and its mark; or why there is none.
	mux.HandleFunc("GET /runs/{id}/interpretation", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		it, err := st.Interpretation(r.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		if err != nil {
			log.Error("interpretation", "run", id, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the run could not be read"})
			return
		}
		if it.Interpretation == nil {
			why := "not explained"
			if it.InterpretationError != nil {
				why = *it.InterpretationError
			}
			reply(w, http.StatusNotFound, map[string]string{"error": why})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, no-cache")
		w.Write(explained.Readable(it.Interpretation))
	})

	// GET /runs/{id}/ai → what the AI did with a public run's version, for Enhance with AI's button
	// (docs/local-version.md §15.5): explained, being explained, not asked for yet, not explained and why —
	// and whether a reader may ask for it now. archdoc reads a repository free; its AI is written when a
	// reader presses Enhance with AI (decisions, 28 Nov).
	mux.HandleFunc("GET /runs/{id}/ai", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		it, err := st.Interpretation(r.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		if err != nil {
			log.Error("ai", "run", id, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the run could not be read"})
			return
		}
		state := "running"
		switch {
		case it.Interpretation != nil:
			state = "enhanced"
		case it.AiQueuedAt != nil:
			state = "running"
		case it.AiSkipped != nil && *it.AiSkipped == store.NotAsked:
			state = "not_asked"
		case it.InterpretationError != nil && strings.Contains(*it.InterpretationError, "paused"):
			state = "paused"
		case it.InterpretationError != nil:
			state = "failed"
		}
		out := map[string]any{"state": state, "models": it.AiModels, "why": it.InterpretationError, "cost": explained.Dollars(it.AiCost)}
		if state == "not_asked" || state == "failed" {
			ans, err := rd.Allowance.Public(r.Context())
			out["can_explain"] = err == nil && ans.OK()
			if err == nil && !ans.OK() {
				out["back"] = ans.Back
			}
		}
		reply(w, http.StatusOK, out)
	})

	// POST /runs/{id}/explain → Enhance with AI on a public version, asked for by a reader: its
	// descriptions, what each part does and the whole system, written by the worker within archdoc's day
	// of AI. 202, then the version reads as being enhanced until it is done. Anyone may ask — so a few
	// times in ten minutes from one address, and never twice for one version.
	perAddressAI := &limit.PerAddress{N: 3, Window: 10 * time.Minute}
	mux.HandleFunc("POST /runs/{id}/explain", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		t, err := st.ExplainTarget(r.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such run"})
			return
		}
		if err != nil {
			log.Error("explain", "run", id, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the run could not be read"})
			return
		}
		switch {
		case t.Explained:
			reply(w, http.StatusConflict, map[string]string{"error": "this version is enhanced already"})
			return
		case t.AiQueuedAt != nil:
			reply(w, http.StatusAccepted, map[string]any{"queued": true})
			return
		case t.Status != queries.RunStatusDone:
			reply(w, http.StatusConflict, map[string]string{"error": "this version is still being read; ask once it is done"})
			return
		}
		if !perAddressAI.Allow(r) {
			w.Header().Set("Retry-After", "600")
			reply(w, http.StatusTooManyRequests, map[string]string{"error": "Enhance with AI was asked for from here a few times already; try again in a few minutes"})
			return
		}
		if ans, err := rd.Allowance.Public(r.Context()); err != nil || !ans.OK() {
			reply(w, http.StatusConflict, map[string]string{"error": "archdoc’s AI is paused for the rest of the day; try again tomorrow"})
			return
		}
		if err := st.QueueExplainRun(r.Context(), t.ID); err != nil {
			log.Error("explain", "run", id, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "Enhance with AI could not be asked for just now"})
			return
		}
		reply(w, http.StatusAccepted, map[string]any{"queued": true})
	})

	mux.HandleFunc("GET /runs/{id}/data/{file...}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		file := r.PathValue("file")
		if err != nil || file == "" || strings.Contains(file, "..") || strings.HasPrefix(file, "/") {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such file"})
			return
		}
		v, err := st.View(r.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && v.SiteKey == nil) {
			reply(w, http.StatusNotFound, map[string]string{"error": "this run has no documentation yet"})
			return
		}
		if err != nil {
			log.Error("data", "run", id, "error", err.Error())
			reply(w, http.StatusInternalServerError, map[string]string{"error": "the run could not be read"})
			return
		}
		f, err := bucket.Get(r.Context(), *v.SiteKey+"data/"+file)
		if errors.Is(err, sites.ErrNotFound) {
			reply(w, http.StatusNotFound, map[string]string{"error": "no such file"})
			return
		}
		if err != nil {
			log.Error("data", "run", id, "file", file, "error", err.Error())
			reply(w, http.StatusBadGateway, map[string]string{"error": "the documentation could not be read"})
			return
		}
		defer f.Body.Close()
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		// A version's site is refreshed when another engine reads the same architecture (decisions,
		// 22 Oct): kept, but asked about each time, and answered "unchanged" while it is.
		h.Set("Cache-Control", "public, no-cache")
		if f.ETag != "" {
			tag := `"` + strings.Trim(f.ETag, `"`) + `"`
			h.Set("ETag", tag)
			if r.Header.Get("If-None-Match") == tag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		h.Set("Content-Type", f.Type)
		h.Set("Content-Length", strconv.FormatInt(f.Size, 10))
		io.Copy(w, f.Body)
	})

	addr := config.Get("API_ADDR", ":8080")
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Info("listening", "addr", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body)
}

// runJSON is a run as the API shows it; "site" once it is a version.
func runJSON(v queries.ViewRunRow, sitesURL string) map[string]any {
	out := map[string]any{
		"id": v.ID, "owner": forge.Repo{Host: v.Host, Owner: v.Owner, Name: v.Name}.Site(), "name": v.Name, "host": v.Host, "repository": v.Repository, "ref": v.Ref,
		"status": v.Status, "phase": v.Phase, "failure": v.Failure, "error": v.Error, "commit": v.CommitSha,
		"queued_at": v.QueuedAt, "started_at": v.StartedAt, "finished_at": v.FinishedAt, "version": v.Version,
		"version_commit": v.VersionCommit, "version_finished_at": v.VersionFinishedAt,
	}
	if v.Progress != nil && v.Status == queries.RunStatusRunning {
		out["progress"] = json.RawMessage(v.Progress)
	}
	if v.SiteKey != nil {
		out["site"] = strings.TrimSuffix(sitesURL, "/") + "/" + *v.SiteKey + "index.html"
	}
	return out
}

// lineOf is the line a repository's address names: a commit, by its whole hash; a branch or tag
// by name — perhaps followed by a path into it, as the hosts' links have — matched against the lines
// read, the longest first; the default branch, by name or by naming nothing. ok is false for a
// line never read.
func lineOf(r *http.Request, repo store.Repository, lines []queries.RepositoryLinesRow) (string, bool) {
	q := r.URL.Query()
	if c := strings.ToLower(q.Get("commit")); c != "" {
		line := "commit/" + c
		for _, l := range lines {
			if l.Ref == line {
				return line, true
			}
		}
		return "", false
	}
	at := strings.Trim(q.Get("at"), "/")
	if at == "" {
		return "", true
	}
	best, found := "", false
	within := func(name string) bool { return at == name || strings.HasPrefix(at, name+"/") }
	if repo.DefaultBranch != "" && within(repo.DefaultBranch) {
		best, found = "", true
	}
	longest := len(repo.DefaultBranch)
	if !found {
		longest = 0
	}
	for _, l := range lines {
		_, name, ok := strings.Cut(l.Ref, "/")
		if !ok || strings.HasPrefix(l.Ref, "commit/") || !within(name) || len(name) <= longest {
			continue
		}
		best, found, longest = l.Ref, true, len(name)
	}
	return best, found
}

// hosted is a stored repository as its host knows it.
func hosted(repo store.Repository) forge.Repo {
	return forge.Repo{Host: repo.Host, Owner: repo.Owner, Name: repo.Name}
}

// repository is the public repository a request's path names, or the answer already sent: not a
// repository's address, or one never asked for.
func repository(w http.ResponseWriter, r *http.Request, st *store.Store, log *slog.Logger) (store.Repository, bool) {
	at, err := forge.FromSite(r.PathValue("owner"), r.PathValue("name"))
	if err != nil {
		reply(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return store.Repository{}, false
	}
	repo, err := st.PublicRepository(r.Context(), at.Host, at.Owner, at.Name)
	if errors.Is(err, store.ErrNoRepository) {
		reply(w, http.StatusNotFound, map[string]string{"error": "archdoc has not read " + at.Path() + " on " + at.HostName() + " yet"})
		return store.Repository{}, false
	}
	if err != nil {
		log.Error("repository", "error", err.Error())
		reply(w, http.StatusInternalServerError, map[string]string{"error": "the repository could not be read"})
		return store.Repository{}, false
	}
	return repo, true
}

// accountsFromEnv is sign-in as the environment configures it. The API refuses to start
// half-configured (platform-plan §8.9): GitHub's client id without its secret, or no way to send mail.
func accountsFromEnv(db *pgxpool.Pool, log *slog.Logger, purge func(context.Context, []int64)) (*accounts.Service, error) {
	appURL, err := config.Must("APP_URL")
	if err != nil {
		return nil, err
	}
	smtpAddr, err := config.Must("MAIL_SMTP")
	if err != nil {
		return nil, err
	}
	cfg := accounts.Config{
		AppURL: appURL,
		Mail: mail.SMTP{Addr: smtpAddr, From: config.Get("MAIL_FROM", "archdoc <signin@archdoc.dev>"),
			User: config.Get("MAIL_USER", ""), Password: config.Get("MAIL_PASSWORD", "")},
		Log:   log,
		Purge: purge,
	}
	for _, p := range []struct {
		name string
		make func(id, secret string) *accounts.Provider
		set  **accounts.Provider
	}{{"GITHUB", accounts.GitHub, &cfg.GitHub}, {"GITLAB", accounts.GitLab, &cfg.GitLab}, {"BITBUCKET", accounts.Bitbucket, &cfg.Bitbucket}} {
		id, secret := config.Get(p.name+"_CLIENT_ID", ""), config.Get(p.name+"_CLIENT_SECRET", "")
		switch {
		case id != "" && secret != "":
			*p.set = p.make(id, secret)
		case id != "" || secret != "":
			return nil, fmt.Errorf("%s_CLIENT_ID and %s_CLIENT_SECRET: set both, or neither — .env.example says what they are", p.name, p.name)
		default:
			log.Info("a way in is off: no OAuth app configured", "way", strings.ToLower(p.name))
		}
	}
	return accounts.New(db, cfg)
}

// privateFromEnv is publishing and the private reads, as the environment configures them.
func privateFromEnv(db *pgxpool.Pool, acc *accounts.Service, bucket *sites.Store, log *slog.Logger) (*publish.Publisher, *private.Reader, error) {
	master, err := vault.MasterFromEnv(config.Must)
	if err != nil {
		return nil, nil, err
	}
	limits, err := allowance.FromEnv(config.Get)
	if err != nil {
		return nil, nil, err
	}
	appURL, _ := config.Must("APP_URL")
	// Where CI sends, and what its token is made for: the app's own address unless set apart — a tunnel
	// in development (platform-plan §8.9).
	url := config.Get("PUBLISH_URL", appURL)
	audience := config.Get("PUBLISH_AUDIENCE", url)
	q := queries.New(db)
	v := &vault.Vault{Master: master, Q: q}
	var extra []publish.Issuer
	// A local issuer — cmd/fakeci — for trying the whole path without a CI: only where the app is on
	// this machine, never anywhere it could be reached.
	if raw := config.Get("PUBLISH_TEST_ISSUERS", ""); raw != "" {
		if !strings.HasPrefix(appURL, "http://localhost:") && !strings.HasPrefix(appURL, "http://127.0.0.1:") {
			return nil, nil, errors.New("PUBLISH_TEST_ISSUERS is for an app on this machine only")
		}
		for _, kv := range strings.Split(raw, ",") {
			provider, u, ok := strings.Cut(strings.TrimSpace(kv), "=")
			if !ok {
				return nil, nil, fmt.Errorf("PUBLISH_TEST_ISSUERS: want provider=url, got %q", kv)
			}
			extra = append(extra, publish.Issuer{URL: u, Provider: provider})
		}
		log.Warn("taking tokens from local test issuers", "issuers", raw)
	}
	pub, err := publish.New(db, publish.Config{Audience: audience, Extra: extra, Vault: v, Mail: acc.Mail(), AppURL: appURL, Log: log.With("from", "publish")})
	if err != nil {
		return nil, nil, err
	}
	rd := &private.Reader{Accounts: acc, Q: q, Vault: v, Bucket: bucket, Allowance: &allowance.Allowance{Q: q, Limits: limits},
		URL: url, Audience: audience, ActionRef: config.Get("ACTION_REF", ""), EngineRepo: config.Get("ENGINE_REPO", private.DefaultEngineRepo),
		Log: log.With("from", "private"), Explain: pub.Explain}
	return pub, rd, nil
}

// positive is a whole number from the environment, def when unset; anything else stops the API, as
// the worker's limits do.
func positive(name string, def int) (int, error) {
	raw := config.Get(name, strconv.Itoa(def))
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s: want a whole number above 0, got %q", name, raw)
	}
	return n, nil
}

// maintenanceFromEnv is the API's own jobs: the daily retention sweep.
func maintenanceFromEnv(db *pgxpool.Pool, bucket *sites.Store, acc *accounts.Service, log *slog.Logger) (*river.Client[pgx.Tx], error) {
	appURL, _ := config.Must("APP_URL")
	workers := river.NewWorkers()
	river.AddWorker(workers, &retention.Worker{Sweeper: &retention.Sweeper{Q: queries.New(db), Bucket: bucket, Mail: acc.Mail(), AppURL: appURL,
		Log: log.With("from", "retention")}})
	return river.NewClient(riverpgxv5.New(db), &river.Config{
		Queues:       map[string]river.QueueConfig{jobs.MaintenanceQueue: {MaxWorkers: 1}},
		Workers:      workers,
		PeriodicJobs: jobs.Periodic(),
		// It schedules jobs the other client works: their kinds aren't registered here.
		SkipUnknownJobCheck: true,
		Logger:              log.With("from", "river"),
	})
}

// headCache keeps where each public line was found, for ten minutes.
type headCache struct {
	mu sync.Mutex
	at map[string]headSeen
}

type headSeen struct {
	commit string
	when   time.Time
}

func (h *headCache) get(key string) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.at[key]
	if !ok || time.Since(s.when) > 10*time.Minute {
		return "", false
	}
	return s.commit, true
}

func (h *headCache) put(key, commit string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.at[key] = headSeen{commit: commit, when: time.Now()}
}
