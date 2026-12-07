package scenarios

import "time"

// Contract scenarios test the opt-in checks of the contract-checks workflow:
// migration lint (magex migrations:lint, squawk), the migration apply check
// (magex migrations:apply against a PostgreSQL service: fresh, upgrade, and schema
// comparison phases), the OpenAPI checks (magex openapi:breaking and
// openapi:changelog with oasdiff, magex openapi:lint with vacuum), and the
// generated-code drift check (magex generate:check).

const (
	// migrationsLintFixture holds the migrations-lint fixture shared by MIG-001 to MIG-003.
	migrationsLintFixture = ".github/ci-tester/fixtures/migrations-lint"

	// migrationsApplyFixture holds the migrations-apply fixture shared by MIG-004 to MIG-006.
	migrationsApplyFixture = ".github/ci-tester/fixtures/migrations-apply"

	// openapiContractFixture holds the openapi-contract fixture shared by OAS-001 to OAS-007.
	openapiContractFixture = ".github/ci-tester/fixtures/openapi-contract"

	// generateDriftFixture holds the generate-drift fixture shared by GEN-001 and GEN-002.
	generateDriftFixture = ".github/ci-tester/fixtures/generate-drift"

	// contractsTimeout covers a cold start: downloading Go, building magex from
	// MAGEX_REF, and then downloading squawk (migration lint), pulling the
	// PostgreSQL image and compiling the fixture's migration runner (migration
	// apply), installing oasdiff (OpenAPI breaking check), or compiling the
	// fixture's generator (generated code).
	contractsTimeout = 300 * time.Second

	// openapiLintTimeout covers the same cold start plus `go install` of vacuum,
	// which builds a large dependency tree from source (about three minutes on its
	// own under act, against well under a minute for oasdiff).
	openapiLintTimeout = 600 * time.Second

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

	// oasdiff change ids (the annotation titles) in the openapi-contract fixture: the
	// User response loses a required property and a property changes type, or the
	// /v1 path is removed.
	changeRequiredPropertyRemoved = `response-required-property-removed`
	changePropertyTypeChanged     = `response-property-type-changed`
	changePathRemoved             = `api-path-removed-without-deprecation`

	// Allow rule reasons as magex reports them for the fixture's specs.
	reasonMajorBump   = `major version bump \(1\.4\.0 -> 2\.0\.0\)`
	reasonPreV1       = `pre-v1 \(base info\.version 0\.3\.0\)`
	reasonPathVersion = `path version bump \(/v1 -> /v2\)`
	reasonIgnoreFile  = `ignore file \.oasdiff-ignore`

	// Allow rules by name, whatever the versions, for the patterns a scenario excludes.
	allowRuleMajorBump   = `major version bump \(`
	allowRulePreV1       = `pre-v1 \(`
	allowRulePathVersion = `path version bump \(`
	allowRuleIgnoreFile  = `ignore file `

	// anyAllowedChange matches the reason magex appends to every allowed change.
	anyAllowedChange = `\[allowed by `

	// Output of magex openapi:breaking and openapi:lint.
	breakingSinceBase  = `Checking OpenAPI specs for breaking changes since [0-9a-f]{12} \([0-9a-f]{40} via MAGE_X_BASE_REF\)`
	breakingNotAllowed = `breaking OpenAPI changes are not allowed`
	noBlockingChanges  = `No blocking OpenAPI breaking changes in 1 spec`
	openapiLintFailed  = `OpenAPI lint findings at or above the fail severity: 1 finding at or above severity "error"`

	// magex generate:check output for the generate-drift fixture.
	generateUpToDate  = "Generated code is up to date: `magex generate` changed no files"
	generateOutOfDate = `Generated code is out of date`
	// generateChangedOne is the drift count: the stale fixture changes exactly one file.
	generateChangedOne = generateOutOfDate + ": `magex generate` changed 1 file\\b"
	generateDriftNote  = `generated code drift`
	generateFixHint    = "run `magex generate` and commit"
	generateDirtyTree  = `working tree is not clean`

	tagContracts  = "contracts"
	tagMigrations = "migrations"
	tagOpenapi    = "openapi"
	tagGenerate   = "generate"
	tagSlow       = "slow"
)

// blockedChange matches the error annotation magex prints in GitHub Actions for
// a breaking change that no rule allows (act prints the workflow command as is).
func blockedChange(id string) string {
	return `::error [^\n]*title=` + id + `::`
}

// allowedChange matches the warning annotation magex prints in GitHub Actions
// for a breaking change that the rule with reason allows.
func allowedChange(id, reason string) string {
	return `::warning [^\n]*title=` + id + `::[^\n]*` + allowedByRule(reason)
}

// allowedByRule matches a change allowed by the rule with reason, alone or with
// other rules.
func allowedByRule(reason string) string {
	return anyAllowedChange + `[^\]\n]*` + reason
}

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

	registerOpenapiScenarios(r)
	registerGeneratedCodeScenarios(r)
}

// registerOpenapiScenarios registers OAS-001 to OAS-007, one per job of the
// openapi-contract fixture. Every allow rule is on in every job, so each allowed
// scenario also checks that no other rule matched.
func registerOpenapiScenarios(r *Registry) {
	// OAS-001: a breaking change in a minor release fails; the changelog still runs
	r.Register(&Scenario{
		ID:          "OAS-001",
		Category:    CategoryTooling,
		Description: "OpenAPI breaking check fails on a removed required property and a type change",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "breaking",
		Expected: ExpectedResult{
			Status: StatusFailure,
			LogPatterns: []string{
				blockedChange(changeRequiredPropertyRemoved),
				blockedChange(changePropertyTypeChanged),
				breakingNotAllowed + `: 2 breaking changes are not allowed in api/openapi\.yaml`,
				// The changelog step runs after the failed check, as in the contract-checks job.
				`Wrote the OpenAPI changelog to the job summary`,
			},
			ExcludePatterns: []string{anyAllowedChange},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "oasdiff", tagSlow},
	})

	// OAS-002: the same change in a major release is allowed
	r.Register(&Scenario{
		ID:          "OAS-002",
		Category:    CategoryTooling,
		Description: "OpenAPI breaking check allows a breaking change with a major version bump",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "breaking-major",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				allowedChange(changeRequiredPropertyRemoved, reasonMajorBump),
				allowedChange(changePropertyTypeChanged, reasonMajorBump),
				noBlockingChanges + ` \(2 allowed, 0 warning-level\)`,
			},
			ExcludePatterns: []string{
				breakingNotAllowed,
				allowedByRule(allowRulePreV1),
				allowedByRule(allowRulePathVersion),
				allowedByRule(allowRuleIgnoreFile),
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "oasdiff", tagSlow},
	})

	// OAS-003: the same change before 1.0.0 is allowed
	r.Register(&Scenario{
		ID:          "OAS-003",
		Category:    CategoryTooling,
		Description: "OpenAPI breaking check allows a breaking change while the base is below 1.0.0",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "pre-v1",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				allowedChange(changeRequiredPropertyRemoved, reasonPreV1),
				allowedChange(changePropertyTypeChanged, reasonPreV1),
				noBlockingChanges + ` \(2 allowed, 0 warning-level\)`,
			},
			ExcludePatterns: []string{
				breakingNotAllowed,
				allowedByRule(allowRuleMajorBump),
				allowedByRule(allowRulePathVersion),
				allowedByRule(allowRuleIgnoreFile),
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "oasdiff", tagSlow},
	})

	// OAS-004: removing /v1 is allowed once /v2 exists
	r.Register(&Scenario{
		ID:          "OAS-004",
		Category:    CategoryTooling,
		Description: "OpenAPI breaking check allows removing /v1 paths when /v2 replaces them",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "path-version",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				allowedChange(changePathRemoved, reasonPathVersion),
				noBlockingChanges + ` \(1 allowed, 0 warning-level\)`,
			},
			ExcludePatterns: []string{
				breakingNotAllowed,
				allowedByRule(allowRuleMajorBump),
				allowedByRule(allowRulePreV1),
				allowedByRule(allowRuleIgnoreFile),
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "oasdiff", tagSlow},
	})

	// OAS-005: the OAS-001 change is allowed when .oasdiff-ignore lists it
	r.Register(&Scenario{
		ID:          "OAS-005",
		Category:    CategoryTooling,
		Description: "OpenAPI breaking check allows breaking changes listed in .oasdiff-ignore",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "ignore-file",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				allowedChange(changeRequiredPropertyRemoved, reasonIgnoreFile),
				allowedChange(changePropertyTypeChanged, reasonIgnoreFile),
				noBlockingChanges + ` \(2 allowed, 0 warning-level\)`,
			},
			ExcludePatterns: []string{
				breakingNotAllowed,
				allowedByRule(allowRuleMajorBump),
				allowedByRule(allowRulePreV1),
				allowedByRule(allowRulePathVersion),
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "oasdiff", tagSlow},
	})

	// OAS-006: additions alone pass without any finding
	r.Register(&Scenario{
		ID:          "OAS-006",
		Category:    CategoryTooling,
		Description: "OpenAPI breaking check passes a new optional property and a new endpoint",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "additive",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				// The comparison ran against the fixture's base commit
				breakingSinceBase,
				noBlockingChanges + ` \(0 allowed, 0 warning-level\)`,
				// From the job summary, which act prints after the step
				`No breaking changes\.`,
			},
			ExcludePatterns: []string{
				breakingNotAllowed,
				anyAllowedChange,
				`\[oasdiff warning`,
			},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "oasdiff", tagSlow},
	})

	// OAS-007: a spec without an info description fails the lint
	r.Register(&Scenario{
		ID:          "OAS-007",
		Category:    CategoryTooling,
		Description: "OpenAPI lint fails on a spec without an info description",
		FixturePath: openapiContractFixture,
		Workflow:    workflowCI,
		Job:         "lint-bad",
		Expected: ExpectedResult{
			Status: StatusFailure,
			LogPatterns: []string{
				`::error file=api/openapi\.yaml,line=\d+,col=\d+,title=info-description::`,
				openapiLintFailed,
			},
		},
		Timeout: openapiLintTimeout,
		Tags:    []string{tagContracts, tagOpenapi, "vacuum", tagSlow},
	})
}

// registerGeneratedCodeScenarios registers GEN-001 and GEN-002, one per job of the
// generate-drift fixture.
func registerGeneratedCodeScenarios(r *Registry) {
	// GEN-001: a generated file left stale by a version bump fails the check
	r.Register(&Scenario{
		ID:          "GEN-001",
		Category:    CategoryTooling,
		Description: "Generated code check fails when go generate changes a committed file",
		FixturePath: generateDriftFixture,
		Workflow:    workflowCI,
		Job:         "stale",
		Expected: ExpectedResult{
			Status: StatusFailure,
			LogPatterns: []string{
				// The generator ran on the bumped version.txt...
				`gen: wrote version_gen\.go for version 1\.3\.0`,
				// ...and magex counted exactly one changed file, annotated it, showed the change,
				// and named the fix.
				generateChangedOne,
				`::error file=version_gen\.go,title=` + generateDriftNote + "::modified by `magex generate`",
				`\+const Version = "1\.3\.0"`,
				generateFixHint,
			},
			// A dirty tree fails before generating anything, for another reason.
			ExcludePatterns: []string{generateUpToDate, generateDirtyTree},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagGenerate, tagSlow},
	})

	// GEN-002: generated code that matches its input passes the check
	r.Register(&Scenario{
		ID:          "GEN-002",
		Category:    CategoryTooling,
		Description: "Generated code check passes when go generate changes no file",
		FixturePath: generateDriftFixture,
		Workflow:    workflowCI,
		Job:         "fresh",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				// The generator must have run: finding no directive would pass too.
				`gen: wrote version_gen\.go for version 1\.2\.0`,
				generateUpToDate,
			},
			ExcludePatterns: []string{generateOutOfDate, generateDriftNote, generateDirtyTree},
		},
		Timeout: contractsTimeout,
		Tags:    []string{tagContracts, tagGenerate, tagSlow},
	})
}
