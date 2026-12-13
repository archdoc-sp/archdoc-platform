// Command worker runs the platform's jobs: clone a repository, document it with the engine, store
// the result (platform-plan step 6). It runs locked down — an unprivileged user, a read-only
// filesystem, limits on CPU and memory, and no network but the code hosts (GitHub, GitLab,
// Bitbucket) and Anthropic's API through the egress proxy — and checks that lockdown before
// anything else: if any check fails, it does not start.
//
// "worker generate <dir>" is the engine's side of a run, which the worker starts as a child so it
// can kill it at the time limit.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/build"
	"github.com/cruzambrociogl/archdoc-platform/internal/config"
	"github.com/cruzambrociogl/archdoc-platform/internal/egress"
	"github.com/cruzambrociogl/archdoc-platform/internal/forge"
	"github.com/cruzambrociogl/archdoc-platform/internal/generate"
	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/recheck"
	"github.com/cruzambrociogl/archdoc-platform/internal/sites"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "generate" {
		if err := generate.Child(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	// The site built again from an enhanced model, by a child without the worker's credentials.
	if len(os.Args) == 3 && os.Args[1] == "site" {
		if err := generate.ChildSite(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("component", "worker")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	checks := egress.Verify(ctx)
	if config.Get("ANTHROPIC_API_KEY", "") != "" {
		checks = append(checks, egress.Anthropic(ctx))
	}
	for _, c := range checks {
		log.Info("egress check", "check", c.What, "ok", c.Ok, "got", c.Got)
	}
	if err := egress.Failed(checks); err != nil {
		log.Error("lockdown does not hold — not starting", "error", err.Error())
		os.Exit(1)
	}
	log.Info("lockdown holds")

	if err := run(ctx, log); err != nil {
		log.Error("stopped", "error", err.Error())
		os.Exit(1)
	}
	log.Info("stopped")
}

func run(ctx context.Context, log *slog.Logger) error {
	dsn, err := config.Must("DATABASE_URL")
	if err != nil {
		return err
	}
	clones, err := config.Must("CLONES_DIR")
	if err != nil {
		return err
	}
	limits, err := readLimits()
	if err != nil {
		return err
	}
	concurrency, err := strconv.Atoi(config.Get("WORKER_CONCURRENCY", "1"))
	if err != nil || concurrency < 1 {
		return fmt.Errorf("WORKER_CONCURRENCY: want a whole number from 1, got %q", os.Getenv("WORKER_CONCURRENCY"))
	}

	// A worker that stopped partway left its clones behind; nothing else writes here.
	if err := sweep(clones); err != nil {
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
	bucket, err := sites.Open()
	if err != nil {
		return err
	}

	batch, err := strconv.Atoi(config.Get("RECHECK_BATCH", "40"))
	if err != nil || batch < 1 {
		return fmt.Errorf("RECHECK_BATCH: want a whole number from 1, got %q", os.Getenv("RECHECK_BATCH"))
	}

	explain, err := readExplainer(log)
	if err != nil {
		return err
	}
	// Private projects (platform-plan §8.2): their versions built from the record their CI sent, sealed
	// with their organisation's key into the private bucket, and explained as the AI allowance allows.
	master, err := vault.MasterFromEnv(config.Must)
	if err != nil {
		return err
	}
	private, err := sites.OpenPrivate()
	if err != nil {
		return err
	}
	aiLimits, err := allowance.FromEnv(config.Get)
	if err != nil {
		return err
	}
	q := queries.New(db)
	allow := &allowance.Allowance{Q: q, Limits: aiLimits}
	builder := &build.Builder{DB: db, Q: q, Vault: &vault.Vault{Master: master, Q: q}, Bucket: private, Allowance: allow,
		Log: log.With("from", "build"), ContentType: sites.ContentType}
	if explain != nil {
		builder.Explain = &build.Explainer{Cap: explain.Cap}
	}

	workers := river.NewWorkers()
	reader := &generate.Worker{Store: st, Sites: bucket, Clones: clones, Limits: limits, Log: log, Explain: explain, Allowance: allow}
	river.AddWorker(workers, reader)
	// Enhance with AI on a public version, when a reader presses it: the same reader, asking the model.
	river.AddWorker(workers, &generate.ExplainRunWorker{Worker: reader})
	river.AddWorker(workers, &build.Worker{Builder: builder})
	river.AddWorker(workers, &build.CatchUpWorker{Builder: builder})
	river.AddWorker(workers, &build.ExplainWorker{Builder: builder})
	river.AddWorker(workers, &recheck.Worker{Store: st, Files: bucket, Public: forge.Public, Batch: batch, Log: log.With("from", "recheck")})
	client, err := river.NewClient(riverpgxv5.New(db), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: concurrency},
			jobs.RecheckQueue:  {MaxWorkers: 1},
		},
		// Each hour, a batch of the public repositories kept here is asked about again: one made
		// private or deleted is hidden, and deleted a day later (decisions, 23 Oct).
		// Every periodic job, the API's too: River schedules them from whichever client leads.
		PeriodicJobs: jobs.Periodic(),
		// It schedules jobs the other client works: their kinds aren't registered here.
		SkipUnknownJobCheck: true,
		Workers:             workers,
		Logger:              log.With("from", "river"),
		// A job still running past its limit belongs to a worker that died — killed, or out of
		// memory. River gives it back, and Work records its run as failed.
		RescueStuckJobsAfter: limits.Time + 2*time.Minute,
	})
	if err != nil {
		return err
	}
	if err := client.Start(ctx); err != nil {
		return err
	}
	engine, _ := generate.Engine()
	log.Info("waiting for jobs", "engine", engine, "reported_limit_mb", limits.Reported>>20, "clone_limit_mb", limits.Clone>>20,
		"time_limit", limits.Time.String(), "concurrency", concurrency)
	<-ctx.Done()

	// Running jobs are cancelled, and each records its run as stopped, rather than left running.
	stopping, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return client.StopAndCancel(stopping)
}

// readExplainer is the Explaining phase's settings: with no ANTHROPIC_API_KEY no run is explained,
// and runs are documented as before; EXPLAIN_CAP is the most one run may spend, in US dollars.
func readExplainer(log *slog.Logger) (*generate.Explainer, error) {
	if config.Get("ANTHROPIC_API_KEY", "") == "" {
		log.Info("no ANTHROPIC_API_KEY: runs are not explained")
		return nil, nil
	}
	limit, err := strconv.ParseFloat(config.Get("EXPLAIN_CAP", "0.05"), 64)
	if err != nil || limit <= 0 {
		return nil, fmt.Errorf("EXPLAIN_CAP: want dollars above zero, such as 0.05, got %q", os.Getenv("EXPLAIN_CAP"))
	}
	log.Info("runs are explained", "cap", fmt.Sprintf("$%.2f", limit))
	return &generate.Explainer{Cap: limit}, nil
}

func readLimits() (generate.Limits, error) {
	reported, err := megabytes("MAX_REPO_MB", "4096")
	if err != nil {
		return generate.Limits{}, err
	}
	clone, err := megabytes("MAX_CLONE_MB", "2048")
	if err != nil {
		return generate.Limits{}, err
	}
	d, err := time.ParseDuration(config.Get("JOB_TIMEOUT", "10m"))
	if err != nil || d <= 0 {
		return generate.Limits{}, fmt.Errorf("JOB_TIMEOUT: want a duration such as 10m, got %q", os.Getenv("JOB_TIMEOUT"))
	}
	return generate.Limits{Reported: reported, Clone: clone, Time: d}, nil
}

func megabytes(name, def string) (int64, error) {
	mb, err := strconv.ParseInt(config.Get(name, def), 10, 64)
	if err != nil || mb < 1 {
		return 0, fmt.Errorf("%s: want a whole number of megabytes, got %q", name, os.Getenv(name))
	}
	return mb << 20, nil
}

// sweep empties dir.
func sweep(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
