package fortress_test

import (
	"bufio"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestRedisService dials the Redis service container that the GoFortress test
// jobs start (REDIS_ADDR, exported by setup-redis-service), checks that it
// answers PING, and that the server version matches the tag of REDIS_IMAGE.
// It skips when no Redis service is configured.
func TestRedisService(t *testing.T) {
	t.Parallel()

	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set; no Redis service")
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	defer func() { _ = conn.Close() }()

	if err = conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	reader := bufio.NewReader(conn)

	if _, err = io.WriteString(conn, "PING\r\n"); err != nil {
		t.Fatalf("send PING: %v", err)
	}
	reply, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read PING reply: %v", err)
	}
	if reply != "+PONG\r\n" {
		t.Fatalf("PING reply = %q, want +PONG", reply)
	}

	if _, err = io.WriteString(conn, "INFO server\r\n"); err != nil {
		t.Fatalf("send INFO: %v", err)
	}
	header, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read INFO header: %v", err)
	}
	size, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(header, "$")))
	if err != nil {
		t.Fatalf("INFO header = %q: %v", header, err)
	}
	body := make([]byte, size)
	if _, err = io.ReadFull(reader, body); err != nil {
		t.Fatalf("read INFO body: %v", err)
	}

	var version string
	for _, line := range strings.Split(string(body), "\r\n") {
		if value, ok := strings.CutPrefix(line, "redis_version:"); ok {
			version = value
		}
	}

	// REDIS_IMAGE=redis:<version>-alpine@sha256:<digest>
	image := os.Getenv("REDIS_IMAGE")
	name, _, _ := strings.Cut(image, "@")
	want, _, _ := strings.Cut(name[strings.LastIndex(name, ":")+1:], "-")
	t.Logf("Redis at %s answered PING; redis_version=%s; REDIS_IMAGE=%s", addr, version, image)
	if version != want {
		t.Fatalf("redis_version = %q, want %q (the tag of REDIS_IMAGE %q)", version, want, image)
	}
}
