package pgservice

import (
	"context"
	"os"
	"testing"
	"time"
)

// requiredExtension must match MAGE_X_POSTGRES_EXTENSIONS in the db-on job.
const requiredExtension = "pgcrypto"

// TestDatabase runs against the PostgreSQL service when the setup step exported
// DATABASE_URL (PG-001) and skips when it did not (PG-002).
func TestDatabase(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set; skipping database test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := Probe(ctx, databaseURL, requiredExtension)
	if err != nil {
		t.Fatalf("probe failed: %v", err)
	}

	if res.One != 1 {
		t.Fatalf("SELECT 1 returned %d, want 1", res.One)
	}
	t.Logf("SELECT 1 returned %d", res.One)

	if !res.ExtensionInstalled {
		t.Fatalf("extension %s is not installed", requiredExtension)
	}
	t.Logf("extension %s is installed", requiredExtension)
}
