<div align="center">

# 🏰&nbsp;&nbsp;go-fortress

**Enterprise-grade CI/CD fortress for Go applications**

<br/>

<a href="https://github.com/mrz1836/go-fortress/releases"><img src="https://img.shields.io/github/release-pre/mrz1836/go-fortress?include_prereleases&style=flat-square&logo=github&color=black" alt="Release"></a>
<a href="https://golang.org/"><img src="https://img.shields.io/github/go-mod/go-version/mrz1836/go-fortress?style=flat-square&logo=go&color=00ADD8" alt="Go Version"></a>
<a href="https://github.com/mrz1836/go-fortress/blob/master/LICENSE"><img src="https://img.shields.io/github/license/mrz1836/go-fortress?style=flat-square&color=blue" alt="License"></a>

<br/>

<table align="center" border="0">
  <tr>
    <td align="right">
       <code>CI / CD</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://github.com/mrz1836/go-fortress/actions"><img src="https://img.shields.io/github/actions/workflow/status/mrz1836/go-fortress/fortress.yml?branch=master&label=build&logo=github&style=flat-square" alt="Build"></a>
       <a href="https://github.com/mrz1836/go-fortress/actions"><img src="https://img.shields.io/github/last-commit/mrz1836/go-fortress?style=flat-square&logo=git&logoColor=white&label=last%20update" alt="Last Commit"></a>
    </td>
    <td align="right">
       &nbsp;&nbsp;&nbsp;&nbsp; <code>Quality</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://codecov.io/gh/mrz1836/go-fortress"><img src="https://codecov.io/gh/mrz1836/go-fortress/branch/master/graph/badge.svg?style=flat-square" alt="Coverage"></a>
    </td>
  </tr>

  <tr>
    <td align="right">
       <code>Security</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://scorecard.dev/viewer/?uri=github.com/mrz1836/go-fortress"><img src="https://api.scorecard.dev/projects/github.com/mrz1836/go-fortress/badge?style=flat-square" alt="Scorecard"></a>
       <a href=".github/SECURITY.md"><img src="https://img.shields.io/badge/policy-active-success?style=flat-square&logo=security&logoColor=white" alt="Security"></a>
    </td>
    <td align="right">
       &nbsp;&nbsp;&nbsp;&nbsp; <code>Community</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://github.com/mrz1836/go-fortress/graphs/contributors"><img src="https://img.shields.io/github/contributors/mrz1836/go-fortress?style=flat-square&color=orange" alt="Contributors"></a>
       <a href="https://mrz1818.com/"><img src="https://img.shields.io/badge/donate-bitcoin-ff9900?style=flat-square&logo=bitcoin" alt="Bitcoin"></a>
    </td>
  </tr>
</table>

</div>

<br/>
<br/>

<div align="center">

### <code>Project Navigation</code>

</div>

<table align="center">
  <tr>
    <td align="center" width="33%">
       🚀&nbsp;<a href="#-quick-start"><code>Quick&nbsp;Start</code></a>
    </td>
    <td align="center" width="33%">
       📚&nbsp;<a href="#-documentation"><code>Documentation</code></a>
    </td>
    <td align="center" width="33%">
       🛠️&nbsp;<a href="#-code-standards"><code>Code&nbsp;Standards</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       🤖&nbsp;<a href="#-ai-usage--assistant-guidelines"><code>AI&nbsp;Usage</code></a>
    </td>
    <td align="center">
       👥&nbsp;<a href="#-maintainers"><code>Maintainers</code></a>
    </td>
    <td align="center">
       🤝&nbsp;<a href="#-contributing"><code>Contributing</code></a>
    </td>
  </tr>
  <tr>
    <td align="center" colspan="3">
       ⚖️&nbsp;<a href="#-license"><code>License</code></a>
    </td>
  </tr>
</table>
<br/>

## 🏰 The GoFortress CI/CD System

> **Built Strong. Tested Harder.** Enterprise-grade CI/CD that transforms your Go development pipeline into an impenetrable fortress of quality through multi-stage verification, pure Go toolchain integration, and zero-dependency architecture.

<br/>

### ⚡ Pipeline Performance

Speed isn't just a feature—it's our religion. Intelligent parallelization, lean job design, and aggressive caching keep the pipeline tight without sacrificing rigor.

<table>
  <thead>
    <tr>
      <th>Capability</th>
      <th>Strategy</th>
      <th>Details</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>⚙️ Parallel Fan-Out</strong></td>
      <td><code>8 top-level jobs</code></td>
      <td>Security, code-quality, pre-commit, test-suite, benchmarks, and the opt-in contract checks all run concurrently after setup and warm-cache; matrix expansion adds further parallelism within test-suite</td>
    </tr>
    <tr>
      <td><strong>📁 Docs-Only Short-Circuit</strong></td>
      <td><code>paths-check gate</code></td>
      <td>Documentation-only PRs skip the heavy pipeline via early paths-filter detection</td>
    </tr>
    <tr>
      <td><strong>🗂️ Multi-Stage Gating</strong></td>
      <td><code>sequential phases, parallel within</code></td>
      <td>Setup → fan-out → status-check → release / completion-report — fast feedback before expensive jobs</td>
    </tr>
    <tr>
      <td><strong>💾 Aggressive Caching</strong></td>
      <td><code>warm-cache + triple-layer lint</code></td>
      <td>Pre-warmed Go module cache, golangci-lint cache, and build cache</td>
    </tr>
    <tr>
      <td><strong>🔀 Fork-Safe Routing</strong></td>
      <td><code>automatic detection</code></td>
      <td>Fork PRs skip secret-dependent jobs (security, coverage upload, release) without breaking the pipeline</td>
    </tr>
    <tr>
      <td><strong>🎯 Lean Job Design</strong></td>
      <td><code>billing-aware</code></td>
      <td>Jobs are sized to minimize per-job billing overhead while preserving readable separation of concerns</td>
    </tr>
  </tbody>
</table>

<br/>

### 🛠️ Pure Go Tool Integration

Say goodbye to Python dependencies and hello to pure Go bliss. These battle-tested tools speak your language natively, delivering enterprise-grade automation without the interpreter overhead or dependency hell.

<table>
  <thead>
    <tr>
      <th>Tool</th>
      <th>Purpose</th>
      <th>Integration</th>
      <th>Key Features</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong><a href="https://github.com/mrz1836/mage-x">MAGE-X</a></strong></td>
      <td>Build Automation</td>
      <td>Zero-config commands</td>
      <td>• 190+ built-in targets<br>• Auto-discovery<br>• Cross-platform<br>• Enterprise-ready</td>
    </tr>
    <tr>
      <td><strong><a href="https://github.com/mrz1836/go-coverage">go-coverage</a></strong></td>
      <td>Coverage Intelligence</td>
      <td>Self-hosted reports</td>
      <td>• GitHub Pages deploy<br>• History tracking (90 days)<br>• SVG badges<br>• PR comments</td>
    </tr>
    <tr>
      <td><strong><a href="https://github.com/mrz1836/go-pre-commit">go-pre-commit</a></strong></td>
      <td>Git Hooks</td>
      <td>17x faster validation</td>
      <td>• Pure Go (no Python)<br>• Parallel execution<br>• 8+ configurable checks<br>• Auto-fix support</td>
    </tr>
  </tbody>
</table>

<br/>

### 🏗️ Multi-Stage Defense System

Like a medieval fortress with multiple walls, each layer of our defense system catches what the previous might miss. From security vulnerabilities to race conditions, nothing gets past this gauntlet of quality gates.

<table>
  <thead>
    <tr>
      <th>Stage</th>
      <th>Components</th>
      <th>Capabilities</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>🛡️ Security Layer</strong></td>
      <td>Nancy, Govulncheck, Gitleaks</td>
      <td>• Dependency vulnerability scanning<br>• Go-specific CVE detection<br>• Secret leak prevention<br>• Fork-safe execution</td>
    </tr>
    <tr>
      <td><strong>📊 Quality Gates</strong></td>
      <td>golangci-lint, go vet, yamlfmt</td>
      <td>• 64 linters enabled<br>• Static analysis<br>• YAML/JSON validation<br>• Triple-layer caching</td>
    </tr>
    <tr>
      <td><strong>🧪 Testing Arsenal</strong></td>
      <td>Unit, Fuzz, Race, Benchmarks, Redis, PostgreSQL</td>
      <td>• Multi-OS matrix (Ubuntu, macOS)<br>• Race condition detection<br>• Fuzz testing (5m timeout)<br>• Benchmark modes (quick/normal/full)<br>• Conditional Redis and PostgreSQL services</td>
    </tr>
    <tr>
      <td><strong>🧾 Contract Checks</strong></td>
      <td>squawk, oasdiff, vacuum, go generate</td>
      <td>• Migration lint and apply checks<br>• OpenAPI breaking-change check and lint<br>• Generated-code drift check<br>• Opt-in, fork-safe, no secrets</td>
    </tr>
    <tr>
      <td><strong>📈 Coverage Intelligence</strong></td>
      <td>go-coverage or Codecov</td>
      <td>• Switchable providers<br>• History tracking (90 days)<br>• Trend analysis<br>• Badge generation</td>
    </tr>
    <tr>
      <td><strong>🚀 Release Automation</strong></td>
      <td>GoReleaser, GoDocs</td>
      <td>• Semantic versioning<br>• Binary distribution<br>• Changelog generation<br>• pkg.go.dev syndication</td>
    </tr>
  </tbody>
</table>

<br/>

### 🛡️ Fortress Guardian - Local CI Validation

Test your CI pipelines before pushing. Guardian provides a Go-native framework for validating GitHub Actions workflows locally.

<table>
  <thead>
    <tr>
      <th>Feature</th>
      <th>Description</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>🔬 Static Validation</strong></td>
      <td>Workflow syntax and policy checks without Docker (< 2s)</td>
    </tr>
    <tr>
      <td><strong>🐳 Local Execution</strong></td>
      <td>Run GitHub Actions locally via <code>nektos/act</code></td>
    </tr>
    <tr>
      <td><strong>📋 52 Scenarios</strong></td>
      <td>Pre-built test cases for quality, security, fork safety, supply chain, service containers, and migration, OpenAPI, and generated-code checks</td>
    </tr>
    <tr>
      <td><strong>🔒 Policy Engine</strong></td>
      <td>Enforce SHA-pinned actions, explicit permissions, and security best practices</td>
    </tr>
  </tbody>
</table>

**Quick Commands:**
```bash
magex ci:static    # Static validation (no Docker required)
magex ci:test      # Quick test with fast scenarios
magex ci:verify    # Full 52-scenario verification
```

See **[guardian/README.md](guardian/README.md)** for complete documentation.

<br/>

### 🎯 Configuration Power

With 280+ knobs to turn and switches to flip, you're the architect of your own CI/CD destiny. Fine-tune every aspect from test matrices to runner selection—because one size never fits all in the real world.

<table>
  <thead>
    <tr>
      <th>Feature</th>
      <th>Configuration</th>
      <th>Flexibility</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>Environment System</strong></td>
      <td><a href=".github/env/README.md">Modular env files</a></td>
      <td>280+ parameters in domain-specific files</td>
    </tr>
    <tr>
      <td><strong>Test Matrices</strong></td>
      <td>Dynamic generation</td>
      <td>Multi-OS, multi-Go version with auto-deduplication</td>
    </tr>
    <tr>
      <td><strong>Feature Flags</strong></td>
      <td>27 granular toggles</td>
      <td>Enable/disable any component individually</td>
    </tr>
    <tr>
      <td><strong>Provider Switching</strong></td>
      <td>Runtime selection</td>
      <td>Internal go-coverage or external Codecov</td>
    </tr>
    <tr>
      <td><strong>Fork Security</strong></td>
      <td>Automatic detection</td>
      <td>Safe job routing for fork PRs</td>
    </tr>
    <tr>
      <td><strong>Cost Optimization</strong></td>
      <td>Runner selection</td>
      <td>Linux (1x) / macOS (10x) cost awareness</td>
    </tr>
  </tbody>
</table>

<br/>

### 📐 Workflow Architecture

Witness the symphony of 15 specialized fortress workflows performing in perfect harmony. Each component knows its role, executes with precision, and passes the baton seamlessly—like a well-oiled machine, but cooler.

```
                          🏰 GoFortress Pipeline
┌─────────────────────────────────────────────────────────────────────────┐
│                                                                         │
│            [Paths Check] ──► [Setup Config] ──► [Warm Cache]            │
│                                                                         │
│                          ┌── Parallel Execution ──┐                     │
│                          │                        │                     │
│    ┌─────────────┬───────┴────┬───────────┬───────┴─────┐               │
│    │             │            │           │             │               │
│    ▼             ▼            ▼           ▼             ▼               │
│ [Security]  [Pre-commit] [Quality]  [Test Suite]  [Benchmarks]          │
│ • Nancy     • Format     • Lint     • Matrix      • Quick/Full          │
│ • Govuln    • Imports    • Vet      • Fuzz        • Performance         │
│ • Gitleaks  • Checks     • YAML     • Race                              │
│                                     • Coverage                          │
│    └─────────────┴────────────┴───────────┴─────────────┘               │
│                                    │                                    │
│                                    ▼                                    │
│                             [Status Check]                              │
│                                    │                                    │
│                    ┌───────────────┴───────────────┐                    │
│                    │                               │                    │
│                    ▼                               ▼                    │
│              [Release]                   [Completion Report]            │
│             (tags only)                  • Statistics                   │
│                                          • Test Analysis                │
│                                          • Timing Metrics               │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

<details>
<summary><strong><code>Detailed Workflow Architecture</code></strong></summary>
<br/>

**15 Fortress Workflows + 8 Utility Workflows:**

```
fortress.yml (Main Orchestrator)
│
├── paths-check ─────────────────► Docs-only short-circuit detection
│
├── setup ────────────────────────► fortress-setup-config.yml
│                                   • Loads modular env files (.github/env/)
│                                   • Verifies MAGE-X installation
│                                   • Fork PR detection
│                                   • Matrix generation
│                                   • Feature flag evaluation
│
├── warm-cache ───────────────────► fortress-warm-cache.yml
│                                   • Pre-warms Go module cache
│                                   • Pre-warms Go build cache
│
├── security ─────────────────────► fortress-security-scans.yml
│   ├── ask-nancy                   • Dependency vulnerabilities
│   ├── govulncheck                 • Go CVE detection
│   └── gitleaks                    • Secret scanning (fork-safe)
│
├── pre-commit ───────────────────► fortress-pre-commit.yml
│                                   • 8+ parallel checks:
│                                   • fmt, fumpt, goimports, lint
│                                   • mod-tidy, whitespace, eof, gitleaks
│
├── code-quality ─────────────────► fortress-code-quality.yml
│   ├── govet                       • Static analysis
│   ├── lint                        • 64 golangci-lint rules
│   └── yaml-format                 • YAML/JSON validation
│
├── test-suite ───────────────────► fortress-test-suite.yml
│   ├── execute-test-matrix ──────► fortress-test-matrix.yml
│   │                               • Multi-OS/Go version matrix
│   ├── execute-fuzz-tests ───────► fortress-test-fuzz.yml
│   │                               • Fuzz testing (5m timeout)
│   └── process-coverage ─────────► fortress-coverage.yml
│                                   • Test result validation
│                                   • go-coverage (internal) or Codecov
│
├── benchmarks ───────────────────► fortress-benchmarks.yml
│                                   • Modes: quick/normal/full
│                                   • Non-blocking (optional)
│
├── contract-checks ──────────────► fortress-contract-checks.yml
│   ├── migrations-lint             • squawk migration lint (opt-in)
│   ├── migrations-apply            • Fresh, upgrade, schema check (opt-in)
│   ├── openapi                     • oasdiff breaking check + changelog, vacuum lint (opt-in)
│   └── generated-code              • go generate drift check (opt-in)
│
├── status-check ─────────────────► Final validation (always runs)
│
├── release ──────────────────────► fortress-release.yml
│                                   • Tag-triggered only (v*)
│                                   • GoReleaser integration
│
└── completion-report ────────────► fortress-completion-report.yml
                                    • Statistics aggregation
                                    • Test analysis
                                    • Timing metrics
```

**Separately triggered:**

```
fortress-guardian.yml ─────────────► Guardian CI validation framework
                                     • Local CI reproduction
                                     • Scenario-based testing
```

</details>

<br/>

### 🚦 Quick Start

```bash
# Clone and setup
git clone https://github.com/mrz1836/go-fortress
cd go-fortress

# Install the pure Go toolchain
go install github.com/mrz1836/mage-x/cmd/magex@latest
go install github.com/mrz1836/go-pre-commit/cmd/go-pre-commit@latest

# Configure pre-commit hooks (17x faster than Python)
go-pre-commit install

# Create your own fortress
cp -r .github/workflows/fortress-* your-project/.github/workflows/
cp -r .github/env your-project/.github/
```

<br/>

## 📚 Documentation

> **Good to know:** As a CI workflow system, `go-fortress` leverages **14 external GitHub Actions**
> (official + security/coverage), integrates with **5+ external services** (Codecov, OSS Index,
> pkg.go.dev, Docker Hub, GitHub Pages), and downloads **pure Go tools** at runtime (MAGE-X ecosystem,
> security scanners). The Go code (primarily Guardian) has four direct dependencies: `testify` (tests),
> `actionlint` (workflow linting), `go-sarif` (SARIF reports), and `go.yaml.in/yaml/v4` (YAML parsing).

<br/>

<details>
<summary><strong><code>Repository Features</code></strong></summary>
<br/>

This repository includes 25+ built-in features covering CI/CD, security, code quality, developer experience, and community tooling.

**[View the full Repository Features list →](.github/docs/repository-features.md)**

</details>

<details>
<summary><strong><code>Library Deployment</code></strong></summary>
<br/>

This project uses [goreleaser](https://github.com/goreleaser/goreleaser) for streamlined binary and library deployment to GitHub. To get started, install it via:

```bash
brew install goreleaser
```

The release process is defined in the [.goreleaser.yml](.goreleaser.yml) configuration file.


Then create and push a new Git tag using:

```bash
magex version:bump push=true bump=patch branch=master
```

This process ensures consistent, repeatable releases with properly versioned artifacts and citation metadata.

</details>

<details>
<summary><strong><code>Pre-commit Hooks</code></strong></summary>
<br/>

Set up the Go-Pre-commit System to run the same formatting, linting, and tests defined in [pre-commit.md](.github/tech-conventions/pre-commit.md) before every commit:

```bash
go install github.com/mrz1836/go-pre-commit/cmd/go-pre-commit@latest
go-pre-commit install
```

The system is configured via the [modular env system](.github/env/README.md) and provides 17x faster execution than traditional Python-based pre-commit hooks. See the [complete documentation](http://github.com/mrz1836/go-pre-commit) for details.

</details>

<details>
<summary><strong><code>GitHub Workflows</code></strong></summary>
<br/>

All workflows are driven by modular configuration in [`.github/env/`](.github/env/README.md) — no YAML editing required.

**[View all workflows and the control center →](.github/docs/workflows.md)**

</details>

<details>
<summary><strong><code>Updating Dependencies</code></strong></summary>
<br/>

To update all dependencies (Go modules, linters, and related tools), run:

```bash
magex deps:update
```

This command ensures all dependencies are brought up to date in a single step, including Go modules and any tools managed by [MAGE-X](https://github.com/mrz1836/mage-x). It is the recommended way to keep your development environment and CI in sync with the latest versions.

</details>

<details>
<summary><strong><code>Build Commands</code></strong></summary>
<br/>

View all build commands

```bash script
magex help
```

</details>

<details>
<summary><strong><code>Fork PR Security</code></strong></summary>
<br/>

GoFortress automatically detects fork PRs and routes jobs safely:

**Fork-Safe Jobs** (always run):
- `paths-check` — Docs-only change detection
- `setup`, `warm-cache` — Infrastructure setup
- `code-quality`, `pre-commit` — Linting and formatting
- `benchmarks` — Performance testing
- `contract-checks` — Migration lint and apply checks, OpenAPI breaking check and lint, generated-code drift check (opt-in; no secrets at all)

**Fork-Unsafe Jobs** (skipped on forks):
- `security` — Requires `OSSI_TOKEN`, `GITLEAKS_LICENSE`
- `test-suite` coverage upload — Requires `CODECOV_TOKEN`
- `release` — Tag-triggered only

Fork contributors see a clear message in the workflow summary explaining which jobs ran and why some were skipped. Maintainers can manually trigger security scans after reviewing fork PRs.

</details>

<details>
<summary><strong><code>Dual Coverage Providers</code></strong></summary>
<br/>

Switch between coverage providers via `90-project.env`:

```bash
# Option 1: Internal go-coverage (default)
GO_COVERAGE_PROVIDER=internal

# Option 2: External Codecov (set in .github/env/90-project.env)
GO_COVERAGE_PROVIDER=codecov
CODECOV_TOKEN_REQUIRED=true
```

**Internal Provider (go-coverage):**
- Self-hosted GitHub Pages deployment
- 90-day history tracking
- SVG badge generation
- PR comments with coverage diff
- HTML reports with github-dark theme

**Codecov Provider:**
- External service integration
- Requires `CODECOV_TOKEN` secret
- Automatic PR annotations

</details>

<details>
<summary><strong><code>Coverage Threshold Enforcement</code></strong></summary>
<br/>

GoFortress enforces minimum coverage requirements in CI. Builds fail if coverage drops below the configured threshold.

```bash
# In .github/env/10-coverage.env or 90-project.env
GO_COVERAGE_THRESHOLD=65.0  # Minimum coverage percentage (0-100)
```

**How it works:**
1. Tests generate coverage data with configured exclusions applied
2. After coverage processing, the threshold is checked
3. If coverage < threshold, the build fails with actionable guidance

**Coverage Exclusions** (applied during test generation):
```bash
GO_COVERAGE_EXCLUDE_PATHS=test/,vendor/,testdata/  # Excluded directories
GO_COVERAGE_EXCLUDE_FILES=*_test.go,*.pb.go        # Excluded file patterns
GO_COVERAGE_EXCLUDE_TESTS=true                      # Exclude test files
GO_COVERAGE_EXCLUDE_GENERATED=true                  # Exclude generated code
```

**Disable threshold enforcement:**
```bash
GO_COVERAGE_THRESHOLD=0  # Set to 0 to disable
```

> **Note:** Exclusions are applied when generating coverage, not when checking the threshold. The threshold check uses the already-filtered coverage data.

</details>

<details>
<summary><strong><code>Benchmark Modes</code></strong></summary>
<br/>

Three benchmark execution modes via `BENCHMARK_MODE`:

| Mode | Duration | Use Case |
|------|----------|----------|
| `quick` | 50ms | Fast CI feedback |
| `normal` | 100ms | Default CI runs |
| `full` | 5s | Comprehensive analysis |

```bash
# In .github/env/00-core.env or 90-project.env
BENCHMARK_MODE=quick  # Fast CI
BENCHMARK_MODE=full   # Detailed benchmarks
```

Benchmarks are **non-blocking** — failures won't fail the pipeline. Results include ns/op, B/op, and allocs/op metrics with 7-day artifact retention.

</details>

<details>
<summary><strong><code>Redis Service Configuration</code></strong></summary>
<br/>

Optional Redis service containers for tests and benchmarks:

```bash
# In .github/env/20-redis.env or 90-project.env
REDIS_SERVICE_MODE=auto    # Auto-detect from go.mod
REDIS_SERVICE_MODE=always  # Always start Redis
REDIS_SERVICE_MODE=never   # Never start Redis (default)

REDIS_IMAGE=redis:<tag>@sha256:<digest>  # Image, pinned by tag and digest
REDIS_PORT=6379                          # Connection port
```

**Image**: the test, benchmark, and Guardian jobs start Redis from `REDIS_IMAGE`, which `20-redis.env` pins by tag and `@sha256:` digest; go-broadcast keeps that pin current on its release track (same major version and variant). To run another image, override `REDIS_IMAGE` in `90-project.env` with a digest-pinned reference, using the multi-platform index digest from `docker buildx imagetools inspect redis:<tag>`. Setup validates the reference, fails on an invalid one while Redis is on, and warns when it has no digest. `REDIS_VERSION` is deprecated: only when `REDIS_IMAGE` is empty does setup fall back to the floating `redis:<REDIS_VERSION>` tag, with a warning that it is not pinned; while `REDIS_IMAGE` is set, a `REDIS_VERSION` override is ignored with a warning. When Redis is off, the jobs run an idle busybox placeholder, also pinned by tag and digest, in its service slot.

**Auto-detection** reads the `require` entries (single-line and block form, direct and `// indirect`) of every `go.mod` in the repository, including nested modules, and enables Redis when one of them is a known Redis client:
- any module under `github.com/redis/` (e.g. `github.com/redis/go-redis/v9`, `github.com/redis/rueidis`)
- any module under `github.com/go-redis/` (e.g. `github.com/go-redis/redis/v8`)
- `github.com/gomodule/redigo`
- `github.com/garyburd/redigo`

`go.mod` files under `vendor/`, `third_party/`, and `.github/ci-tester/fixtures/` are ignored. When nothing matches, `ENABLE_REDIS_SERVICE` decides.

**Health checks** are configurable:
```bash
REDIS_HEALTH_CHECK_RETRIES=10
REDIS_HEALTH_CHECK_INTERVAL=10
REDIS_HEALTH_CHECK_TIMEOUT=5
```

The Redis container is a job-level service, so the runner pulls its image before any step runs; there is no step-level image cache. `REDIS_CACHE_FORCE_PULL` is deprecated and ignored (setting it to `true` only logs a notice).

</details>

<details>
<summary><strong><code>PostgreSQL Service Configuration</code></strong></summary>
<br/>

Optional PostgreSQL service container for tests and benchmarks (off by default; requires MAGE-X v1.32.0+):

```bash
# In .github/env/90-project.env (defaults live in .github/env/20-postgres.env)
ENABLE_POSTGRES_SERVICE=true
MAGE_X_POSTGRES_EXTENSIONS=pgcrypto,citext      # Created before tests run
MAGE_X_POSTGRES_INIT_SQL=testdata/schema.sql    # Run after the extensions
```

When enabled, the test-matrix and benchmark jobs start a `postgres` service from `MAGE_X_POSTGRES_IMAGE` (one version, pinned by tag and digest in `20-postgres.env` and kept current by go-broadcast; override the image to change it) with its data directory on tmpfs. A setup step runs `magex postgres:setup`, which waits for the server, creates the extensions, runs the init SQL, and exports the connection URL for the tests:

```bash
DATABASE_URL=postgres://test:test@127.0.0.1:5432/test?sslmode=disable
```

The database, user, password, host port, initdb arguments, URL variable name (`MAGE_X_POSTGRES_URL_ENV`), and health checks (`MAGE_X_POSTGRES_HEALTH_*`, whole seconds or Go durations such as `500ms`) are configurable. Setup checks them by the rules MAGE-X applies, and fails on an invalid value only when a job starts the service. The `test` password is a fixed credential for a throwaway CI database, not a secret. Service containers only run on Linux runners. When disabled, the jobs run only an idle placeholder container in the service slot.

Locally, `magex postgres:test` starts the same database, runs the tests with the URL set, and removes it; `eval "$(magex postgres:up)"` and `magex postgres:down` cover a longer session.

**[Read the Database and Contract Checks guide →](.github/docs/database-checks.md#postgresql-service)**

</details>

<details>
<summary><strong><code>Contract Checks (Database Migrations)</code></strong></summary>
<br/>

Optional checks for PostgreSQL schema migrations, run by the `contract-checks` job (`fortress-contract-checks.yml`; off by default; requires MAGE-X v1.32.0+):

```bash
# In .github/env/90-project.env (defaults live in .github/env/10-migrations.env)
ENABLE_MIGRATION_LINT=true                        # magex migrations:lint (squawk)
ENABLE_MIGRATION_APPLY_CHECK=true                 # magex migrations:apply
MAGE_X_MIGRATION_PATHS=db/migrations/**/*.sql     # Comma-separated globs
# Required by the apply check (single-quote command values; a comment never follows them)
MAGE_X_MIGRATE_COMMAND='go run ./cmd/migrate'
```

- **Migration lint** runs [squawk](https://github.com/sbdchd/squawk), downloaded by MAGE-X at a pinned version and verified against pinned SHA-256 digests, on the migrations changed against the pull request base (`MAGE_X_MIGRATION_LINT_CHANGED_ONLY=false` lints them all). It fails on statements that are unsafe on a live database, such as `CREATE INDEX` without `CONCURRENTLY` or a column type change, and reports each finding as an annotation titled `squawk/<rule>`. Tag pushes skip it with a notice: a new tag has no comparison base, and the pull request already linted its migrations.
- **Migration apply check** starts a PostgreSQL service from the `20-postgres.env` settings (no need for `ENABLE_POSTGRES_SERVICE`) and runs `MAGE_X_MIGRATE_COMMAND`, which gets the scratch database URL in `DATABASE_URL`, in three phases: on a fresh database; as an upgrade from the latest release tag below `HEAD` (`MAGE_X_MIGRATE_BASE_REF` overrides the starting point); and a `pg_dump --schema-only` comparison of the two databases (`MAGE_X_MIGRATE_SCHEMA_COMPARE`), which catches edits to migrations that were already released. Each run of the command must add tables to its scratch database, which proves it used the URL. It needs a Linux `PRIMARY_RUNNER`. To pass the URL as an argument, single-quote the setting so it expands when the command runs, not when the env files load: `MAGE_X_MIGRATE_COMMAND='migrate -path db/migrations -database ${DATABASE_URL} up'`. The job installs only Go and MAGE-X, so in CI run such a CLI through `go run <module>@<version>`.

The job takes no secrets and has read-only access, so it also runs on fork pull requests. With both switches off it is skipped and the rest of the pipeline is unchanged; when it runs, a failure blocks the `🎯 All Tests Passed` check.

**[Read the Database and Contract Checks guide →](.github/docs/database-checks.md#migration-checks)**

</details>

<details>
<summary><strong><code>Contract Checks (OpenAPI)</code></strong></summary>
<br/>

Optional checks for OpenAPI specs, run by the `openapi` job of the same `contract-checks` workflow (off by default; requires MAGE-X v1.32.0+):

```bash
# In .github/env/90-project.env (defaults live in .github/env/10-openapi.env)
ENABLE_OPENAPI_BREAKING_CHECK=true                             # magex openapi:breaking, then openapi:changelog (oasdiff)
ENABLE_OPENAPI_LINT=true                                       # magex openapi:lint (vacuum)
MAGE_X_OPENAPI_SPECS=api/**/*.yaml,api/**/*.yml,api/**/*.json  # Comma-separated globs
```

- **Breaking-change check** compares every spec with the pull request base (`MAGE_X_OPENAPI_BASE=last-tag` compares with the latest release tag instead) using [oasdiff](https://github.com/oasdiff/oasdiff) and fails on breaking changes, such as a removed required response property or a changed property type. A breaking change passes, as a warning annotation that names the rule, when the base `info.version` is below 1.0.0, when `info.version` gains a major version, when its path family gains a higher `/vN` version, or when `.oasdiff-ignore` lists it (each rule has its own `MAGE_X_OPENAPI_ALLOW_BREAKING_*` or `MAGE_X_OPENAPI_IGNORE_FILE` setting). The oasdiff changelog then goes to the job summary, also when the check failed. The job checks out the full history, since a pull request run fails when the base is missing; oasdiff runs in a worktree of the base, so only the base's oasdiff configuration (`.oasdiff.*`, or the legacy `oasdiff.*`) applies; the allow rules, ignore file, and ruleset come from the pull request, so protect them with `CODEOWNERS`.
- **Lint** runs [vacuum](https://github.com/daveshanley/vacuum) with the repository's `.vacuum.yaml` or `.spectral.yaml` ruleset, or vacuum's recommended rules, and fails on findings at or above `MAGE_X_OPENAPI_LINT_FAIL_SEVERITY` (`error` by default).

MAGE-X installs both tools with `go install` at the pinned `MAGE_X_OASDIFF_VERSION` and `MAGE_X_VACUUM_VERSION`, and the job caches them. Like the migration checks, the job takes no secrets, runs on fork pull requests, is skipped while both switches are off, and blocks the `🎯 All Tests Passed` check when it fails.

**[Read the Database and Contract Checks guide →](.github/docs/database-checks.md#openapi-checks)** (including what each allow rule permits)

</details>

<details>
<summary><strong><code>Contract Checks (Generated Code)</code></strong></summary>
<br/>

An optional check that committed generated code is up to date, run by the `generated-code` job of the same `contract-checks` workflow (off by default; requires MAGE-X v1.32.0+):

```bash
# In .github/env/90-project.env (defaults live in .github/env/10-generate.env)
ENABLE_GENERATED_CODE_CHECK=true                  # magex generate:check
# go generate in every module (the default; single-quote command values)
MAGE_X_GENERATE_COMMAND='magex generate'
```

`magex generate:check` runs the generation command on the clean checkout and fails when it changes, adds, or deletes any file, with an annotation on each out-of-date file and the diff in the log and step summary. Run `magex generate` and commit the result to fix it. Pin generators as go.mod `tool` directives (`//go:generate go tool stringer ...`); `MAGE_X_GENERATE_TOOLS` lists `module@vX.Y.Z` generators (exact versions only) that MAGE-X installs and caches instead.

**[Read the Database and Contract Checks guide →](.github/docs/database-checks.md#generated-code-check)**

</details>

<details>
<summary><strong><code>Multi-Module Support</code></strong></summary>
<br/>

Enable `go.work` workspace testing for monorepos:

```bash
# In .github/env/00-core.env or 90-project.env
ENABLE_MULTI_MODULE_TESTING=true
GO_SUM_FILE=go.sum  # Or path to specific module
```

When enabled:
- Tests run from repository root
- All modules in `go.work` are included
- Coverage aggregated across modules
- Matrix testing applies to all modules

</details>

<details>
<summary><strong><code>Completion Report Analytics</code></strong></summary>
<br/>

Automatic workflow analytics when `ENABLE_COMPLETION_REPORT=true`:

**Statistics Collected:**
- Cache hit/miss rates per job
- Benchmark performance metrics
- Coverage percentages and trends
- Lines of code analysis

**Timing Analysis:**
- Per-job execution duration
- Bottleneck identification
- Parallel vs sequential breakdown

**Report Generation:**
- `fortress-completion-report.yml` — Single workflow with named steps for statistics aggregation, test analysis, and final assembly

Reports appear in the GitHub Actions workflow summary with expandable sections.

</details>

<br/>

## 🛠️ Code Standards
Read more about this Go project's [code standards](.github/CODE_STANDARDS.md).

<br/>

## 🤖 AI Usage & Assistant Guidelines
Read the [AI Usage & Assistant Guidelines](.github/tech-conventions/ai-compliance.md) for details on how AI is used in this project and how to interact with the AI assistants.

<br/>

## 👥 Maintainers
| [<img src="https://github.com/mrz1836.png" height="50" width="50" alt="MrZ" />](https://github.com/mrz1836) |
|:-----------------------------------------------------------------------------------------------------------:|
|                                      [MrZ](https://github.com/mrz1836)                                      |

<br/>

## 🤝 Contributing
View the [contributing guidelines](.github/CONTRIBUTING.md) and please follow the [code of conduct](.github/CODE_OF_CONDUCT.md).

### How can I help?
All kinds of contributions are welcome :raised_hands:!
The most basic way to show your support is to star :star2: the project, or to raise issues :speech_balloon:.
You can also support this project by [becoming a sponsor on GitHub](https://github.com/sponsors/mrz1836) :clap:
or by making a [**bitcoin donation**](https://mrz1818.com/?tab=tips&utm_source=github&utm_medium=sponsor-link&utm_campaign=go-fortress&utm_term=go-fortress&utm_content=go-fortress) to ensure this journey continues indefinitely! :rocket:

[![Stars](https://img.shields.io/github/stars/mrz1836/go-fortress?label=Please%20like%20us&style=social&v=1)](https://github.com/mrz1836/go-fortress/stargazers)

<br/>

## 📝 License

[![License](https://img.shields.io/github/license/mrz1836/go-fortress.svg?style=flat&v=1)](LICENSE)
