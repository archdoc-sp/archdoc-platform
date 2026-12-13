// Package recheck asks each repository's host — GitHub, GitLab or Bitbucket —, once a day for
// each, whether the public repositories archdoc keeps are still public (decisions, 23 Oct). A
// repository its owner made private, or deleted, should not stay readable here: it is hidden the
// first time its host does not show it, and deleted — its runs, and their files in storage, which
// are served to anyone with the address — when a check a day later still finds it gone. Only the
// host's definite answer counts as gone (forge.Public): a rate limit or an outage concludes
// nothing, and the repository is asked about again in a later round.
package recheck

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/cruzambrociogl/archdoc-platform/internal/forge"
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
	// Public asks the repository's host: forge.Public, or a test's stand-in.
	Public func(ctx context.Context, r forge.Repo) (bool, error)
	// Batch keeps a round under the hosts' unauthenticated limits — GitHub's API, about sixty
	// requests an hour from one address, which pasting links spends too.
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
	// A host whose rate limit is reached is asked nothing more this round; the others still are.
	limited := map[string]bool{}
	for _, r := range due {
		repo := forge.Repo{Host: r.Host, Owner: r.Owner, Name: r.Name}
		log := w.Log.With("repository", repo.String())
		if limited[r.Host] {
			continue
		}
		public, err := w.Public(ctx, repo)
		switch {
		case errors.Is(err, forge.ErrRateLimited):
			log.Info(repo.HostName() + "'s rate limit is reached; its others wait for the next round")
			limited[r.Host] = true
			continue
		case err != nil:
			log.Warn(repo.HostName()+" did not say whether it is public; asked again next round", "error", err.Error())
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
			log.Info(repo.HostName() + " no longer shows it: hidden, and deleted if a check a day from now agrees")
			continue
		}
		if err := w.forget(ctx, r.ID); err != nil {
			return err
		}
		log.Info(repo.HostName()+" has not shown it for a day: deleted, with its runs and their files", "gone_since", since)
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
