package generate

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
)

// Enhance with AI on a public repository: archdoc reads a repository free, and asks a model only when a
// reader presses the button. The version is enhanced where it stands — its model and coverage, stored
// when it was read, in a scratch directory; no clone — then its site built again from the enhanced
// model, by a child without the worker's credentials, and its whole system explained, as a run's
// would have been. The version reads as being enhanced until this records how it ended.

// ExplainRunWorker runs Enhance with AI on a public version.
type ExplainRunWorker struct {
	river.WorkerDefaults[jobs.ExplainRun]
	*Worker
}

// Timeout: from the stored model, no code is read; ten minutes is plenty.
func (w *ExplainRunWorker) Timeout(*river.Job[jobs.ExplainRun]) time.Duration {
	return 10 * time.Minute
}

// Work enhances one public version. Whatever happens, the version ends no longer queued: explained, or
// with why not.
func (w *ExplainRunWorker) Work(ctx context.Context, job *river.Job[jobs.ExplainRun]) error {
	id := job.Args.RunID
	log := w.Log.With("run", id, "from", "explain")
	t, err := w.Store.ExplainTarget(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(err) // gone from GitHub since, or never public
	}
	if err != nil {
		return err
	}
	recorded := false
	finish := func(e store.Explanation) {
		recorded = true
		if err := w.Store.ExplainedLater(context.WithoutCancel(ctx), t.ID, e); err != nil {
			log.Error("could not record the explanation", "error", err.Error())
		}
	}
	if t.Explained {
		return nil
	}
	if w.Explain == nil {
		finish(store.Explanation{Error: "not explained: no AI is set up on this archdoc"})
		return nil
	}
	dir, err := os.MkdirTemp(w.Clones, "explain-")
	if err != nil {
		finish(store.Explanation{Error: "not explained: the version could not be opened"})
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.MkdirAll(filepath.Join(dir, ".archdoc"), 0o755); err == nil {
		err = os.WriteFile(filepath.Join(dir, modelFile), t.Model, 0o644)
		if err == nil && len(t.Coverage) > 0 {
			err = os.WriteFile(filepath.Join(dir, coverageFile), t.Coverage, 0o644)
		}
	}
	if err != nil {
		finish(store.Explanation{Error: "not explained: the version could not be opened"})
		return err
	}

	j := store.Job{Run: t.ID, Repository: t.RepositoryID}
	w.enhance(ctx, j, dir, true, log)
	// What enhance wrote: the model, and a site built from it, in place of the version's — the model
	// kept only where its site went up with it, so the two never disagree.
	if after, err := os.ReadFile(filepath.Join(dir, modelFile)); err == nil && !bytes.Equal(after, t.Model) {
		kept := true
		if _, err := os.Stat(filepath.Join(dir, siteDir)); err == nil && t.SiteKey != nil && *t.SiteKey != "" && w.Sites != nil {
			key := strings.TrimSuffix(*t.SiteKey, "/")
			if _, _, err := w.Sites.Upload(ctx, filepath.Join(dir, siteDir), key); err != nil {
				log.Error("could not upload the enhanced site", "error", err.Error())
				kept = false
			} else if _, err := w.Sites.Put(ctx, filepath.Join(dir, modelFile), strings.TrimSuffix(key, "site")+"model.json"); err != nil {
				log.Error("could not upload the enhanced model", "error", err.Error())
			}
		}
		if kept {
			if err := w.Store.SetModel(ctx, t.ID, after); err != nil {
				log.Error("could not keep the enhanced model", "error", err.Error())
			}
		}
	}
	w.explain(ctx, j, dir, true, finish, log)
	if !recorded {
		finish(store.Explanation{Error: "not explained: the version's model could not be read"})
	}
	return nil
}
