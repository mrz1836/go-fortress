package scenarios

import "time"

// Contract scenarios test the opt-in checks of the contract-checks workflow:
// migration lint (magex migrations:lint, squawk) and the migration apply check
// (magex migrations:apply against a PostgreSQL service).

const (
	// migrationsLintFixture holds the migrations-lint fixture shared by MIG-001 to MIG-003.
	migrationsLintFixture = ".github/ci-tester/fixtures/migrations-lint"

	// migrationsApplyFixture holds the migrations-apply fixture shared by MIG-004 and MIG-005.
	migrationsApplyFixture = ".github/ci-tester/fixtures/migrations-apply"

	// contractsTimeout covers a cold start: downloading Go, building magex from
	// MAGEX_REF, and then either downloading squawk (lint) or pulling the
	// PostgreSQL image and compiling the fixture's migration runner (apply).
	contractsTimeout = 300 * time.Second

	// Migration file names in the migrations-lint fixture.
	unsafeLintMigration = `0002_index_email_and_retype_balance\.sql`
	safeLintMigration   = `0003_index_created_at_and_add_display_name\.sql`

	// squawk rules the unsafe migration breaks.
	ruleConcurrentIndex = `require-concurrent-index-creation`
	ruleColumnType      = `changing-column-type`

	tagContracts  = "contracts"
	tagMigrations = "migrations"
	tagSlow       = "slow"
)

func registerContractScenarios(r *Registry) {
	// MIG-001: an unsafe migration fails the lint on both rules
	r.Register(&Scenario{
		ID:          "MIG-001",
		Category:    CategoryTooling,
		Description: "Migration lint fails on a blocking index and a column type change",
		FixturePath: migrationsLintFixture,
		Workflow:    workflowCI,
		Job:         "unsafe",
		Expected: ExpectedResult{
			Status: StatusFailure,
			LogPatterns: []string{
				ruleConcurrentIndex,
				ruleColumnType,
				unsafeLintMigration,
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "squawk", tagSlow},
	})

	// MIG-002: a safe migration passes the lint
	r.Register(&Scenario{
		ID:          "MIG-002",
		Category:    CategoryTooling,
		Description: "Migration lint passes a concurrent index and a nullable column",
		FixturePath: migrationsLintFixture,
		Workflow:    workflowCI,
		Job:         "safe",
		Expected: ExpectedResult{
			Status:          StatusSuccess,
			LogPatterns:     []string{safeLintMigration},
			ExcludePatterns: []string{ruleConcurrentIndex, ruleColumnType},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "squawk", tagSlow},
	})

	// MIG-003: changed-only mode lints the new migration and not the shipped unsafe one
	r.Register(&Scenario{
		ID:          "MIG-003",
		Category:    CategoryTooling,
		Description: "Migration lint in changed-only mode lints only the new migration",
		FixturePath: migrationsLintFixture,
		Workflow:    workflowCI,
		Job:         "changed-only",
		Expected: ExpectedResult{
			Status:      StatusSuccess,
			LogPatterns: []string{safeLintMigration},
			// The base commit holds the unsafe migration: it must not be linted or listed.
			ExcludePatterns: []string{unsafeLintMigration, ruleConcurrentIndex, ruleColumnType},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "squawk", tagSlow},
	})

	// MIG-004: migrations apply on a fresh database and as an upgrade from v0.1.0
	r.Register(&Scenario{
		ID:          "MIG-004",
		Category:    CategoryTooling,
		Description: "Migration apply check passes on a fresh database and an upgrade from the latest tag",
		FixturePath: migrationsApplyFixture,
		Workflow:    workflowCI,
		Job:         "fresh-and-upgrade",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				`migrate: applied 0001_create_widgets\.sql`,
				`migrate: applied 0002_add_widget_color\.sql`,
				// Only the upgrade run finds v0.1.0's migration already applied.
				`migrate: already applied 0001_create_widgets\.sql`,
			},
			ExcludePatterns: []string{`SQLSTATE`},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "postgres", tagSlow},
	})

	// MIG-005: a migration with a syntax error fails the apply check
	r.Register(&Scenario{
		ID:          "MIG-005",
		Category:    CategoryTooling,
		Description: "Migration apply check fails on a migration with a syntax error",
		FixturePath: migrationsApplyFixture,
		Workflow:    workflowCI,
		Job:         "broken",
		Expected: ExpectedResult{
			Status: StatusFailure,
			LogPatterns: []string{
				`apply 0002_add_widget_color\.sql: ERROR: syntax error at or near "DEFALT" \(SQLSTATE 42601\)`,
			},
			ExcludePatterns: []string{`migrate: applied 0002_add_widget_color\.sql`},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "postgres", tagSlow},
	})
}
