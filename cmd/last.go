package cmd

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/callmegautam/axo/internal/clip"
	"github.com/callmegautam/axo/internal/last"
	"github.com/callmegautam/axo/internal/record"
	"github.com/callmegautam/axo/internal/ui"
)

var (
	//go:embed hooks/hook.zsh
	zshHook string
	//go:embed hooks/hook.bash
	bashHook string
	//go:embed hooks/hook.fish
	fishHook string
)

const pickLimit = 20

type lastOptions struct {
	withCommand, markdown, print, pick, raw bool
}

func lastCommands() []*cobra.Command {
	var options lastOptions
	lastCommand := &cobra.Command{
		Use:   "last [count]",
		Short: "Copy the previous command's output",
		Example: `  axo last          copy the previous output
  axo last 3        the last three, with their commands
  axo last -c --md  with the command, in a code fence
  axo last --pick   choose from recent commands`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			return runLast(options, args)
		},
	}
	flags := lastCommand.Flags()
	flags.BoolVarP(&options.withCommand, "command", "c", false, "include the command")
	flags.BoolVar(&options.markdown, "md", false, "wrap in a code fence")
	flags.BoolVar(&options.print, "print", false, "print instead of copying")
	flags.BoolVar(&options.pick, "pick", false, "choose from recent commands")
	flags.BoolVar(&options.raw, "raw", false, "do not hide tokens, keys and passwords")

	initCommand := &cobra.Command{
		Use:       "init zsh|bash|fish",
		Short:     "Print the shell hook",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"zsh", "bash", "fish"},
		RunE: func(command *cobra.Command, args []string) error {
			hook, ok := map[string]string{"zsh": zshHook, "bash": bashHook, "fish": fishHook}[args[0]]
			if !ok {
				return errors.New("supported shells: zsh, bash, fish")
			}
			fmt.Print(hook)
			return nil
		},
	}

	shellCommand := &cobra.Command{
		Use:   "shell",
		Short: "Start a recorded shell, so `last` works without tmux",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			code, err := record.Shell()
			if err == nil && code != 0 {
				return exitCode(code)
			}
			return err
		},
	}

	doctorCommand := &cobra.Command{
		Use:   "doctor",
		Short: "Check the shell hook, terminal and clipboard",
		Args:  cobra.NoArgs,
		RunE:  runDoctor,
	}
	return []*cobra.Command{lastCommand, initCommand, shellCommand, doctorCommand}
}

func runLast(options lastOptions, args []string) error {
	count := 1
	if len(args) == 1 {
		parsed, err := strconv.Atoi(args[0])
		if err != nil || parsed < 1 {
			return errors.New("count must be a positive number")
		}
		count = parsed
	}
	source, err := last.Detect()
	if err != nil {
		return err
	}
	limit := count
	if options.pick {
		limit = pickLimit
	}
	blocks, err := source.Blocks(limit)
	if err != nil {
		return err
	}
	if options.pick {
		labels := make([]string, len(blocks))
		for i, block := range blocks {
			labels[i] = block.Command
		}
		chosen, err := ui.Choose("command", labels)
		if err != nil {
			return err
		}
		blocks = blocks[chosen : chosen+1]
	}
	text, err := last.Format(blocks, last.FormatOptions{WithCommand: options.withCommand, Markdown: options.markdown})
	if err != nil {
		return err
	}
	if !options.raw {
		var hidden int
		text, hidden = last.Redact(text)
		if hidden > 0 {
			fmt.Fprintf(os.Stderr, "hid %d secret(s), use --raw to keep them\n", hidden)
		}
	}
	if options.print {
		fmt.Println(text)
		return nil
	}
	if err := clip.Copy(text); err != nil {
		return err
	}
	if len(blocks) > 1 {
		fmt.Fprintf(os.Stderr, "copied the last %d commands\n", len(blocks))
	} else {
		fmt.Fprintln(os.Stderr, "copied the last output")
	}
	return nil
}

func runDoctor(command *cobra.Command, _ []string) error {
	isHealthy := true
	check := func(passed bool, good, bad string) {
		if passed {
			fmt.Println("ok  ", good)
			return
		}
		isHealthy = false
		fmt.Println("fail", bad)
	}
	check(os.Getenv("AXO_HOOK") != "", "shell hook loaded", `shell hook not loaded, add: eval "$(axo init zsh)"`)
	source, err := last.Detect()
	if err != nil {
		check(false, "", err.Error())
	} else {
		check(true, "reading output through "+source.Name(), "")
	}
	if os.Getenv("TMUX") != "" {
		version, err := exec.Command("tmux", "-V").Output()
		check(err == nil, strings.TrimSpace(string(version)), "tmux is not on PATH")
	}
	check(clip.Available(), "clipboard available", "no clipboard tool, install wl-clipboard or xclip")
	if !isHealthy {
		return exitCode(1)
	}
	return nil
}
