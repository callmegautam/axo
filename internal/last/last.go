package last

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	endOfLineMark = "\u2060"
	commandMark   = "\u2064"
)

var (
	errNoSource = errors.New("run inside tmux, kitty, or a shell started with `axo shell`")
	errNoMarks  = errors.New("no earlier command found, is the shell hook loaded? see `axo doctor`")
	errNoOutput = errors.New("the last command printed nothing")
)

type Block struct {
	Command string `json:"command"`
	Output  string `json:"output"`
}

// Blocks returns earlier commands, newest first.
type Source interface {
	Name() string
	Blocks(limit int) ([]Block, error)
}

func Detect() (Source, error) {
	if path := os.Getenv("AXO_LOG"); path != "" {
		return logSource{path}, nil
	}
	if pane := os.Getenv("TMUX_PANE"); pane != "" {
		return tmuxSource{pane}, nil
	}
	if os.Getenv("KITTY_WINDOW_ID") != "" {
		return kittySource{}, nil
	}
	return nil, errNoSource
}

// A run of `axo last` that only reported something is skipped, so repeating it copies the same thing.
func isOwnRun(block Block) bool {
	fields := strings.Fields(block.Command)
	if len(fields) < 2 || filepath.Base(fields[0]) != "axo" || fields[1] != "last" {
		return false
	}
	for _, prefix := range []string{"copied ", "hid ", "axo: "} {
		if strings.HasPrefix(block.Output, prefix) {
			return true
		}
	}
	return block.Output == ""
}

type FormatOptions struct {
	WithCommand bool
	Markdown    bool
}

func Format(blocks []Block, options FormatOptions) (string, error) {
	if len(blocks) == 0 {
		return "", errNoMarks
	}
	withCommand := options.WithCommand || len(blocks) > 1
	if !withCommand && blocks[0].Output == "" {
		return "", errNoOutput
	}
	parts := make([]string, 0, len(blocks))
	for i := len(blocks) - 1; i >= 0; i-- {
		part := blocks[i].Output
		if withCommand {
			part = strings.TrimRight("$ "+blocks[i].Command+"\n"+part, "\n")
		}
		parts = append(parts, part)
	}
	text := strings.Join(parts, "\n\n")
	if options.Markdown {
		fence := "```"
		for strings.Contains(text, fence) {
			fence += "`"
		}
		text = fence + "\n" + text + "\n" + fence
	}
	return text, nil
}

var secretPatterns = []struct {
	pattern     *regexp.Regexp
	replacement string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(-----END [A-Z ]*PRIVATE KEY-----|$)`), "[hidden private key]"},
	{regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`), "[hidden]"},
	{regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|npm_[A-Za-z0-9]{30,}|xox[abprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9_-]{20,}|AIza[0-9A-Za-z_-]{30,})`), "[hidden]"},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`), "[hidden]"},
	{regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/=-]{12,}`), "${1}[hidden]"},
	{regexp.MustCompile(`(://[^/\s:@]*:)[^/\s@]+@`), "${1}[hidden]@"},
	{regexp.MustCompile(`(?i)([A-Za-z0-9_.-]*(password|passwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)[A-Za-z0-9_.-]*["']?\s*[=:]\s*["']?)([^\s"',;\[]{4,})`), "${1}[hidden]"},
}

func Redact(text string) (string, int) {
	hidden := 0
	for _, secret := range secretPatterns {
		hidden += len(secret.pattern.FindAllStringIndex(text, -1))
		text = secret.pattern.ReplaceAllString(text, secret.replacement)
	}
	return text, hidden
}

func clean(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	output := strings.Trim(strings.Join(lines, "\n"), "\n")
	if mark := strings.LastIndex(output, endOfLineMark); mark > strings.LastIndex(output, "\n") {
		output = strings.TrimRight(output[:mark], "\n")
	}
	return output
}

func commandText(lines string) string {
	if _, after, found := strings.Cut(lines, commandMark); found {
		lines = after
	}
	lines, _, _ = strings.Cut(lines, commandMark)
	return strings.TrimSpace(strings.ReplaceAll(lines, endOfLineMark, ""))
}
