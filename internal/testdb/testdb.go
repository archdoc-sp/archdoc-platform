// Package testdb gives each test a database of its own (docs/testing.md): cloned from a template
// that has every migration applied, so tests are isolated and quick — a clone copies files rather
// than replaying migrations. The template is named after the migrations' contents, so a changed
// migration builds a new one instead of testing against a stale schema, and removes the old.
package testdb

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/cruzambrociogl/archdoc-platform/db"
)

var (
	once     sync.Once
	template string
	failed   error
)

// New is a pool on a fresh database with the whole schema, dropped when the test ends.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	once.Do(func() { template, failed = ensureTemplate(context.Background()) })
	if failed != nil {
		t.Fatal(failed)
	}
	return pool(t, create(t, "TEMPLATE "+pgx.Identifier{template}.Sanitize()))
}

// Empty is a fresh database with no schema at all, dropped when the test ends — for testing the
// migrations themselves.
func Empty(t testing.TB) *pgx.ConnConfig {
	t.Helper()
	return create(t, "")
}

// Migrate applies every migration up to the latest, or, with down, undoes every one.
func Migrate(ctx context.Context, cfg *pgx.ConnConfig, down bool) error {
	sqlDB := stdlib.OpenDB(*cfg)
	defer sqlDB.Close()
	migrations, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return err
	}
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations)
	if err != nil {
		return err
	}
	if down {
		_, err = p.DownTo(ctx, 0)
	} else {
		_, err = p.Up(ctx)
	}
	return err
}

// admin is a connection to the server the tests run against: DATABASE_URL's, as everywhere else.
func admin(ctx context.Context) (*pgx.Conn, *pgx.ConnConfig, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, nil, fmt.Errorf("DATABASE_URL is not set — the tests run in the Dev Container (task test) or CI")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, nil, err
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	return conn, cfg, err
}

// ensureTemplate builds the template once per schema. Packages test in parallel processes, so an
// advisory lock decides which one builds it; it is built under a temporary name and renamed, so a
// half-built template is never cloned.
func ensureTemplate(ctx context.Context) (string, error) {
	conn, cfg, err := admin(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)

	h := sha256.New()
	err = fs.WalkDir(db.Migrations, "migrations", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := db.Migrations.ReadFile(p)
		h.Write([]byte(p))
		h.Write(b)
		return err
	})
	if err != nil {
		return "", err
	}
	name := "archdoc_template_" + hex.EncodeToString(h.Sum(nil))[:12]

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(hashtext('archdoc_test_template'))"); err != nil {
		return "", err
	}
	defer conn.Exec(ctx, "SELECT pg_advisory_unlock(hashtext('archdoc_test_template'))")

	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		return "", err
	}
	if exists {
		return name, nil
	}
	building := name + "_building"
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{building}.Sanitize()); err != nil {
		return "", err
	}
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{building}.Sanitize()); err != nil {
		return "", err
	}
	target := cfg.Copy()
	target.Database = building
	if err := Migrate(ctx, target, false); err != nil {
		return "", fmt.Errorf("migrating the test template: %w", err)
	}
	if _, err := conn.Exec(ctx, "ALTER DATABASE "+pgx.Identifier{building}.Sanitize()+" RENAME TO "+pgx.Identifier{name}.Sanitize()); err != nil {
		return "", err
	}

	// Templates of earlier migrations are stale now; clones of them, being tests', go with them.
	rows, err := conn.Query(ctx, "SELECT datname FROM pg_database WHERE datname LIKE 'archdoc\\_template\\_%' AND datname <> $1", name)
	if err != nil {
		return "", err
	}
	stale, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	for _, old := range stale {
		if _, err := conn.Exec(ctx, "DROP DATABASE "+pgx.Identifier{old}.Sanitize()+" WITH (FORCE)"); err != nil {
			return "", err
		}
	}
	return name, nil
}

// create makes a database with a random name, and drops it when the test ends.
func create(t testing.TB, from string) *pgx.ConnConfig {
	t.Helper()
	ctx := context.Background()
	conn, cfg, err := admin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	name := "archdoc_test_" + rand.Text()[:12]
	ident := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+ident+" "+from); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		conn, _, err := admin(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close(ctx)
		if _, err := conn.Exec(ctx, "DROP DATABASE "+ident+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	target := cfg.Copy()
	target.Database = name
	return target
}

func pool(t testing.TB, cfg *pgx.ConnConfig) *pgxpool.Pool {
	t.Helper()
	pcfg, err := pgxpool.ParseConfig("")
	if err != nil {
		t.Fatal(err)
	}
	pcfg.ConnConfig = cfg
	p, err := pgxpool.NewWithConfig(context.Background(), pcfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}
