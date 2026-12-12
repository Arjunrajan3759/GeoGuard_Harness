// Package toolcatalog derives transport metadata from the semantic tool schemas.
package toolcatalog

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

// Annotations describe computation only: commands are data, never actuation.
type Annotations struct {
	ReadOnly    bool `json:"readOnlyHint"`
	Destructive bool `json:"destructiveHint"`
	Idempotent  bool `json:"idempotentHint"`
	OpenWorld   bool `json:"openWorldHint"`
}

// Tool is the MCP tool representation with the original input schema.
type Tool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations Annotations     `json:"annotations"`
}

// List returns all semantic tools in deterministic name order.
func List() ([]Tool, error) {
	schemas, err := tools.Schemas()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	descriptions := tools.ToolDescriptions()
	result := make([]Tool, 0, len(names))
	for _, name := range names {
		result = append(result, Tool{name, strings.ReplaceAll(name, "_", " "), descriptions[name], schemas[name], Annotations{ReadOnly: true, Idempotent: true}})
	}
	return result, nil
}

// Export derives provider definitions without modifying optional field semantics.
// json-schema preserves the historical CLI function-definition array.
func Export(format, filter string) (any, error) {
	catalog, err := List()
	if err != nil {
		return nil, err
	}
	if filter != "" {
		found := false
		for _, tool := range catalog {
			if tool.Name == filter {
				catalog = []Tool{tool}
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown tool; try list_capabilities, triangulate_object or build_move_command")
		}
	}
	result := make([]any, 0, len(catalog))
	for _, tool := range catalog {
		switch format {
		case "json-schema", "openai":
			result = append(result, struct {
				Type     string   `json:"type"`
				Function function `json:"function"`
			}{"function", function{tool.Name, tool.Description, tool.InputSchema}})
		case "openai-responses":
			result = append(result, struct {
				Type string `json:"type"`
				function
				Strict bool `json:"strict"`
			}{"function", function{tool.Name, tool.Description, tool.InputSchema}, false})
		case "anthropic":
			result = append(result, struct {
				Name        string          `json:"name"`
				Description string          `json:"description"`
				Schema      json.RawMessage `json:"input_schema"`
			}{tool.Name, tool.Description, tool.InputSchema})
		case "mcp":
			result = append(result, tool)
		default:
			return nil, fmt.Errorf("unknown schema format; try json-schema, openai, openai-responses, anthropic or mcp")
		}
	}
	return result, nil
}

type function struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}
