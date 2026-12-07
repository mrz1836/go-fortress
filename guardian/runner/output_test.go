package runner

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// numberedLines returns n lines "line 1" .. "line n" joined by newlines.
func numberedLines(n int) string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}

	return strings.Join(lines, "\n")
}

func TestOutputTail(t *testing.T) {
	tests := []struct {
		name     string
		output   string
		maxLines int
		maxBytes int
		want     string
	}{
		{
			name:     "empty output",
			output:   "",
			maxLines: 60,
			maxBytes: 1024,
			want:     "",
		},
		{
			name:     "whitespace and color codes only",
			output:   " \n\t\r\n\x1b[0m\n",
			maxLines: 60,
			maxBytes: 1024,
			want:     "",
		},
		{
			name:     "short output kept whole",
			output:   "a\nb\nc\n",
			maxLines: 60,
			maxBytes: 1024,
			want:     "a\nb\nc",
		},
		{
			name:     "exactly max lines kept whole",
			output:   numberedLines(3),
			maxLines: 3,
			maxBytes: 1024,
			want:     "line 1\nline 2\nline 3",
		},
		{
			name:     "long output keeps the last lines",
			output:   numberedLines(10),
			maxLines: 3,
			maxBytes: 1024,
			want:     "[... 7 earlier lines omitted]\nline 8\nline 9\nline 10",
		},
		{
			name:     "trailing blank lines do not use up the line budget",
			output:   numberedLines(5) + "\n\n\n   \n",
			maxLines: 2,
			maxBytes: 1024,
			want:     "[... 3 earlier lines omitted]\nline 4\nline 5",
		},
		{
			name:     "windows and carriage-return line endings are normalized",
			output:   "a\r\nb\rc",
			maxLines: 60,
			maxBytes: 1024,
			want:     "a\nb\nc",
		},
		{
			name:     "ANSI color codes are stripped",
			output:   "\x1b[31mError:\x1b[0m job failed",
			maxLines: 60,
			maxBytes: 1024,
			want:     "Error: job failed",
		},
		{
			name:     "zero max lines keeps every line",
			output:   numberedLines(4),
			maxLines: 0,
			maxBytes: 0,
			want:     numberedLines(4),
		},
		{
			name:     "byte cap cuts at a line boundary",
			output:   "first line\nsecond line\nthird",
			maxLines: 60,
			maxBytes: 14,
			want:     "[... earlier output omitted; last 5 bytes]\nthird",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, OutputTail(tt.output, tt.maxLines, tt.maxBytes))
		})
	}
}

func TestOutputTailByteCapWithoutNewlineKeepsValidUTF8(t *testing.T) {
	// One long line of multi-byte characters: the cut cannot move to a line
	// start, so it must move to the next character boundary instead.
	output := strings.Repeat("é", 100) // 200 bytes

	tail := OutputTail(output, 60, 51)

	body := strings.TrimPrefix(tail, "[... earlier output omitted; last 50 bytes]\n")
	require.NotEqual(t, tail, body, "tail should carry the truncation marker")
	assert.True(t, utf8.ValidString(body), "tail must stay valid UTF-8")
	assert.Len(t, body, 50)
}

func TestOutputTailDefaultLimits(t *testing.T) {
	tail := OutputTail(numberedLines(500), DefaultTailLines, DefaultTailBytes)

	lines := strings.Split(tail, "\n")
	require.Len(t, lines, DefaultTailLines+1, "marker line plus the kept lines")
	assert.Equal(t, "[... 440 earlier lines omitted]", lines[0])
	assert.Equal(t, "line 500", lines[len(lines)-1])
	assert.LessOrEqual(t, len(tail), DefaultTailBytes+64)
}

func TestRedactorRedact(t *testing.T) {
	environ := []string{
		"GITHUB_TOKEN=ghs_abcdefghijklmnop",
		"MY_API_KEY=key-1234567890",
		"DB_PASSWORD=short",        // too short to mask safely
		"PATH=/usr/bin:/bin",       // not a secret name
		"EMPTY_SECRET=",            // nothing to mask
		"MALFORMED_TOKEN_NO_VALUE", // no "=": ignored
	}
	r := NewRedactor(environ, "/home/runner", "/home/runner/work/repo/repo")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "token value masked",
			input: "Authorization: token ghs_abcdefghijklmnop",
			want:  "Authorization: token ***",
		},
		{
			name:  "api key masked",
			input: "key=key-1234567890;",
			want:  "key=***;",
		},
		{
			name:  "short secret left alone",
			input: "password is short",
			want:  "password is short",
		},
		{
			name:  "non-secret variable left alone",
			input: "PATH=/usr/bin:/bin",
			want:  "PATH=/usr/bin:/bin",
		},
		{
			name:  "working directory shortened before the home directory",
			input: "docker cp src=/home/runner/work/repo/repo/.github/ci-tester/fixtures/lint-fail/.",
			want:  "docker cp src=./.github/ci-tester/fixtures/lint-fail/.",
		},
		{
			name:  "home directory shortened",
			input: "docker cp src=/home/runner/.cache/act/actions-setup-go@v5/",
			want:  "docker cp src=~/.cache/act/actions-setup-go@v5/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, r.Redact(tt.input))
		})
	}
}

func TestRedactorIgnoresRootAndEmptyDirectories(t *testing.T) {
	r := NewRedactor(nil, "/", "")

	assert.Equal(t, "/usr/bin and /tmp", r.Redact("/usr/bin and /tmp"))
}

func TestRedactorNilIsNoOp(t *testing.T) {
	var r *Redactor

	assert.Equal(t, "unchanged", r.Redact("unchanged"))
}
