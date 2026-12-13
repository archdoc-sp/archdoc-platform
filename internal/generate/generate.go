// Package generate is the job that documents a repository (platform-plan step 6): resolve the
// default branch's commit, reuse what is stored at it if anything is, else clone it, run the
// engine, upload the site, store the model — and leave nothing behind, on success or failure.
//
// The engine runs in a child process. It does not stop when asked to, so a time limit enforced by
// cancellation alone would let a runaway run go on; a child can be killed outright.
package generate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/riverqueue/river"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/forge"
	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
)

// Where the engine leaves its results in a repository: its own directory, named in the engine's
// closed write set.
const (
	modelFile    = ".archdoc/model.json"
	coverageFile = ".archdoc/coverage.json"
	siteDir      = ".archdoc/site"
)

// Limits bound a run. GitHub and Bitbucket report the size of the whole history, well above what a
// shallow clone fetches — Supabase: 2442 MB reported, 1466 MB cloned (21 Oct) — so each is limited
// apart; GitLab reports none to an anonymous visitor, and only the clone's limit holds there.
type Limits struct {
	Reported int64         // bytes, as the host reports the repository, checked before cloning
	Clone    int64         // bytes on disk, enforced while cloning
	Time     time.Duration // the whole run, from resolving the commit to storing the result
}

// Worker runs generate jobs.
type Worker struct {
	river.WorkerDefaults[jobs.Generate]
	Store  *store.Store
	Sites  *sites.Store
	Clones string // the scratch directory clones are made in
	Limits Limits
	Log    *slog.Logger
	// Explain explains each run's architecture once it is read (explain.go); nil explains none.
	Explain *Explainer
	// Allowance stops explaining when the platform's day is used up, and counts what each cost; nil
	// counts nothing.
	Allowance *allowance.Allowance
}

// Work runs one job. A run that fails is recorded as failed and the job cancelled, not retried:
// asking again is a new run, with a clear answer in between.
func (w *Worker) Work(ctx context.Context, job *river.Job[jobs.Generate]) error {
	id := job.Args.RunID
	log := w.Log.With("run", id)
	j, err := w.Store.ForJob(ctx, id)
	if err != nil {
		return err
	}
	switch {
	case j.Status == queries.RunStatusRunning && job.Attempt > 1:
		// A worker stopped partway — killed, or out of memory — and River gave the job back.
		err := errors.New("the worker stopped partway through; ask again")
		w.cleanUp(id, log)
		w.Store.Fail(ctx, id, store.Stopped, err)
		return river.JobCancel(err)
	case j.Status != queries.RunStatusQueued:
		return river.JobCancel(fmt.Errorf("run %d is %s, not queued", id, j.Status))
	}
	if err := w.Store.Start(ctx, id); err != nil {
		return err
	}

	started := time.Now()
	limited, cancel := context.WithTimeout(ctx, w.Limits.Time)
	defer cancel()
	out, err := w.run(limited, j, log)
	if err != nil {
		kind := store.Failed
		var tooBig forge.ErrTooLarge
		switch {
		case ctx.Err() != nil:
			kind, err = store.Stopped, errors.New("the worker was stopped partway through; ask again")
		case errors.Is(limited.Err(), context.DeadlineExceeded):
			kind, err = store.TimedOut, fmt.Errorf("the run took longer than its %s limit", w.Limits.Time)
		case errors.Is(err, forge.ErrNotFound):
			kind = store.NotFound
		case errors.As(err, &tooBig):
			kind = store.TooBig
		case errors.Is(err, ErrNothing):
			kind = store.Nothing
		}
		w.cleanUp(id, log)
		if ferr := w.Store.Fail(context.WithoutCancel(ctx), id, kind, err); ferr != nil {
			log.Error("could not record the failure", "error", ferr.Error())
		}
		log.Info("run failed", "error", err.Error(), "took", since(started))
		return river.JobCancel(err)
	}
	log.Info("run done", "changed", out.Changed, "version", out.Version, "took", since(started))
	return nil
}

// ErrNothing is a repository with nothing archdoc reads — the engine's "nothing to document", said
// without the clone's path, which is the worker's business and not the visitor's.
var ErrNothing = errors.New("nothing to document: no Compose file, no application manifest, and no Python, JavaScript or HTML files")

// Timeout leaves the time limit to Work, which reports it clearly; River's own would only cancel.
func (w *Worker) Timeout(*river.Job[jobs.Generate]) time.Duration { return w.Limits.Time + time.Minute }

func (w *Worker) run(ctx context.Context, j store.Job, log *slog.Logger) (store.Outcome, error) {
	repo := forge.Repo{Host: j.Host, Owner: j.Owner, Name: j.Name}
	w.phase(ctx, j.Run, store.Resolving, log)
	if size, ok, err := forge.Size(ctx, repo); err != nil {
		return store.Outcome{}, err
	} else if ok && size > w.Limits.Reported {
		return store.Outcome{}, forge.ErrTooLarge{Limit: w.Limits.Reported, When: repo.HostName() + " reports " + forge.Megabytes(size)}
	}
	// The line's commit now: the default branch's, a branch's or a tag's — which may have moved since
	// the request — or the one a commit's line names.
	commit := j.Commit
	if commit == "" {
		var branch string
		var err error
		if commit, branch, err = forge.At(ctx, repo, j.Line); err != nil {
			return store.Outcome{}, err
		}
		if branch != "" {
			if err := w.Store.SetDefaultBranch(ctx, j.Repository, branch); err != nil {
				log.Error("could not record the default branch", "error", err.Error())
			}
		}
		if err := w.Store.SetCommit(ctx, j.Run, commit); err != nil {
			log.Error("could not record the commit", "error", err.Error())
		}
	}

	engine, reusable := Engine()
	if reusable {
		if out, ok, err := w.Store.Reuse(ctx, j, commit, engine); err != nil || ok {
			if ok {
				log.Info("served from what is stored", "commit", commit, "version", out.Version)
			}
			return out, err
		}
	}

	scratch, err := os.MkdirTemp(w.Clones, fmt.Sprintf("run-%d-", j.Run))
	if err != nil {
		return store.Outcome{}, err
	}
	defer os.RemoveAll(scratch)
	// The engine names the system after its directory, so the clone takes the repository's name —
	// safe as a path: forge.Parse admits in a name only letters, digits, '.', '-' and '_', and never "."
	// or "..", on every host.
	dir := filepath.Join(scratch, j.Name)
	w.phase(ctx, j.Run, store.Cloning, log)
	phase := time.Now()
	if err := forge.Clone(ctx, repo, commit, dir, w.Limits.Clone); err != nil {
		return store.Outcome{}, err
	}
	log.Info("cloned", "commit", commit, "took", since(phase))
	w.phase(ctx, j.Run, store.Generating, log)
	phase = time.Now()
	// What the engine says as it reads, recorded for the Generating screen; a failure to record it
	// is logged, not fatal: the run itself is unaffected.
	said := func(line []byte) {
		if !json.Valid(line) {
			return
		}
		if err := w.Store.SetProgress(ctx, j.Run, line); err != nil {
			log.Error("could not record the progress", "error", err.Error())
		}
	}
	if err := runEngine(ctx, dir, said); err != nil {
		return store.Outcome{}, err
	}
	log.Info("generated", "took", since(phase))
	// Free only: what was answered before is applied, nothing is asked (Enhance with AI asks).
	w.enhance(ctx, j, dir, false, log)
	w.explain(ctx, j, dir, false, func(e store.Explanation) {
		if err := w.Store.Explained(context.WithoutCancel(ctx), j.Run, e); err != nil {
			log.Error("could not record the explanation", "error", err.Error())
		}
	}, log)
	w.phase(ctx, j.Run, store.Storing, log)

	model, err := os.ReadFile(filepath.Join(dir, modelFile))
	if err != nil {
		return store.Outcome{}, fmt.Errorf("the engine wrote no model: %w", err)
	}
	coverage, err := os.ReadFile(filepath.Join(dir, coverageFile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return store.Outcome{}, err
	}
	prefix := sites.RunPrefix(j.Run)
	if _, _, err := w.Sites.Upload(ctx, filepath.Join(dir, siteDir), prefix+"site"); err != nil {
		return store.Outcome{}, fmt.Errorf("uploading the site: %w", err)
	}
	// The exact file, which the JSONB is not.
	if _, err := w.Sites.Put(ctx, filepath.Join(dir, modelFile), prefix+"model.json"); err != nil {
		return store.Outcome{}, fmt.Errorf("uploading the model: %w", err)
	}

	out, err := w.Store.Complete(ctx, j.Run, store.Result{
		Commit: commit, Engine: engine, Model: model, Coverage: coverage, SiteKey: prefix + "site/",
	})
	if err == nil && !out.Changed {
		if out.Refreshed {
			// Another engine read the same architecture: its site is now the version's, and the one
			// it replaced goes (decisions, 22 Oct).
			if out.Replaced != "" {
				err = w.Sites.Remove(ctx, out.Replaced)
			}
			log.Info("refreshed the site", "version", out.Version, "engine", engine)
		} else {
			// The version's own site stands; this run's copy of it is not kept.
			err = w.Sites.Remove(ctx, prefix)
		}
	}
	return out, err
}

// phase records where the run is, for the Generating screen. A failure to record it is logged, not
// fatal: the run itself is unaffected.
func (w *Worker) phase(ctx context.Context, id int64, p store.Phase, log *slog.Logger) {
	if err := w.Store.SetPhase(ctx, id, p); err != nil {
		log.Error("could not record the phase", "phase", string(p), "error", err.Error())
	}
}

// cleanUp removes whatever a run had uploaded. The clone goes with its scratch directory.
func (w *Worker) cleanUp(id int64, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := w.Sites.Remove(ctx, sites.RunPrefix(id)); err != nil {
		log.Error("could not remove the run's uploads", "error", err.Error())
	}
}

func since(t time.Time) string { return time.Since(t).Round(time.Millisecond).String() }

// engineVersion is set by the production image (-ldflags -X), which builds against the engine's
// source at the commit go.mod pins — a replace, which Engine would otherwise take for a checkout.
var engineVersion string

// Engine is the engine this worker was built with, as the version of its module. A build against
// a local checkout has no version — "(devel)" — so it is never reusable: the checkout may have
// changed since anything was stored.
func Engine() (version string, reusable bool) {
	if engineVersion != "" {
		return engineVersion, true
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown", false
	}
	for _, m := range info.Deps {
		if m.Path != "github.com/cruzambrociogl/archdoc" {
			continue
		}
		if m.Replace != nil || m.Version == "" || m.Version == "(devel)" {
			return "devel", false
		}
		return m.Version, true
	}
	return "devel", false
}

// runEngine runs this program's generate command on dir as a child in its own process group, and
// kills the group when ctx ends. Each line the child writes — what it is doing — goes to said.
func runEngine(ctx context.Context, dir string, said func([]byte)) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, self, "generate", dir)
	// The child parses a stranger's code: it gets the worker's environment without its credentials.
	cmd.Env = childEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var tail tailBuffer
	cmd.Stdout, cmd.Stderr = &lines{each: said}, &tail
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if msg := bytes.TrimSpace(tail.b); len(msg) > 0 {
			if bytes.Contains(msg, []byte("nothing to document")) {
				return ErrNothing
			}
			return fmt.Errorf("the engine failed: %s", msg)
		}
		return fmt.Errorf("the engine failed: %w", err)
	}
	return nil
}

// Child is the generate command: document dir and build its site, in .archdoc. What it is doing
// goes to stdout, a JSON line each step; errors to stderr. The parent reads both.
func Child(dir string) error {
	ctx := context.Background()
	say := json.NewEncoder(os.Stdout)
	if _, err := archdoc.Generate(ctx, dir, archdoc.GenerateOptions{Progress: func(p archdoc.Progress) { say.Encode(p) }}); err != nil {
		return err
	}
	site, err := archdoc.BuildSite(ctx, dir, 0)
	if err != nil {
		return err
	}
	_, _, err = site.Write(dir)
	return err
}

// tailBuffer keeps the last 2 KB written to it: the end of a child's error output.
type tailBuffer struct{ b []byte }

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if over := len(t.b) - 2048; over > 0 {
		t.b = t.b[over:]
	}
	return len(p), nil
}

// lines hands each complete line written to it to each, without its newline.
type lines struct {
	each    func([]byte)
	pending []byte
}

func (l *lines) Write(p []byte) (int, error) {
	l.pending = append(l.pending, p...)
	for {
		i := bytes.IndexByte(l.pending, '\n')
		if i < 0 {
			break
		}
		l.each(append([]byte(nil), l.pending[:i]...))
		l.pending = l.pending[i+1:]
	}
	return len(p), nil
}
