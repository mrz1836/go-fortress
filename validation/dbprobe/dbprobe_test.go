package dbprobe_test

import (
	"net"
	"net/url"
	"os"
	"testing"
)

// TestDatabaseURLReachable dials the host:port in DATABASE_URL. In GitHub Actions the
// variable must be set (magex postgres:setup exports it); elsewhere the test skips.
func TestDatabaseURLReachable(t *testing.T) {
	t.Parallel()

	raw := os.Getenv("DATABASE_URL")
	if raw == "" {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal("DATABASE_URL is not set: magex postgres:setup did not export it")
		}
		t.Skip("DATABASE_URL is not set")
	}

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("DATABASE_URL does not parse: %v", err)
	}
	if u.Hostname() == "" || u.Port() == "" {
		t.Fatalf("DATABASE_URL has no host:port (host %q, port %q)", u.Hostname(), u.Port())
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(t.Context(), "tcp", u.Host)
	if err != nil {
		t.Fatalf("dial %s: %v", u.Host, err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close %s: %v", u.Host, err)
	}
	t.Logf("PostgreSQL reachable at %s (database %s)", u.Host, u.Path)
}
