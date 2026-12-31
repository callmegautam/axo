package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCompareEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, ".env.example", "A=\nexport B=1\n# C=\n")
	write(t, ".env", "B=\"line\nX=not a key\"\nD=2\n")
	got, err := CompareEnv(".env.example", ".env")
	if err != nil || !slices.Equal(got.Missing, []string{"A"}) || !slices.Equal(got.Extra, []string{"D"}) {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestScripts(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, "package.json", `{"scripts":{"dev":"x"}}`)
	write(t, "bun.lock", "")
	write(t, "Makefile", "VERSION := 1\n.PHONY: build\nbuild: deps\n\tgo build\n")
	scripts, err := Scripts(".")
	if err != nil || len(scripts) != 2 || scripts[0].Argv[0] != "bun" || scripts[1].Name != "build" {
		t.Errorf("got %+v %v", scripts, err)
	}
}

func TestRemovable(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, "app/package.json", "{}")
	write(t, "app/node_modules/x/index.js", "1")
	write(t, "notes/build/keep.txt", "mine")
	found, err := Removable(".")
	if err != nil || len(found) != 1 || found[0].Path != filepath.Join("app", "node_modules") {
		t.Errorf("got %+v %v", found, err)
	}
}
