package last

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// How many commands back `last` can reach.
const maxWalk = 50

type tmuxSource struct{ pane string }

func (tmuxSource) Name() string { return "tmux" }

func (s tmuxSource) Blocks(limit int) ([]Block, error) {
	prompts, outputs, err := s.marks()
	if err != nil {
		return nil, err
	}
	var blocks []Block
	for i := 1; i < len(prompts) && len(blocks) < limit; i++ {
		block, err := s.block(prompts[i], prompts[i-1], outputs)
		if err != nil {
			return nil, err
		}
		if block.Command != "" && !isOwnRun(block) {
			blocks = append(blocks, block)
		}
	}
	if len(blocks) == 0 {
		return nil, errNoMarks
	}
	return blocks, nil
}

func (s tmuxSource) block(start, next int, outputs []int) (Block, error) {
	commandEnd := next
	hasOutput := false
	for _, output := range outputs {
		if output > start && output < next {
			commandEnd, hasOutput = output, true
		}
	}
	command, err := s.capture(start, commandEnd-1)
	if err != nil {
		return Block{}, err
	}
	block := Block{Command: commandText(command)}
	if hasOutput {
		text, err := s.capture(commandEnd, next-1)
		if err != nil {
			return Block{}, err
		}
		block.Output = clean(text)
	}
	return block, nil
}

func (s tmuxSource) capture(start, end int) (string, error) {
	return tmux("capture-pane", "-p", "-J", "-t", s.pane, "-S", strconv.Itoa(start), "-E", strconv.Itoa(end))
}

// Only copy mode can jump between prompt marks. The walk goes in on stdin because it is too long for arguments.
func (s tmuxSource) marks() (prompts, outputs []int, err error) {
	var script strings.Builder
	position := fmt.Sprintf("display-message -p -t %s '#{copy_cursor_y} #{scroll_position}'\n", s.pane)
	for _, flags := range []string{"", " -o"} {
		fmt.Fprintf(&script, "copy-mode -t %s\n%s", s.pane, position)
		for range maxWalk {
			fmt.Fprintf(&script, "send-keys -X -t %s previous-prompt%s\n%s", s.pane, flags, position)
		}
		fmt.Fprintf(&script, "send-keys -X -t %s cancel\n", s.pane)
	}
	command := exec.Command("tmux", "source-file", "-")
	command.Stdin = strings.NewReader(script.String())
	out, err := run(command)
	if err != nil {
		return nil, nil, err
	}
	lines, err := parsePositions(out)
	if err != nil {
		return nil, nil, err
	}
	walk := maxWalk + 1
	prompts = slices.Compact(lines[:walk])[1:]
	outputs = slices.Compact(lines[walk:])[1:]
	if len(prompts) == 0 {
		return nil, nil, errNoMarks
	}
	return prompts, outputs, nil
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
	if len(lines) != 2*(maxWalk+1) {
		return nil, errors.New("unexpected tmux reply")
	}
	return lines, nil
}

func tmux(args ...string) (string, error) {
	return run(exec.Command("tmux", args...))
}

func run(command *exec.Cmd) (string, error) {
	out, err := command.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("tmux failed: %s", strings.TrimSpace(string(exit.Stderr)))
	}
	if err != nil {
		return "", fmt.Errorf("tmux failed: %w", err)
	}
	return string(out), nil
}

type kittySource struct{}

func (kittySource) Name() string { return "kitty" }

func (kittySource) Blocks(limit int) ([]Block, error) {
	if limit > 1 {
		return nil, errors.New("kitty only gives the last output, use tmux or `axo shell` for more")
	}
	out, err := exec.Command("kitten", "@", "get-text", "--extent=last_cmd_output").Output()
	if err != nil {
		return nil, errors.New("kitty needs allow_remote_control and shell integration")
	}
	return []Block{{Output: clean(string(out))}}, nil
}

type logSource struct{ path string }

func (logSource) Name() string { return "axo shell" }

func (s logSource) Blocks(limit int) ([]Block, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errNoMarks
	}
	if err != nil {
		return nil, err
	}
	var recorded []Block
	if err := json.Unmarshal(data, &recorded); err != nil {
		return nil, err
	}
	var blocks []Block
	for i := len(recorded) - 1; i >= 0 && len(blocks) < limit; i-- {
		if !isOwnRun(recorded[i]) {
			blocks = append(blocks, recorded[i])
		}
	}
	if len(blocks) == 0 {
		return nil, errNoMarks
	}
	return blocks, nil
}
