package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type terminalCase struct {
	name     string
	commands []string
	last     string
	want     string
}

func TestLast(t *testing.T) {
	long := make([]string, 200)
	for i := range long {
		long[i] = strconv.Itoa(i + 1)
	}
	runTerminalCases(t, "zsh", false, []terminalCase{
		{"single line", []string{"echo hello"}, "last", "hello"},
		{"longer than the screen", []string{"seq 200"}, "last", strings.Join(long, "\n")},
		{"wrapped line is joined", []string{"printf 'x%.0s' {1..150}; echo"}, "last", strings.Repeat("x", 150)},
		{"colors are stripped", []string{`printf '\e[31mred\e[0m\n'`}, "last", "red"},
		{"no trailing newline", []string{"printf abc"}, "last", "abc"},
		{"real percent sign is kept", []string{"echo 100%"}, "last", "100%"},
		{"blank lines inside are kept", []string{`printf 'a\n\nb\n'`}, "last", "a\n\nb"},
		{"only the latest command", []string{"echo old", "echo new"}, "last", "new"},
		{"after clear", []string{"clear", "echo fresh"}, "last", "fresh"},
		{"no output does not fall back", []string{"echo old", "true"}, "last", "axo: the last command printed nothing"},
		{"copying twice keeps the output", []string{"echo hello", "axo last", "axo last"}, "last", "hello"},
		{"empty enter is ignored", []string{"echo one", ""}, "last", "one"},
		{"last three", []string{"echo one", "true", "echo two"}, "last 3", "$ echo one\none\n\n$ true\n\n$ echo two\ntwo"},
		{"with command", []string{"echo one"}, "last -c", "$ echo one\none"},
		{"markdown", []string{"echo one"}, "last --md", "```\none\n```"},
		{"secrets are hidden", []string{"echo API_KEY=abcdef123456"}, "last", "hid 1 secret(s), use --raw to keep them\nAPI_KEY=[hidden]"},
		{"raw keeps secrets", []string{"echo API_KEY=abcdef123456"}, "last --raw", "API_KEY=abcdef123456"},
		{"no earlier command", nil, "last", "axo: no earlier command found, is the shell hook loaded? see `axo doctor`"},
	})
}

func TestLastBash(t *testing.T) {
	runTerminalCases(t, "bash", false, []terminalCase{
		{"single line", []string{"echo hello"}, "last", "hello"},
		{"with command", []string{"echo one"}, "last -c", "$ echo one\none"},
		{"no trailing newline", []string{"printf abc"}, "last", "abc"},
		{"no output", []string{"echo old", "true"}, "last", "axo: the last command printed nothing"},
	})
}

func TestRecordedShell(t *testing.T) {
	for _, shell := range []string{"zsh", "bash"} {
		t.Run(shell, func(t *testing.T) {
			runTerminalCases(t, shell, true, []terminalCase{
				{"single line", []string{"echo old", "echo hello"}, "last", "hello"},
				{"colors and no newline", []string{`printf '\e[31mred\e[0m'`}, "last", "red"},
				{"last two", []string{"echo one", "echo two"}, "last 2", "$ echo one\none\n\n$ echo two\ntwo"},
			})
		})
	}
}

func runTerminalCases(t *testing.T, shell string, isRecorded bool, cases []terminalCase) {
	t.Helper()
	for _, tool := range []string{"tmux", shell} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}

	dir := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(dir, "axo"), ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s", out)
	}
	export := "export WAYLAND_DISPLAY=fake PATH=" + dir + ":$PATH\n"
	start := "zsh -d -i"
	if shell == "bash" {
		start = "bash --noprofile --rcfile " + filepath.Join(dir, "bashrc") + " -i"
	}
	for name, content := range map[string]string{
		".zshrc":   export + "PROMPT=$'\\n%~ on main\\n> '\neval \"$(axo init zsh)\"\n",
		"bashrc":   export + "PS1='\\w\\n$ '\neval \"$(axo init bash)\"\n",
		"shell":    "#!/bin/sh\nexec " + start + "\n",
		"wl-copy":  "#!/bin/sh\ncat > " + filepath.Join(dir, "clipboard") + "\n",
		"wl-paste": "#!/bin/sh\ncat " + filepath.Join(dir, "clipboard") + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	for i, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			socket := fmt.Sprintf("axo-test-%d-%s-%v-%d", os.Getpid(), shell, isRecorded, i)
			tmux := func(args ...string) {
				out, err := exec.Command("tmux", append([]string{"-L", socket, "-f", "/dev/null"}, args...)...).CombinedOutput()
				if err != nil {
					t.Fatalf("tmux %v: %s", args, out)
				}
			}
			send := func(command string) {
				time.Sleep(400 * time.Millisecond)
				tmux("send-keys", "-l", command)
				tmux("send-keys", "Enter")
			}
			tmux("new-session", "-d", "-x", "80", "-y", "24", "-e", "ZDOTDIR="+dir, "-e", "HISTFILE=/dev/null", start)
			defer exec.Command("tmux", "-L", socket, "kill-server").Run()
			os.Remove(filepath.Join(dir, "clipboard"))

			if isRecorded {
				send("SHELL=" + filepath.Join(dir, "shell") + " " + filepath.Join(dir, "axo") + " shell")
				time.Sleep(time.Second)
			}
			result := filepath.Join(dir, fmt.Sprintf("result-%d", i))
			for _, command := range test.commands {
				send(command)
			}
			send("axo " + test.last + " --print > " + result + " 2>&1; touch " + result + ".done")
			waitFor(t, result+".done")
			defer os.Remove(result + ".done")

			got, err := os.ReadFile(result)
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimRight(string(got), "\n") != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func waitFor(t *testing.T, path string) {
	t.Helper()
	for range 100 {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timed out waiting for axo")
}
