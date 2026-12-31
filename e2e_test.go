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

func TestLast(t *testing.T) {
	for _, tool := range []string{"tmux", "zsh"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}

	dir := t.TempDir()
	binary := filepath.Join(dir, "axo")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s", out)
	}
	fakeClipboard(t, dir)
	rc := "export WAYLAND_DISPLAY=fake PATH=" + dir + ":$PATH\nPROMPT=$'\\n%~ on main\\n> '\neval \"$(" + binary + " init zsh)\"\n"
	if err := os.WriteFile(filepath.Join(dir, ".zshrc"), []byte(rc), 0o600); err != nil {
		t.Fatal(err)
	}

	long := make([]string, 200)
	for i := range long {
		long[i] = strconv.Itoa(i + 1)
	}
	wide := strings.Repeat("x", 150)

	cases := []struct {
		name     string
		commands []string
		want     string
	}{
		{"single line", []string{"echo hello"}, "hello"},
		{"longer than the screen", []string{"seq 200"}, strings.Join(long, "\n")},
		{"wrapped line is joined", []string{"printf 'x%.0s' {1..150}; echo"}, wide},
		{"colors are stripped", []string{`printf '\e[31mred\e[0m\n'`}, "red"},
		{"no trailing newline", []string{"printf abc"}, "abc"},
		{"real percent sign is kept", []string{"echo 100%"}, "100%"},
		{"blank lines inside are kept", []string{`printf 'a\n\nb\n'`}, "a\n\nb"},
		{"only the latest command", []string{"echo old", "echo new"}, "new"},
		{"after clear", []string{"clear", "echo fresh"}, "fresh"},
		{"no output does not fall back", []string{"echo old", "true"}, "axo: the last command printed nothing"},
		{"copying twice keeps the output", []string{"echo hello", binary + " last", binary + " last"}, "hello"},
		{"no earlier command", nil, "axo: no earlier command found, is the zsh hook loaded?"},
	}

	for i, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			socket := fmt.Sprintf("axo-test-%d-%d", os.Getpid(), i)
			tmux := func(args ...string) string {
				out, err := exec.Command("tmux", append([]string{"-L", socket, "-f", "/dev/null"}, args...)...).CombinedOutput()
				if err != nil {
					t.Fatalf("tmux %v: %s", args, out)
				}
				return string(out)
			}
			tmux("new-session", "-d", "-x", "80", "-y", "24", "-e", "ZDOTDIR="+dir, "zsh -d -i")
			defer exec.Command("tmux", "-L", socket, "kill-server").Run()
			os.Remove(filepath.Join(dir, "clipboard"))

			result := filepath.Join(dir, fmt.Sprintf("result-%d", i))
			commands := append(test.commands, binary+" last --print > "+result+" 2>&1; touch "+result+".done")
			for _, command := range commands {
				time.Sleep(400 * time.Millisecond)
				tmux("send-keys", "-l", command)
				tmux("send-keys", "Enter")
			}
			waitFor(t, result+".done")

			got, err := os.ReadFile(result)
			if err != nil {
				t.Fatal(err)
			}
			if copied, err := os.ReadFile(filepath.Join(dir, "clipboard")); err == nil && string(copied) != test.want {
				t.Errorf("copied %q, want %q", copied, test.want)
			}
			if strings.TrimRight(string(got), "\n") != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func fakeClipboard(t *testing.T, dir string) {
	t.Helper()
	scripts := map[string]string{
		"wl-copy":  "#!/bin/sh\ncat > " + filepath.Join(dir, "clipboard") + "\n",
		"wl-paste": "#!/bin/sh\ncat " + filepath.Join(dir, "clipboard") + "\n",
	}
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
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
