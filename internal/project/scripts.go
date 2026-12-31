package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

type Script struct {
	Name string
	Argv []string
}

var (
	makeTarget = regexp.MustCompile(`(?m)^([A-Za-z0-9][A-Za-z0-9_./-]*)\s*:([^=]|$)`)
	justRecipe = regexp.MustCompile(`(?m)^@?([A-Za-z0-9][A-Za-z0-9_-]*)(?:\s+[^:=\n]*)?:([^=]|$)`)
)

var lockFiles = []struct{ file, manager string }{
	{"bun.lock", "bun"}, {"bun.lockb", "bun"}, {"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"},
}

func packageManager(folder string) string {
	for _, lock := range lockFiles {
		if _, err := os.Stat(filepath.Join(folder, lock.file)); err == nil {
			return lock.manager
		}
	}
	return "npm"
}

func Scripts(folder string) ([]Script, error) {
	var scripts []Script
	if data, err := os.ReadFile(filepath.Join(folder, "package.json")); err == nil {
		var manifest struct {
			Scripts map[string]string `json:"scripts"`
		}
		if err := json.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("package.json: %w", err)
		}
		var names []string
		for name := range manifest.Scripts {
			names = append(names, name)
		}
		slices.Sort(names)
		manager := packageManager(folder)
		for _, name := range names {
			scripts = append(scripts, Script{name, []string{manager, "run", name}})
		}
	}
	for _, source := range []struct {
		tool    string
		pattern *regexp.Regexp
		files   []string
	}{
		{"make", makeTarget, []string{"Makefile", "makefile", "GNUmakefile"}},
		{"just", justRecipe, []string{"justfile", "Justfile", ".justfile"}},
	} {
		for _, file := range source.files {
			data, err := os.ReadFile(filepath.Join(folder, file))
			if err != nil {
				continue
			}
			for _, match := range source.pattern.FindAllStringSubmatch(string(data), -1) {
				scripts = append(scripts, Script{match[1], []string{source.tool, match[1]}})
			}
			break
		}
	}
	if len(scripts) == 0 {
		return nil, errors.New("no package.json scripts, Makefile or justfile here")
	}
	return scripts, nil
}
