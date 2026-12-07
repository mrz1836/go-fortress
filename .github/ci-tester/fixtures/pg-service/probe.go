// Package pgservice is a Guardian fixture for the opt-in PostgreSQL service.
//
// It connects through the connection URL that `magex postgres:setup` exports
// (DATABASE_URL by default), runs a trivial query, and reports whether an
// extension the setup step was asked to create is installed.
package pgservice

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Result is what Probe observed on the server.
type Result struct {
	// One is the value returned by SELECT 1.
	One int
	// ExtensionInstalled reports whether the requested extension exists.
	ExtensionInstalled bool
}

// Probe connects to databaseURL, runs SELECT 1, and checks pg_extension for
// the named extension.
func Probe(ctx context.Context, databaseURL, extension string) (Result, error) {
	var res Result

	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return res, fmt.Errorf("connect: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	if err = conn.QueryRow(ctx, "SELECT 1").Scan(&res.One); err != nil {
		return res, fmt.Errorf("select 1: %w", err)
	}

	const extensionQuery = "SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = $1)"
	if err = conn.QueryRow(ctx, extensionQuery, extension).Scan(&res.ExtensionInstalled); err != nil {
		return res, fmt.Errorf("query pg_extension: %w", err)
	}

	return res, nil
}
