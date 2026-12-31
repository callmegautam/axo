package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// Config holds aliases ("p": ["port"]) and default flags per command ("serve": ["--timeout=30m"]).
type Config struct {
	Aliases  map[string][]string `json:"aliases"`
	Defaults map[string][]string `json:"defaults"`
}

func Path() string {
	if path := os.Getenv("AXO_CONFIG"); path != "" {
		return path
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "axo", "config.json")
}

func Load() (Config, error) {
	var config Config
	data, err := os.ReadFile(Path())
	if errors.Is(err, fs.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, err
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("%s: %w", Path(), err)
	}
	return config, nil
}

// Apply expands an alias and puts defaults first, so typed flags win.
func (c Config) Apply(args []string) []string {
	if len(args) == 0 {
		return []string{}
	}
	if expanded, ok := c.Aliases[args[0]]; ok && len(expanded) > 0 {
		args = slices.Concat(expanded, args[1:])
	}
	return slices.Concat([]string{args[0]}, c.Defaults[args[0]], args[1:])
}
