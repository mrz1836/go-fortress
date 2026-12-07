package guardian

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/mrz1836/go-fortress/guardian/policy"
	"github.com/mrz1836/go-fortress/guardian/scenarios"
)

// actNameSeparators matches the characters act replaces with "-" when it
// derives a container name from a workflow and job name.
var actNameSeparators = regexp.MustCompile(`[^a-zA-Z0-9]`)

// scenarioLocks serializes the scenarios that cannot run at the same time:
//
//   - scenarios that share a fixture directory, and
//   - scenarios whose jobs get the same act container name.
//
// act names a job's container (and its "-env" volume and service network) after
// the workflow name and the job name only, for example act-CI-Test-<hash>, and
// removes any container with that name before it creates its own. Most fixtures
// name their workflow "CI" and several name a job "Test" or "Lint", so two such
// scenarios started together delete each other's container.
//
// Each scenario holds a fixed, sorted set of mutexes, which it always locks in
// the same global order, so scenarios with overlapping sets cannot deadlock.
type scenarioLocks struct {
	byScenario map[*scenarios.Scenario][]*sync.Mutex
}

// newScenarioLocks builds the locks for list. The workflow of each scenario is
// read from its fixture to find the jobs act will run; a workflow that cannot
// be read only gets its fixture lock (act then fails on it by itself).
func newScenarioLocks(list []*scenarios.Scenario) *scenarioLocks {
	mutexes := make(map[string]*sync.Mutex)
	locks := &scenarioLocks{byScenario: make(map[*scenarios.Scenario][]*sync.Mutex, len(list))}

	for _, s := range list {
		keys := append([]string{"fixture:" + s.FixturePath}, actContainerKeys(s)...)
		sort.Strings(keys)

		set := make([]*sync.Mutex, 0, len(keys))

		for i, key := range keys {
			if i > 0 && keys[i-1] == key {
				continue
			}

			m, ok := mutexes[key]
			if !ok {
				m = &sync.Mutex{}
				mutexes[key] = m
			}

			set = append(set, m)
		}

		locks.byScenario[s] = set
	}

	return locks
}

// lock blocks until s may run and returns the function that releases it.
func (l *scenarioLocks) lock(s *scenarios.Scenario) func() {
	set := l.byScenario[s]
	for _, m := range set {
		m.Lock()
	}

	return func() {
		for i := len(set) - 1; i >= 0; i-- {
			set[i].Unlock()
		}
	}
}

// actContainerKeys returns one key per job that act runs for s, equal for two
// jobs exactly when act gives them the same container name. act runs the
// scenario's job and every job it needs, or every job when no job is set.
func actContainerKeys(s *scenarios.Scenario) []string {
	if s.Workflow == "" {
		return nil
	}

	wf, err := policy.ParseWorkflow(filepath.Join(s.FixturePath, ".github", "workflows", s.Workflow))
	if err != nil {
		return nil
	}

	workflowName := wf.Name
	if workflowName == "" {
		// act names a workflow without a name after its file
		workflowName = filepath.Base(s.Workflow)
	}

	var keys []string

	for _, id := range jobsToRun(wf, s.Job) {
		jobName := wf.Jobs[id].Name
		if jobName == "" {
			jobName = id
		}

		keys = append(keys, "container:"+actContainerBaseName(workflowName, jobName))
	}

	return keys
}

// jobsToRun returns the IDs of the jobs act runs for job in wf: the job and,
// transitively, the jobs it needs; or all jobs when job is empty. Unknown job
// IDs are skipped.
func jobsToRun(wf *policy.Workflow, job string) []string {
	if job == "" {
		ids := make([]string, 0, len(wf.Jobs))
		for id := range wf.Jobs {
			ids = append(ids, id)
		}

		return ids
	}

	var ids []string

	seen := make(map[string]bool)
	pending := []string{job}

	for len(pending) > 0 {
		id := pending[0]
		pending = pending[1:]

		j, ok := wf.Jobs[id]
		if !ok || seen[id] {
			continue
		}

		seen[id] = true
		ids = append(ids, id)
		pending = append(pending, j.Needs...)
	}

	return ids
}

// actContainerBaseName mirrors how act (pkg/runner createContainerName) builds
// the readable part of a job container name before it appends a hash of it:
// "act-<workflow>-<job>", every character other than a letter or digit replaced
// with "-", then each "--" collapsed once. Equal results mean equal container names.
func actContainerBaseName(workflowName, jobName string) string {
	name := strings.Join([]string{"act", workflowName + "/" + jobName}, "-")
	name = actNameSeparators.ReplaceAllString(name, "-")

	return strings.ReplaceAll(name, "--", "-")
}
