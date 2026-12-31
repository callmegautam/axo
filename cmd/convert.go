package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/callmegautam/axo/internal/convert"
)

func printResult(value string, err error) error {
	if err != nil {
		return err
	}
	fmt.Println(value)
	return nil
}

func inputCommand(use, short string, transform func(string) (string, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(command *cobra.Command, args []string) error {
			text, err := argumentOrStdin(args)
			if err != nil {
				return err
			}
			return printResult(transform(text))
		},
	}
}

func convertCommands() []*cobra.Command {
	return []*cobra.Command{
		inputCommand("jwt [token]", "Decode a JWT locally, without checking it", func(token string) (string, error) {
			return convert.JWT(token, time.Now())
		}),
		timeCommand(), uuidCommand(), secretCommand(), base64Command(), urlCommand(), hashCommand(),
		inputCommand("json [text]", "Validate and pretty print JSON", convert.JSON),
	}
}

func timeCommand() *cobra.Command {
	var zones []string
	command := &cobra.Command{
		Use:   "time [timestamp or date]",
		Short: "Convert between unix timestamps, dates and time zones",
		Example: `  axo time
  axo time 1798675200
  axo time "2026-12-31 09:00" -z Europe/London`,
		RunE: func(command *cobra.Command, args []string) error {
			return printResult(convert.Time(strings.Join(args, " "), zones, time.Now()))
		},
	}
	command.Flags().StringSliceVarP(&zones, "zone", "z", nil, "also show these time zones")
	return command
}

func uuidCommand() *cobra.Command {
	var count int
	var isOrdered bool
	command := &cobra.Command{
		Use:   "uuid",
		Short: "Generate UUIDs",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			for range max(count, 1) {
				fmt.Println(convert.UUID(isOrdered, time.Now()))
			}
			return nil
		},
	}
	command.Flags().IntVarP(&count, "count", "n", 1, "how many")
	command.Flags().BoolVar(&isOrdered, "v7", false, "time ordered version 7")
	return command
}

func secretCommand() *cobra.Command {
	var length int
	var format string
	command := &cobra.Command{
		Use:   "secret",
		Short: "Generate a random secret",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return printResult(convert.Secret(length, format))
		},
	}
	command.Flags().IntVarP(&length, "length", "l", 32, "characters")
	command.Flags().StringVarP(&format, "format", "f", "alnum", "alnum, hex or base64")
	return command
}

func base64Command() *cobra.Command {
	var isDecode, isURLSafe bool
	command := inputCommand("b64 [text]", "Base64 encode or decode", func(text string) (string, error) {
		return convert.Base64(text, isDecode, isURLSafe)
	})
	command.Flags().BoolVarP(&isDecode, "decode", "d", false, "decode")
	command.Flags().BoolVar(&isURLSafe, "url", false, "URL safe alphabet")
	return command
}

func urlCommand() *cobra.Command {
	var isDecode bool
	command := inputCommand("url [text]", "URL encode or decode", func(text string) (string, error) {
		return convert.URL(text, isDecode)
	})
	command.Flags().BoolVarP(&isDecode, "decode", "d", false, "decode")
	return command
}

func hashCommand() *cobra.Command {
	var algorithm, expected string
	command := &cobra.Command{
		Use:   "hash [file]",
		Short: "Checksum a file or pipe, and verify a download",
		Example: `  axo hash app.tar.gz
  axo hash app.tar.gz --verify 9f86d08...`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			var reader io.Reader = os.Stdin
			if len(args) == 1 {
				file, err := os.Open(args[0])
				if err != nil {
					return err
				}
				defer file.Close()
				reader = file
			}
			if expected != "" && !command.Flags().Changed("algorithm") {
				algorithm = convert.GuessAlgorithm(expected)
			}
			sum, err := convert.Hash(reader, algorithm)
			if err != nil {
				return err
			}
			if expected == "" {
				fmt.Println(sum)
				return nil
			}
			if !strings.EqualFold(sum, strings.TrimSpace(expected)) {
				return fmt.Errorf("checksum does not match, got %s", sum)
			}
			fmt.Println("ok")
			return nil
		},
	}
	command.Flags().StringVarP(&algorithm, "algorithm", "a", "sha256", "md5, sha1, sha256 or sha512")
	command.Flags().StringVar(&expected, "verify", "", "checksum to compare with")
	return command
}
