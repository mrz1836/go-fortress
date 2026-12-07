package guardian

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-fortress/guardian/reporter"
	"github.com/mrz1836/go-fortress/guardian/runner"
	"github.com/mrz1836/go-fortress/guardian/scenarios"
)

// errRunnerBroken is returned by a runner that cannot start act at all.
var errRunnerBroken = errors.New("act binary not found")

// sequencedRunner returns a different RunResult per call, in order, repeating
// the last one. Used to simulate "first attempt fails, second attempt passes".
type sequencedRunner struct {
	mu      sync.Mutex
	results []*runner.RunResult
	delays  []time.Duration
	err     error
	callIdx int32
}

func (s *sequencedRunner) Run(_ context.Context, _ runner.RunOptions) (*runner.RunResult, error) {
	n := int(atomic.AddInt32(&s.callIdx, 1)) - 1
	if s.err != nil {
		return nil, s.err
	}

	if n >= len(s.results) {
		n = len(s.results) - 1
	}

	s.mu.Lock()
	delay := time.Duration(0)
	if n < len(s.delays) {
		delay = s.delays[n]
	}
	result := s.results[n]
	s.mu.Unlock()

	if delay > 0 {
		time.Sleep(delay)
	}

	return result, nil
}

func (s *sequencedRunner) CheckAvailable(_ context.Context) error { return nil }

// retryGuardian wires up a Guardian with the given runner and retry count, no
// backoff, and a captured log.
func retryGuardian(r runner.Runner, retries int) (*Guardian, *bytes.Buffer) {
	cfg := DefaultConfig()
	cfg.ParallelScenarios = 1
	cfg.ScenarioTimeout = 5 * time.Second
	cfg.FlakeRetries = retries
	cfg.FlakeRetryBackoff = 0 // no wait in tests

	logBuf := &bytes.Buffer{}

	return &Guardian{
		config:    cfg,
		runner:    r,
		scenarios: scenarios.NewRegistry(),
		reporters: reporter.NewRegistry(),
		log:       logBuf,
	}, logBuf
}

// expectFailureScenario expects the workflow to fail and print "needle".
func expectFailureScenario() *scenarios.Scenario {
	return &scenarios.Scenario{
		ID:          "FLAKE-001",
		Category:    scenarios.CategoryQuality,
		FixturePath: "fixture-flake",
		Expected: scenarios.ExpectedResult{
			Status:      scenarios.StatusFailure,
			LogPatterns: []string{"needle"},
		},
		Timeout: 5 * time.Second,
	}
}

// expectSuccessScenario expects the workflow to succeed.
func expectSuccessScenario() *scenarios.Scenario {
	return &scenarios.Scenario{
		ID:          "FLAKE-002",
		Category:    scenarios.CategoryTooling,
		FixturePath: "fixture-flake",
		Expected:    scenarios.ExpectedResult{Status: scenarios.StatusSuccess},
		Timeout:     5 * time.Second,
	}
}

const (
	// startupConflictOutput is act failing in "Set up job" because another act run
	// owns a container with the same name: no step started.
	startupConflictOutput = "[CI/Test] ⭐ Run Set up job\n" +
		"[CI/Test] \U0001F680  Start image=catthehacker/ubuntu:act-latest\n" +
		"[CI/Test] failed to create container: 'Error response from daemon: Conflict. " +
		"The container name \"/act-CI-Test-1a2b\" is already in use by container \"3c4d\".'\n" +
		"Error: Job 'Test' failed\n"

	// stepFailureOutput is a job whose step ran and failed: an assertion result.
	stepFailureOutput = "[CI/Test] ⭐ Run Set up job\n" +
		"[CI/Test]   ✅  Success - Set up job\n" +
		"[CI/Test] ⭐ Run Main Run tests\n" +
		"[CI/Test]   | --- FAIL: TestAdd (0.00s)\n" +
		"[CI/Test]   ❌  Failure - Main Run tests\n" +
		"Error: Job 'Test' failed\n"
)

func TestExecuteScenarioRetriesStartupFailureOnce(t *testing.T) {
	r := &sequencedRunner{results: []*runner.RunResult{
		{ExitCode: 1, Output: startupConflictOutput},
		{ExitCode: 0, Output: "[CI/Test] \U0001F3C1  Job succeeded\n"},
	}}
	g, logBuf := retryGuardian(r, 1)

	result, err := g.executeScenario(t.Context(), expectSuccessScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultPass, result.Status, "the retry's result is reported")
	assert.Equal(t, int32(2), atomic.LoadInt32(&r.callIdx))
	require.Len(t, result.Retries, 1)
	assert.Equal(t, 1, result.Retries[0].Attempt)
	assert.Equal(t, "the job container was removed or replaced by another act run", result.Retries[0].Reason)
	assert.Contains(t, result.Retries[0].OutputTail, "is already in use")
	assert.Empty(t, result.OutputTail, "the passing retry keeps no output")

	logged := logBuf.String()
	assert.Contains(t, logged, "[RETRY 1/1] FLAKE-002 attempt 1 failed in")
	assert.Contains(t, logged, "the job container was removed or replaced by another act run; retrying")
	assert.Contains(t, logged, "        | [CI/Test] failed to create container:")
	assert.Contains(t, logged, "[RETRY-PASS] FLAKE-002 passed on attempt 2")
}

func TestExecuteScenarioRetriesSlowStartupFailure(t *testing.T) {
	// OAS-006 once failed in 2.5s, past the old 2s fast-fail threshold, and was
	// not retried. The decision no longer depends on duration.
	r := &sequencedRunner{
		results: []*runner.RunResult{
			{ExitCode: 1, Output: startupConflictOutput},
			{ExitCode: 0, Output: "ok"},
		},
		delays: []time.Duration{50 * time.Millisecond},
	}
	g, _ := retryGuardian(r, 1)

	result, err := g.executeScenario(t.Context(), expectSuccessScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultPass, result.Status)
	assert.Len(t, result.Retries, 1)
}

func TestExecuteScenarioDoesNotRetry(t *testing.T) {
	tests := []struct {
		name     string
		scenario *scenarios.Scenario
		result   *runner.RunResult
		retries  int
		want     reporter.ResultStatus
	}{
		{
			name:     "assertion failure after a step ran",
			scenario: expectSuccessScenario(),
			result:   &runner.RunResult{ExitCode: 1, Output: stepFailureOutput},
			retries:  3,
			want:     reporter.ResultFail,
		},
		{
			name:     "start-up text inside a step that already started",
			scenario: expectSuccessScenario(),
			result: &runner.RunResult{ExitCode: 1, Output: "[CI/Test] ⭐ Run Main Start database\n" +
				"[CI/Test]   | Error response from daemon: Conflict. The container name \"/db\" is already in use\n"},
			retries: 3,
			want:    reporter.ResultFail,
		},
		{
			name:     "failure before any step without a known signature",
			scenario: expectSuccessScenario(),
			result:   &runner.RunResult{ExitCode: 1, Output: "[CI/Test] ⭐ Run Set up job\nError: Job 'Test' failed\n"},
			retries:  3,
			want:     reporter.ResultFail,
		},
		{
			name:     "expected failure missing its pattern after a step ran",
			scenario: expectFailureScenario(),
			result:   &runner.RunResult{ExitCode: 1, Output: stepFailureOutput},
			retries:  3,
			want:     reporter.ResultFail,
		},
		{
			name:     "act succeeded but a pattern is missing",
			scenario: expectFailureScenario(),
			result:   &runner.RunResult{ExitCode: 0, Output: startupConflictOutput},
			retries:  3,
			want:     reporter.ResultFail,
		},
		{
			name:     "retries disabled",
			scenario: expectSuccessScenario(),
			result:   &runner.RunResult{ExitCode: 1, Output: startupConflictOutput},
			retries:  0,
			want:     reporter.ResultFail,
		},
		{
			name:     "expected failure that passes",
			scenario: expectFailureScenario(),
			result:   &runner.RunResult{ExitCode: 1, Output: "[CI/Test] ⭐ Run Main Run tests\nfound the needle\n"},
			retries:  3,
			want:     reporter.ResultPass,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &sequencedRunner{results: []*runner.RunResult{tt.result}}
			g, logBuf := retryGuardian(r, tt.retries)

			result, err := g.executeScenario(t.Context(), tt.scenario, ScenarioOptions{}, 0)
			require.NoError(t, err)

			assert.Equal(t, tt.want, result.Status)
			assert.Equal(t, int32(1), atomic.LoadInt32(&r.callIdx), "the scenario must run exactly once")
			assert.Empty(t, result.Retries)
			assert.NotContains(t, logBuf.String(), "[RETRY")
		})
	}
}

func TestExecuteScenarioDoesNotRetryRunnerError(t *testing.T) {
	r := &sequencedRunner{err: errRunnerBroken}
	g, _ := retryGuardian(r, 3)

	result, err := g.executeScenario(t.Context(), expectSuccessScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultError, result.Status)
	assert.Equal(t, errRunnerBroken.Error(), result.Error)
	assert.Equal(t, int32(1), atomic.LoadInt32(&r.callIdx))
	assert.Empty(t, result.Retries)
}

func TestExecuteScenarioStopsAfterConfiguredRetries(t *testing.T) {
	r := &sequencedRunner{results: []*runner.RunResult{
		{ExitCode: 1, Output: startupConflictOutput},
	}}
	g, logBuf := retryGuardian(r, 2) // 1 initial + 2 retries = 3 attempts

	result, err := g.executeScenario(t.Context(), expectSuccessScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultFail, result.Status)
	assert.Equal(t, int32(3), atomic.LoadInt32(&r.callIdx))
	require.Len(t, result.Retries, 2)
	assert.Equal(t, 1, result.Retries[0].Attempt)
	assert.Equal(t, 2, result.Retries[1].Attempt)
	assert.Contains(t, result.OutputTail, "is already in use", "the final failure keeps its output")
	assert.Contains(t, logBuf.String(), "[RETRY-FAIL] FLAKE-002 failed again on attempt 3")
}

func TestExecuteScenarioRetryStopsWhenContextEnds(t *testing.T) {
	r := &sequencedRunner{results: []*runner.RunResult{
		{ExitCode: 1, Output: startupConflictOutput},
	}}
	g, _ := retryGuardian(r, 1)
	g.config.FlakeRetryBackoff = time.Hour // the context ends first

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	result, err := g.executeScenario(ctx, expectSuccessScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultFail, result.Status)
	assert.Equal(t, int32(1), atomic.LoadInt32(&r.callIdx), "no retry after the context ended")
	assert.Len(t, result.Retries, 1, "the retry decision is still recorded")
}
