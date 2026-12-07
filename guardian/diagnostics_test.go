package guardian

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-fortress/guardian/reporter"
	"github.com/mrz1836/go-fortress/guardian/runner"
	"github.com/mrz1836/go-fortress/guardian/scenarios"
)

// diagnosticsGuardian returns a Guardian whose runner always returns result,
// with a redactor that masks one token and shortens one working directory.
func diagnosticsGuardian(result *runner.RunResult) (*Guardian, *bytes.Buffer) {
	cfg := DefaultConfig()
	cfg.ParallelScenarios = 1
	cfg.ScenarioTimeout = 5 * time.Second
	cfg.FlakeRetries = 0

	logBuf := &bytes.Buffer{}

	return &Guardian{
		config:    cfg,
		runner:    &sequencedRunner{results: []*runner.RunResult{result}},
		scenarios: scenarios.NewRegistry(),
		reporters: reporter.NewRegistry(),
		redactor:  runner.NewRedactor([]string{"GITHUB_TOKEN=ghs_secretvalue123"}, "/home/dev", "/home/dev/repo"),
		log:       logBuf,
	}, logBuf
}

func successScenario() *scenarios.Scenario {
	return &scenarios.Scenario{
		ID:          "DIAG-001",
		Category:    scenarios.CategoryQuality,
		FixturePath: "fixture-diag",
		Expected:    scenarios.ExpectedResult{Status: scenarios.StatusSuccess},
		Timeout:     5 * time.Second,
	}
}

func TestExecuteScenarioFailureKeepsRedactedOutputTail(t *testing.T) {
	g, _ := diagnosticsGuardian(&runner.RunResult{
		ExitCode: 1,
		Output: "[CI/Test] 🚀  Start image=catthehacker/ubuntu:act-latest\n" +
			"[CI/Test]   🐳  docker cp src=/home/dev/repo/fixtures/test/.\n" +
			"token=ghs_secretvalue123\n" +
			"Error: Job 'Test' failed\n",
	})

	result, err := g.executeScenario(t.Context(), successScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultFail, result.Status)
	assert.Equal(t,
		"[CI/Test] 🚀  Start image=catthehacker/ubuntu:act-latest\n"+
			"[CI/Test]   🐳  docker cp src=./fixtures/test/.\n"+
			"token=***\n"+
			"Error: Job 'Test' failed",
		result.OutputTail)
}

func TestExecuteScenarioPassKeepsNoOutputTail(t *testing.T) {
	g, logBuf := diagnosticsGuardian(&runner.RunResult{ExitCode: 0, Output: "Job succeeded"})

	result, err := g.executeScenario(t.Context(), successScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultPass, result.Status)
	assert.Empty(t, result.OutputTail)
	assert.Empty(t, result.Retries)
	assert.Empty(t, logBuf.String(), "a passing scenario logs nothing")
}

func TestExecuteScenarioFailureWithoutOutputKeepsEmptyTail(t *testing.T) {
	g, _ := diagnosticsGuardian(&runner.RunResult{ExitCode: 1, Output: ""})

	result, err := g.executeScenario(t.Context(), successScenario(), ScenarioOptions{}, 0)
	require.NoError(t, err)

	assert.Equal(t, reporter.ResultFail, result.Status)
	assert.Empty(t, result.OutputTail)
}

func TestCalculateSummaryCountsRetries(t *testing.T) {
	g, _ := diagnosticsGuardian(&runner.RunResult{})

	summary := g.calculateSummary(&reporter.Report{
		ScenarioResults: []reporter.ScenarioResult{
			{ScenarioID: "A", Status: reporter.ResultPass},
			{ScenarioID: "B", Status: reporter.ResultPass, Retries: []reporter.RetryRecord{{Attempt: 1}}},
			{ScenarioID: "C", Status: reporter.ResultFail, Retries: []reporter.RetryRecord{{Attempt: 1}, {Attempt: 2}}},
		},
	})

	assert.Equal(t, 2, summary.RetriedScenarios)
	assert.Equal(t, 3, summary.Retries)
	assert.Equal(t, 2, summary.PassedScenarios)
	assert.Equal(t, 1, summary.FailedScenarios)
}
