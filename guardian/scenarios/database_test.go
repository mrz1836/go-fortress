package scenarios_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-fortress/guardian/policy"
	"github.com/mrz1836/go-fortress/guardian/reporter"
	"github.com/mrz1836/go-fortress/guardian/runner"
	"github.com/mrz1836/go-fortress/guardian/scenarios"
)

const (
	// pgServiceWorkflow is the pg-service fixture workflow, relative to this package.
	pgServiceWorkflow = "../../.github/ci-tester/fixtures/pg-service/.github/workflows/ci.yml"

	// Files that pin the PostgreSQL image, the Redis image, or the busybox placeholder,
	// relative to this package.
	postgresEnvFile         = "../../.github/env/20-postgres.env"
	configurePostgresAction = "../../.github/actions/configure-postgres/action.yml"
	redisEnvFile            = "../../.github/env/20-redis.env"
	configureRedisAction    = "../../.github/actions/configure-redis/action.yml"
	testMatrixWorkflow      = "../../.github/workflows/fortress-test-matrix.yml"
	benchmarksWorkflow      = "../../.github/workflows/fortress-benchmarks.yml"
	guardianWorkflow        = "../../.github/workflows/fortress-guardian.yml"

	// githubDir is the tree whose copies of a pinned image reference must all match:
	// go-broadcast keeps the pins current by replacing every copy under .github/.
	githubDir = "../../.github"

	// Representative `go test -v` output (as act prints it) for each pg-service job.
	pgServiceOnOutput = `[CI/Database (service on)]   | === RUN   TestDatabase
[CI/Database (service on)]   |     probe_test.go:31: SELECT 1 returned 1
[CI/Database (service on)]   |     probe_test.go:36: extension pgcrypto is installed
[CI/Database (service on)]   | --- PASS: TestDatabase (0.02s)
[CI/Database (service on)]   | PASS`
	pgServiceOffOutput = `[CI/Database (service off)]   | === RUN   TestDatabase
[CI/Database (service off)]   |     probe_test.go:17: DATABASE_URL not set; skipping database test
[CI/Database (service off)]   | --- SKIP: TestDatabase (0.00s)
[CI/Database (service off)]   | PASS`
)

// TestRegisterAll_DatabaseScenarios verifies the PG-* scenarios are registered
// under Services and target jobs that exist in the pg-service fixture.
func TestRegisterAll_DatabaseScenarios(t *testing.T) {
	t.Parallel()

	reg := scenarios.NewRegistry()
	scenarios.RegisterAll(reg)

	services := reg.ByCategory(scenarios.CategoryServices)
	require.Len(t, services, 2)

	workflow, err := policy.ParseWorkflow(pgServiceWorkflow)
	require.NoError(t, err)

	expected := []struct {
		id  string
		job string
	}{
		{id: "PG-001", job: "db-on"},
		{id: "PG-002", job: "db-off"},
	}

	for i, want := range expected {
		s := services[i]
		assert.Equal(t, want.id, s.ID)
		assert.Equal(t, want.job, s.Job)
		assert.Equal(t, ".github/ci-tester/fixtures/pg-service", s.FixturePath)
		assert.Equal(t, "ci.yml", s.Workflow)
		assert.Equal(t, scenarios.StatusSuccess, s.Expected.Status)
		assert.Equal(t, 300*time.Second, s.Timeout)
		assert.NotContains(t, s.Tags, "fast", "%s needs Docker and network access, so it must stay out of ci:test", s.ID)
		assert.Contains(t, workflow.Jobs, s.Job, "%s targets a job missing from the pg-service fixture", s.ID)
	}
}

// TestDatabaseScenarios_Validate checks each PG-* scenario accepts its own job's
// output and rejects the other job's (a skipped test must never pass PG-001).
func TestDatabaseScenarios_Validate(t *testing.T) {
	t.Parallel()

	reg := scenarios.NewRegistry()
	scenarios.RegisterAll(reg)

	tests := []struct {
		name   string
		id     string
		output string
		want   reporter.ResultStatus
	}{
		{name: "PG-001 passes when the query ran", id: "PG-001", output: pgServiceOnOutput, want: reporter.ResultPass},
		{name: "PG-001 fails when the test skipped", id: "PG-001", output: pgServiceOffOutput, want: reporter.ResultFail},
		{name: "PG-002 passes when the test skipped", id: "PG-002", output: pgServiceOffOutput, want: reporter.ResultPass},
		{name: "PG-002 fails when the query ran", id: "PG-002", output: pgServiceOnOutput, want: reporter.ResultFail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s, ok := reg.Get(tt.id)
			require.True(t, ok, "scenario %s not registered", tt.id)

			status, _, _ := s.Validate(&runner.RunResult{ExitCode: 0, Output: tt.output})
			assert.Equal(t, tt.want, status)
		})
	}
}

// TestServiceImagePinsMatch verifies that the pinned images stay in sync across
// the files that repeat them: the PostgreSQL image in 20-postgres.env, the
// configure-postgres default, and the fixtures that run the service; the Redis
// image in 20-redis.env, the configure-redis default, and every other copy under
// .github; and the busybox placeholder in every file under .github that names it,
// which must include each service slot (Redis and PostgreSQL) of the test,
// benchmark, and Guardian workflows and the pg-service fixture. A bump that
// misses one file would otherwise leave Guardian testing a different image, and
// go-broadcast, which updates a pin by replacing every copy of the old reference,
// would leave the odd copy behind.
func TestServiceImagePinsMatch(t *testing.T) {
	t.Parallel()

	postgresPin := regexp.MustCompile(`postgres:[0-9][0-9.]*@sha256:[0-9a-f]{64}`)
	// Any digest-pinned Redis reference, whatever its tag.
	redisPin := regexp.MustCompile(`redis:[0-9][A-Za-z0-9._-]*@sha256:[0-9a-f]{64}`)
	// Any busybox reference with a tag, a digest, or both: a stale digest-only or
	// tag-only copy must fail as well as a copy with another digest.
	busyboxRef := regexp.MustCompile(`busybox(?::[A-Za-z0-9_.-]+(?:@sha256:[0-9a-f]+)?|@sha256:[0-9a-f]+)`)

	read := func(t *testing.T, path string) string {
		t.Helper()
		data, err := os.ReadFile(path) //nolint:gosec // G304: fixed paths inside this repository
		require.NoError(t, err)
		return string(data)
	}

	t.Run("postgres image", func(t *testing.T) {
		t.Parallel()

		match := regexp.MustCompile(`(?m)^MAGE_X_POSTGRES_IMAGE=(\S+)$`).FindStringSubmatch(read(t, postgresEnvFile))
		require.Len(t, match, 2, "20-postgres.env must set MAGE_X_POSTGRES_IMAGE")
		want := match[1]
		require.Regexp(t, `^`+postgresPin.String()+`$`, want, "the default image must be pinned by digest")

		assert.Contains(t, read(t, configurePostgresAction), `DEFAULT_POSTGRES_IMAGE="`+want+`"`,
			"configure-postgres must default to the 20-postgres.env image")

		for _, path := range []string{configurePostgresAction, pgServiceWorkflow, migrationsApplyWorkflow} {
			pins := postgresPin.FindAllString(read(t, path), -1)
			require.NotEmpty(t, pins, "%s pins no PostgreSQL image", path)
			for _, pin := range pins {
				assert.Equal(t, want, pin, "%s pins a different PostgreSQL image", path)
			}
		}
	})

	t.Run("redis image", func(t *testing.T) {
		t.Parallel()

		env := read(t, redisEnvFile)
		match := regexp.MustCompile(`(?m)^REDIS_IMAGE=(\S+)$`).FindStringSubmatch(env)
		require.Len(t, match, 2, "20-redis.env must set REDIS_IMAGE")
		want := match[1]
		require.Regexp(t, `^`+redisPin.String()+`$`, want, "the default image must be pinned by tag and digest")

		// configure-redis repeats both defaults: the image, and the deprecated
		// REDIS_VERSION it compares against to warn that an override is ignored.
		action := read(t, configureRedisAction)
		assert.Contains(t, action, `DEFAULT_REDIS_IMAGE="`+want+`"`,
			"configure-redis must default to the 20-redis.env image")
		version := regexp.MustCompile(`(?m)^REDIS_VERSION=(\S+)$`).FindStringSubmatch(env)
		require.Len(t, version, 2, "20-redis.env must keep the deprecated REDIS_VERSION fallback")
		assert.Contains(t, action, `DEFAULT_REDIS_VERSION="`+version[1]+`"`,
			"configure-redis must know the REDIS_VERSION that 20-redis.env ships")

		assertSameRefs(t, want, refsUnderGitHub(t, redisPin),
			[]string{redisEnvFile, configureRedisAction}, "Redis image pin")
	})

	t.Run("busybox placeholder", func(t *testing.T) {
		t.Parallel()

		// The reference is the Redis placeholder, the first busybox in the test matrix.
		reference := busyboxRef.FindString(read(t, testMatrixWorkflow))
		require.NotEmpty(t, reference, "fortress-test-matrix.yml names no busybox placeholder")
		require.Regexp(t, `^busybox:[0-9][0-9.]*@sha256:[0-9a-f]{64}$`, reference,
			"the placeholder must be pinned by tag and digest")

		assertSameRefs(t, reference, refsUnderGitHub(t, busyboxRef),
			[]string{testMatrixWorkflow, benchmarksWorkflow, guardianWorkflow, pgServiceWorkflow}, "busybox placeholder")
	})
}

// refsUnderGitHub returns every match of pattern in the regular files under
// .github, keyed by path (githubDir joined with the path inside .github).
func refsUnderGitHub(t *testing.T, pattern *regexp.Regexp) map[string][]string {
	t.Helper()

	refs := make(map[string][]string)
	err := filepath.WalkDir(githubDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path) //nolint:gosec // G304: walking this repository's .github tree
		if err != nil {
			return err
		}
		if found := pattern.FindAllString(string(data), -1); len(found) > 0 {
			refs[path] = found
		}
		return nil
	})
	require.NoError(t, err)
	return refs
}

// assertSameRefs checks that each required file has at least one reference in
// refs, and that every reference in refs, in any file, equals want.
func assertSameRefs(t *testing.T, want string, refs map[string][]string, required []string, what string) {
	t.Helper()

	for _, path := range required {
		assert.Contains(t, refs, filepath.Clean(path), "%s has no %s", path, what)
	}
	for path, found := range refs {
		for _, ref := range found {
			assert.Equal(t, want, ref, "%s has a different %s", path, what)
		}
	}
}
