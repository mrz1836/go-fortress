package runner

import "regexp"

// stepStartedPattern matches the line act prints when a job step begins
// ("⭐ Run Main actions/setup-go@v5", "⭐ Run Pre ...", "⭐ Run Post ..."). The
// "⭐ Run Set up job" line is act preparing the job container, not a step.
var stepStartedPattern = regexp.MustCompile(`(?m)\x{2B50} Run (?:Pre|Main|Post) `)

// startupSignature is a known way act or Docker fails while act prepares a job.
type startupSignature struct {
	pattern *regexp.Regexp
	reason  string
}

// startupSignatures are the act and Docker failures that can stop a job before
// its first step and say nothing about the workflow under test. They are tried
// in order; the first match names the reason.
//
// The list deliberately excludes workflow and action errors that act reports
// at the same stage (YAML parse errors, unknown jobs, an invalid action.yml),
// because those are what several scenarios assert.
//
//nolint:gochecknoglobals // immutable table of compiled patterns
var startupSignatures = []startupSignature{
	{
		// Seen when two act runs share a job container name (act-<workflow>-<job>-<hash>)
		pattern: regexp.MustCompile(`Conflict\. The container name "[^"]*" is already in use|No such container|` +
			`removal of container \S+ is already in progress|container \S+ is not running|` +
			`volume is in use|no such volume|RWLayer of container \S+ is unexpectedly nil`),
		reason: "the job container was removed or replaced by another act run",
	},
	{
		pattern: regexp.MustCompile(`network with name \S+ already exists|network \S+ not found`),
		reason:  "the job network was created or removed by another act run",
	},
	{
		// act's messages around its go-git clone of an action, and the go-git errors
		// a fetch returns unprefixed, as seen when two act processes update the same
		// clone: "Unable to checkout <sha>: EOF", "Unable to reset to <sha>:
		// unexpected EOF", "ref file is empty"
		pattern: regexp.MustCompile(`Unable to (?:clone|checkout|reset to|resolve) |failed to fetch "[^"]*" version|` +
			`ref file is empty|reference has changed concurrently|object not found|packfile not found|(?m:^Error: (?:unexpected )?EOF$)`),
		reason: "act could not update its clone of an action",
	},
	{
		pattern: regexp.MustCompile(`failed to read '[^']*' from action '[^']*' with path '' of step`),
		reason:  "act read an incomplete clone of a remote action",
	},
	{
		pattern: regexp.MustCompile(`toomanyrequests|TLS handshake timeout|i/o timeout|connection reset by peer|unexpected EOF|` +
			`net/http: request canceled|Client\.Timeout exceeded`),
		reason: "a network request from act or Docker failed",
	},
	{
		pattern: regexp.MustCompile(`Cannot connect to the Docker daemon|failed to connect to docker daemon|Error response from daemon`),
		reason:  "the Docker daemon rejected a request from act",
	},
	{
		pattern: regexp.MustCompile(`failed to (?:create|start|attach to) container|failed to (?:create|attach to|inspect) exec|failed to copy content to container`),
		reason:  "act could not start the job container",
	},
}

// ClassifyStartupFailure reports whether act's output shows that a failed run
// stopped while act was preparing the job, for a reason outside the workflow
// under test, so that running it again is meaningful.
//
// Both conditions must hold:
// - no job step started: the output has no "⭐ Run Pre|Main|Post" line, so
// nothing the scenario checks has run yet, and
// - the output matches a known act or Docker start-up failure (startupSignatures).
//
// Parameters:
// - output: act's combined output of the failed run
//
// Returns:
// - The reason of the matched signature, and true; or "" and false when a step
// started or no signature matches
func ClassifyStartupFailure(output string) (string, bool) {
	if stepStartedPattern.MatchString(output) {
		return "", false
	}

	for _, sig := range startupSignatures {
		if sig.pattern.MatchString(output) {
			return sig.reason, true
		}
	}

	return "", false
}
