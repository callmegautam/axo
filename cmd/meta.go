package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"

	"github.com/callmegautam/axo/internal/update"
)

func metaCommands() []*cobra.Command {
	var isCheckOnly bool
	updateCommand := &cobra.Command{
		Use:   "update",
		Short: "Update axo to the latest release",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			message, err := update.Run(currentVersion(), isCheckOnly)
			if err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, message)
			return nil
		},
	}
	updateCommand.Flags().BoolVar(&isCheckOnly, "check", false, "only say if there is a newer version")

	var isMarkdown bool
	manCommand := &cobra.Command{
		Use:    "man <folder>",
		Short:  "Write man pages",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			if err := os.MkdirAll(args[0], 0o755); err != nil {
				return err
			}
			root := command.Root()
			root.DisableAutoGenTag = true
			if isMarkdown {
				return doc.GenMarkdownTree(root, args[0])
			}
			return doc.GenManTree(root, &doc.GenManHeader{Title: "AXO", Section: "1"}, args[0])
		},
	}
	manCommand.Flags().BoolVar(&isMarkdown, "markdown", false, "write markdown instead")
	return []*cobra.Command{updateCommand, manCommand}
}
