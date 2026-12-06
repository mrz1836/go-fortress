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
	// Fixture paths and workflows (workflows relative to this package).
	migrationsLintFixture   = ".github/ci-tester/fixtures/migrations-lint"
	migrationsApplyFixture  = ".github/ci-tester/fixtures/migrations-apply"
	migrationsLintWorkflow  = "../../" + migrationsLintFixture + "/.github/workflows/ci.yml"
	migrationsApplyWorkflow = "../../" + migrationsApplyFixture + "/.github/workflows/ci.yml"

	// Representative output (as act prints it) for each migrations-lint job.
	lintUnsafeOutput = `[CI/Migration lint (unsafe change)]   | db/migrations/0002_index_email_and_retype_balance.sql:8:0: warning: require-concurrent-index-creation during normal index creation, table updates are blocked, but reads are still allowed
[CI/Migration lint (unsafe change)]   | db/migrations/0002_index_email_and_retype_balance.sql:11:42: warning: changing-column-type changing a column type rewrites the table under an ` + "`access exclusive`" + ` lock
[CI/Migration lint (unsafe change)]   | Found 2 issues in 1 file (checked 1 source file)`
	lintSafeOutput = `[CI/Migration lint (safe change)]   | Linting 1 migration file:
[CI/Migration lint (safe change)]   |   db/migrations/0003_index_created_at_and_add_display_name.sql
[CI/Migration lint (safe change)]   | No issues found`
	lintChangedOnlyOutput = `[CI/Migration lint (changed files only)]   | Linting 1 migration file:
[CI/Migration lint (changed files only)]   |   db/migrations/0003_index_created_at_and_add_display_name.sql
[CI/Migration lint (changed files only)]   | No issues found`
	// lintAllFilesOutput is what changed-only mode must never produce: the shipped
	// unsafe migration listed even though the lint passed.
	lintAllFilesOutput = `[CI/Migration lint (changed files only)]   | Linting 3 migration files:
[CI/Migration lint (changed files only)]   |   db/migrations/0001_create_accounts.sql
[CI/Migration lint (changed files only)]   |   db/migrations/0002_index_email_and_retype_balance.sql
[CI/Migration lint (changed files only)]   |   db/migrations/0003_index_created_at_and_add_display_name.sql`

	// Representative output for each migrations-apply job.
	applyFreshAndUpgradeOutput = `[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: already applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql`
	// applyFreshOnlyOutput lacks the upgrade run, so it must not pass MIG-004.
	applyFreshOnlyOutput = `[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql`
	applyBrokenOutput = `[CI/Migration apply (broken migration)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (broken migration)]   | migrate: apply 0002_add_widget_color.sql: ERROR: syntax error at or near "DEFALT" (SQLSTATE 42601)`
	// applyUnreachableOutput is a failure for another reason, which must not pass MIG-005.
	applyUnreachableOutput = `[CI/Migration apply (broken migration)]   | migrate: connect: failed to connect to host=127.0.0.1: dial error (connection refused)`
)

// TestRegisterAll_ContractScenarios verifies the MIG-* scenarios are registered
// under Tooling and target jobs that exist in their fixtures.
func TestRegisterAll_ContractScenarios(t *testing.T) {
	t.Parallel()

	reg := scenarios.NewRegistry()
	scenarios.RegisterAll(reg)

	tooling := reg.ByCategory(scenarios.CategoryTooling)
	require.Len(t, tooling, 5)

	lintWorkflow, err := policy.ParseWorkflow(migrationsLintWorkflow)
	require.NoError(t, err)
	applyWorkflow, err := policy.ParseWorkflow(migrationsApplyWorkflow)
	require.NoError(t, err)

	expected := []struct {
		id       string
		job      string
		fixture  string
		workflow *policy.Workflow
		status   scenarios.ExpectedStatus
	}{
		{id: "MIG-001", job: "unsafe", fixture: migrationsLintFixture, workflow: lintWorkflow, status: scenarios.StatusFailure},
		{id: "MIG-002", job: "safe", fixture: migrationsLintFixture, workflow: lintWorkflow, status: scenarios.StatusSuccess},
		{id: "MIG-003", job: "changed-only", fixture: migrationsLintFixture, workflow: lintWorkflow, status: scenarios.StatusSuccess},
		{id: "MIG-004", job: "fresh-and-upgrade", fixture: migrationsApplyFixture, workflow: applyWorkflow, status: scenarios.StatusSuccess},
		{id: "MIG-005", job: "broken", fixture: migrationsApplyFixture, workflow: applyWorkflow, status: scenarios.StatusFailure},
	}

	for i, want := range expected {
		s := tooling[i]
		assert.Equal(t, want.id, s.ID)
		assert.Equal(t, want.job, s.Job)
		assert.Equal(t, want.fixture, s.FixturePath)
		assert.Equal(t, "ci.yml", s.Workflow)
		assert.Equal(t, want.status, s.Expected.Status)
		assert.Equal(t, 300*time.Second, s.Timeout)
		assert.NotContains(t, s.Tags, "fast", "%s builds magex and needs network access, so it must stay out of ci:test", s.ID)
		assert.Contains(t, want.workflow.Jobs, s.Job, "%s targets a job missing from its fixture", s.ID)
	}
}

// TestContractScenarios_Validate checks each MIG-* scenario accepts its own job's
// output and rejects output that only looks like it (the wrong rule set, the
// unsafe migration linted in changed-only mode, no upgrade run, or a failure for
// another reason).
func TestContractScenarios_Validate(t *testing.T) {
	t.Parallel()

	reg := scenarios.NewRegistry()
	scenarios.RegisterAll(reg)

	tests := []struct {
		name     string
		id       string
		exitCode int
		output   string
		want     reporter.ResultStatus
	}{
		{name: "MIG-001 passes when both rules fail the lint", id: "MIG-001", exitCode: 1, output: lintUnsafeOutput, want: reporter.ResultPass},
		{name: "MIG-001 fails when the lint failed without the rules", id: "MIG-001", exitCode: 1, output: lintSafeOutput, want: reporter.ResultFail},
		{name: "MIG-001 fails when the lint passed", id: "MIG-001", exitCode: 0, output: lintSafeOutput, want: reporter.ResultFail},
		{name: "MIG-002 passes when the safe migration is clean", id: "MIG-002", exitCode: 0, output: lintSafeOutput, want: reporter.ResultPass},
		{name: "MIG-002 fails when a rule is reported", id: "MIG-002", exitCode: 0, output: lintSafeOutput + "\n" + lintUnsafeOutput, want: reporter.ResultFail},
		{name: "MIG-003 passes when only the new migration is linted", id: "MIG-003", exitCode: 0, output: lintChangedOnlyOutput, want: reporter.ResultPass},
		{name: "MIG-003 fails when the shipped migration is linted too", id: "MIG-003", exitCode: 0, output: lintAllFilesOutput, want: reporter.ResultFail},
		{name: "MIG-004 passes when both runs applied the migrations", id: "MIG-004", exitCode: 0, output: applyFreshAndUpgradeOutput, want: reporter.ResultPass},
		{name: "MIG-004 fails without the upgrade run", id: "MIG-004", exitCode: 0, output: applyFreshOnlyOutput, want: reporter.ResultFail},
		{name: "MIG-005 passes when the syntax error fails the check", id: "MIG-005", exitCode: 1, output: applyBrokenOutput, want: reporter.ResultPass},
		{name: "MIG-005 fails when the check failed for another reason", id: "MIG-005", exitCode: 1, output: applyUnreachableOutput, want: reporter.ResultFail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s, ok := reg.Get(tt.id)
			require.True(t, ok, "scenario %s not registered", tt.id)

			status, _, _ := s.Validate(&runner.RunResult{ExitCode: tt.exitCode, Output: tt.output})
			assert.Equal(t, tt.want, status)
		})
	}
}
