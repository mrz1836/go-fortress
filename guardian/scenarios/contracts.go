package scenarios

import "time"

// Contract scenarios test the opt-in checks of the contract-checks workflow:
// migration lint (magex migrations:lint, squawk) and the migration apply check
// (magex migrations:apply against a PostgreSQL service: fresh, upgrade, and schema
// comparison phases).

const (
	// migrationsLintFixture holds the migrations-lint fixture shared by MIG-001 to MIG-003.
	migrationsLintFixture = ".github/ci-tester/fixtures/migrations-lint"

	// migrationsApplyFixture holds the migrations-apply fixture shared by MIG-004 to MIG-006.
	migrationsApplyFixture = ".github/ci-tester/fixtures/migrations-apply"

	// contractsTimeout covers a cold start: downloading Go, building magex from
	// MAGEX_REF, and then either downloading squawk (lint) or pulling the
	// PostgreSQL image and compiling the fixture's migration runner (apply).
	contractsTimeout = 300 * time.Second

	// Migration files in the migrations-lint fixture, as magex lists them.
	unsafeLintMigration = `db/migrations/0002_index_email_and_retype_balance\.sql`
	safeLintMigration   = `db/migrations/0003_index_created_at_and_add_display_name\.sql`

	// magex migrations:lint output.
	lintChangedSinceBase = `migrations:lint: checking migration files added or modified since [0-9a-f]{12} \([0-9a-f]{40} via MAGE_X_BASE_REF\)`
	lintOneFile          = `Linting 1 migration file\(s\):`
	lintClean            = `migrations:lint: squawk found no problems in 1 migration file\(s\)`
	lintAnyFinding       = `\[squawk/`
	ruleConcurrentIndex  = `error: \[squawk/require-concurrent-index-creation\]`
	ruleColumnType       = `error: \[squawk/changing-column-type\]`

	// magex migrations:apply output and the fixture runner's (cmd/migrate) lines.
	applyFreshHeading    = `migrations:apply: === fresh: .* \(magex_migrate_fresh\) ===`
	applyFreshPassed     = `migrations:apply: fresh passed in`
	applyUpgradeHeading  = `migrations:apply: === upgrade from v0\.1\.0: .* \(magex_migrate_upgrade\) ===`
	applyUpgradePassed   = `migrations:apply: upgrade from v0\.1\.0 passed in`
	applySchemaHeading   = `migrations:apply: === schema comparison: .* ===`
	applySchemaSkipped   = `skipping the schema comparison`
	migrateApplied0002   = `migrate: applied 0002_add_widget_color\.sql`
	migrateAlreadyHas001 = `migrate: already applied 0001_create_widgets\.sql`

	tagContracts  = "contracts"
	tagMigrations = "migrations"
	tagSlow       = "slow"
)

func registerContractScenarios(r *Registry) {
	// MIG-001: an unsafe migration fails the lint on exactly its two rules
	r.Register(&Scenario{
		ID:          "MIG-001",
		Category:    CategoryTooling,
		Description: "Migration lint fails on a blocking index and a column type change",
		FixturePath: migrationsLintFixture,
		Workflow:    workflowCI,
		Job:         "unsafe",
		Expected: ExpectedResult{
			Status: StatusFailure,
			// Positions are 1-based lines and columns of the statements in the fixture file.
			LogPatterns: []string{
				lintOneFile,
				unsafeLintMigration + `:9:1: ` + ruleConcurrentIndex,
				unsafeLintMigration + `:12:43: ` + ruleColumnType,
				`migrations:lint: squawk found 2 problem\(s\) in 1 migration file\(s\)`,
				`Error: migrations:lint: squawk found problems in the migrations`,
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
			LogPatterns:     []string{lintOneFile, safeLintMigration, lintClean},
			ExcludePatterns: []string{lintAnyFinding},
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
			LogPatterns: []string{lintChangedSinceBase, lintOneFile, safeLintMigration, lintClean},
			// The base commit holds the unsafe migration: it must not be linted or listed,
			// and the check must not pass by skipping squawk altogether.
			ExcludePatterns: []string{
				unsafeLintMigration,
				lintAnyFinding,
				`no migration files were added or modified`,
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "squawk", tagSlow},
	})

	// MIG-004: migrations apply on a fresh database and as an upgrade from v0.1.0, and
	// the two schemas match (pg_dump runs in the service container)
	r.Register(&Scenario{
		ID:          "MIG-004",
		Category:    CategoryTooling,
		Description: "Migration apply check passes fresh, upgrade from the latest tag, and schema comparison",
		FixturePath: migrationsApplyFixture,
		Workflow:    workflowCI,
		Job:         "fresh-and-upgrade",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				applyFreshHeading,
				applyFreshPassed,
				applyUpgradeHeading,
				// HEAD's runner finds v0.1.0's migration applied, then applies the new one.
				migrateAlreadyHas001,
				migrateApplied0002,
				applyUpgradePassed,
				applySchemaHeading,
				`migrations:apply: schema comparison passed in`,
				`migrations:apply: dropped scratch database\(s\) magex_migrate_fresh, magex_migrate_upgrade`,
			},
			// Neither phase may be skipped: no tag found, or pg_dump unavailable.
			ExcludePatterns: []string{`SQLSTATE`, `no release tag found`, applySchemaSkipped},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "postgres", tagSlow},
	})

	// MIG-005: a migration with a syntax error fails the apply check in the fresh phase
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
				applyFreshHeading,
				`apply 0002_add_widget_color\.sql: ERROR: syntax error at or near "DEFALT" \(SQLSTATE 42601\)`,
				`migrations:apply: upgrade +not run`,
				`migrations:apply: schema comparison +not run`,
				`Error: migrations:apply: fresh failed while running MAGE_X_MIGRATE_COMMAND: exit status 1`,
			},
			ExcludePatterns: []string{migrateApplied0002},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "postgres", tagSlow},
	})

	// MIG-006: an edit to the migration released in v0.1.0 passes fresh and upgrade but
	// fails the schema comparison
	r.Register(&Scenario{
		ID:          "MIG-006",
		Category:    CategoryTooling,
		Description: "Migration apply check fails when a released migration was edited (schemas differ)",
		FixturePath: migrationsApplyFixture,
		Workflow:    workflowCI,
		Job:         "edited-release",
		Expected: ExpectedResult{
			Status: StatusFailure,
			LogPatterns: []string{
				applyFreshPassed,
				// The upgraded database recorded the released file, so HEAD's edit never runs.
				migrateAlreadyHas001,
				applyUpgradePassed,
				applySchemaHeading,
				// The diff names the column only the fresh database has.
				`-\s+description text,`,
				`Error: migrations:apply: schema comparison failed: fresh and upgraded schemas differ`,
			},
			ExcludePatterns: []string{`SQLSTATE`, applySchemaSkipped},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagMigrations, "postgres", tagSlow},
	})
}
