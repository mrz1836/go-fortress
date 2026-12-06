// Command migrate is the migration runner of the migrations-apply Guardian fixture,
// which uses it as MAGE_X_MIGRATE_COMMAND ("go run ./cmd/migrate").
//
// It applies the SQL files in db/migrations, in file name order, to the database at
// DATABASE_URL (the connection URL magex provides) and records each applied file in
// the schema_migrations table, so a later run applies only the files added since.
// Each file runs in its own transaction. It prints one line per file:
//
//	migrate: applied <file>
//	migrate: already applied <file>
//
// and exits non-zero when a migration fails.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// migrationsDir holds the migration files, relative to the repository root.
	migrationsDir = "db/migrations"

	// runTimeout bounds a single run; magex applies its own limit around it.
	runTimeout = 2 * time.Minute

	// createTrackingTable creates the table that records applied migrations.
	createTrackingTable = `CREATE TABLE IF NOT EXISTS schema_migrations (
	version text PRIMARY KEY,
	applied_at timestamptz NOT NULL DEFAULT now()
)`
)

// errNoDatabaseURL reports a run without a connection URL.
var errNoDatabaseURL = errors.New("DATABASE_URL is not set")

func main() {
	if err := migrate(); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}

// migrate applies the pending migrations within runTimeout.
func migrate() error {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	return run(ctx, os.Getenv("DATABASE_URL"), migrationsDir)
}

// run applies every migration in dir that the database at databaseURL has not
// recorded yet, in file name order, and stops at the first failure.
func run(ctx context.Context, databaseURL, dir string) error {
	if databaseURL == "" {
		return errNoDatabaseURL
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(files)

	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()

	if _, err = conn.Exec(ctx, createTrackingTable); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for _, file := range files {
		if err = apply(ctx, conn, file); err != nil {
			return err
		}
	}

	return nil
}

// apply runs one migration file and records it, in a single transaction, unless
// schema_migrations already lists it.
func apply(ctx context.Context, conn *pgx.Conn, file string) error {
	version := filepath.Base(file)

	var applied bool
	const isApplied = "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)"
	if err := conn.QueryRow(ctx, isApplied, version).Scan(&applied); err != nil {
		return fmt.Errorf("check %s: %w", version, err)
	}
	if applied {
		fmt.Printf("migrate: already applied %s\n", version)
		return nil
	}

	statements, err := os.ReadFile(file) //nolint:gosec // G304: the path comes from the fixed migrations directory
	if err != nil {
		return fmt.Errorf("read %s: %w", version, err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin %s: %w", version, err)
	}
	// Rolls back a failed migration; after a successful commit it is a no-op.
	defer func() { _ = tx.Rollback(context.Background()) }()

	// Without arguments, Exec uses the simple protocol, so a file may hold several statements.
	if _, err = tx.Exec(ctx, string(statements)); err != nil {
		return fmt.Errorf("apply %s: %w", version, err)
	}
	if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
		return fmt.Errorf("record %s: %w", version, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit %s: %w", version, err)
	}

	fmt.Printf("migrate: applied %s\n", version)

	return nil
}
