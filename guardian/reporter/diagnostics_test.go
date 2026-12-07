package reporter_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-fortress/guardian/reporter"
	"github.com/mrz1836/go-fortress/guardian/validator"
)

// diagnosticsReport returns a report with one quiet pass, one pass after a
// retry, and one failure with an act output tail.
func diagnosticsReport() *reporter.Report {
	now := time.Now()

	return &reporter.Report{
		Version:   "1.0.0",
		StartTime: now,
		EndTime:   now.Add(time.Minute),
		Duration:  time.Minute,
		Mode:      reporter.ModeVerify,
		ScenarioResults: []reporter.ScenarioResult{
			{
				ScenarioID: "PASS-001",
				Status:     reporter.ResultPass,
				Duration:   3 * time.Second,
			},
			{
				ScenarioID: "OAS-006",
				Status:     reporter.ResultPass,
				Duration:   9 * time.Second,
				Retries: []reporter.RetryRecord{{
					Attempt:    1,
					Reason:     "act could not start the job container",
					Duration:   1500 * time.Millisecond,
					OutputTail: "[CI/additive] 🚀  Start image=catthehacker/ubuntu:act-latest\nError: container start failed",
				}},
			},
			{
				ScenarioID:      "LINT-001",
				Status:          reporter.ResultFail,
				Duration:        2 * time.Second,
				ExitCode:        1,
				MissingPatterns: []string{"expected success but workflow failed"},
				OutputTail:      "[CI/Lint] ❌  Failure - Main Run go vet\nError: Job 'Lint' failed",
			},
		},
		RunnerStatus: &reporter.RunnerStatus{Available: true, RegisteredCount: 3, ExecutedCount: 3},
		Summary: reporter.ReportSummary{
			TotalScenarios:   3,
			PassedScenarios:  2,
			FailedScenarios:  1,
			RetriedScenarios: 1,
			Retries:          1,
			FindingsByLevel:  map[validator.Severity]int{},
		},
	}
}

func TestJSONLReporterWriteIncludesDiagnostics(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, reporter.NewJSONLReporter().Write(t.Context(), diagnosticsReport(), &buf))

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 5) // run_start, 3 scenarios, run_end

	events := make([]map[string]any, len(lines))
	for i, line := range lines {
		require.NoError(t, json.Unmarshal([]byte(line), &events[i]))
	}

	quiet := events[1]
	assert.Equal(t, "PASS-001", quiet["id"])
	assert.NotContains(t, quiet, "output_tail", "a passing scenario keeps no output")
	assert.NotContains(t, quiet, "retries")
	assert.NotContains(t, quiet, "missing_patterns")

	retried := events[2]
	assert.Equal(t, "OAS-006", retried["id"])
	assert.NotContains(t, retried, "output_tail", "the final attempt passed")
	retries, ok := retried["retries"].([]any)
	require.True(t, ok, "retries should be an array")
	require.Len(t, retries, 1)
	retry, ok := retries[0].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, 1, retry["attempt"], 0.0001)
	assert.Equal(t, "act could not start the job container", retry["reason"])
	assert.InDelta(t, 1500, retry["duration_ms"], 0.0001)
	assert.Contains(t, retry["output_tail"], "container start failed")

	failed := events[3]
	assert.Equal(t, "LINT-001", failed["id"])
	assert.Equal(t, []any{"expected success but workflow failed"}, failed["missing_patterns"])
	assert.Equal(t, "[CI/Lint] ❌  Failure - Main Run go vet\nError: Job 'Lint' failed", failed["output_tail"])

	runEnd := events[4]
	assert.Equal(t, "run_end", runEnd["type"])
	assert.InDelta(t, 1, runEnd["retried"], 0.0001)
}

func TestTerminalReporterWriteShowsOutputTailOnlyForFailures(t *testing.T) {
	r := reporter.NewTerminalReporter()
	r.SetColorEnabled(false)

	var buf bytes.Buffer
	require.NoError(t, r.Write(t.Context(), diagnosticsReport(), &buf))

	output := buf.String()

	assert.Contains(t, output, "Missing: [expected success but workflow failed]")
	assert.Contains(t, output, "act output (tail):")
	assert.Contains(t, output, "        | Error: Job 'Lint' failed")
	assert.Contains(t, output,
		"Retried: attempt 1 failed in 1.5s before any job step ran (act could not start the job container)")
	assert.Contains(t, output, "Retries: 1 (1 scenario) after act failed to start the job")

	// The retried attempt's tail belongs to the retry log, not to a scenario that passed
	assert.NotContains(t, output, "container start failed")
	assert.Equal(t, 1, strings.Count(output, "act output (tail):"))
}

func TestTerminalReporterWriteOmitsRetrySummaryWithoutRetries(t *testing.T) {
	report := diagnosticsReport()
	report.Summary.Retries = 0
	report.Summary.RetriedScenarios = 0

	r := reporter.NewTerminalReporter()
	r.SetColorEnabled(false)

	var buf bytes.Buffer
	require.NoError(t, r.Write(t.Context(), report, &buf))

	assert.NotContains(t, buf.String(), "Retries:")
}
