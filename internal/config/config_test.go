package config

import (
	"slices"
	"testing"
)

func TestApply(t *testing.T) {
	config := Config{Aliases: map[string][]string{"p": {"port"}}, Defaults: map[string][]string{"port": {"--json"}}}
	if got := config.Apply([]string{"p", "3000"}); !slices.Equal(got, []string{"port", "--json", "3000"}) {
		t.Errorf("got %q", got)
	}
}
