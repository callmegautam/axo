package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/callmegautam/axo/internal/project"
	"github.com/callmegautam/axo/internal/ui"
)

func projectCommands() []*cobra.Command {
	return []*cobra.Command{envCommand(), runCommand(), cleanCommand(), sizeCommand()}
}

func envCommand() *cobra.Command {
	var example, file string
	var asJSON bool
	command := &cobra.Command{
		Use:   "env",
		Short: "Compare .env keys with .env.example, without values",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			difference, err := project.CompareEnv(example, file)
			if err != nil {
				return err
			}
			if asJSON {
				if err := printJSON(os.Stdout, difference); err != nil {
					return err
				}
			} else {
				for _, key := range difference.Missing {
					fmt.Println("missing", key)
				}
				for _, key := range difference.Extra {
					fmt.Println("extra  ", key)
				}
				if len(difference.Missing)+len(difference.Extra) == 0 {
					fmt.Fprintln(os.Stderr, "keys match")
				}
			}
			if len(difference.Missing) > 0 {
				return exitCode(1)
			}
			return nil
		},
	}
	command.Flags().StringVar(&example, "example", ".env.example", "file listing the keys")
	command.Flags().StringVar(&file, "file", ".env", "file to check")
	command.Flags().BoolVar(&asJSON, "json", false, "output JSON")
	return command
}

func runCommand() *cobra.Command {
	var isDryRun bool
	command := &cobra.Command{
		Use:   "run [script] [args]",
		Short: "Run a script from package.json, Makefile or justfile",
		RunE: func(command *cobra.Command, args []string) error {
			scripts, err := project.Scripts(".")
			if err != nil {
				return err
			}
			var script project.Script
			if len(args) == 0 {
				labels := make([]string, len(scripts))
				for i, found := range scripts {
					labels[i] = fmt.Sprintf("%-20s %s", found.Name, strings.Join(found.Argv, " "))
				}
				chosen, err := ui.Choose("run", labels)
				if err != nil {
					return err
				}
				script = scripts[chosen]
			} else {
				for _, found := range scripts {
					if found.Name == args[0] {
						script = found
						break
					}
				}
				if script.Name == "" {
					return fmt.Errorf("no script called %s", args[0])
				}
				args = args[1:]
			}
			argv := append(script.Argv, args...)
			fmt.Fprintln(os.Stderr, "$", strings.Join(argv, " "))
			if isDryRun {
				return nil
			}
			process := exec.Command(argv[0], argv[1:]...)
			process.Stdin, process.Stdout, process.Stderr = os.Stdin, os.Stdout, os.Stderr
			err = process.Run()
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				return exitCode(exit.ExitCode())
			}
			return err
		},
	}
	command.Flags().SetInterspersed(false)
	command.Flags().BoolVar(&isDryRun, "dry-run", false, "only print the command")
	return command
}

func cleanCommand() *cobra.Command {
	var assumeYes, isDryRun, asJSON bool
	command := &cobra.Command{
		Use:   "clean [folder]",
		Short: "Find and delete build and dependency folders",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			folder := "."
			if len(args) == 1 {
				folder = args[0]
			}
			found, err := project.Removable(folder)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(os.Stdout, found)
			}
			if len(found) == 0 {
				fmt.Fprintln(os.Stderr, "nothing to clean")
				return nil
			}
			labels := make([]string, len(found))
			for i, entry := range found {
				labels[i] = fmt.Sprintf("%8s  %s", project.HumanSize(entry.Size), entry.Path)
			}
			if isDryRun {
				fmt.Println(strings.Join(labels, "\n"))
				return nil
			}
			chosen := make([]int, len(found))
			for i := range chosen {
				chosen[i] = i
			}
			if !assumeYes {
				if chosen, err = ui.ChooseMany("delete", labels); err != nil {
					if !ui.IsInteractive() {
						return errors.New("not a terminal, pass --yes or --dry-run")
					}
					return err
				}
				if len(chosen) == 0 {
					return ui.ErrCancelled
				}
				if err := ui.Confirm(fmt.Sprintf("delete %d folder(s)?", len(chosen)), false); err != nil {
					return err
				}
			}
			for _, i := range chosen {
				if err := os.RemoveAll(found[i].Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				fmt.Fprintln(os.Stderr, "deleted", found[i].Path)
			}
			return nil
		},
	}
	command.Flags().BoolVarP(&assumeYes, "yes", "y", false, "delete everything found without asking")
	command.Flags().BoolVar(&isDryRun, "dry-run", false, "only list")
	command.Flags().BoolVar(&asJSON, "json", false, "list as JSON")
	return command
}

func sizeCommand() *cobra.Command {
	var limit int
	var asJSON bool
	command := &cobra.Command{
		Use:   "size [folder]",
		Short: "Show what is taking space in a folder",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			folder := "."
			if len(args) == 1 {
				folder = args[0]
			}
			entries, total, err := project.Sizes(folder)
			if err != nil {
				return err
			}
			if limit > 0 && len(entries) > limit {
				entries = entries[:limit]
			}
			if asJSON {
				return printJSON(os.Stdout, map[string]any{"total": total, "entries": entries})
			}
			for _, entry := range entries {
				fmt.Printf("%8s  %s\n", project.HumanSize(entry.Size), entry.Path)
			}
			fmt.Printf("%8s  total\n", project.HumanSize(total))
			return nil
		},
	}
	command.Flags().IntVarP(&limit, "limit", "n", 15, "entries to show, 0 for all")
	command.Flags().BoolVar(&asJSON, "json", false, "output JSON")
	return command
}
