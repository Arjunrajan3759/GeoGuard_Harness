package toolcatalog

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExportGolden(t *testing.T) {
	t.Parallel()
	for _, format := range []string{"json-schema", "openai", "openai-responses", "anthropic", "mcp"} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()
			value, err := Export(format, "")
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.MarshalIndent(value, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			data = append(data, '\n')
			// #nosec G304 -- Format comes only from this fixed test table.
			want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "schemas", format+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, want) {
				t.Fatal("schema changed: review and regenerate golden deliberately")
			}
			if bytes.Contains(data, []byte{'\r'}) {
				t.Fatal("CRLF output")
			}
		})
	}
	for _, format := range []string{"json-schema", "openai", "openai-responses", "anthropic", "mcp"} {
		value, err := Export(format, "list_capabilities")
		if err != nil {
			t.Fatal(err)
		}
		if len(value.([]any)) != 1 {
			t.Fatal(value)
		}
	}
	for _, tc := range [][2]string{{"invalid", ""}, {"openai", "register_capture"}} {
		if _, err := Export(tc[0], tc[1]); err == nil {
			t.Fatal("accepted unknown format/tool")
		}
	}
}
