# Fortress Guardian

A Go-native CI validation framework that treats GitHub Actions workflows as testable code.

## Overview

Fortress Guardian enables:
- **Local CI reproduction**: Run GitHub Actions locally via `nektos/act`
- **Static validation**: Check workflow syntax and policies without Docker
- **Security policies**: Enforce best practices as code
- **Scenario testing**: Validate CI behaviors with predefined test cases

## Installation

Guardian is part of the go-fortress module. Install dependencies:

```bash
# Install MAGE-X
go install github.com/mrz1836/mage-x/cmd/magex@latest

# Install Guardian dependencies
magex deps:install

# Or manually:
go install github.com/nektos/act@v0.2.84
go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.10
```

## Quick Start

### Static Validation (< 2s, no Docker)

```bash
magex ci:static
```

Validates all workflow files for:
- YAML syntax errors (via actionlint)
- Policy violations (SHA-pinned actions, explicit permissions, etc.)
- Deprecated actions and runners
- Schema compliance

### Quick Test (< 60s)

```bash
magex ci:test
```

Runs static validation plus fast failure scenarios.

### Full Verification (< 5min)

```bash
magex ci:verify
```

Executes all 52 scenarios for comprehensive pre-merge validation.

### List Scenarios

```bash
magex ci:list                   # All scenarios
magex ci:list filter=security   # Filter by category
```

### Run Single Scenario

```bash
magex ci:scenario name=LINT-001              # Basic
magex ci:scenario name=LINT-001 verbose=true # Verbose output
magex ci:scenario name=SEC-001 keep=true     # Keep container for debugging
```

## Package Structure

```text
guardian/
├── guardian.go       # Main entry point, public API
├── config.go         # Configuration loading
├── runner/           # Act wrapper for workflow execution
├── validator/        # Static analysis validators
├── policy/           # Security policies as code
├── reporter/         # Output formatters (terminal, JSONL, SARIF)
└── scenarios/        # Test scenario definitions
```

## API Reference

### Creating a Guardian Instance

```go
import "github.com/mrz1836/go-fortress/guardian"

// With default configuration
g, err := guardian.New(ctx, guardian.DefaultConfig())

// Or load from environment
cfg := guardian.LoadFromEnv()
g, err := guardian.New(ctx, cfg)
```

### Running Validation

```go
ctx := context.Background()

// Static validation only
results, err := g.RunStatic(ctx)

// Quick test (static + fast scenarios)
report, err := g.RunTest(ctx)

// Full verification
report, err := g.RunVerify(ctx)

// Single scenario
result, err := g.RunScenario(ctx, "LINT-001", guardian.ScenarioOptions{
    Verbose: true,
})
```

### Listing Scenarios

```go
scenarios, err := g.ListScenarios(ctx, guardian.ScenarioFilter{
    Category: "security",
    Tags:     []string{"fast"},
})
```

## Configuration

### Environment Variables

```bash
# Execution settings
GUARDIAN_SCENARIO_TIMEOUT=30s
GUARDIAN_STATIC_TIMEOUT=5s
GUARDIAN_PARALLEL_SCENARIOS=4

# act action cache: each scenario worker clones remote actions into its own
# subdirectory (worker-1, worker-2, ...). Default: fortress-guardian/act-actions
# in the user cache directory (~/.cache on Linux, ~/Library/Caches on macOS)
GUARDIAN_ACTION_CACHE_DIR=

# Start-up retries: how often a scenario is run again when act failed before any
# job step started (0 disables), and the pause before each retry
GUARDIAN_FLAKE_RETRIES=1
GUARDIAN_FLAKE_RETRY_BACKOFF=2s

# Output
GUARDIAN_OUTPUT_DIR=.mage-x
GUARDIAN_SARIF_OUTPUT=guardian.sarif
GUARDIAN_JSONL_OUTPUT=ci-results.jsonl

# Debug options
GUARDIAN_VERBOSE=false
GUARDIAN_DRY_RUN=false
GUARDIAN_KEEP_CONTAINERS=false
GUARDIAN_POLICY_STRICT=false
```

### Parallel Execution

`GUARDIAN_PARALLEL_SCENARIOS` workers run scenarios at the same time (CI uses 2,
from `.github/env/90-project.env`). Two kinds of scenarios never overlap:

- **Scenarios that share a fixture** run one after another.
- **Scenarios whose jobs get the same act container name** run one after another.
  act names a job's container, its `-env` volume, and its service network after
  the workflow name and the job name only (`act-CI-Test-<hash>`), and removes any
  container with that name before it creates its own. Most fixtures name their
  workflow `CI`, and several have a job named `Test` or `Lint`, so two of them
  started together would delete each other's container. Guardian reads each
  scenario's workflow to find the jobs act will run (the scenario's job and the
  jobs it `needs`, or every job) and serializes scenarios that share a name.

Each worker also gives act its own action cache (`--action-cache-path`, see
`GUARDIAN_ACTION_CACHE_DIR`). act updates its clone of every remote action on
each run (fetch, forced checkout, hard reset) without any lock between processes,
and go-git rewrites the clone's index in place, so two act runs that update the
same clone at the same moment can corrupt it for each other. With one cache per
worker, no two act runs touch the same clone at once.

Run only one Guardian suite against a Docker daemon at a time: container names
come from the fixtures, so two suites (for example from two worktrees) would
still remove each other's containers.

### Start-up Retries

A scenario is run again (once by default) only when its attempt failed while act
was still preparing the job, which says nothing about the workflow under test:

1. act exited with a non-zero code,
2. no job step started: act's output has no `⭐ Run Pre`, `⭐ Run Main`, or
   `⭐ Run Post` line, and
3. the output matches a known act or Docker start-up failure: a container or
   network removed or replaced by another act run, a failed update of an action
   clone, an incomplete action clone, a network error, or a Docker daemon error
   (see `runner.ClassifyStartupFailure`).

A failure after any step started, which covers every assertion a scenario makes,
is never retried, and neither is a failure that matches no known signature. Each
retry is logged with its reason and the failed attempt's act output, recorded in
the scenario's result, and counted in the summary (`Retries: 1 (1 scenario)`).
The final status is that of the last attempt.

### Policy Exceptions

Create `.github/guardian.yaml` to exempt specific rules:

```yaml
exceptions:
  - policy: sha-pinned-actions
    path: .github/workflows/test.yml
    reason: "Testing unpinned action behavior"
    expires: 2026-06-01
    approved_by: "@username"
    created_at: 2026-01-24
```

## Built-in Policies

| Policy | Severity | Description |
|--------|----------|-------------|
| `sha-pinned-actions` | error | All actions must be SHA-pinned |
| `explicit-permissions` | warning | Workflows should declare permissions |
| `no-dangerous-workflows` | error | No pull_request_target with write |
| `no-secret-logging` | error | Secrets must not be logged |
| `concurrency-defined` | warning | Concurrency groups recommended |
| `minimal-permissions` | warning | Use least-privilege permissions |

## Scenario Categories

- **Quality**: LINT-001 to LINT-004, TEST-001 to TEST-003, RACE-001, COV-001/002, BENCH-001, FUZZ-001
- **Security**: SEC-001 to SEC-003, VULN-001/002, GITLEAKS-001/002
- **Fork Safety**: FORK-001 to FORK-003
- **Config**: MATRIX-001, ENV-001, CACHE-001/002, WORKFLOW-001/002, ACTION-001/002
- **Supply Chain**: SLSA-001 to SLSA-003
- **Services**: PG-001/002 (PostgreSQL service on/off; PG-001 installs the MAGE-X release in the fixture's `MAGEX_REF`)
- **Tooling**: MIG-001 to MIG-003 (migration lint with squawk: unsafe, safe, changed-only), MIG-004 to MIG-006 (migration apply check: fresh, upgrade, and schema comparison passing; broken migration; edited released migration), OAS-001 to OAS-006 (OpenAPI breaking check with oasdiff: not allowed, then allowed by a major version bump, pre-v1, a path version bump, and the ignore file, and an additive change), OAS-007 (OpenAPI lint with vacuum), GEN-001/002 (generated-code drift check: stale, fresh); each installs the MAGE-X release in its fixture's `MAGEX_REF`
- **Pass Cases**: PASS-001/002

## Creating Custom Scenarios

1. Create a fixture directory:
```bash
mkdir -p .github/ci-tester/fixtures/my-fail
```

2. Add a minimal Go module with the failure condition

3. Add a workflow that triggers the failure

4. Register the scenario in `guardian/scenarios/`:
```go
var MyScenario = &Scenario{
    ID:          "MY-001",
    Category:    CategoryQuality,
    Description: "My custom failure scenario",
    FixturePath: ".github/ci-tester/fixtures/my-fail",
    Workflow:    "ci.yml",
    Expected: ExpectedResult{
        Status:      StatusFailure,
        LogPatterns: []string{"expected error pattern"},
    },
}
```

## Reading a Failed Scenario

For every scenario that does not pass, Guardian keeps the end of act's combined
output: the last 60 lines, at most 8 KiB. Before it is stored, the values of
environment variables whose names look secret (`TOKEN`, `SECRET`, `PASSWORD`,
`API_KEY`, `ACCESS_KEY`, `PRIVATE_KEY`, `CREDENTIAL`; at least eight characters
long) are replaced with `***`, the working directory with `.`, and the home
directory with `~`. Passing scenarios keep nothing.

The tail appears in three places:

- **Guardian log** (`magex ci:verify`, `magex ci:test`, and the Guardian Scenarios
  job): under the scenario's line, after `act output (tail):`. `magex ci:scenario`
  prints it after the result.
- **`ci-results.jsonl`**: the scenario event's `output_tail`, next to
  `missing_patterns`, `exit_code`, and `retries`.
- **Guardian Status step summary**: in the Failure Analysis section.

```text
  [FAIL] GEN-001 fail (2.8s)
      Missing: [gen: wrote version_gen\.go for version 1\.3\.0 ...]
      act output (tail):
        | [CI/Generated code check (stale)] ⭐ Run Set up job
        | [CI/Generated code check (stale)] 🚀  Start image=catthehacker/ubuntu:act-latest
        | ...
        | [CI/Generated code check (stale)]   ✅  Success - Set up job
        | [CI/Generated code check (stale)]   ☁  git clone 'https://github.com/actions/setup-go' # ref=d8cbb80...
        | [CI/Generated code check (stale)] Unable to checkout d8cbb80...: EOF
        | [CI/Generated code check (stale)] 🏁  Job failed
```

(This failure is the shared action cache described under Parallel Execution,
from before each worker had its own.)

How to read it:

- **No `⭐ Run Main ...` line**: the job never reached its first step. act or
  Docker failed while starting the job (pulling the image, creating the container,
  cloning an action); the lines just before `Job failed` say what failed. Such a
  failure is retried when it matches a known start-up signature (see Start-up
  Retries); one that is not retried needs a new signature or a fix in Guardian.
- **A `❌ Failure - Main <step>` line**: the workflow ran and that step failed. The
  step's own output (prefixed with `|`) is right above it.
- **Every step succeeded but patterns are missing**: the workflow's behavior
  changed; compare `missing_patterns` with the output.

A retried scenario shows `Retried: attempt 1 failed in 1.4s before any job step
ran (<reason>)`; the failed attempt's output is in the log at the `[RETRY 1/1]`
line and in `retries[].output_tail` in `ci-results.jsonl`.

Run one scenario with full output with `magex ci:scenario name=<ID> verbose=true`.

## Report Formats

### Terminal
Human-readable colored output to stdout.

### JSONL
Machine-readable line-delimited JSON at `.mage-x/ci-results.jsonl`. Scenario
events carry `id`, `status`, `duration_ms`, and `exit_code`; a scenario that did not
pass adds `missing_patterns` and `output_tail`, and a retried scenario adds
`retries` (`attempt`, `reason`, `duration_ms`, `output_tail` per retry). The
`run_end` event counts `passed`, `failed`, `skipped`, `errors`, and `retried`.

### SARIF
GitHub Security integration at `.mage-x/guardian.sarif`. It holds the static
findings only; scenario results, including the act output of failed scenarios,
are in the JSONL file. Upload with:
```bash
gh api repos/{owner}/{repo}/code-scanning/sarifs -X POST -F sarif=@.mage-x/guardian.sarif
```

### GitHub Annotations
When running in GitHub Actions, findings appear as PR annotations.

## Requirements

- Go 1.24
- Docker 20.10+ (for scenario execution)
- 10 GB disk space (for container images)
- 4 GB memory (for parallel execution)

## License

MIT - See [LICENSE](../LICENSE) for details.
