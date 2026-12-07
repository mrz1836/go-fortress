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

	openapiContractFixture  = ".github/ci-tester/fixtures/openapi-contract"
	openapiContractWorkflow = "../../" + openapiContractFixture + "/.github/workflows/ci.yml"

	// Output of each openapi-contract job as act printed it (magex at mage-x ebdda23,
	// unchanged at a94d958; oasdiff v1.42.0, vacuum v0.43.0), trimmed to the lines the
	// scenarios look at.
	// The messages hold backticks, so these are interpreted string literals.
	oasBreakingOutput = "[CI/OpenAPI breaking (not allowed)]   | 00:07:47 [INFO] Checking OpenAPI specs for breaking changes since b5af53c42062 (b5af53c420624ef38ac271e7cc2d92d9ff38c094 via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (not allowed)]   ❗  ::error file=api/openapi.yaml,line=52,col=11,title=response-property-type-changed::GET /v1/users/{id}: the `id` response's property `type/format` changed from `string` to `integer/int64` for status `200`\n" +
		"[CI/OpenAPI breaking (not allowed)]   ❗  ::error file=api/openapi.yaml,title=response-required-property-removed::GET /v1/users/{id}: removed the required property `email` from the response with the `200` status\n" +
		oasBreakingErrorLine + "\n" +
		"[CI/OpenAPI breaking (not allowed)]   | 00:07:48 [INFO] Building the OpenAPI changelog since b5af53c42062 (b5af53c420624ef38ac271e7cc2d92d9ff38c094 via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (not allowed)]   | ✅ Wrote the OpenAPI changelog to the job summary"
	oasBreakingErrorLine = "[CI/OpenAPI breaking (not allowed)]   | ❌ Error: breaking OpenAPI changes are not allowed: 2 breaking changes are not allowed in api/openapi.yaml (see the annotations above; allow rules are described in docs/CONFIGURATION.md)"
	// oasBreakingNoChangelogOutput failed the same way, but the changelog step never ran.
	oasBreakingNoChangelogOutput = "[CI/OpenAPI breaking (not allowed)]   ❗  ::error file=api/openapi.yaml,line=52,col=11,title=response-property-type-changed::GET /v1/users/{id}: the `id` response's property `type/format` changed from `string` to `integer/int64` for status `200`\n" +
		"[CI/OpenAPI breaking (not allowed)]   ❗  ::error file=api/openapi.yaml,title=response-required-property-removed::GET /v1/users/{id}: removed the required property `email` from the response with the `200` status\n" +
		oasBreakingErrorLine
	oasMajorOutput = "[CI/OpenAPI breaking (major version bump)]   | 00:13:16 [INFO] Checking OpenAPI specs for breaking changes since d8b6a65c7be7 (d8b6a65c7be7b39d5c41a3dfa21e5a04264cc3e8 via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (major version bump)]   🚧  ::warning file=api/openapi.yaml,line=52,col=11,title=response-property-type-changed::GET /v1/users/{id}: the `id` response's property `type/format` changed from `string` to `integer/int64` for status `200` [allowed by major version bump (1.4.0 -> 2.0.0)]\n" +
		"[CI/OpenAPI breaking (major version bump)]   🚧  ::warning file=api/openapi.yaml,title=response-required-property-removed::GET /v1/users/{id}: removed the required property `email` from the response with the `200` status [allowed by major version bump (1.4.0 -> 2.0.0)]\n" +
		"[CI/OpenAPI breaking (major version bump)]   | ✅ No blocking OpenAPI breaking changes in 1 spec (2 allowed, 0 warning-level)"
	// oasMajorAndPathOutput is allowed by a second rule as well, which OAS-002 must reject.
	oasMajorAndPathOutput = "[CI/OpenAPI breaking (major version bump)]   🚧  ::warning file=api/openapi.yaml,line=52,col=11,title=response-property-type-changed::GET /v1/users/{id}: the `id` response's property `type/format` changed from `string` to `integer/int64` for status `200` [allowed by major version bump (1.4.0 -> 2.0.0); path version bump (/v1 -> /v2)]\n" +
		"[CI/OpenAPI breaking (major version bump)]   🚧  ::warning file=api/openapi.yaml,title=response-required-property-removed::GET /v1/users/{id}: removed the required property `email` from the response with the `200` status [allowed by major version bump (1.4.0 -> 2.0.0); path version bump (/v1 -> /v2)]\n" +
		"[CI/OpenAPI breaking (major version bump)]   | ✅ No blocking OpenAPI breaking changes in 1 spec (2 allowed, 0 warning-level)"
	oasPreV1Output = "[CI/OpenAPI breaking (pre-v1 base)]   | 00:13:22 [INFO] Checking OpenAPI specs for breaking changes since f68d8e12b172 (f68d8e12b1721e4b8cdec8e423ea5bf3058e2cd7 via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (pre-v1 base)]   🚧  ::warning file=api/openapi.yaml,line=52,col=11,title=response-property-type-changed::GET /v1/users/{id}: the `id` response's property `type/format` changed from `string` to `integer/int64` for status `200` [allowed by pre-v1 (base info.version 0.3.0)]\n" +
		"[CI/OpenAPI breaking (pre-v1 base)]   🚧  ::warning file=api/openapi.yaml,title=response-required-property-removed::GET /v1/users/{id}: removed the required property `email` from the response with the `200` status [allowed by pre-v1 (base info.version 0.3.0)]\n" +
		"[CI/OpenAPI breaking (pre-v1 base)]   | ✅ No blocking OpenAPI breaking changes in 1 spec (2 allowed, 0 warning-level)"
	oasPathVersionOutput = "[CI/OpenAPI breaking (path version bump)]   | 00:13:28 [INFO] Checking OpenAPI specs for breaking changes since e97fb8632ec6 (e97fb8632ec6328afea70cefc82ef92a2780d4ee via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (path version bump)]   🚧  ::warning file=api/openapi.yaml,title=api-path-removed-without-deprecation::GET /v1/users/{id}: API path removed without deprecation [allowed by path version bump (/v1 -> /v2)]\n" +
		"[CI/OpenAPI breaking (path version bump)]   | ✅ No blocking OpenAPI breaking changes in 1 spec (1 allowed, 0 warning-level)"
	oasIgnoreFileOutput = "[CI/OpenAPI breaking (ignore file)]   | 00:13:37 [INFO] Checking OpenAPI specs for breaking changes since a73cbc485097 (a73cbc485097e827ee349fab881ce5fba973615b via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (ignore file)]   🚧  ::warning file=api/openapi.yaml,line=52,col=11,title=response-property-type-changed::GET /v1/users/{id}: the `id` response's property `type/format` changed from `string` to `integer/int64` for status `200` [allowed by ignore file .oasdiff-ignore]\n" +
		"[CI/OpenAPI breaking (ignore file)]   🚧  ::warning file=api/openapi.yaml,title=response-required-property-removed::GET /v1/users/{id}: removed the required property `email` from the response with the `200` status [allowed by ignore file .oasdiff-ignore]\n" +
		"[CI/OpenAPI breaking (ignore file)]   | ✅ No blocking OpenAPI breaking changes in 1 spec (2 allowed, 0 warning-level)"
	oasAdditiveOutput = "[CI/OpenAPI breaking (additive change)]   | 00:13:43 [INFO] Checking OpenAPI specs for breaking changes since ee23e0857f0a (ee23e0857f0a798f13ce81f7ebdcd78f7f4a1074 via MAGE_X_BASE_REF)\n" +
		"[CI/OpenAPI breaking (additive change)]   | ✅ No blocking OpenAPI breaking changes in 1 spec (0 allowed, 0 warning-level)\n" +
		"[CI/OpenAPI breaking (additive change)]   ⚙  Summary - ## OpenAPI breaking changes\n\n" +
		"Compared 1 spec with base `ee23e0857f0a (ee23e0857f0a798f13ce81f7ebdcd78f7f4a1074 via MAGE_X_BASE_REF)`.\n\n" +
		"No breaking changes."
	// oasNothingChangedOutput and oasNoBaseOutput pass without comparing anything, so they
	// prove nothing for OAS-006: no commit after the base, or no base on a push event.
	oasNothingChangedOutput = "[CI/OpenAPI breaking (additive change)]   ❓  ::notice::openapi:breaking skipped: nothing changed since ee23e0857f0a (ee23e0857f0a798f13ce81f7ebdcd78f7f4a1074 via MAGE_X_BASE_REF)"
	oasNoBaseOutput         = "[CI/OpenAPI breaking (additive change)]   🚧  ::warning::openapi:breaking skipped: no comparison base found (MAGE_X_OPENAPI_BASE=pr-base); set MAGE_X_BASE_REF, run in a pull_request or push workflow with enough history, or pass base=<ref>"
	oasLintBadOutput        = "[CI/OpenAPI lint (missing info description)]   | 00:17:00 [INFO] Linting 1 OpenAPI spec with vacuum (vacuum recommended rules, fail severity error)\n" +
		"[CI/OpenAPI lint (missing info description)]   ❗  ::error file=api/openapi.yaml,line=5,col=1,title=info-description::`info` section must have a `description` (error)\n" +
		"[CI/OpenAPI lint (missing info description)]   | ❌ Error: OpenAPI lint findings at or above the fail severity: 1 finding at or above severity \"error\" (MAGE_X_OPENAPI_LINT_FAIL_SEVERITY)"
	// oasLintOtherRuleOutput failed the lint on a different rule, which must not pass OAS-007.
	oasLintOtherRuleOutput = "[CI/OpenAPI lint (missing info description)]   ❗  ::error file=api/openapi.yaml,line=2,col=1,title=oas3-schema::`info` is missing required property `title` (error)\n" +
		"[CI/OpenAPI lint (missing info description)]   | ❌ Error: OpenAPI lint findings at or above the fail severity: 1 finding at or above severity \"error\" (MAGE_X_OPENAPI_LINT_FAIL_SEVERITY)"
	// oasLintToolErrorOutput is a failure before vacuum ran, which must not pass OAS-007.
	oasLintToolErrorOutput = "[CI/OpenAPI lint (missing info description)]   ❗  ::error title=openapi:lint::install vacuum v0.43.0: go install github.com/daveshanley/vacuum@v0.43.0: exit status 1\n" +
		"[CI/OpenAPI lint (missing info description)]   | ❌ Error: install vacuum v0.43.0: go install github.com/daveshanley/vacuum@v0.43.0: exit status 1"

	generateDriftFixture  = ".github/ci-tester/fixtures/generate-drift"
	generateDriftWorkflow = "../../" + generateDriftFixture + "/.github/workflows/ci.yml"

	// magexGenerate is the generation command as magex quotes it in its output.
	magexGenerate = "`magex generate`"

	// Output (as act prints it) of each generate-drift job, cut to the relevant lines.
	generateStaleOutput = `[CI/Generated code check (stale)]   | gen: wrote version_gen.go for version 1.3.0
[CI/Generated code check (stale)]   | 00:10:41 [ERROR] Generated code is out of date: ` + magexGenerate + ` changed 1 file
[CI/Generated code check (stale)]   ❗  ::error file=version_gen.go,title=generated code drift::modified by ` + magexGenerate + `
[CI/Generated code check (stale)]   |  version_gen.go | 2 +-
[CI/Generated code check (stale)]   | -const Version = "1.2.0"
[CI/Generated code check (stale)]   | +const Version = "1.3.0"
[CI/Generated code check (stale)]   | ❌ Error: generated files need to be regenerated: ` + magexGenerate + ` changed 1 file; run ` + magexGenerate + ` and commit the result`
	generateFreshOutput = `[CI/Generated code check (fresh)]   | 00:11:37 [INFO] Found generate directives in 1 file
[CI/Generated code check (fresh)]   | gen: wrote version_gen.go for version 1.2.0
[CI/Generated code check (fresh)]   | ✅ Generated code is up to date: ` + magexGenerate + ` changed no files`
	// generateOtherFileOutput reports drift on a file other than the stale one, so it
	// must not pass GEN-001.
	generateOtherFileOutput = `[CI/Generated code check (stale)]   | gen: wrote version_gen.go for version 1.3.0
[CI/Generated code check (stale)]   | 00:10:41 [ERROR] Generated code is out of date: ` + magexGenerate + ` changed 1 file
[CI/Generated code check (stale)]   ❗  ::error file=go.sum,title=generated code drift::added (untracked) by ` + magexGenerate + `
[CI/Generated code check (stale)]   | ❌ Error: generated files need to be regenerated: ` + magexGenerate + ` changed 1 file; run ` + magexGenerate + ` and commit the result`
	// generateTwoFilesOutput reports drift on the stale file and one more, so it must not
	// pass GEN-001, which expects exactly one changed file.
	generateTwoFilesOutput = `[CI/Generated code check (stale)]   | gen: wrote version_gen.go for version 1.3.0
[CI/Generated code check (stale)]   | 00:10:41 [ERROR] Generated code is out of date: ` + magexGenerate + ` changed 2 files
[CI/Generated code check (stale)]   ❗  ::error file=version_gen.go,title=generated code drift::modified by ` + magexGenerate + `
[CI/Generated code check (stale)]   ❗  ::error file=go.sum,title=generated code drift::added (untracked) by ` + magexGenerate + `
[CI/Generated code check (stale)]   | +const Version = "1.3.0"
[CI/Generated code check (stale)]   | ❌ Error: generated files need to be regenerated: ` + magexGenerate + ` changed 2 files; run ` + magexGenerate + ` and commit the result`
	// generateDirtyTreeOutput is a failure before generation, which must not pass GEN-001.
	generateDirtyTreeOutput = `[CI/Generated code check (stale)]   | 00:10:41 [ERROR] generate:check needs a clean working tree; commit, stash, or discard these changes first:
[CI/Generated code check (stale)]   |   ?? notes.txt
[CI/Generated code check (stale)]   | ❌ Error: working tree is not clean: commit, stash, or discard 1 file before running generate:check`
	// generateSkippedOutput passes without the generator running (as when magex finds
	// no directive), so it must not pass GEN-002.
	generateSkippedOutput = `[CI/Generated code check (fresh)]   | ✅ Generated code is up to date: ` + magexGenerate + ` changed no files`
)

// TestRegisterAll_ContractScenarios verifies the MIG-*, OAS-*, and GEN-* scenarios
// are registered under Tooling and target jobs that exist in their fixtures.
func TestRegisterAll_ContractScenarios(t *testing.T) {
	t.Parallel()

	reg := scenarios.NewRegistry()
	scenarios.RegisterAll(reg)

	tooling := reg.ByCategory(scenarios.CategoryTooling)
	require.Len(t, tooling, 15)

	lintWorkflow, err := policy.ParseWorkflow(migrationsLintWorkflow)
	require.NoError(t, err)
	applyWorkflow, err := policy.ParseWorkflow(migrationsApplyWorkflow)
	require.NoError(t, err)
	openapiWorkflow, err := policy.ParseWorkflow(openapiContractWorkflow)
	require.NoError(t, err)
	generateWorkflow, err := policy.ParseWorkflow(generateDriftWorkflow)
	require.NoError(t, err)

	const (
		defaultTimeout = 300 * time.Second
		// OAS-007 also builds vacuum from source.
		vacuumTimeout = 600 * time.Second
	)

	expected := []struct {
		id       string
		job      string
		fixture  string
		workflow *policy.Workflow
		status   scenarios.ExpectedStatus
		timeout  time.Duration
	}{
		{id: "MIG-001", job: "unsafe", fixture: migrationsLintFixture, workflow: lintWorkflow, status: scenarios.StatusFailure, timeout: defaultTimeout},
		{id: "MIG-002", job: "safe", fixture: migrationsLintFixture, workflow: lintWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "MIG-003", job: "changed-only", fixture: migrationsLintFixture, workflow: lintWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "MIG-004", job: "fresh-and-upgrade", fixture: migrationsApplyFixture, workflow: applyWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "MIG-005", job: "broken", fixture: migrationsApplyFixture, workflow: applyWorkflow, status: scenarios.StatusFailure, timeout: defaultTimeout},
		{id: "MIG-006", job: "edited-release", fixture: migrationsApplyFixture, workflow: applyWorkflow, status: scenarios.StatusFailure, timeout: defaultTimeout},
		{id: "OAS-001", job: "breaking", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusFailure, timeout: defaultTimeout},
		{id: "OAS-002", job: "breaking-major", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "OAS-003", job: "pre-v1", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "OAS-004", job: "path-version", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "OAS-005", job: "ignore-file", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "OAS-006", job: "additive", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
		{id: "OAS-007", job: "lint-bad", fixture: openapiContractFixture, workflow: openapiWorkflow, status: scenarios.StatusFailure, timeout: vacuumTimeout},
		{id: "GEN-001", job: "stale", fixture: generateDriftFixture, workflow: generateWorkflow, status: scenarios.StatusFailure, timeout: defaultTimeout},
		{id: "GEN-002", job: "fresh", fixture: generateDriftFixture, workflow: generateWorkflow, status: scenarios.StatusSuccess, timeout: defaultTimeout},
	}

	for i, want := range expected {
		s := tooling[i]
		assert.Equal(t, want.id, s.ID)
		assert.Equal(t, want.job, s.Job)
		assert.Equal(t, want.fixture, s.FixturePath)
		assert.Equal(t, "ci.yml", s.Workflow)
		assert.Equal(t, want.status, s.Expected.Status)
		assert.Equal(t, want.timeout, s.Timeout)
		assert.NotContains(t, s.Tags, "fast", "%s builds magex and needs network access, so it must stay out of ci:test", s.ID)
		assert.Contains(t, want.workflow.Jobs, s.Job, "%s targets a job missing from its fixture", s.ID)
	}
}

// TestContractScenarios_Validate checks each MIG-*, OAS-*, and GEN-* scenario
// accepts its own job's output and rejects output that only looks like it (a lint
// that failed for another reason, findings on the safe migration, the shipped
// migration linted or squawk skipped in changed-only mode, a skipped upgrade or
// schema comparison, a breaking check without its changelog, a change allowed by the
// wrong or an extra rule, a skipped OpenAPI comparison, drift on another file, a
// generator that never ran, or a failure for another reason).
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
		{name: "OAS-001 passes when both changes block and the changelog runs", id: "OAS-001", exitCode: 1, output: oasBreakingOutput, want: reporter.ResultPass},
		{name: "OAS-001 fails when the changelog did not run after the failure", id: "OAS-001", exitCode: 1, output: oasBreakingNoChangelogOutput, want: reporter.ResultFail},
		{name: "OAS-001 fails when a rule allowed the changes", id: "OAS-001", exitCode: 1, output: oasMajorOutput, want: reporter.ResultFail},
		{name: "OAS-001 fails when the check passed", id: "OAS-001", exitCode: 0, output: oasBreakingOutput, want: reporter.ResultFail},
		{name: "OAS-002 passes when the major version bump allows both changes", id: "OAS-002", exitCode: 0, output: oasMajorOutput, want: reporter.ResultPass},
		{name: "OAS-002 fails when another rule matched too", id: "OAS-002", exitCode: 0, output: oasMajorAndPathOutput, want: reporter.ResultFail},
		{name: "OAS-002 fails when a different rule allowed the changes", id: "OAS-002", exitCode: 0, output: oasPreV1Output, want: reporter.ResultFail},
		{name: "OAS-003 passes when pre-v1 allows both changes", id: "OAS-003", exitCode: 0, output: oasPreV1Output, want: reporter.ResultPass},
		{name: "OAS-003 fails when a different rule allowed the changes", id: "OAS-003", exitCode: 0, output: oasMajorOutput, want: reporter.ResultFail},
		{name: "OAS-004 passes when the path version bump allows the removal", id: "OAS-004", exitCode: 0, output: oasPathVersionOutput, want: reporter.ResultPass},
		{name: "OAS-004 fails when the check blocked the removal", id: "OAS-004", exitCode: 0, output: oasBreakingOutput, want: reporter.ResultFail},
		{name: "OAS-005 passes when the ignore file allows both changes", id: "OAS-005", exitCode: 0, output: oasIgnoreFileOutput, want: reporter.ResultPass},
		{name: "OAS-005 fails when a different rule allowed the changes", id: "OAS-005", exitCode: 0, output: oasMajorOutput, want: reporter.ResultFail},
		{name: "OAS-006 passes when the additions break nothing", id: "OAS-006", exitCode: 0, output: oasAdditiveOutput, want: reporter.ResultPass},
		{name: "OAS-006 fails when nothing changed since the base", id: "OAS-006", exitCode: 0, output: oasNothingChangedOutput, want: reporter.ResultFail},
		{name: "OAS-006 fails when no base was found", id: "OAS-006", exitCode: 0, output: oasNoBaseOutput, want: reporter.ResultFail},
		{name: "OAS-006 fails when a breaking change was allowed", id: "OAS-006", exitCode: 0, output: oasAdditiveOutput + "\n" + oasMajorOutput, want: reporter.ResultFail},
		{name: "OAS-007 passes when info-description fails the lint", id: "OAS-007", exitCode: 1, output: oasLintBadOutput, want: reporter.ResultPass},
		{name: "OAS-007 fails when another rule failed the lint", id: "OAS-007", exitCode: 1, output: oasLintOtherRuleOutput, want: reporter.ResultFail},
		{name: "OAS-007 fails when vacuum never ran", id: "OAS-007", exitCode: 1, output: oasLintToolErrorOutput, want: reporter.ResultFail},
		{name: "GEN-001 passes when the stale file fails the check", id: "GEN-001", exitCode: 1, output: generateStaleOutput, want: reporter.ResultPass},
		{name: "GEN-001 fails when drift is reported on another file", id: "GEN-001", exitCode: 1, output: generateOtherFileOutput, want: reporter.ResultFail},
		{name: "GEN-001 fails when more than one file changed", id: "GEN-001", exitCode: 1, output: generateTwoFilesOutput, want: reporter.ResultFail},
		{name: "GEN-001 fails when the check refused a dirty tree", id: "GEN-001", exitCode: 1, output: generateDirtyTreeOutput, want: reporter.ResultFail},
		{name: "GEN-001 fails when the check passed", id: "GEN-001", exitCode: 0, output: generateFreshOutput, want: reporter.ResultFail},
		{name: "GEN-002 passes when the regenerated code matches", id: "GEN-002", exitCode: 0, output: generateFreshOutput, want: reporter.ResultPass},
		{name: "GEN-002 fails when the generator did not run", id: "GEN-002", exitCode: 0, output: generateSkippedOutput, want: reporter.ResultFail},
		{name: "GEN-002 fails when the check found drift", id: "GEN-002", exitCode: 1, output: generateStaleOutput, want: reporter.ResultFail},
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
