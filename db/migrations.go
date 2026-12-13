// Package db holds the schema: numbered goose migrations, applied by `task migrate` and, embedded
// here, by the tests' template database. The queries beside them generate internal/queries.
package db

import "embed"

// Migrations are the files of migrations/, in goose's format.
//
//go:embed migrations/*.sql
var Migrations embed.FS
