package guardian

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-fortress/guardian/reporter"
	"github.com/mrz1836/go-fortress/guardian/runner"
	"github.com/mrz1836/go-fortress/guardian/scenarios"
)

// writeFixture creates a fixture directory under root holding one workflow
// file and returns the fixture path.
func writeFixture(t *testing.T, root, name, workflowFile, content string) string {
	t.Helper()

	dir := filepath.Join(root, name)
	workflows := filepath.Join(dir, ".github", "workflows")
	require.NoError(t, os.MkdirAll(workflows, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(workflows, workflowFile), []byte(content), 0o600))

	return dir
}

const lockTestWorkflow = `name: CI
on: push
jobs:
  test:
    name: Test
    runs-on: ubuntu-latest
    steps:
      - run: echo test
  build:
    runs-on: ubuntu-latest
    steps:
      - run: echo build
  release:
    name: Release (${{ github.ref_name }})
    needs: [build]
    runs-on: ubuntu-latest
    steps:
      - run: echo release
`

func TestActContainerKeys(t *testing.T) {
	root := t.TempDir()
	fixture := writeFixture(t, root, "fixture", "ci.yml", lockTestWorkflow)
	unnamed := writeFixture(t, root, "unnamed", "release.yml", "on: push\njobs:\n  build:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo\n")

	tests := []struct {
		name     string
		scenario *scenarios.Scenario
		want     []string
	}{
		{
			name:     "job with a display name uses the display name",
			scenario: &scenarios.Scenario{FixturePath: fixture, Workflow: "ci.yml", Job: "test"},
			want:     []string{"container:act-CI-Test"},
		},
		{
			name:     "job without a display name uses its ID",
			scenario: &scenarios.Scenario{FixturePath: fixture, Workflow: "ci.yml", Job: "build"},
			want:     []string{"container:act-CI-build"},
		},
		{
			name:     "a job brings the jobs it needs",
			scenario: &scenarios.Scenario{FixturePath: fixture, Workflow: "ci.yml", Job: "release"},
			want:     []string{"container:act-CI-Release---github-ref-name--", "container:act-CI-build"},
		},
		{
			name:     "no job runs every job",
			scenario: &scenarios.Scenario{FixturePath: fixture, Workflow: "ci.yml"},
			want:     []string{"container:act-CI-Test", "container:act-CI-build", "container:act-CI-Release---github-ref-name--"},
		},
		{
			name:     "a workflow without a name is named after its file",
			scenario: &scenarios.Scenario{FixturePath: unnamed, Workflow: "release.yml", Job: "build"},
			want:     []string{"container:act-release-yml-build"},
		},
		{
			name:     "unknown job yields no keys",
			scenario: &scenarios.Scenario{FixturePath: fixture, Workflow: "ci.yml", Job: "missing"},
			want:     nil,
		},
		{
			name:     "unreadable workflow yields no keys",
			scenario: &scenarios.Scenario{FixturePath: filepath.Join(root, "absent"), Workflow: "ci.yml", Job: "test"},
			want:     nil,
		},
		{
			name:     "no workflow yields no keys",
			scenario: &scenarios.Scenario{FixturePath: fixture},
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, actContainerKeys(tt.scenario))
		})
	}
}

func TestActContainerBaseNameMatchesAct(t *testing.T) {
	// Expected values follow act's createContainerName for "act" and "<workflow>/<job>"
	assert.Equal(t, "act-CI-OpenAPI-breaking-additive-change-", actContainerBaseName("CI", "OpenAPI breaking (additive change)"))
	assert.Equal(t, "act-CI-Test", actContainerBaseName("CI", "Test"))
	assert.Equal(t, "act-Release-Generate-Provenance", actContainerBaseName("Release", "Generate Provenance"))
}

func TestNewScenarioLocksSharesMutexForSameContainerName(t *testing.T) {
	root := t.TempDir()
	first := writeFixture(t, root, "first", "ci.yml", lockTestWorkflow)
	second := writeFixture(t, root, "second", "ci.yml", lockTestWorkflow)

	testA := &scenarios.Scenario{ID: "A", FixturePath: first, Workflow: "ci.yml", Job: "test"}
	testB := &scenarios.Scenario{ID: "B", FixturePath: second, Workflow: "ci.yml", Job: "test"}
	buildB := &scenarios.Scenario{ID: "C", FixturePath: second, Workflow: "ci.yml", Job: "build"}
	releaseA := &scenarios.Scenario{ID: "D", FixturePath: first, Workflow: "ci.yml", Job: "release"}

	locks := newScenarioLocks([]*scenarios.Scenario{testA, testB, buildB, releaseA})

	shares := func(a, b *scenarios.Scenario) bool {
		for _, ma := range locks.byScenario[a] {
			for _, mb := range locks.byScenario[b] {
				if ma == mb {
					return true
				}
			}
		}

		return false
	}

	assert.True(t, shares(testA, testB), "same workflow and job name in different fixtures")
	assert.True(t, shares(testB, buildB), "same fixture")
	assert.True(t, shares(buildB, releaseA), "release needs build, whose container name build/B also uses")
	assert.False(t, shares(testA, buildB), "different fixture and different container names")
}

func TestScenarioLocksUnlockReleasesEveryMutex(t *testing.T) {
	root := t.TempDir()
	fixture := writeFixture(t, root, "fixture", "ci.yml", lockTestWorkflow)
	s := &scenarios.Scenario{ID: "A", FixturePath: fixture, Workflow: "ci.yml"}

	locks := newScenarioLocks([]*scenarios.Scenario{s})
	require.Len(t, locks.byScenario[s], 4, "fixture plus three container names")

	unlock := locks.lock(s)
	unlock()

	for _, m := range locks.byScenario[s] {
		assert.True(t, m.TryLock(), "mutex should be free after unlock")
		m.Unlock()
	}
}

// overlapRunner records the largest number of runs in flight at once per group
// of fixtures, and every action cache path in use while another run used it.
type overlapRunner struct {
	mu         sync.Mutex
	group      map[string]string // fixture path -> group
	active     map[string]int    // group -> runs in flight
	maxActive  map[string]int    // group -> most runs in flight at once
	cacheInUse map[string]bool   // action cache paths in use
	sharedPath []string          // paths used by two runs at once
	paths      map[string]bool   // every path seen
	delay      time.Duration
}

func newOverlapRunner(group map[string]string, delay time.Duration) *overlapRunner {
	return &overlapRunner{
		group:      group,
		active:     make(map[string]int),
		maxActive:  make(map[string]int),
		cacheInUse: make(map[string]bool),
		paths:      make(map[string]bool),
		delay:      delay,
	}
}

func (o *overlapRunner) Run(_ context.Context, opts runner.RunOptions) (*runner.RunResult, error) {
	g := o.group[opts.WorkingDir]

	o.mu.Lock()
	o.active[g]++
	o.maxActive[g] = max(o.maxActive[g], o.active[g])

	if o.cacheInUse[opts.ActionCachePath] {
		o.sharedPath = append(o.sharedPath, opts.ActionCachePath)
	}

	o.cacheInUse[opts.ActionCachePath] = true
	o.paths[opts.ActionCachePath] = true
	o.mu.Unlock()

	time.Sleep(o.delay)

	o.mu.Lock()
	o.active[g]--
	o.cacheInUse[opts.ActionCachePath] = false
	o.mu.Unlock()

	return &runner.RunResult{ExitCode: 0}, nil
}

func (o *overlapRunner) CheckAvailable(_ context.Context) error { return nil }

func TestExecuteScenariosParallelSerializesSharedContainerNames(t *testing.T) {
	root := t.TempDir()
	fixtures := make([]string, 4)
	group := make(map[string]string)

	for i := range fixtures {
		fixtures[i] = writeFixture(t, root, string(rune('a'+i)), "ci.yml", lockTestWorkflow)
		group[fixtures[i]] = "CI/Test"
	}

	other := writeFixture(t, root, "other", "ci.yml", "name: Other\non: push\njobs:\n  lint:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo\n")
	group[other] = "Other/lint"

	tracker := newOverlapRunner(group, 20*time.Millisecond)

	cfg := DefaultConfig()
	cfg.ParallelScenarios = 3
	cfg.ScenarioTimeout = 5 * time.Second
	cfg.ActionCacheDir = filepath.Join(root, "act-actions")

	g := &Guardian{config: cfg, runner: tracker, scenarios: scenarios.NewRegistry(), reporters: reporter.NewRegistry()}

	list := make([]*scenarios.Scenario, 0, len(fixtures)+1)
	for i, f := range fixtures {
		list = append(list, &scenarios.Scenario{
			ID: string(rune('A' + i)), FixturePath: f, Workflow: "ci.yml", Job: "test",
			Expected: scenarios.ExpectedResult{Status: scenarios.StatusSuccess},
		})
	}

	list = append(list, &scenarios.Scenario{
		ID: "OTHER", FixturePath: other, Workflow: "ci.yml", Job: "lint",
		Expected: scenarios.ExpectedResult{Status: scenarios.StatusSuccess},
	})

	results, err := g.executeScenarios(t.Context(), list)
	require.NoError(t, err)
	require.Len(t, results, len(list))

	for _, r := range results {
		assert.Equal(t, reporter.ResultPass, r.Status, r.ScenarioID)
	}

	assert.Equal(t, 1, tracker.maxActive["CI/Test"], "jobs with the same act container name must not overlap")
	assert.Empty(t, tracker.sharedPath, "two act runs must never share an action cache directory")

	for path := range tracker.paths {
		assert.Equal(t, cfg.ActionCacheDir, filepath.Dir(path), "per-worker caches live under ActionCacheDir")
	}
}

func TestActionCachePathIsPerWorker(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ActionCacheDir = filepath.Join("base", "act")
	g := &Guardian{config: cfg}

	assert.Equal(t, filepath.Join("base", "act", "worker-1"), g.actionCachePath(0))
	assert.Equal(t, filepath.Join("base", "act", "worker-2"), g.actionCachePath(1))
}

func TestActionCachePathDefaultsToUserCacheDir(t *testing.T) {
	g := &Guardian{config: DefaultConfig()}

	path := g.actionCachePath(0)

	assert.Equal(t, "worker-1", filepath.Base(path))
	assert.Equal(t, filepath.Join("fortress-guardian", "act-actions"),
		filepath.Join(filepath.Base(filepath.Dir(filepath.Dir(path))), filepath.Base(filepath.Dir(path))))
}
