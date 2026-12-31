package project

import (
	"os"
	"regexp"
	"slices"
)

var envKey = regexp.MustCompile(`(?m)^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_.]*)\s*=(?:\s*"(?:\\.|[^"\\])*"|\s*'[^']*'|.*)`)

type EnvDifference struct {
	Missing []string `json:"missing"`
	Extra   []string `json:"extra"`
}

func envKeys(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, match := range envKey.FindAllSubmatch(data, -1) {
		keys = append(keys, string(match[1]))
	}
	slices.Sort(keys)
	return slices.Compact(keys), nil
}

func without(keys, others []string) []string {
	result := []string{}
	for _, key := range keys {
		if !slices.Contains(others, key) {
			result = append(result, key)
		}
	}
	return result
}

func CompareEnv(example, file string) (EnvDifference, error) {
	wanted, err := envKeys(example)
	if err != nil {
		return EnvDifference{}, err
	}
	actual, err := envKeys(file)
	if err != nil {
		return EnvDifference{}, err
	}
	return EnvDifference{Missing: without(wanted, actual), Extra: without(actual, wanted)}, nil
}
