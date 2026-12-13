// Package jobs names the River jobs the API enqueues and the worker runs. Arguments carry ids, never
// state: the run's row is the truth, read when the job starts.
package jobs

import (
	"time"

	"github.com/riverqueue/river"
)

// Generate documents a run's repository: clone, generate, store (platform-plan step 6).
type Generate struct {
	RunID int64 `json:"run_id"`
}

// Kind is the job's name in River's tables; renaming it orphans queued jobs.
func (Generate) Kind() string { return "generate" }

// Recheck asks GitHub whether the public repositories archdoc keeps are still public, a batch an
// hour, each once a day (decisions, 23 Oct). Periodic, and on a queue of its own, so a long read
// does not hold it up.
type Recheck struct{}

func (Recheck) Kind() string { return "recheck" }

// RecheckQueue is the queue rechecks run on.
const RecheckQueue = "recheck"

// Build builds a private project's published version from its record (platform-plan §8.2): the site,
// sealed; the version, or none when nothing changed; and its explanation, as the AI allowance allows.
type Build struct {
	RunID int64 `json:"run_id"`
}

func (Build) Kind() string { return "build" }

// Explain writes one private version's AI again — descriptions, parts and the whole system — when an
// Admin or Owner asks (Explain now, docs/local-version.md §15.5). Afresh is Enhance again: on a version
// explained already, every part and the whole system asked anew, nothing remembered reused.
type Explain struct {
	RunID  int64 `json:"run_id"`
	Afresh bool  `json:"afresh,omitempty"`
}

func (Explain) Kind() string { return "explain" }

// ExplainRun writes a public version's AI — descriptions, parts and the whole system — when a reader
// presses Enhance with AI: archdoc reads a repository free, and asks a model only then.
type ExplainRun struct {
	RunID int64 `json:"run_id"`
}

func (ExplainRun) Kind() string { return "explain_run" }

// CatchUp explains the versions the AI allowance stopped, once the AI is back: each line's newest,
// the default branch first (decisions, 18 Nov). Periodic.
type CatchUp struct{}

func (CatchUp) Kind() string { return "catch_up" }

// Retention applies platform-plan §8.7's rules: what is kept, how long, then gone (internal/retention).
// Periodic, daily.
type Retention struct{}

func (Retention) Kind() string { return "retention" }

// MaintenanceQueue is the API's queue: the retention sweep, which sends email and so runs where email
// can be sent. The worker never takes from it.
const MaintenanceQueue = "maintenance"

// Periodic is every periodic job, for every River client that runs jobs — the worker's and the API's.
// River schedules periodic jobs from one leader, whichever client that is, and only those configured on
// it: so each client declares them all, and works only the queues it has.
func Periodic() []*river.PeriodicJob {
	every := func(d time.Duration, args river.JobArgs, queue string) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d), func() (river.JobArgs, *river.InsertOpts) {
			// One per interval, however often a client restarts and runs it on start.
			return args, &river.InsertOpts{Queue: queue, UniqueOpts: river.UniqueOpts{ByPeriod: d}}
		}, &river.PeriodicJobOpts{RunOnStart: true})
	}
	return []*river.PeriodicJob{
		// Each hour, a batch of the public repositories kept here is asked about again: one made private or
		// deleted is hidden, and deleted a day later (decisions, 23 Oct).
		every(time.Hour, Recheck{}, RecheckQueue),
		// Each hour, the versions the AI allowance stopped are explained, if it allows now (decisions, 18 Nov).
		every(time.Hour, CatchUp{}, RecheckQueue),
		// Each day, what is kept and how long (platform-plan §8.7).
		every(24*time.Hour, Retention{}, MaintenanceQueue),
	}
}
