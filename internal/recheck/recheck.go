// Package recheck asks GitHub, once a day for each, whether the public repositories archdoc keeps
// are still public (decisions, 23 Oct). A repository its owner made private, or deleted, should
// not stay readable here: it is hidden the first time GitHub does not show it, and deleted — its
// runs, and their files in storage, which are served to anyone with the address — when a check a
// day later still finds it gone. Only GitHub's 404 counts as gone: a rate limit or an outage
// concludes nothing, and the repository is asked about again in a later round.
package recheck

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/cruzambrociogl/archdoc-platform/internal/github"
	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
)

// Every is how often each repository is asked about, and how long one found gone stays hidden
// before it is deleted.
const Every = 24 * time.Hour

// Files is where a run's files are removed from: the sites bucket, or a test's stand-in.
type Files interface {
	Remove(ctx context.Context, prefix string) error
}

// Worker runs a round: the repositories due, longest unasked first, at most Batch of them.
type Worker struct {
	river.WorkerDefaults[jobs.Recheck]
	Store *store.Store
	Files Files
	// Public asks GitHub: github.Public, or a test's stand-in.
	Public func(ctx context.Context, r github.Repo) (bool, error)
	// Batch keeps a round under GitHub's unauthenticated limit, about sixty requests an hour from
	// one address — which pasting links spends too.
	Batch int
	Now   func() time.Time
	Log   *slog.Logger
}

func (w *Worker) Work(ctx context.Context, _ *river.Job[jobs.Recheck]) error {
	now := time.Now()
	if w.Now != nil {
		now = w.Now()
	}
	due, err := w.Store.DueForCheck(ctx, now.Add(-Every), w.Batch)
	if err != nil {
		return err
	}
	for _, r := range due {
		repo := github.Repo{Owner: r.Owner, Name: r.Name}
		log := w.Log.With("repository", r.Owner+"/"+r.Name)
		public, err := w.Public(ctx, repo)
		switch {
		case errors.Is(err, github.ErrRateLimited):
			log.Info("GitHub's rate limit is reached; the rest wait for the next round")
			return nil
		case err != nil:
			log.Warn("GitHub did not say whether it is public; asked again next round", "error", err.Error())
			continue
		case public:
			if err := w.Store.Seen(ctx, r.ID, now); err != nil {
				return err
			}
			continue
		}
		since, err := w.Store.Unseen(ctx, r.ID, now)
		if err != nil {
			return err
		}
		if now.Sub(since) < Every {
			log.Info("GitHub no longer shows it: hidden, and deleted if a check a day from now agrees")
			continue
		}
		if err := w.forget(ctx, r.ID); err != nil {
			return err
		}
		log.Info("GitHub has not shown it for a day: deleted, with its runs and their files", "gone_since", since)
	}
	return nil
}

// forget deletes a hidden repository: its runs' files first, then the rows — so a failure partway
// leaves rows that point at what remains, and the next round removes it.
func (w *Worker) forget(ctx context.Context, id int64) error {
	runs, err := w.Store.RunsOf(ctx, id)
	if err != nil {
		return err
	}
	for _, run := range runs {
		if err := w.Files.Remove(ctx, sites.RunPrefix(run)); err != nil {
			return err
		}
	}
	_, err = w.Store.DeleteHidden(ctx, id)
	return err
}
