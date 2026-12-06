package scenarios

import "time"

// Database scenarios test the opt-in PostgreSQL service container that the
// test and benchmark jobs declare when ENABLE_POSTGRES_SERVICE=true.

const (
	// pgServiceFixture holds the pg-service fixture shared by the PG-* scenarios.
	pgServiceFixture = ".github/ci-tester/fixtures/pg-service"

	// pgServiceTimeout covers a cold start: pulling the PostgreSQL image,
	// downloading Go, building magex (db-on), and compiling the pgx test.
	pgServiceTimeout = 300 * time.Second
)

func registerDatabaseScenarios(r *Registry) {
	// PG-001: PostgreSQL service on, prepared by magex postgres:setup
	r.Register(&Scenario{
		ID:          "PG-001",
		Category:    CategoryServices,
		Description: "PostgreSQL service with magex postgres:setup (query and extension)",
		FixturePath: pgServiceFixture,
		Workflow:    workflowCI,
		Job:         "db-on",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				`SELECT 1 returned 1`,
				`extension pgcrypto is installed`,
				`--- PASS: TestDatabase`,
			},
			ExcludePatterns: []string{`DATABASE_URL not set`},
		},
		Timeout: pgServiceTimeout,
		Tags:    []string{"services", "postgres", "slow"},
	})

	// PG-002: PostgreSQL service off, database test skips cleanly
	r.Register(&Scenario{
		ID:          "PG-002",
		Category:    CategoryServices,
		Description: "PostgreSQL service off skips the database test",
		FixturePath: pgServiceFixture,
		Workflow:    workflowCI,
		Job:         "db-off",
		Expected: ExpectedResult{
			Status: StatusSuccess,
			LogPatterns: []string{
				`DATABASE_URL not set`,
				`--- SKIP: TestDatabase`,
			},
			ExcludePatterns: []string{`SELECT 1 returned`},
		},
		Timeout: pgServiceTimeout,
		Tags:    []string{"services", "postgres"},
	})
}
