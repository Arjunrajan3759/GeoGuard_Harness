package testutil_test

import (
	"gopkg.in/yaml.v3"
	"os"
	"strings"
	"testing"
)

func TestReleaseHygiene(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ path, text string }{{"../../LICENSE", "Copyright (c) 2026 Arjun K Rajan"}, {"../../README.md", "## Security"}, {"../../docs/LIMITATIONS.md", "consistent"}} {
		b, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), tc.text) {
			t.Fatal(tc.path)
		}
	}
	b, err := os.ReadFile("../../.github/workflows/check.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Strategy struct {
				Matrix struct {
					OS []string `yaml:"os"`
					Go []string `yaml:"go"`
				} `yaml:"matrix"`
			} `yaml:"strategy"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &workflow); err != nil {
		t.Fatal(err)
	}
	if len(workflow.Jobs["tests"].Strategy.Matrix.OS) != 2 {
		t.Fatal("missing OS matrix")
	}
}
