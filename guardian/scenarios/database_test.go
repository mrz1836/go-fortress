package scenarios_test

import (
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
