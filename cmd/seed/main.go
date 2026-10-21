// Command seed asks for the gallery's repositories to be documented, so a fresh environment has
// something to show (platform-plan step 4, "first start"). It only queues runs — the worker does
// them in the background — and skips any repository with a result or a run on the way, so `task
// setup` can run it every time; one whose runs all failed is asked for again.
//
// The list is the plan's test data until the gallery's own is settled
// (../archdoc/docs/platform-surface.md §10, question 4).
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cruzambrociogl/archdoc-platform/internal/config"
	"github.com/cruzambrociogl/archdoc-platform/internal/github"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
)

var gallery = []string{
	"https://github.com/immich-app/immich",
	"https://github.com/supabase/supabase",
	"https://github.com/mastodon/mastodon",
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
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
	for _, link := range gallery {
		repo, err := github.Parse(link)
		if err != nil {
			return err
		}
		covered, err := st.Covered(ctx, repo.Owner, repo.Name)
		if err != nil {
			return err
		}
		if covered {
			fmt.Printf("%s/%s: documented, or on the way\n", repo.Owner, repo.Name)
			continue
		}
		id, err := st.Request(ctx, repo.Owner, repo.Name)
		if err != nil {
			return err
		}
		fmt.Printf("%s/%s: run %d queued\n", repo.Owner, repo.Name, id)
	}
	return nil
}
