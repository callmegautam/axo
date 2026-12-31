package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/callmegautam/axo/internal/clip"
	"github.com/callmegautam/axo/internal/extract"
	"github.com/callmegautam/axo/internal/ports"
	"github.com/callmegautam/axo/internal/ui"
)

func systemCommands() []*cobra.Command {
	return []*cobra.Command{portCommand(), extractCommand(), clipCommand()}
}

func portCommand() *cobra.Command {
	var shouldKill, assumeYes, isDryRun, asJSON bool
	command := &cobra.Command{
		Use:   "port [number]",
		Short: "Show what is using a port, and stop it",
		Example: `  axo port              list listening ports
  axo port 3000         what is on 3000
  axo port 3000 --kill  stop it`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			wanted := 0
			if len(args) == 1 {
				number, err := strconv.Atoi(args[0])
				if err != nil || number < 1 || number > 65535 {
					return errors.New("port must be between 1 and 65535")
				}
				wanted = number
			}
			if shouldKill && wanted == 0 {
				return errors.New("--kill needs a port number")
			}
			listeners, err := ports.List(wanted)
			if err != nil {
				return err
			}
			if asJSON {
				if err := printJSON(os.Stdout, listeners); err != nil {
					return err
				}
			} else if len(listeners) > 0 {
				table := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
				fmt.Fprintln(table, "PORT\tPID\tPROCESS\tADDRESS")
				for _, listener := range listeners {
					pid := "?"
					if listener.PID > 0 {
						pid = strconv.Itoa(listener.PID)
					}
					fmt.Fprintf(table, "%d\t%s\t%s\t%s\n", listener.Port, pid, listener.Process, listener.Address)
				}
				if err := table.Flush(); err != nil {
					return err
				}
			}
			if len(listeners) == 0 {
				fmt.Fprintln(os.Stderr, "nothing is listening")
				return exitCode(1)
			}
			if !shouldKill {
				return nil
			}
			return killListeners(listeners, assumeYes, isDryRun)
		},
	}
	flags := command.Flags()
	flags.BoolVar(&shouldKill, "kill", false, "stop the process using the port")
	flags.BoolVarP(&assumeYes, "yes", "y", false, "do not ask")
	flags.BoolVar(&isDryRun, "dry-run", false, "only say what would be stopped")
	flags.BoolVar(&asJSON, "json", false, "output JSON")
	return command
}

func killListeners(listeners []ports.Listener, assumeYes, isDryRun bool) error {
	done := map[int]bool{}
	for _, listener := range listeners {
		if done[listener.PID] {
			continue
		}
		done[listener.PID] = true
		if listener.PID <= 0 {
			return errors.New("the process belongs to another user, try with sudo")
		}
		label := fmt.Sprintf("%s (pid %d)", listener.Process, listener.PID)
		if isDryRun {
			fmt.Fprintln(os.Stderr, "would stop", label)
			continue
		}
		if err := ui.Confirm("stop "+label+"?", assumeYes); err != nil {
			return err
		}
		if err := ports.Kill(listener.PID); err != nil {
			return fmt.Errorf("could not stop %s: %w", label, err)
		}
		fmt.Fprintln(os.Stderr, "stopped", label)
	}
	return nil
}

func extractCommand() *cobra.Command {
	var destination string
	var isDryRun bool
	command := &cobra.Command{
		Use:   "x <archive>",
		Short: "Extract any archive into its own folder",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			if isDryRun {
				fmt.Fprintln(os.Stderr, "would extract into", extract.Destination(args[0], destination))
				return nil
			}
			path, err := extract.Extract(args[0], destination)
			if err != nil {
				return err
			}
			fmt.Println(path)
			return nil
		},
	}
	command.Flags().StringVarP(&destination, "output", "o", "", "folder or file to create")
	command.Flags().BoolVar(&isDryRun, "dry-run", false, "only say where it would go")
	return command
}

func clipCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "clip [file]",
		Short: "Copy from a pipe or file, paste when run alone",
		Example: `  cat notes.txt | axo clip
  axo clip notes.txt
  axo clip > pasted.txt`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			var data []byte
			var err error
			info, statError := os.Stdin.Stat()
			switch {
			case len(args) == 1:
				data, err = os.ReadFile(args[0])
			case statError == nil && (info.Mode()&os.ModeNamedPipe != 0 || info.Mode().IsRegular()):
				data, err = io.ReadAll(os.Stdin)
			default:
				text, err := clip.Paste()
				if err != nil {
					return err
				}
				_, err = fmt.Print(text)
				return err
			}
			if err != nil {
				return err
			}
			return clip.Copy(string(data))
		},
	}
}
