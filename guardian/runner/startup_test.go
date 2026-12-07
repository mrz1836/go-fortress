package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassifyStartupFailure(t *testing.T) {
	const setUp = "[CI/Test] ⭐ Run Set up job\n" +
		"[CI/Test] \U0001F680  Start image=catthehacker/ubuntu:act-latest\n" +
		"[CI/Test]   \U0001F433  docker pull image=catthehacker/ubuntu:act-latest platform= username= forcePull=true\n"

	tests := []struct {
		name       string
		output     string
		wantReason string
		wantRetry  bool
	}{
		{
			name: "container name conflict before any step",
			output: setUp +
				"[CI/Test]   \U0001F433  docker create image=catthehacker/ubuntu:act-latest platform= entrypoint=[\"tail\" \"-f\" \"/dev/null\"] cmd=[] network=\"host\"\n" +
				"[CI/Test] failed to create container: 'Error response from daemon: Conflict. The container name \"/act-CI-Test-0f1e\" is already in use by container \"9b2c\". You have to remove (or rename) that container to be able to reuse that name.'\n" +
				"[CI/Test] \U0001F3C1  Job failed\n",
			wantReason: "the job container was removed or replaced by another act run",
			wantRetry:  true,
		},
		{
			name: "job container removed under act before any step",
			output: setUp +
				"[CI/Test] failed to create exec: Error response from daemon: container 3f2a9c is not running\n" +
				"Error: Job 'Test' failed\n",
			wantReason: "the job container was removed or replaced by another act run",
			wantRetry:  true,
		},
		{
			name: "action clone checkout failure before any step",
			output: setUp +
				"[CI/Test]   ✅  Success - Set up job\n" +
				"[CI/Test]   ☁  git clone 'https://github.com/actions/setup-go' # ref=v5\n" +
				"[CI/Test] Unable to checkout 0aaccfd150d50ccaeb58ebd88d36e91967a5f35b: unexpected EOF\n" +
				"Error: Job 'Test' failed\n",
			wantReason: "act could not update its clone of an action",
			wantRetry:  true,
		},
		{
			// Captured from a local `magex ci:verify` run (GEN-001, 2.8s)
			name: "action clone index read while another act run rewrote it",
			output: setUp +
				"[CI/Generated code check (stale)]   ✅  Success - Set up job\n" +
				"[CI/Generated code check (stale)]   ☁  git clone 'https://github.com/actions/setup-go' # ref=d8cbb8045d7f43706b9177cceb36c1f91a6644d5\n" +
				"[CI/Generated code check (stale)] Unable to checkout d8cbb8045d7f43706b9177cceb36c1f91a6644d5: EOF\n" +
				"[CI/Generated code check (stale)] EOF\n" +
				"[CI/Generated code check (stale)] ⭐ Run Complete job\n" +
				"[CI/Generated code check (stale)]   ✅  Success - Complete job\n" +
				"[CI/Generated code check (stale)] \U0001F3C1  Job failed\n" +
				"Error: EOF\n",
			wantReason: "act could not update its clone of an action",
			wantRetry:  true,
		},
		{
			name: "action clone reset hit a truncated index",
			output: setUp +
				"[CI/Cache race 2] Unable to reset to d8cbb8045d7f43706b9177cceb36c1f91a6644d5: unexpected EOF\n" +
				"[CI/Cache race 2] unexpected EOF\n" +
				"Error: unexpected EOF\n",
			wantReason: "act could not update its clone of an action",
			wantRetry:  true,
		},
		{
			name: "action clone fetch read a ref while another act run rewrote it",
			output: setUp +
				"[CI/Cache race 3]   ☁  git clone 'https://github.com/actions/setup-go' # ref=d8cbb8045d7f43706b9177cceb36c1f91a6644d5\n" +
				"[CI/Cache race 3] ref file is empty\n" +
				"[CI/Cache race 3] ⭐ Run Complete job\n" +
				"Error: ref file is empty\n",
			wantReason: "act could not update its clone of an action",
			wantRetry:  true,
		},
		{
			name: "job volume still used by the other run's container",
			output: setUp +
				"[CI/Test] Error response from daemon: remove act-CI-Test-5d1c: volume is in use - [9f8e]\n" +
				"[CI/Test]   ❌  Failure - Set up job\n",
			wantReason: "the job container was removed or replaced by another act run",
			wantRetry:  true,
		},
		{
			name: "job container removed while act copied into it",
			output: setUp +
				"[CI/Test] failed to copy content to container: Error response from daemon: RWLayer of container 7a6b is unexpectedly nil\n" +
				"[CI/Test]   ❌  Failure - Set up job\n",
			wantReason: "the job container was removed or replaced by another act run",
			wantRetry:  true,
		},
		{
			name: "registry timeout during act's image pull",
			output: setUp +
				"[CI/Test] Error response from daemon: Get \"https://registry-1.docker.io/v2/\": context deadline exceeded (Client.Timeout exceeded while awaiting headers)\n" +
				"[CI/Test]   ❌  Failure - Set up job\n",
			wantReason: "a network request from act or Docker failed",
			wantRetry:  true,
		},
		{
			name: "incomplete action clone before any step",
			output: setUp +
				"[CI/Test] failed to read 'action.yml' from action 'actions/setup-go@v5' with path '' of step: file does not exist\n",
			wantReason: "act read an incomplete clone of a remote action",
			wantRetry:  true,
		},
		{
			name:       "registry rate limit while pulling the job image",
			output:     setUp + "Error: toomanyrequests: You have reached your unauthenticated pull rate limit.\n",
			wantReason: "a network request from act or Docker failed",
			wantRetry:  true,
		},
		{
			name:       "Docker daemon unavailable",
			output:     "Error: Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?\n",
			wantReason: "the Docker daemon rejected a request from act",
			wantRetry:  true,
		},
		{
			name: "a step started, so the failure is the workflow's",
			output: setUp +
				"[CI/Test] ⭐ Run Main Run tests\n" +
				"[CI/Test]   | Error response from daemon: Conflict. The container name \"/db\" is already in use\n" +
				"[CI/Test]   ❌  Failure - Main Run tests\n",
			wantRetry: false,
		},
		{
			name: "pre step started",
			output: setUp +
				"[CI/Test] ⭐ Run Pre actions/cache@v4\n" +
				"[CI/Test] Unable to checkout abc: unexpected EOF\n",
			wantRetry: false,
		},
		{
			name: "assertion failure in a step",
			output: setUp +
				"[CI/Test] ⭐ Run Main Run tests\n" +
				"[CI/Test]   | --- FAIL: TestAdd (0.00s)\n" +
				"[CI/Test]   ❌  Failure - Main Run tests\n" +
				"Error: Job 'Test' failed\n",
			wantRetry: false,
		},
		{
			name:      "invalid workflow is a real result, not infrastructure",
			output:    "Error: yaml: line 7: did not find expected key\n",
			wantRetry: false,
		},
		{
			name:      "unknown failure without a signature",
			output:    setUp + "Error: Job 'Test' failed\n",
			wantRetry: false,
		},
		{
			name:      "empty output",
			output:    "",
			wantRetry: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, retry := ClassifyStartupFailure(tt.output)

			assert.Equal(t, tt.wantRetry, retry)
			assert.Equal(t, tt.wantReason, reason)
		})
	}
}
