package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"

	"github.com/callmegautam/axo/internal/config"
	"github.com/callmegautam/axo/internal/ui"
)

var version = ""

// Lets a command set the exit code without printing an error.
type exitCode int

func (e exitCode) Error() string { return "exit status" }

func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "axo",
		Short:         "Small tools for the terminal",
		Version:       currentVersion(),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE:          runMenu,
	}
	root.AddCommand(lastCommands()...)
	root.AddCommand(systemCommands()...)
	root.AddCommand(shareCommands()...)
	root.AddCommand(projectCommands()...)
	root.AddCommand(convertCommands()...)
	root.AddCommand(metaCommands()...)
	return root
}

func runMenu(command *cobra.Command, _ []string) error {
	if !ui.IsInteractive() {
		return command.Help()
	}
	var tools []*cobra.Command
	var labels []string
	for _, tool := range command.Commands() {
		if tool.IsAvailableCommand() {
			tools = append(tools, tool)
			labels = append(labels, fmt.Sprintf("%-10s %s", tool.Name(), tool.Short))
		}
	}
	chosen, err := ui.Choose("axo", labels)
	if err != nil {
		return err
	}
	tool := tools[chosen]
	line, err := ui.Prompt("axo " + tool.Use + " ")
	if err != nil {
		return err
	}
	command.SetArgs(append([]string{tool.Name()}, strings.Fields(line)...))
	return command.Execute()
}

func Execute() int {
	root := newRoot()
	settings, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "axo:", err)
		return 1
	}
	root.SetArgs(settings.Apply(os.Args[1:]))
	err = root.Execute()
	var code exitCode
	switch {
	case err == nil, errors.Is(err, ui.ErrCancelled):
		return 0
	case errors.As(err, &code):
		return int(code)
	}
	fmt.Fprintln(os.Stderr, "axo:", err)
	return 1
}

func printJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func argumentOrStdin(args []string) (string, error) {
	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}
	if ui.StdinIsTerminal() {
		return "", errors.New("pass a value or pipe one in")
	}
	data, err := io.ReadAll(os.Stdin)
	return strings.TrimRight(string(data), "\n"), err
}
