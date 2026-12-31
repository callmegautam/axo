//go:build !windows

package record

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

func Shell() (int, error) {
	if os.Getenv("AXO_LOG") != "" {
		return 0, errors.New("already inside `axo shell`")
	}
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	dir, err := os.MkdirTemp(os.Getenv("XDG_RUNTIME_DIR"), "axo-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)
	log := filepath.Join(dir, "log.json")

	command := exec.Command(shell)
	command.Env = append(os.Environ(), "AXO_LOG="+log)
	terminal, err := pty.Start(command)
	if err != nil {
		return 0, err
	}
	defer terminal.Close()

	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)
	go func() {
		for range resize {
			_ = pty.InheritSize(os.Stdin, terminal)
		}
	}()
	resize <- syscall.SIGWINCH

	// Closing the pty ends the read loop, so the log is removed when the terminal window is closed.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGHUP, syscall.SIGTERM)
	defer signal.Stop(stop)
	go func() {
		<-stop
		terminal.Close()
	}()

	if state, err := term.MakeRaw(int(os.Stdin.Fd())); err == nil {
		defer term.Restore(int(os.Stdin.Fd()), state)
	}
	go func() { _, _ = io.Copy(terminal, os.Stdin) }()

	var state parser
	buffer := make([]byte, 32<<10)
	for {
		count, err := terminal.Read(buffer)
		if count > 0 {
			// Saved before echoing the prompt, so the log is ready when the next command runs.
			if state.feed(buffer[:count]) {
				if data, err := json.Marshal(state.blocks); err == nil {
					if err := os.WriteFile(log, data, 0o600); err != nil {
						fmt.Fprintln(os.Stderr, "axo:", err)
					}
				}
			}
			_, _ = os.Stdout.Write(buffer[:count])
		}
		if err != nil {
			break
		}
	}
	var exit *exec.ExitError
	if err := command.Wait(); errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, nil
}
