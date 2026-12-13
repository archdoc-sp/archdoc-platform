// Package retention keeps what archdoc holds for as long as platform-plan §8.7 says, and no longer:
//
//	sessions               until they expire, or 14 days unused
//	sign-in links, invites until used, revoked or expired
//	the audit log          12 months
//	spent token ids        until the token would have expired
//	a deleted project      read-only for 30 days, then gone with every version, its files included
//
// and anything in the private bucket whose project is gone — a deleted organisation's — is removed. A
// project with no new version for 40 days is told so, once, to its Admins and Owners. The sweep runs
// daily in the worker; every rule takes its time from the caller, so each is tested against a clock.
package retention

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/riverqueue/river"

	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// How long things are kept.
const (
	SessionIdle  = 14 * 24 * time.Hour
	AuditKept    = 365 * 24 * time.Hour
	DeletedKept  = 30 * 24 * time.Hour
	StaleAfter   = 40 * 24 * time.Hour
	privateFiles = "private/"
)

// Bucket is the private bucket, as the sweep needs it.
type Bucket interface {
	// Prefixes are the "folders" directly under prefix: private/12/, private/13/…
	Prefixes(ctx context.Context, prefix string) ([]string, error)
	Remove(ctx context.Context, prefix string) error
}

// Sweeper sweeps.
type Sweeper struct {
	Q      *queries.Queries
	Bucket Bucket
	Mail   mail.Sender
	AppURL string
	Now    func() time.Time
	Log    *slog.Logger
}

// Swept is what one sweep removed, and whom it told.
type Swept struct {
	Sessions, Links, Invites, Audit, Tokens int64
	Projects, Orphans, Stale                int
}

func (s *Sweeper) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Sweep applies every rule once.
func (s *Sweeper) Sweep(ctx context.Context) (Swept, error) {
	now := s.now()
	var out Swept
	var err error
	if out.Sessions, err = s.Q.PruneSessions(ctx, queries.PruneSessionsParams{Now: now, IdleSince: now.Add(-SessionIdle)}); err != nil {
		return out, err
	}
	if out.Links, err = s.Q.PruneEmailLinks(ctx, now); err != nil {
		return out, err
	}
	if out.Invites, err = s.Q.PruneInvites(ctx, now); err != nil {
		return out, err
	}
	if out.Audit, err = s.Q.PruneAudit(ctx, now.Add(-AuditKept)); err != nil {
		return out, err
	}
	if out.Tokens, err = s.Q.PruneSeenTokens(ctx, now); err != nil {
		return out, err
	}
	// Deleted projects whose read-only month is over: their files, then their rows and every version.
	ids, err := s.Q.ProjectsToPurge(ctx, now.Add(-DeletedKept))
	if err != nil {
		return out, err
	}
	for _, id := range ids {
		if err := s.Bucket.Remove(ctx, ProjectPrefix(id)); err != nil {
			return out, fmt.Errorf("removing project %d's files: %w", id, err)
		}
		if err := s.Q.PurgeProject(ctx, id); err != nil {
			return out, err
		}
		out.Projects++
	}
	if out.Orphans, err = s.orphans(ctx); err != nil {
		return out, err
	}
	if out.Stale, err = s.stale(ctx, now); err != nil {
		return out, err
	}
	return out, nil
}

// ProjectPrefix is where every file of a project's versions is kept.
func ProjectPrefix(project int64) string { return privateFiles + strconv.FormatInt(project, 10) + "/" }

// orphans removes the files of projects that no longer exist: an organisation deleted at once takes
// its projects' rows with it, and its key — so its files could not be opened — and here they go too.
func (s *Sweeper) orphans(ctx context.Context) (int, error) {
	prefixes, err := s.Bucket.Prefixes(ctx, privateFiles)
	if err != nil {
		return 0, err
	}
	byID := map[int64]string{}
	var ids []int64
	for _, p := range prefixes {
		id, err := strconv.ParseInt(strings.Trim(strings.TrimPrefix(p, privateFiles), "/"), 10, 64)
		if err != nil {
			continue
		}
		byID[id] = p
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return 0, nil
	}
	live, err := s.Q.LiveProjects(ctx, ids)
	if err != nil {
		return 0, err
	}
	for _, id := range live {
		delete(byID, id)
	}
	n := 0
	for _, p := range byID {
		if err := s.Bucket.Remove(ctx, p); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// stale tells each project's Admins and Owners, once, that it has had no new version for 40 days.
func (s *Sweeper) stale(ctx context.Context, now time.Time) (int, error) {
	rows, err := s.Q.StaleProjects(ctx, now.Add(-StaleAfter))
	if err != nil {
		return 0, err
	}
	for _, p := range rows {
		who, err := s.Q.TellAboutProject(ctx, queries.TellAboutProjectParams{OrganisationID: p.OrganisationID, ProjectID: p.ID, Kind: "stale"})
		if err != nil {
			return 0, err
		}
		branch := strings.TrimPrefix(p.Ref, "heads/")
		if p.Ref == "" {
			branch = p.DefaultBranch
		}
		since := p.FinishedAt.UTC().Format("2 Jan")
		for _, m := range who {
			msg := mail.Message{To: m.Email, Subject: p.Name + " hasn’t had an update in 40 days",
				Text: p.Name + ", in " + p.OrganisationName + ", has had no new version since " + since + ": its documentation is " + branch + " as of then. " +
					"Its CI may have stopped running.\n\nCheck its setup: " + s.AppURL + "/o/" + p.OrganisationSlug + "/" + p.Slug + "/setup\n\n" +
					"You get this once, as an Admin or Owner of " + p.OrganisationName + ". Stop these emails: " + s.AppURL + "/account/emails\n"}
			if s.Mail != nil {
				if err := s.Mail.Send(ctx, msg); err != nil {
					s.Log.Error("could not tell of a stale project", "project", p.ID, "error", err.Error())
				}
			}
		}
		if err := s.Q.MarkStaleNotified(ctx, queries.MarkStaleNotifiedParams{ID: p.ID, Run: &p.RunID}); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}

// Worker runs the sweep as a periodic job.
type Worker struct {
	river.WorkerDefaults[jobs.Retention]
	*Sweeper
}

func (w *Worker) Work(ctx context.Context, _ *river.Job[jobs.Retention]) error {
	out, err := w.Sweep(ctx)
	w.Log.Info("swept", "sessions", out.Sessions, "links", out.Links, "invites", out.Invites, "audit", out.Audit, "tokens", out.Tokens,
		"projects", out.Projects, "orphans", out.Orphans, "stale", out.Stale)
	return err
}
