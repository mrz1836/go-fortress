// Package guardian provides a CI validation framework for GitHub Actions workflows.
//
// Fortress Guardian enables local reproduction of CI failures via nektos/act,
// performs static validation using actionlint, enforces security policies as Go code,
// and integrates with MAGE-X through the ci: command namespace.
//
// # Quick Start
//
// Create a Guardian instance with default configuration:
//
//	g, err := guardian.New(ctx, guardian.DefaultConfig())
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Run static validation (no Docker required):
//
//	results, err := g.RunStatic(ctx)
//
// Run comprehensive verification:
//
//	report, err := g.RunVerify(ctx)
package guardian

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mrz1836/go-fortress/guardian/policy"
	"github.com/mrz1836/go-fortress/guardian/reporter"
	"github.com/mrz1836/go-fortress/guardian/runner"
	"github.com/mrz1836/go-fortress/guardian/scenarios"
	"github.com/mrz1836/go-fortress/guardian/validator"
)

// Version is the Guardian version.
const Version = "1.0.0"

// Sentinel errors for Guardian operations.
var (
	// ErrScenarioNotFound is returned when a requested scenario ID does not exist.
	ErrScenarioNotFound = errors.New("scenario not found")
	// ErrRunnerNotAvailable is returned when the runner is not available (e.g., Docker not running).
	ErrRunnerNotAvailable = errors.New("runner not available: Docker may not be running")
)

// Guardian is the main entry point for CI validation.
type Guardian struct {
	config      *Config
	validators  *validator.Registry
	runner      runner.Runner
	runnerError string // Stores the reason if runner initialization failed
	policy      *policy.Engine
	reporters   *reporter.Registry
	scenarios   *scenarios.Registry
	redactor    *runner.Redactor // Masks secrets and local paths in act output tails
	log         io.Writer        // Progress messages during a run (retries); os.Stderr when nil
}

// ScenarioOptions configures single scenario execution.
type ScenarioOptions struct {
	Verbose       bool
	KeepContainer bool
	Timeout       time.Duration
}

// ScenarioFilter configures scenario listing.
type ScenarioFilter struct {
	Category        string
	Tags            []string
	IncludeDisabled bool
}

// New creates a Guardian instance with the given configuration.
func New(ctx context.Context, cfg *Config) (*Guardian, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	g := &Guardian{
		config:     cfg,
		validators: validator.NewRegistry(),
		reporters:  reporter.NewRegistry(),
		scenarios:  scenarios.NewRegistry(),
		redactor:   newOutputRedactor(),
		log:        os.Stderr,
	}

	// Initialize policy engine
	policyEngine, err := policy.NewEngine()
	if err != nil {
		return nil, fmt.Errorf("creating policy engine: %w", err)
	}

	g.policy = policyEngine

	// Load policy exceptions if config file exists
	if cfg.ExceptionsFile != "" {
		if loadErr := g.policy.LoadExceptions(ctx, cfg.ExceptionsFile); loadErr != nil {
			// Non-fatal: exceptions file may not exist yet
			_ = loadErr
		}
	}

	// Initialize runner (may fail if Docker unavailable)
	r, err := runner.NewActRunner(cfg.ActPath)
	if err != nil {
		// Runner initialization failure is non-fatal; static validation still works
		g.runner = nil
		g.runnerError = err.Error()
	} else {
		g.runner = r
	}

	// Register default validators
	g.registerDefaultValidators()

	// Register default reporters
	g.registerDefaultReporters()

	// Register default scenarios
	g.registerDefaultScenarios()

	return g, nil
}

// RunStatic performs static validation only (no Docker required).
// Returns findings from all validators and policy checks.
// Target execution time: < 5 seconds.
func (g *Guardian) RunStatic(ctx context.Context) (*reporter.StaticResults, error) {
	start := time.Now()

	results := &reporter.StaticResults{
		Findings:      []validator.Finding{},
		ValidatorsRun: []string{},
	}

	// Find all workflow files
	workflows, err := g.findWorkflows()
	if err != nil {
		return nil, fmt.Errorf("finding workflows: %w", err)
	}

	// Run all validators on each workflow
	for _, wf := range workflows {
		findings, err := g.validators.ValidateAll(ctx, wf)
		if err != nil {
			return nil, fmt.Errorf("validating %s: %w", wf, err)
		}

		results.Findings = append(results.Findings, findings...)
	}

	// Record which validators ran
	for _, v := range g.validators.All() {
		results.ValidatorsRun = append(results.ValidatorsRun, v.Name())
	}

	// Run policy checks
	for _, wf := range workflows {
		workflow, err := policy.ParseWorkflow(wf)
		if err != nil {
			// Skip files that can't be parsed as workflows
			continue
		}

		policyFindings, err := g.policy.Evaluate(ctx, workflow)
		if err != nil {
			return nil, fmt.Errorf("evaluating policies for %s: %w", wf, err)
		}

		results.Findings = append(results.Findings, policyFindings...)
	}

	results.Duration = time.Since(start)

	return results, nil
}

// RunTest executes quick validation scenarios.
// Includes static validation plus fast failure scenarios.
// Target execution time: < 60 seconds.
func (g *Guardian) RunTest(ctx context.Context) (*reporter.Report, error) {
	start := time.Now()

	report := &reporter.Report{
		Version:   Version,
		StartTime: start,
		Mode:      reporter.ModeTest,
	}

	// Run static validation first
	staticResults, err := g.RunStatic(ctx)
	if err != nil {
		return nil, fmt.Errorf("static validation: %w", err)
	}

	report.StaticResults = staticResults

	// Track runner status (for test mode, we only look at fast scenarios)
	fastScenarios := g.scenarios.ByTags([]string{"fast"})
	runnerStatus := &reporter.RunnerStatus{
		RegisteredCount: len(fastScenarios),
		ExecutedCount:   0,
	}

	// Run fast scenarios if runner is available
	if g.runner == nil {
		runnerStatus.Available = false
		runnerStatus.UnavailableMsg = g.runnerError
	} else if err := g.runner.CheckAvailable(ctx); err != nil {
		runnerStatus.Available = false
		runnerStatus.UnavailableMsg = err.Error()
	} else {
		runnerStatus.Available = true

		scenarioResults, err := g.executeScenarios(ctx, fastScenarios)
		if err != nil {
			return nil, fmt.Errorf("executing scenarios: %w", err)
		}

		report.ScenarioResults = scenarioResults
		runnerStatus.ExecutedCount = len(scenarioResults)
	}

	report.RunnerStatus = runnerStatus
	report.EndTime = time.Now()
	report.Duration = report.EndTime.Sub(report.StartTime)
	report.Summary = g.calculateSummary(report)

	return report, nil
}

// RunVerify executes comprehensive validation.
// Includes all scenarios for pre-merge verification.
// Target execution time: < 5 minutes.
func (g *Guardian) RunVerify(ctx context.Context) (*reporter.Report, error) {
	start := time.Now()

	report := &reporter.Report{
		Version:   Version,
		StartTime: start,
		Mode:      reporter.ModeVerify,
	}

	// Run static validation first
	staticResults, err := g.RunStatic(ctx)
	if err != nil {
		return nil, fmt.Errorf("static validation: %w", err)
	}

	report.StaticResults = staticResults

	// Track runner status
	allScenarios := g.scenarios.All()
	runnerStatus := &reporter.RunnerStatus{
		RegisteredCount: len(allScenarios),
		ExecutedCount:   0,
	}

	// Run all scenarios if runner is available
	if g.runner == nil {
		runnerStatus.Available = false
		runnerStatus.UnavailableMsg = g.runnerError
	} else if err := g.runner.CheckAvailable(ctx); err != nil {
		runnerStatus.Available = false
		runnerStatus.UnavailableMsg = err.Error()
	} else {
		runnerStatus.Available = true

		scenarioResults, err := g.executeScenarios(ctx, allScenarios)
		if err != nil {
			return nil, fmt.Errorf("executing scenarios: %w", err)
		}

		report.ScenarioResults = scenarioResults
		runnerStatus.ExecutedCount = len(scenarioResults)
	}

	report.RunnerStatus = runnerStatus
	report.EndTime = time.Now()
	report.Duration = report.EndTime.Sub(report.StartTime)
	report.Summary = g.calculateSummary(report)

	return report, nil
}

// RunScenario executes a single scenario by ID.
// Used for debugging specific CI behaviors.
func (g *Guardian) RunScenario(ctx context.Context, id string, opts ScenarioOptions) (*reporter.ScenarioResult, error) {
	scenario, ok := g.scenarios.Get(id)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrScenarioNotFound, id)
	}

	if g.runner == nil {
		return nil, ErrRunnerNotAvailable
	}

	if err := g.runner.CheckAvailable(ctx); err != nil {
		return nil, fmt.Errorf("runner not available: %w", err)
	}

	return g.executeScenario(ctx, scenario, opts, 0)
}

// ListScenarios returns all available scenarios.
// Supports filtering by category or tags.
func (g *Guardian) ListScenarios(_ context.Context, filter ScenarioFilter) ([]scenarios.Info, error) {
	var result []scenarios.Info

	allScenarios := g.scenarios.All()

	for _, s := range allScenarios {
		// Apply category filter
		if filter.Category != "" && string(s.Category) != filter.Category {
			continue
		}

		// Apply tag filter
		if len(filter.Tags) > 0 && !hasAllTags(s.Tags, filter.Tags) {
			continue
		}

		result = append(result, scenarios.Info{
			ID:             s.ID,
			Category:       string(s.Category),
			Description:    s.Description,
			ExpectedStatus: string(s.Expected.Status),
			Tags:           s.Tags,
		})
	}

	return result, nil
}

// registerDefaultValidators sets up the standard validators.
func (g *Guardian) registerDefaultValidators() {
	// Actionlint validator
	g.validators.Register(validator.NewActionlintValidator(g.config.ActionlintPath))

	// Schema validator for action.yml files
	g.validators.Register(validator.NewSchemaValidator())

	// Deprecation validator
	g.validators.Register(validator.NewDeprecationValidator())

	// Env validator for .env.base files
	g.validators.Register(validator.NewEnvValidator())
}

// registerDefaultReporters sets up the standard reporters.
func (g *Guardian) registerDefaultReporters() {
	g.reporters.Register(reporter.NewTerminalReporter())
	g.reporters.Register(reporter.NewJSONLReporter())
	g.reporters.Register(reporter.NewSARIFReporter())
	g.reporters.Register(reporter.NewAnnotationsReporter())
}

// registerDefaultScenarios sets up the built-in test scenarios.
func (g *Guardian) registerDefaultScenarios() {
	scenarios.RegisterAll(g.scenarios)
}

// findWorkflows returns all workflow files in the configured directory.
func (g *Guardian) findWorkflows() ([]string, error) {
	return validator.FindWorkflowFiles(g.config.WorkflowsDir)
}

// executeScenarios runs multiple scenarios with parallelism control.
// When ParallelScenarios > 1, scenarios run concurrently using a worker pool.
func (g *Guardian) executeScenarios(ctx context.Context, scenarioList []*scenarios.Scenario) ([]reporter.ScenarioResult, error) {
	if len(scenarioList) == 0 {
		return []reporter.ScenarioResult{}, nil
	}

	// Sequential fallback for single scenario or parallelism disabled
	if g.config.ParallelScenarios <= 1 || len(scenarioList) == 1 {
		return g.executeScenariosSequential(ctx, scenarioList)
	}

	return g.executeScenariosParallel(ctx, scenarioList)
}

// executeScenariosSequential runs scenarios one at a time.
func (g *Guardian) executeScenariosSequential(ctx context.Context, scenarioList []*scenarios.Scenario) ([]reporter.ScenarioResult, error) {
	results := make([]reporter.ScenarioResult, 0, len(scenarioList))

	for _, s := range scenarioList {
		select {
		case <-ctx.Done():
			// Context canceled, skip remaining scenarios
			for _, remaining := range scenarioList[len(results):] {
				results = append(results, reporter.ScenarioResult{
					ScenarioID: remaining.ID,
					Status:     reporter.ResultSkip,
					Error:      "context canceled",
				})
			}

			return results, ctx.Err()
		default:
		}

		result, err := g.executeScenario(ctx, s, ScenarioOptions{}, 0)
		if err != nil {
			// Record error but continue with other scenarios
			results = append(results, reporter.ScenarioResult{
				ScenarioID: s.ID,
				Status:     reporter.ResultError,
				Error:      err.Error(),
			})

			continue
		}

		results = append(results, *result)
	}

	return results, nil
}

// executeScenariosParallel runs scenarios concurrently using a worker pool.
// Results are collected and returned in the same order as the input scenarios.
// Scenarios that share a fixture or an act job container name are serialized
// (see scenarioLocks), and each worker gives act its own action cache directory.
func (g *Guardian) executeScenariosParallel(ctx context.Context, scenarioList []*scenarios.Scenario) ([]reporter.ScenarioResult, error) {
	type indexedResult struct {
		index  int
		result reporter.ScenarioResult
	}

	locks := newScenarioLocks(scenarioList)

	// Create work channel and results channel
	work := make(chan struct {
		index    int
		scenario *scenarios.Scenario
	}, len(scenarioList))
	results := make(chan indexedResult, len(scenarioList))

	// Determine worker count (don't exceed scenario count)
	workerCount := g.config.ParallelScenarios
	if workerCount > len(scenarioList) {
		workerCount = len(scenarioList)
	}

	// Create a child context for workers
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Start worker pool
	for worker := 0; worker < workerCount; worker++ {
		go func() {
			for item := range work {
				select {
				case <-workerCtx.Done():
					results <- indexedResult{
						index: item.index,
						result: reporter.ScenarioResult{
							ScenarioID: item.scenario.ID,
							Status:     reporter.ResultSkip,
							Error:      "context canceled",
						},
					}

					continue
				default:
				}

				// Wait until no running scenario shares this one's fixture or act container names
				unlock := locks.lock(item.scenario)
				result, err := g.executeScenario(workerCtx, item.scenario, ScenarioOptions{}, worker)
				unlock()
				if err != nil {
					results <- indexedResult{
						index: item.index,
						result: reporter.ScenarioResult{
							ScenarioID: item.scenario.ID,
							Status:     reporter.ResultError,
							Error:      err.Error(),
						},
					}

					continue
				}

				results <- indexedResult{
					index:  item.index,
					result: *result,
				}
			}
		}()
	}

	// Send work to workers
	for i, s := range scenarioList {
		work <- struct {
			index    int
			scenario *scenarios.Scenario
		}{index: i, scenario: s}
	}
	close(work)

	// Collect results in order
	orderedResults := make([]reporter.ScenarioResult, len(scenarioList))
	for i := 0; i < len(scenarioList); i++ {
		r := <-results
		orderedResults[r.index] = r.result
	}

	return orderedResults, nil
}

// executeScenario runs a scenario for a worker (0-based) and retries it, up to
// FlakeRetries times, only when an attempt failed while act was still preparing
// the job: no job step started and act's output matches a known act or Docker
// start-up failure (see startupFailureReason). Each retry is logged with its
// reason and the failed attempt's output, and recorded in the result. The total
// time across attempts is bounded by the scenario timeout.
func (g *Guardian) executeScenario(ctx context.Context, s *scenarios.Scenario, opts ScenarioOptions, worker int) (*reporter.ScenarioResult, error) {
	timeout := s.Timeout
	if opts.Timeout > 0 {
		timeout = opts.Timeout
	}

	if timeout == 0 {
		timeout = g.config.ScenarioTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	runOpts := runner.RunOptions{
		WorkingDir:      s.FixturePath,
		WorkflowFile:    s.Workflow,
		Job:             s.Job,
		EventFile:       s.EventFile,
		Timeout:         timeout,
		Verbose:         opts.Verbose,
		KeepContainer:   opts.KeepContainer,
		ActionCachePath: g.actionCachePath(worker),
	}

	result := g.executeScenarioOnce(ctx, s, runOpts)

	var retries []reporter.RetryRecord

	for attempt := 1; attempt <= g.config.FlakeRetries; attempt++ {
		reason, ok := startupFailureReason(result)
		if !ok {
			break
		}

		retry := reporter.RetryRecord{
			Attempt:    attempt,
			Reason:     reason,
			Duration:   result.Duration,
			OutputTail: result.OutputTail,
		}
		retries = append(retries, retry)
		g.logRetry(s.ID, &retry)

		// Brief backoff between attempts. Wakes early if the parent ctx is canceled
		// or the per-scenario timeout fires.
		if g.config.FlakeRetryBackoff > 0 {
			select {
			case <-ctx.Done():
				result.Retries = retries
				return result, nil
			case <-time.After(g.config.FlakeRetryBackoff):
			}
		}

		result = g.executeScenarioOnce(ctx, s, runOpts)

		if result.Status == reporter.ResultPass {
			_, _ = fmt.Fprintf(g.logWriter(), "  [RETRY-PASS] %s passed on attempt %d\n", s.ID, attempt+1)
		} else {
			_, _ = fmt.Fprintf(g.logWriter(), "  [RETRY-FAIL] %s failed again on attempt %d\n", s.ID, attempt+1)
		}
	}

	result.Retries = retries

	return result, nil
}

// startupFailureReason reports why an attempt may be retried: it failed with a
// non-zero act exit code, no job step started, and act's output matches a known
// act or Docker start-up failure (runner.ClassifyStartupFailure). A failure
// after any step started, including every assertion a scenario makes, is
// never retried.
func startupFailureReason(result *reporter.ScenarioResult) (string, bool) {
	if result.Status != reporter.ResultFail || result.ExitCode == 0 {
		return "", false
	}

	return runner.ClassifyStartupFailure(result.Output)
}

// logRetry writes a retry notice, with the failed attempt's act output tail,
// to the Guardian log.
func (g *Guardian) logRetry(id string, retry *reporter.RetryRecord) {
	w := g.logWriter()

	_, _ = fmt.Fprintf(w, "  [RETRY %d/%d] %s attempt %d failed in %v: %s; retrying\n",
		retry.Attempt, g.config.FlakeRetries, id, retry.Attempt, retry.Duration, retry.Reason)

	if retry.OutputTail == "" {
		_, _ = fmt.Fprintf(w, "      act printed no output\n")
		return
	}

	_, _ = fmt.Fprintf(w, "      act output (tail):\n")

	for _, line := range strings.Split(retry.OutputTail, "\n") {
		_, _ = fmt.Fprintf(w, "        | %s\n", line)
	}
}

// logWriter returns where run progress messages go: the configured writer, or
// os.Stderr.
func (g *Guardian) logWriter() io.Writer {
	if g.log != nil {
		return g.log
	}

	return os.Stderr
}

// executeScenarioOnce runs a single attempt and validates the result.
// Runner errors are captured into the result (Status=ResultError) so the
// retry wrapper sees a consistent return shape.
func (g *Guardian) executeScenarioOnce(ctx context.Context, s *scenarios.Scenario, runOpts runner.RunOptions) *reporter.ScenarioResult {
	start := time.Now()
	runResult, err := g.runner.Run(ctx, runOpts)
	duration := time.Since(start)

	result := &reporter.ScenarioResult{
		ScenarioID: s.ID,
		Duration:   duration,
	}

	if err != nil {
		result.Status = reporter.ResultError
		result.Error = err.Error()

		return result
	}

	result.ExitCode = runResult.ExitCode
	result.Output = runResult.Output

	// Validate against expected results
	result.Status, result.MatchedPatterns, result.MissingPatterns = s.Validate(runResult)

	// Keep the end of act's output for anything that did not pass: it is the only
	// record of why act or the job failed. Passing scenarios stay quiet.
	if result.Status != reporter.ResultPass {
		result.OutputTail = runner.OutputTail(g.redactor.Redact(runResult.Output),
			runner.DefaultTailLines, runner.DefaultTailBytes)
	}

	return result
}

// actionCachePath returns the act action cache directory for a scenario worker
// (0-based): <ActionCacheDir>/worker-<n>, n being 1-based. act updates its action
// clones in place on every run with no lock across processes, so each worker
// keeps its own copies and two act runs never touch the same clone at once.
func (g *Guardian) actionCachePath(worker int) string {
	base := g.config.ActionCacheDir
	if base == "" {
		base = defaultActionCacheDir()
	}

	return filepath.Join(base, fmt.Sprintf("worker-%d", worker+1))
}

// defaultActionCacheDir is the base for the per-worker act action caches when
// none is configured: fortress-guardian/act-actions in the user cache directory,
// or in the temporary directory when there is no user cache directory.
func defaultActionCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}

	return filepath.Join(dir, "fortress-guardian", "act-actions")
}

// newOutputRedactor builds the Redactor for act output from the process
// environment, the home directory, and the working directory (the repository
// root when Guardian runs through magex). A directory that cannot be determined
// is simply not shortened.
func newOutputRedactor() *runner.Redactor {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	wd, err := os.Getwd()
	if err != nil {
		wd = ""
	}

	return runner.NewRedactor(os.Environ(), home, wd)
}

// calculateSummary computes aggregate statistics for a report.
func (g *Guardian) calculateSummary(report *reporter.Report) reporter.ReportSummary {
	summary := reporter.ReportSummary{
		FindingsByLevel: make(map[validator.Severity]int),
	}

	// Count findings
	if report.StaticResults != nil {
		summary.TotalFindings = len(report.StaticResults.Findings)

		for _, f := range report.StaticResults.Findings {
			summary.FindingsByLevel[f.Severity]++
		}
	}

	// Count scenarios
	summary.TotalScenarios = len(report.ScenarioResults)

	for _, r := range report.ScenarioResults {
		switch r.Status {
		case reporter.ResultPass:
			summary.PassedScenarios++
		case reporter.ResultFail:
			summary.FailedScenarios++
		case reporter.ResultSkip:
			summary.SkippedScenarios++
		case reporter.ResultError:
			summary.ErrorScenarios++
		}

		if len(r.Retries) > 0 {
			summary.RetriedScenarios++
			summary.Retries += len(r.Retries)
		}
	}

	return summary
}

// hasAllTags checks if the scenario has all required tags.
func hasAllTags(scenarioTags, requiredTags []string) bool {
	tagSet := make(map[string]bool)

	for _, t := range scenarioTags {
		tagSet[t] = true
	}

	for _, t := range requiredTags {
		if !tagSet[t] {
			return false
		}
	}

	return true
}
