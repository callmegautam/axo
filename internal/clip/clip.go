package clip

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/atotto/clipboard"
)

// OSC 52 asks the terminal to set the clipboard, which also works over SSH.
func Copy(text string) error {
	isRemote := os.Getenv("SSH_TTY") != ""
	if !isRemote && !clipboard.Unsupported {
		return clipboard.WriteAll(text)
	}
	if os.Getenv("TMUX") != "" {
		command := exec.Command("tmux", "load-buffer", "-w", "-")
		command.Stdin = strings.NewReader(text)
		return command.Run()
	}
	terminal, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return errors.New("no clipboard available")
	}
	defer terminal.Close()
	_, err = fmt.Fprintf(terminal, "\x1b]52;c;%s\a", base64.StdEncoding.EncodeToString([]byte(text)))
	return err
}

func Paste() (string, error) {
	return clipboard.ReadAll()
}

func Available() bool {
	return !clipboard.Unsupported || os.Getenv("SSH_TTY") != ""
}
