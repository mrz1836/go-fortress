package runner

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Limits for the act output that Guardian keeps for a scenario that did not pass.
const (
	// DefaultTailLines is how many trailing lines of act output are kept.
	DefaultTailLines = 60

	// DefaultTailBytes caps the kept tail, so a few very long lines (a dumped
	// environment, a minified stack trace) cannot bloat the reports.
	DefaultTailBytes = 8 * 1024

	// minSecretLength is the shortest environment value Redactor masks. Shorter
	// values ("true", "1", "main") are too common to mask without hiding real output.
	minSecretLength = 8

	// redactedValue replaces a masked secret, as GitHub Actions and act do.
	redactedValue = "***"
)

// ansiEscapePattern matches ANSI escape sequences such as color codes.
var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// secretNamePattern matches environment variable names whose values must never
// appear in a report: tokens, passwords, private and API keys, and credentials.
var secretNamePattern = regexp.MustCompile(`(?i)(TOKEN|SECRET|PASSWORD|PASSWD|PRIVATE_KEY|API_KEY|ACCESS_KEY|CREDENTIAL)`)

// OutputTail returns the end of act's combined output for a report.
//
// This function performs the following steps:
// - Normalizes line endings and strips ANSI escape sequences
// - Drops trailing blank lines
// - Keeps the last maxLines lines, noting how many earlier lines were omitted
// - Keeps at most the last maxBytes bytes, cut at a line boundary when possible and
// never inside a UTF-8 character
//
// Parameters:
// - output: act's combined stdout and stderr
// - maxLines: the number of trailing lines to keep; values below 1 keep all lines
// - maxBytes: the size cap for the kept text; values below 1 disable the cap
//
// Returns:
// - The tail, or an empty string when output has no visible content
func OutputTail(output string, maxLines, maxBytes int) string {
	text := strings.ReplaceAll(output, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = ansiEscapePattern.ReplaceAllString(text, "")
	text = strings.TrimRight(text, " \t\n")

	if strings.TrimSpace(text) == "" {
		return ""
	}

	lines := strings.Split(text, "\n")
	omitted := 0

	if maxLines > 0 && len(lines) > maxLines {
		omitted = len(lines) - maxLines
		lines = lines[omitted:]
	}

	tail := strings.Join(lines, "\n")
	truncated := false

	if maxBytes > 0 && len(tail) > maxBytes {
		tail = keepLastBytes(tail, maxBytes)
		truncated = true
	}

	switch {
	case truncated:
		return fmt.Sprintf("[... earlier output omitted; last %d bytes]\n%s", len(tail), tail)
	case omitted > 0:
		return fmt.Sprintf("[... %d earlier lines omitted]\n%s", omitted, tail)
	default:
		return tail
	}
}

// keepLastBytes returns at most the last n bytes of s. The cut moves forward to
// the next line start when one exists in the kept part, and otherwise to the next
// UTF-8 character boundary.
func keepLastBytes(s string, n int) string {
	kept := s[len(s)-n:]

	if i := strings.IndexByte(kept, '\n'); i >= 0 && i < len(kept)-1 {
		return kept[i+1:]
	}

	for len(kept) > 0 && !utf8.RuneStart(kept[0]) {
		kept = kept[1:]
	}

	return kept
}

// Redactor removes sensitive and machine-specific text from act output before
// Guardian writes it to a log or report: the values of secret-looking
// environment variables become "***", the working directory becomes "." and the
// home directory becomes "~".
//
// act copies the whole host environment into each job and echoes some of it, so
// any token in Guardian's environment can reach act's output.
type Redactor struct {
	replacer *strings.Replacer
}

// NewRedactor builds a Redactor.
//
// Parameters:
// - environ: the environment in os.Environ form ("NAME=value"); the values of
// variables whose names look secret (TOKEN, SECRET, PASSWORD, API_KEY, ...) and
// are at least eight characters long are masked
// - homeDir: the user's home directory, replaced by "~" (ignored when empty or "/")
// - workDir: the working directory, replaced by "." (ignored when empty or "/")
//
// Returns:
// - A Redactor; it is never nil
func NewRedactor(environ []string, homeDir, workDir string) *Redactor {
	type pair struct{ from, to string }

	var pairs []pair

	for _, kv := range environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || len(value) < minSecretLength || !secretNamePattern.MatchString(name) {
			continue
		}

		pairs = append(pairs, pair{from: value, to: redactedValue})
	}

	if workDir != "" && workDir != "/" {
		pairs = append(pairs, pair{from: workDir, to: "."})
	}

	if homeDir != "" && homeDir != "/" {
		pairs = append(pairs, pair{from: homeDir, to: "~"})
	}

	// strings.Replacer tries its old strings in argument order at each position, so
	// longer strings go first: the working directory usually sits under the home
	// directory, and a secret may contain a shorter one.
	sort.SliceStable(pairs, func(i, j int) bool { return len(pairs[i].from) > len(pairs[j].from) })

	args := make([]string, 0, 2*len(pairs))
	for _, p := range pairs {
		args = append(args, p.from, p.to)
	}

	return &Redactor{replacer: strings.NewReplacer(args...)}
}

// Redact returns s with secrets masked and local paths shortened. A nil
// Redactor returns s unchanged.
func (r *Redactor) Redact(s string) string {
	if r == nil || r.replacer == nil {
		return s
	}

	return r.replacer.Replace(s)
}
