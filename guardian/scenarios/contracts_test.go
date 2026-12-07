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

	// Output of each migrations-lint job as act printed it (magex at mage-x 9be1d3c,
	// squawk v2.74.0), trimmed to the lines the scenarios look at. Under act
	// GITHUB_ACTIONS=true, so the file list and findings sit inside ::stop-commands::.
	lintUnsafeOutput = `[CI/Migration lint (unsafe change)]   | migrations:lint: checking migration files added or modified since d1577f7e872c (d1577f7e872cb07b96da89f1afca7661af3f6d53 via MAGE_X_BASE_REF)
[CI/Migration lint (unsafe change)]   ⚙  ::stop-commands::MAGEX_EOF_c74e3585662151e7a972e1857d45934d
[CI/Migration lint (unsafe change)]   | Linting 1 migration file(s):
[CI/Migration lint (unsafe change)]   |   db/migrations/0002_index_email_and_retype_balance.sql
[CI/Migration lint (unsafe change)]   ⚙  ::MAGEX_EOF_c74e3585662151e7a972e1857d45934d::
[CI/Migration lint (unsafe change)]   | migrations:lint: running squawk --reporter=json --no-error-on-unmatched-pattern --pg-version=18.7 (PostgreSQL version from the MAGE_X_POSTGRES_IMAGE tag)
[CI/Migration lint (unsafe change)]   ⚙  ::stop-commands::MAGEX_EOF_60bb89fb0ba0d3d599edbeb4eb01ccb1
[CI/Migration lint (unsafe change)]   | db/migrations/0002_index_email_and_retype_balance.sql:9:1: error: [squawk/require-concurrent-index-creation] during normal index creation, table updates are blocked, but reads are still allowed
[CI/Migration lint (unsafe change)]   | db/migrations/0002_index_email_and_retype_balance.sql:12:43: error: [squawk/changing-column-type] changing a column type rewrites the table under an ` + "`access exclusive`" + ` lock
[CI/Migration lint (unsafe change)]   ⚙  ::MAGEX_EOF_60bb89fb0ba0d3d599edbeb4eb01ccb1::
[CI/Migration lint (unsafe change)]   | migrations:lint: squawk found 2 problem(s) in 1 migration file(s)
[CI/Migration lint (unsafe change)]   | ❌ Error: migrations:lint: squawk found problems in the migrations: 2 problem(s) in 1 file(s); fix them, or configure rules in .squawk.toml (see MAGE_X_SQUAWK_CONFIG)`
	lintSafeOutput = `[CI/Migration lint (safe change)]   | migrations:lint: checking migration files added or modified since c07ced7a8dc9 (c07ced7a8dc9b7302543ce2949c119a6e71dc379 via MAGE_X_BASE_REF)
[CI/Migration lint (safe change)]   ⚙  ::stop-commands::MAGEX_EOF_fec231faf9853501a8708aecb096cc43
[CI/Migration lint (safe change)]   | Linting 1 migration file(s):
[CI/Migration lint (safe change)]   |   db/migrations/0003_index_created_at_and_add_display_name.sql
[CI/Migration lint (safe change)]   ⚙  ::MAGEX_EOF_fec231faf9853501a8708aecb096cc43::
[CI/Migration lint (safe change)]   | migrations:lint: running squawk --reporter=json --no-error-on-unmatched-pattern --pg-version=18.7 (PostgreSQL version from the MAGE_X_POSTGRES_IMAGE tag)
[CI/Migration lint (safe change)]   | migrations:lint: squawk found no problems in 1 migration file(s)`
	lintChangedOnlyOutput = `[CI/Migration lint (changed files only)]   | migrations:lint: checking migration files added or modified since 75fb06eaf241 (75fb06eaf24144b1cd39d4980b8af33ca711a9d8 via MAGE_X_BASE_REF)
[CI/Migration lint (changed files only)]   ⚙  ::stop-commands::MAGEX_EOF_f6fbc7276566c10bf4548859b824ad3c
[CI/Migration lint (changed files only)]   | Linting 1 migration file(s):
[CI/Migration lint (changed files only)]   |   db/migrations/0003_index_created_at_and_add_display_name.sql
[CI/Migration lint (changed files only)]   ⚙  ::MAGEX_EOF_f6fbc7276566c10bf4548859b824ad3c::
[CI/Migration lint (changed files only)]   | migrations:lint: running squawk --reporter=json --no-error-on-unmatched-pattern --pg-version=18.7 (PostgreSQL version from the MAGE_X_POSTGRES_IMAGE tag)
[CI/Migration lint (changed files only)]   | migrations:lint: squawk found no problems in 1 migration file(s)`
	// lintNoBaseOutput is what changed-only mode prints without a comparison base:
	// every file is linted, including the shipped unsafe migration.
	lintNoBaseOutput = `[CI/Migration lint (changed files only)]   | migrations:lint: no comparison base found (set MAGE_X_BASE_REF to choose one); linting every migration file
[CI/Migration lint (changed files only)]   | Linting 3 migration file(s):
[CI/Migration lint (changed files only)]   |   db/migrations/0001_create_accounts.sql
[CI/Migration lint (changed files only)]   |   db/migrations/0002_index_email_and_retype_balance.sql
[CI/Migration lint (changed files only)]   |   db/migrations/0003_index_created_at_and_add_display_name.sql
[CI/Migration lint (changed files only)]   | db/migrations/0002_index_email_and_retype_balance.sql:9:1: error: [squawk/require-concurrent-index-creation] during normal index creation, table updates are blocked, but reads are still allowed
[CI/Migration lint (changed files only)]   | migrations:lint: squawk found 2 problem(s) in 3 migration file(s)`
	// lintSkippedOutput passes without running squawk, so it proves nothing about changed-only mode.
	lintSkippedOutput = `[CI/Migration lint (changed files only)]   ❓  ::notice::migrations:lint: no migration files were added or modified since 75fb06eaf241 (75fb06eaf24144b1cd39d4980b8af33ca711a9d8 via MAGE_X_BASE_REF); skipped squawk (all=true lints every migration file)`

	// Output of each migrations-apply job as act printed it, trimmed likewise.
	applyFreshAndUpgradeOutput = `[CI/Migration apply (fresh and upgrade)]   | migrations:apply: upgrade check starts from v0.1.0, the latest release tag reachable from HEAD
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === fresh: every migration on an empty database (magex_migrate_fresh) ===
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: fresh passed in 483ms
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === upgrade from v0.1.0: the migrations of v0.1.0, then HEAD's, on one database (magex_migrate_upgrade) ===
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: step 1/2: the migrations of v0.1.0, from a temporary worktree
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: step 2/2: HEAD's migrations on top of v0.1.0
[CI/Migration apply (fresh and upgrade)]   | migrate: already applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: upgrade from v0.1.0 passed in 518ms
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === schema comparison: the fresh and upgraded schemas must match ===
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: schema comparison passed in 204ms
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: dropped scratch database(s) magex_migrate_fresh, magex_migrate_upgrade`
	// applyNoSchemaCompareOutput skipped the schema comparison, so it must not pass MIG-004.
	applyNoSchemaCompareOutput = `[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === fresh: every migration on an empty database (magex_migrate_fresh) ===
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: fresh passed in 483ms
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === upgrade from v0.1.0: the migrations of v0.1.0, then HEAD's, on one database (magex_migrate_upgrade) ===
[CI/Migration apply (fresh and upgrade)]   | migrate: already applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: upgrade from v0.1.0 passed in 518ms
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === schema comparison: the fresh and upgraded schemas must match ===
[CI/Migration apply (fresh and upgrade)]   ❓  ::notice::migrations:apply: skipping the schema comparison: pg_dump is not available
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: dropped scratch database(s) magex_migrate_fresh, magex_migrate_upgrade`
	// applyFreshOnlyOutput skipped the upgrade phase (no release tag), so it must not pass MIG-004.
	applyFreshOnlyOutput = `[CI/Migration apply (fresh and upgrade)]   | migrations:apply: === fresh: every migration on an empty database (magex_migrate_fresh) ===
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (fresh and upgrade)]   | migrate: applied 0002_add_widget_color.sql
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: fresh passed in 483ms
[CI/Migration apply (fresh and upgrade)]   ❓  ::notice::migrations:apply: no release tag found; skipping upgrade check (no vX.Y.Z tag below HEAD is reachable from HEAD; set MAGE_X_MIGRATE_BASE_REF to choose a starting point)
[CI/Migration apply (fresh and upgrade)]   | migrations:apply: dropped scratch database(s) magex_migrate_fresh`
	applyBrokenOutput = `[CI/Migration apply (broken migration)]   | migrations:apply: === fresh: every migration on an empty database (magex_migrate_fresh) ===
[CI/Migration apply (broken migration)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (broken migration)]   | migrate: apply 0002_add_widget_color.sql: ERROR: syntax error at or near "DEFALT" (SQLSTATE 42601)
[CI/Migration apply (broken migration)]   | exit status 1
[CI/Migration apply (broken migration)]   | migrations:apply: fresh failed while running MAGE_X_MIGRATE_COMMAND: exit status 1 (after 413ms)
[CI/Migration apply (broken migration)]   | migrations:apply: Phase              Result    Duration
[CI/Migration apply (broken migration)]   | migrations:apply: fresh              failed    413ms
[CI/Migration apply (broken migration)]   | migrations:apply: upgrade            not run   -
[CI/Migration apply (broken migration)]   | migrations:apply: schema comparison  not run   -
[CI/Migration apply (broken migration)]   | migrations:apply: dropped scratch database(s) magex_migrate_fresh
[CI/Migration apply (broken migration)]   | ❌ Error: migrations:apply: fresh failed while running MAGE_X_MIGRATE_COMMAND: exit status 1`
	// applyUnreachableOutput is a failure for another reason, which must not pass MIG-005 or MIG-006.
	applyUnreachableOutput   = `[CI/Migration apply (broken migration)]   | ❌ Error: migrations:apply: PostgreSQL is not accepting connections on 127.0.0.1:55434`
	applyEditedReleaseOutput = `[CI/Migration apply (edited released migration)]   | migrations:apply: === fresh: every migration on an empty database (magex_migrate_fresh) ===
[CI/Migration apply (edited released migration)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (edited released migration)]   | migrations:apply: fresh passed in 476ms
[CI/Migration apply (edited released migration)]   | migrations:apply: === upgrade from v0.1.0: the migrations of v0.1.0, then HEAD's, on one database (magex_migrate_upgrade) ===
[CI/Migration apply (edited released migration)]   | migrate: applied 0001_create_widgets.sql
[CI/Migration apply (edited released migration)]   | migrate: already applied 0001_create_widgets.sql
[CI/Migration apply (edited released migration)]   | migrations:apply: upgrade from v0.1.0 passed in 518ms
[CI/Migration apply (edited released migration)]   | migrations:apply: === schema comparison: the fresh and upgraded schemas must match ===
[CI/Migration apply (edited released migration)]   ⚙  ::stop-commands::MAGEX_EOF_c76ec0e2995300de473ec1435e608e85
[CI/Migration apply (edited released migration)]   | --- magex_migrate_fresh
[CI/Migration apply (edited released migration)]   | +++ magex_migrate_upgrade
[CI/Migration apply (edited released migration)]   | @@ -5,7 +5,6 @@
[CI/Migration apply (edited released migration)]   |  CREATE TABLE public.widgets (
[CI/Migration apply (edited released migration)]   |      id bigint NOT NULL,
[CI/Migration apply (edited released migration)]   |      name text NOT NULL,
[CI/Migration apply (edited released migration)]   | -    description text,
[CI/Migration apply (edited released migration)]   |      created_at timestamp with time zone DEFAULT now() NOT NULL
[CI/Migration apply (edited released migration)]   |  );
[CI/Migration apply (edited released migration)]   ⚙  ::MAGEX_EOF_c76ec0e2995300de473ec1435e608e85::
[CI/Migration apply (edited released migration)]   | migrations:apply: schema comparison failed: fresh and upgraded schemas differ: a released migration was probably edited, which the upgrade does not apply (see the diff above) (after 187ms)
[CI/Migration apply (edited released migration)]   | ❌ Error: migrations:apply: schema comparison failed: fresh and upgraded schemas differ: a released migration was probably edited, which the upgrade does not apply (see the diff above)`
)

// TestRegisterAll_ContractScenarios verifies the MIG-* scenarios are registered
// under Tooling and target jobs that exist in their fixtures.
func TestRegisterAll_ContractScenarios(t *testing.T) {
	t.Parallel()

	reg := scenarios.NewRegistry()
	scenarios.RegisterAll(reg)

	tooling := reg.ByCategory(scenarios.CategoryTooling)
	require.Len(t, tooling, 6)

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
		{id: "MIG-006", job: "edited-release", fixture: migrationsApplyFixture, workflow: applyWorkflow, status: scenarios.StatusFailure},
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
// output and rejects output that only looks like it (a lint that failed for
// another reason, findings on the safe migration, the shipped migration linted or
// squawk skipped in changed-only mode, a skipped upgrade or schema comparison, or a
// failure for another reason).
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
		{name: "MIG-003 fails when every migration is linted", id: "MIG-003", exitCode: 1, output: lintNoBaseOutput, want: reporter.ResultFail},
		{name: "MIG-003 fails when squawk was skipped", id: "MIG-003", exitCode: 0, output: lintSkippedOutput, want: reporter.ResultFail},
		{name: "MIG-004 passes when all three phases passed", id: "MIG-004", exitCode: 0, output: applyFreshAndUpgradeOutput, want: reporter.ResultPass},
		{name: "MIG-004 fails without the upgrade phase", id: "MIG-004", exitCode: 0, output: applyFreshOnlyOutput, want: reporter.ResultFail},
		{name: "MIG-004 fails when the schema comparison was skipped", id: "MIG-004", exitCode: 0, output: applyNoSchemaCompareOutput, want: reporter.ResultFail},
		{name: "MIG-005 passes when the syntax error fails the fresh phase", id: "MIG-005", exitCode: 1, output: applyBrokenOutput, want: reporter.ResultPass},
		{name: "MIG-005 fails when the check failed for another reason", id: "MIG-005", exitCode: 1, output: applyUnreachableOutput, want: reporter.ResultFail},
		{name: "MIG-006 passes when the schemas differ", id: "MIG-006", exitCode: 1, output: applyEditedReleaseOutput, want: reporter.ResultPass},
		{name: "MIG-006 fails when the fresh phase failed instead", id: "MIG-006", exitCode: 1, output: applyBrokenOutput, want: reporter.ResultFail},
		{name: "MIG-006 fails when the check failed for another reason", id: "MIG-006", exitCode: 1, output: applyUnreachableOutput, want: reporter.ResultFail},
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
