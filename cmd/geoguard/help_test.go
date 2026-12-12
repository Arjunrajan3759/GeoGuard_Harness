package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIHelp(t *testing.T) {
	t.Parallel()
	commands := []string{"", "demo", "eval", "serve", "mcp", "schema", "schema export", "config", "config validate", "version", "schemas"}
	for _, command := range commands {
		for _, option := range []string{"-h", "--help"} {
			t.Run(command+option, func(t *testing.T) {
				t.Parallel()
				args := append(strings.Fields(command), option)
				var out, diagnostics bytes.Buffer
				if err := run(context.Background(), args, strings.NewReader(""), &out, &diagnostics); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(out.String(), "Usage: geoguard") || diagnostics.Len() != 0 {
					t.Fatalf("stdout=%q stderr=%q", out.String(), diagnostics.String())
				}
				if strings.HasPrefix(command, "schema") {
					for _, flag := range []string{"-format", "-tool", "openai-responses", "anthropic", "mcp"} {
						if !strings.Contains(out.String(), flag) {
							t.Errorf("help missing %s: %s", flag, &out)
						}
					}
				}
			})
		}
	}
	var out, diagnostics bytes.Buffer
	if err := run(context.Background(), []string{"help"}, strings.NewReader(""), &out, &diagnostics); err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"demo", "eval", "serve", "mcp", "schema", "config", "version"} {
		found := false
		for _, line := range strings.Split(out.String(), "\n") {
			if strings.HasPrefix(line, "  "+command+" ") && strings.TrimSpace(strings.TrimPrefix(line, "  "+command)) != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("top-level help missing %s and its description", command)
		}
	}
}

func TestHelpDoesNotOpenConfigAuditOrInput(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"serve", "mcp"} {
		path := filepath.Join(t.TempDir(), "audit.jsonl")
		var out, diagnostics bytes.Buffer
		err := run(context.Background(), []string{command, "--config", "missing.yaml", "--audit", path, "--help"}, brokenReader{}, &out, &diagnostics)
		if err != nil || diagnostics.Len() != 0 {
			t.Fatalf("%s: %v; %s", command, err, &diagnostics)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("help created audit file: %v", err)
		}
	}
}

func TestUnknownCommandPrintsUsageOnStderr(t *testing.T) {
	t.Parallel()
	var out, diagnostics bytes.Buffer
	if err := run(context.Background(), []string{"unknown"}, strings.NewReader(""), &out, &diagnostics); err == nil {
		t.Fatal("unknown command succeeded")
	}
	if out.Len() != 0 || !strings.Contains(diagnostics.String(), "Usage: geoguard") {
		t.Fatalf("stdout=%q stderr=%q", out.String(), diagnostics.String())
	}
}
