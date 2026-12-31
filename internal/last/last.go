package last

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Printed after copying, and skipped when looking for output so a second run copies the same thing.
const CopiedMessage = "copied the last output"

const endOfLineMark = "\u2060"

var (
	errNoTmux   = errors.New("needs to run inside tmux")
	errNoMarks  = errors.New("no earlier command found, is the zsh hook loaded?")
	errNoOutput = errors.New("the last command printed nothing")
)

func Output(pane string) (string, error) {
	if pane == "" {
		return "", errNoTmux
	}
	for back := 0; ; back++ {
		text, err := read(pane, back)
		if err != nil || text != CopiedMessage {
			return text, err
		}
	}
}

func read(pane string, back int) (string, error) {
	start, end, err := findRange(pane, back)
	if err != nil {
		return "", err
	}
	text, err := tmux("capture-pane", "-p", "-J", "-t", pane, "-S", strconv.Itoa(start), "-E", strconv.Itoa(end))
	if err != nil {
		return "", err
	}
	return clean(text)
}

// Only copy mode can jump between prompt marks, so walk them there and leave again in one call.
func findRange(pane string, back int) (int, int, error) {
	position := []string{";", "display-message", "-p", "-t", pane, "#{copy_cursor_y} #{scroll_position}"}
	jump := func(command ...string) []string {
		return append([]string{";", "send-keys", "-X", "-t", pane}, command...)
	}

	args := []string{"copy-mode", "-t", pane}
	args = append(args, position...)
	for range back + 1 {
		args = append(args, jump("previous-prompt")...)
	}
	args = append(args, position...)
	args = append(args, jump("previous-prompt")...)
	args = append(args, position...)
	args = append(args, jump("next-prompt")...)
	args = append(args, jump("previous-prompt", "-o")...)
	args = append(args, position...)
	args = append(args, jump("cancel")...)

	out, err := tmux(args...)
	if err != nil {
		return 0, 0, err
	}
	lines, err := parsePositions(out)
	if err != nil {
		return 0, 0, err
	}
	return outputRange(lines[0], lines[1], lines[2], lines[3])
}

// Lines are numbered like capture-pane does: 0 is the top visible line, history is negative.
func parsePositions(out string) ([]int, error) {
	var lines []int
	for _, row := range strings.Split(strings.TrimSpace(out), "\n") {
		var cursor, scroll int
		if _, err := fmt.Sscan(row, &cursor, &scroll); err != nil {
			return nil, fmt.Errorf("unexpected tmux reply %q", row)
		}
		lines = append(lines, cursor-scroll)
	}
	if len(lines) != 4 {
		return nil, fmt.Errorf("unexpected tmux reply %q", out)
	}
	return lines, nil
}

func outputRange(origin, endPrompt, previousPrompt, outputStart int) (int, int, error) {
	if endPrompt == origin || previousPrompt == endPrompt {
		return 0, 0, errNoMarks
	}
	// tmux skips past a command with no output and lands on an older one.
	if outputStart <= previousPrompt || outputStart >= endPrompt {
		return 0, 0, errNoOutput
	}
	return outputStart, endPrompt - 1, nil
}

func clean(text string) (string, error) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	output := strings.Trim(strings.Join(lines, "\n"), "\n")
	if mark := strings.LastIndex(output, endOfLineMark); mark > strings.LastIndex(output, "\n") {
		output = output[:mark]
	}
	if output == "" {
		return "", errNoOutput
	}
	return output, nil
}

func tmux(args ...string) (string, error) {
	out, err := exec.Command("tmux", args...).Output()
	if err != nil {
		return "", fmt.Errorf("tmux failed: %w", err)
	}
	return string(out), nil
}
