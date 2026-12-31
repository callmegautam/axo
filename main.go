package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"

	"github.com/atotto/clipboard"
	"github.com/callmegautam/axo/internal/last"
)

//go:embed hook.zsh
var zshHook string

const usage = `axo: small tools for the terminal

  axo last           copy the previous command's output
  axo last --print   print it instead of copying

Setup, in .zshrc after your prompt is set up:
  eval "$(axo init zsh)"
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "axo:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 2 && args[0] == "init" && args[1] == "zsh":
		fmt.Print(zshHook)
		return nil
	case len(args) == 1 && args[0] == "last":
		return copyLast(false)
	case len(args) == 2 && args[0] == "last" && args[1] == "--print":
		return copyLast(true)
	case len(args) == 0 || args[0] == "--help" || args[0] == "-h":
		fmt.Print(usage)
		return nil
	}
	return errors.New("unknown command, see axo --help")
}

func copyLast(shouldPrint bool) error {
	output, err := last.Output(os.Getenv("TMUX_PANE"))
	if err != nil {
		return err
	}
	if shouldPrint {
		fmt.Println(output)
		return nil
	}
	if err := clipboard.WriteAll(output); err != nil {
		return fmt.Errorf("could not copy: %w", err)
	}
	fmt.Fprintln(os.Stderr, last.CopiedMessage)
	return nil
}
