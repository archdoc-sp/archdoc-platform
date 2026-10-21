package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// The migrations apply up, undo down to nothing, and apply up again: a Down that misses something
// fails the second Up, and one that drops too much fails the first Down.
func TestMigrationsUpDownUp(t *testing.T) {
	ctx := context.Background()
	cfg := testdb.Empty(t)

	for i, down := range []bool{false, true, false} {
		if err := testdb.Migrate(ctx, cfg, down); err != nil {
			t.Fatalf("step %d (down=%v): %v", i+1, down, err)
		}
	}

	// Down really is down: nothing is left of the schema but goose's own table.
	if err := testdb.Migrate(ctx, cfg, true); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	var left []string
	rows, err := conn.Query(ctx, `
		SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'S', 'v', 'm') AND c.relname NOT LIKE 'goose_db_version%'
		UNION ALL
		SELECT t.typname FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname = 'public' AND t.typtype = 'e'`)
	if err != nil {
		t.Fatal(err)
	}
	if left, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("after every Down, still there: %v", left)
	}
}
