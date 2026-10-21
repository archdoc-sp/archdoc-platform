// Command worker runs the platform's jobs: clone a repository, document it with the engine, store
// the result (platform-plan step 6). It runs locked down — an unprivileged user, a read-only
// filesystem, limits on CPU and memory, and no network but GitHub through the egress proxy — and
// checks that lockdown before anything else: if any check fails, it does not start.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cruzambrociogl/archdoc-platform/internal/egress"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("component", "worker")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	checks := egress.Verify(ctx)
	for _, c := range checks {
		log.Info("egress check", "check", c.What, "ok", c.Ok, "got", c.Got)
	}
	if err := egress.Failed(checks); err != nil {
		log.Error("lockdown does not hold — not starting", "error", err.Error())
		os.Exit(1)
	}
	log.Info("lockdown holds; waiting for jobs")

	// Jobs arrive with River in step 6. Until then the worker proves its lockdown and waits.
	<-ctx.Done()
	log.Info("stopped")
}
