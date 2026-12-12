package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaFormatCLI(t *testing.T) {
	t.Parallel()
	for _, format := range []string{"json-schema", "openai", "openai-responses", "anthropic", "mcp"} {
		t.Run(format, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(context.Background(), []string{"schema", "export", "--format", format}, nil, &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			// #nosec G304 -- Fixed test table selects committed fixture names.
			want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "schemas", format+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), want) {
				t.Fatal("CLI export differs from golden")
			}
			out.Reset()
			if err := run(context.Background(), []string{"schema", "export", "--format", format, "--tool", "list_capabilities"}, nil, &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(out.Bytes(), []byte(`"name": "list_capabilities"`)) || bytes.Contains(out.Bytes(), []byte(`"name": "build_move_command"`)) {
				t.Fatal("filter not applied")
			}
		})
	}
	for _, args := range [][]string{{"schema", "export", "--format", "bad"}, {"schema", "export", "--tool", "register_capture"}, {"schema", "export", "--strict"}, {"schema", "export", "extra"}} {
		if err := run(context.Background(), args, nil, io.Discard, io.Discard); err == nil {
			t.Fatal(args)
		}
	}
}

func TestMCPFlagsAndAudit(t *testing.T) {
	t.Parallel()
	auditPath := filepath.Join(t.TempDir(), "audit.jsonl")
	input := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_capabilities","arguments":{}}}` + "\n"
	var out, diagnostics bytes.Buffer
	if err := run(context.Background(), []string{"mcp", "--audit", auditPath, "--timeout", "1s"}, strings.NewReader(input), &out, &diagnostics); err != nil {
		t.Fatal(err)
	}
	if diagnostics.Len() != 0 || bytes.Count(out.Bytes(), []byte{'\n'}) != 1 {
		t.Fatal("stdout/stderr contamination")
	}
	// #nosec G304 -- Test-owned audit file under t.TempDir, never agent input.
	audit, err := os.ReadFile(auditPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(audit, []byte{'\n'}) != 1 || !bytes.Contains(audit, []byte(`"tool":"list_capabilities"`)) {
		t.Fatal("missing audit")
	}
	for _, args := range [][]string{{"mcp", "--http", "127.0.0.1:0"}, {"mcp", "--timeout", "0s"}, {"mcp", "extra"}, {"mcp", "--config", filepath.Join(t.TempDir(), "missing.yaml")}} {
		if err := run(context.Background(), args, strings.NewReader(""), io.Discard, io.Discard); err == nil {
			t.Fatal(args)
		}
	}
}
